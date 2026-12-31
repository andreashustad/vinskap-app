package web

import (
	"cmp"
	"context"
	"crypto/rand"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

const (
	maxDish    = 100              // letters, as in the form
	adviceTime = 25 * time.Second // below the 30 seconds that the server gives an answer
	maxAdvice  = 50
)

// advice is what the model suggested for one dish. The page is made from it each time, so that it shows what is left.
type advice struct {
	token, dish string
	picks       []pick
	left        int // wines that were not asked about, because they are saved for an occasion
	bad         int // or because somebody did not like them
	limit       int // the highest price that was asked about, 0 for any
}

type pick struct {
	id  int64 // of a bottle, or of a box
	box bool
	why string
}

// advices holds the last answers, so that the way back from a wine does not ask again.
// shortcut: they are gone after a restart. Use a table when old answers are worth something.
type advices struct {
	mu   sync.Mutex
	last []advice
}

func (a *advices) add(x advice) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.last = append(a.last, x)
	if len(a.last) > maxAdvice {
		a.last = slices.Delete(a.last, 0, 1)
	}
}

func (a *advices) find(token string) (advice, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := slices.IndexFunc(a.last, func(x advice) bool { return x.token == token })
	if i < 0 {
		return advice{}, false
	}
	return a.last[i], true
}

// oneDish makes one short line of what somebody wrote.
func oneDish(text string) string {
	dish := strings.Join(strings.Fields(text), " ")
	if runes := []rune(dish); len(runes) > maxDish {
		dish = string(runes[:maxDish])
	}
	return dish
}

// suggest asks the model which wines in the cabinet suit a dish.
func (s *server) suggest(w http.ResponseWriter, r *http.Request, _ int64) error {
	dish := oneDish(r.PostFormValue("rett"))
	all, err := s.cards()
	if err != nil {
		return err
	}
	boxes, err := s.boxes()
	if err != nil {
		return err
	}
	if dish == "" || len(all)+len(boxes) == 0 {
		return seeOther(w, r, "/")
	}
	// What is saved for an occasion is not for tonight, unless there is nothing else.
	open := slices.DeleteFunc(slices.Clone(all), func(c card) bool { return c.Keep })
	left := len(all) - len(open)
	if len(open) > 0 {
		all = open
	} else {
		left = 0
	}
	all = append(boxes, all...)
	people, err := s.st.People()
	if err != nil {
		return err
	}
	verdicts, err := s.st.Verdicts()
	if err != nil {
		return err
	}
	// Nor is a wine that one of them did not like, unless there is nothing else.
	good := slices.DeleteFunc(slices.Clone(all), func(c card) bool {
		on, _ := s.st.VerdictOn(verdicts, c.Bottle.Wine)
		low := on.Low(people)
		return low > 0 && low <= disliked
	})
	bad := len(all) - len(good)
	if len(good) > 0 {
		all = good
	} else {
		bad = 0
	}
	// One entry per name, the oldest vintage, and an open box before a full one. Two vintages of one wine would take two of the three places.
	var cards []card
	for _, c := range all {
		i := slices.IndexFunc(cards, func(o card) bool {
			return name(o.Bottle.Wine) == name(c.Bottle.Wine) && (o.Box == nil) == (c.Box == nil)
		})
		if i < 0 {
			cards = append(cards, c)
		} else if v := c.Bottle.Wine.Vintage; c.Box == nil && v != 0 && (v < cards[i].Bottle.Wine.Vintage || cards[i].Bottle.Wine.Vintage == 0) {
			cards[i] = c
		}
	}
	limit := 0
	if thrifty(dish) && r.PostFormValue("alle") == "" {
		if limit = cheapest(cards); limit > 0 {
			cards = slices.DeleteFunc(cards, func(c card) bool { return c.Price > limit || c.Price == 0 && !c.opened() })
		}
	}
	var opened []card
	cards = slices.DeleteFunc(cards, func(c card) bool {
		if c.opened() {
			opened = append(opened, c)
		}
		return c.opened()
	})
	ctx, cancel := context.WithTimeout(r.Context(), adviceTime)
	defer cancel()
	askBox := sync.OnceValues(func() ([]label.Pick, error) { return s.pair(ctx, dish, opened) })
	var early sync.WaitGroup
	if s.worker.Room(2) { // otherwise the bottles go first: the box must not take their time, or the last question of the day
		early.Go(func() { askBox() })
	}
	picks, err := s.pair(ctx, dish, cards)
	early.Wait()
	fromBox, boxErr := []label.Pick(nil), error(nil)
	if err == nil {
		fromBox, boxErr = askBox()
	}
	if boxErr != nil {
		log.Printf("web: food, box: %v", boxErr) // the bottles are an answer too
		if len(cards) == 0 {
			err = boxErr
		}
	}
	if err != nil {
		log.Printf("web: food: %v", err) // fixed texts, never the dish or the answer
		render(w, r, http.StatusServiceUnavailable, "suggestions", view{Title: "Vin til maten", Class: "docked", Dock: "-", Dish: dish,
			Message: "Fikk ikke noe forslag akkurat nå. Tjenesten kan være nede, eller dagens grense kan være nådd. Prøv igjen om litt."})
		return nil
	}
	a := advice{token: rand.Text(), dish: dish, left: left, bad: bad, limit: limit}
	add := func(c card, why string) {
		p := pick{id: c.Bottle.ID, why: why}
		if c.Box != nil {
			p.id, p.box = c.Box.ID, true
		}
		if len(a.picks) < 3 && !slices.ContainsFunc(a.picks, func(o pick) bool { return o.id == p.id && o.box == p.box }) {
			a.picks = append(a.picks, p)
		}
	}
	for _, p := range fromBox {
		c := opened[p.Wine]
		if len(cards) == 0 || slices.ContainsFunc(picks, func(o label.Pick) bool { return cards[o.Wine].Type == c.Type }) {
			add(c, p.Why)
		}
	}
	// What they wrote about this dish themselves comes before the model, also when the model did not think of it.
	for i, c := range cards {
		if on, _ := s.st.VerdictOn(verdicts, c.Bottle.Wine); about(on, dish).ID != 0 {
			why := ""
			if at := slices.IndexFunc(picks, func(p label.Pick) bool { return p.Wine == i }); at >= 0 {
				why = picks[at].Why
			}
			add(c, why)
		}
	}
	for _, p := range picks {
		add(cards[p.Wine], p.Why)
	}
	if limit > 0 && len(a.picks) == 0 { // "telttur" is no dish to the model, but the cheapest are an answer
		slices.SortStableFunc(cards, func(a, b card) int { return cmp.Compare(a.Price, b.Price) })
		for _, c := range append(opened, cards...) {
			add(c, "")
		}
	}
	s.advice.add(a)
	return seeOther(w, r, "/mat/"+a.token)
}

// pair asks the model which of these wines suit a dish. Without wines there is no question.
func (s *server) pair(ctx context.Context, dish string, cards []card) ([]label.Pick, error) {
	var list []string
	for _, c := range cards {
		list = append(list, describe(c))
	}
	if len(list) == 0 {
		return nil, nil
	}
	return s.worker.Pair(ctx, dish, list)
}

// opened tells whether it is a box that somebody has opened. Such a box should be drunk, so it comes first when it suits the
// dish. It gets a question of its own, and counts only when a wine of the same colour is among the ordinary answers.
//
// Measured on 2026-12-25 with an invented red and an invented white box, each like a wine whose answers are known, and the 33
// dishes. Among the 24 wines the model named the box 23 of the 64 times it suits, because it has only three places. Asked alone
// 56, but also twice of 16 with a dish it is wrong for, such as white wine to beef. With the same colour 48, and never wrong.
func (c card) opened() bool { return c.Box != nil && c.Box.Open() }

// disliked is the highest average, from the one who liked it least, of a wine that is not suggested.
//
// Measured on 2026-12-25 with 33 dishes in four orders of the list, 66 questions at a time, and invented
// scores: 63 and 64 fitting first wines without scores. With scores and words in the question to the model 60 and 56: it took
// a wine with a 5 that does not suit the dish. As it is here 63 and 61. With the liked wines first among those the model picked
// 59 and 58, and red wine before the one without alcohol for somebody who asked for that. So the model does not see the scores.
const disliked = 2

// thrifty tells whether the text asks for a cheap wine: sangria, a trip, or in so many words.
//
// Measured on 2026-12-25 with 13 such texts in two orders of the list and the real prices. A right and cheap wine came first 3 of
// 26 times without the prices, with a Barolo of 850 kroner for a trip. With the prices in the question to the model 22, and 5
// answers had a bottle over 200 kroner. When the model only gets the cheapest third 24, and none.
func thrifty(text string) bool {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	has := func(starts ...string) int {
		return slices.IndexFunc(words, func(w string) bool {
			return slices.ContainsFunc(starts, func(s string) bool { return strings.HasPrefix(w, s) })
		})
	}
	if i := has("billig", "rimelig"); i >= 0 {
		return i == 0 || words[i-1] != "ikke"
	}
	if slices.ContainsFunc(words, func(w string) bool { return slices.Contains(trips, w) }) || has("sangria", "gløgg", "hytte", "hytta") >= 0 {
		return true
	}
	return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(dear, w) }) && has("ikke", "spar", "uten") >= 0
}

var dear = strings.Fields("dyr dyrt dyre dyrere dyrest dyreste") // whole words: dyrestek is venison

var trips = strings.Fields("tur turen telttur skitur fjelltur båttur gåtur piknik")

// cheapest is the highest price among the cheapest third of the wines, and at least three of them. 0 when too few have a price.
func cheapest(cards []card) (limit int) {
	var prices []int
	for _, c := range cards {
		if c.Price > 0 {
			prices = append(prices, c.Price)
		}
	}
	slices.Sort(prices)
	if len(prices) < 3 {
		return 0
	}
	limit = prices[2]
	for i, p := range prices {
		// Wines with the same price go together.
		if last := i+1 == len(prices) || prices[i+1] != p; last && (i+1)*3 <= len(prices) {
			limit = max(limit, p)
		}
	}
	return limit
}

// common are words that say nothing about the dish: how somebody liked it, how it was made, and what kind of wine it was.
var common = strings.Fields("godt gode veldig passa passer passet perfekt nydelig litt mye ikke uten igjen kjøp skal noen andre over under etter sammen " +
	"stekt kokt grillet bakt ovnsbakt fersk varm kald saus middag middagen maten kveld helg " +
	"vinen rødvin hvitvin rosévin rosé musserende bobler champagne alkoholfri alkoholfritt")

// short3 are the dishes with fewer than four letters. Other short words are not about food.
var short3 = []string{"lam", "ost", "and", "sei"}

func foodWords(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	return slices.DeleteFunc(words, func(w string) bool {
		return utf8.RuneCountInString(w) < 4 && !slices.Contains(short3, w) || slices.Contains(common, w)
	})
}

// about finds the newest time they drank a wine, did not dislike it, and wrote a word of the dish: "Passa godt til Lutefisk".
func about(on store.Verdict, dish string) store.Tasting {
	words := foodWords(dish)
	for _, t := range on.All {
		text, low := "", 5
		for _, score := range t.Scores {
			text, low = text+" "+score.Words, min(low, score.Score)
		}
		if low > disliked && slices.ContainsFunc(foodWords(text), func(said string) bool {
			return slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, said) || strings.HasPrefix(said, w) })
		}) {
			return t
		}
	}
	return store.Tasting{}
}

// describe is one wine in words for the model: the name, and what the guide says about its type.
func describe(c card) string {
	wine := c.Bottle.Wine
	line := join(name(wine), year(wine.Vintage)) + ", " + c.Type.Label
	if e := guide.For(wine, c.origin); e != nil {
		line += ". " + e.Name + ": " + e.Taste
		if e.Food != "" {
			line += ". Passer til: " + e.Food
		}
		return line
	}
	return line + ". " + pretty(wine.Region)
}

// picked is the wine of a suggestion as it is now: the bottles that are left, or what is in the box.
func (s *server) picked(p pick, said func(label.Reading) store.Said) (card, error) {
	if p.box {
		d, err := s.st.Drink(p.id)
		if err != nil {
			return card{}, err
		}
		return s.boxCard(d)
	}
	b, err := s.st.Bottle(p.id)
	if err != nil {
		return card{}, err
	}
	same, err := s.st.SameWine(b)
	if err != nil {
		return card{}, err
	}
	left := len(same)
	if left == 0 {
		same = []store.Bottle{b}
	}
	c, err := s.cardOf(same)
	c.Count, c.Price = left, said(b.Wine).Price
	return c, err
}

// suggestions shows an answer again, with the shelves and numbers of now.
func (s *server) suggestions(w http.ResponseWriter, r *http.Request, _ int64) error {
	a, ok := s.advice.find(r.PathValue("token"))
	if !ok {
		return seeOther(w, r, "/")
	}
	v := view{Title: "Vin til maten", Class: "docked", Dock: "-", Dish: a.dish, Left: a.left, Bad: a.bad, Limit: a.limit}
	people, err := s.st.People()
	if err != nil {
		return err
	}
	verdicts, err := s.st.Verdicts()
	if err != nil {
		return err
	}
	said, err := s.st.Said()
	if err != nil {
		return err
	}
	for _, p := range a.picks {
		c, err := s.picked(p, said)
		if err != nil {
			return err
		}
		c.Why = p.why
		if on, ok := s.st.VerdictOn(verdicts, c.Bottle.Wine); ok {
			c.Given = given(people, on)
			if t := about(on, a.dish); t.ID != 0 {
				on.Quote = t
			}
			c.Quotes = quotes(people, on.Quote)
		}
		v.Cards = append(v.Cards, c)
	}
	render(w, r, http.StatusOK, "suggestions", v)
	return nil
}
