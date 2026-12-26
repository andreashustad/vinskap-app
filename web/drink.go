package web

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"vinskap/label"
	"vinskap/match"
	"vinskap/store"
)

func drinkURL(id int64) string { return "/annet/" + strconv.FormatInt(id, 10) }

// The kinds in the order of the list, with their Norwegian names.
var drinkKinds = []sorting{{label.Boxed, "Vin på boks"}, {"whisky", "Whisky"}, {"cognac or brandy", "Cognac og brandy"}, {"aquavit", "Akevitt"}, {"gin", "Gin"}, {"rum", "Rom"},
	{"tequila", "Tequila"}, {"vodka", "Vodka"}, {"liqueur", "Likør"}, {"beer or cider", "Øl og sider"}, {"other spirit", "Annet brennevin"}}

// drinkTypes are the parts of the bar over the list, with names that are short enough for a phone.
var drinkTypes = map[string]wineType{label.Boxed: {"boxed", "Boks"}, "whisky": {"whisky", "Whisky"}, "cognac or brandy": {"cognac", "Cognac"}, "aquavit": {"aquavit", "Akevitt"},
	"gin": {"gin", "Gin"}, "rum": {"rum", "Rom"}, "tequila": {"tequila", "Tequila"}, "vodka": {"vodka", "Vodka"}, "liqueur": {"liqueur", "Likør"}, "beer or cider": {"beer", "Øl"},
	"other spirit": {"other", "Annet"}}

func drinkKind(key string) string {
	if i := slices.IndexFunc(drinkKinds, func(k sorting) bool { return k.Key == key }); i >= 0 {
		return drinkKinds[i].Label
	}
	return ""
}

// levels are the four amounts, the fullest first.
var levels = []struct {
	Level, Top int // Top is where the drink stands in the drawing, which is 100 high
	Label      string
}{{3, 34, "Full"}, {2, 65, "Halv"}, {1, 84, "Snart tom"}, {0, 100, "Tom"}}

func levelName(level int) string { return levels[store.FullLevel-level].Label }

// drinkMaker and drinkTitle are the small and the large line. Many bottles have only one name.
func drinkMaker(d store.Drink) string {
	if d.Name == "" || strings.HasPrefix(strings.ToLower(d.Name), strings.ToLower(d.Maker)) { // Soerlie XO
		return ""
	}
	return pretty(d.Maker)
}

func drinkTitle(d store.Drink) string { return cmp.Or(pretty(d.Name), pretty(d.Maker), "Uten navn") }

// sizes are the boxes that are sold, in centilitres.
var sizes = []struct {
	Size  int
	Label string
}{{150, "1,5 liter"}, {200, "2 liter"}, {225, "2,25 liter"}, {300, "3 liter"}, {500, "5 liter"}, {1000, "10 liter"}}

// boxFacts are the size, the price of a bottle of it, and when it was opened.
func boxFacts(d store.Drink) (parts []string) {
	for _, s := range sizes {
		if s.Size == d.Size {
			parts = append(parts, s.Label)
		}
	}
	if d.Price != 0 {
		parts = append(parts, strconv.Itoa(d.PerBottle())+" kr per flaske")
	}
	if !d.Opened.IsZero() {
		parts = append(parts, "åpnet "+strings.ToLower(date(d.Opened, time.Now())))
	}
	return parts
}

func drinkFacts(d store.Drink) string {
	var parts []string
	if d.Boxed() && !d.Draft {
		parts = boxFacts(d)
	}
	if d.Age != 0 {
		parts = append(parts, strconv.Itoa(d.Age)+" år")
	}
	if d.Alcohol != 0 {
		parts = append(parts, percent(d.Alcohol))
	}
	if d.Size != 0 && !d.Boxed() {
		parts = append(parts, strconv.Itoa(d.Size)+" cl")
	}
	return strings.Join(parts, " · ")
}

// spot is a place where bottles stand.
type spot struct {
	Name  string
	Count int
}

// spots lists the places for other bottles, with the most used first. Before the first bottle there is one to start with.
func spots(all []store.Place) []spot {
	var out []spot
	for _, p := range all {
		if p.Other {
			out = append(out, spot{Name: p.Name, Count: p.Drinks})
		}
	}
	if len(out) == 0 {
		return []spot{{Name: "Barskapet"}}
	}
	slices.SortStableFunc(out, func(a, b spot) int { return cmp.Compare(b.Count, a.Count) })
	return out
}

var drinkSorts = []sorting{{"slag", "Slag"}, {"sted", "Sted"}, {"igjen", "Snart tom"}}

func (s *server) drinks(w http.ResponseWriter, r *http.Request, _ int64) error {
	all, err := s.st.Drinks()
	if err != nil {
		return err
	}
	v := view{Title: "Annet", Name: s.about.Name, Class: "docked wide", Dock: "skapet", Admin: s.person.Admin, Sorts: drinkSorts, Sort: drinkSorts[0].Key, ModelOK: s.worker.ModelOK()}
	if err := s.fillWaiting(&v); err != nil {
		return err
	}
	if sort := r.URL.Query().Get("sort"); slices.ContainsFunc(drinkSorts, func(s sorting) bool { return s.Key == sort }) {
		v.Sort = sort
	}
	kind := func(d store.Drink) int {
		return slices.IndexFunc(drinkKinds, func(k sorting) bool { return k.Key == d.Kind })
	}
	slices.SortStableFunc(all, func(a, b store.Drink) int {
		byKind := cmp.Or(cmp.Compare(kind(a), kind(b)), cmp.Compare(strings.ToLower(a.Maker+a.Name), strings.ToLower(b.Maker+b.Name)))
		switch v.Sort {
		case "sted":
			return cmp.Or(cmp.Compare(strings.ToLower(a.Place), strings.ToLower(b.Place)), byKind)
		case "igjen":
			return cmp.Or(cmp.Compare(a.Level, b.Level), byKind)
		}
		return byKind
	})
	v.fillDrinkTypes(all, r.URL.Query().Get("type"))
	for _, d := range all {
		if v.Type != "" && drinkTypes[d.Kind].Key != v.Type {
			continue
		}
		switch d.Level {
		case 0:
			v.Empty = append(v.Empty, d)
			continue
		case 1:
			v.Count++
		}
		v.Drinks = append(v.Drinks, d)
	}
	render(w, http.StatusOK, "drinks", v)
	return nil
}

// fillDrinkTypes makes the bar: the kinds of the bottles that are not empty, the most common first. A type that is not there counts
// as none.
func (v *view) fillDrinkTypes(all []store.Drink, only string) {
	count := map[string]int{}
	for _, d := range all {
		if d.Level > 0 {
			count[d.Kind]++
		}
	}
	for _, k := range drinkKinds {
		if n := count[k.Key]; n > 0 {
			v.Types = append(v.Types, typeCount{wineType: drinkTypes[k.Key], Count: n})
		}
	}
	slices.SortStableFunc(v.Types, func(a, b typeCount) int { return cmp.Compare(b.Count, a.Count) })
	for i, t := range v.Types {
		v.Types[i].Start = v.Total
		v.Total += t.Count
		if t.Key == only {
			v.Type = only
		}
	}
}

// drink shows one bottle. Until it has a place, the page is the last step of the intake.
func (s *server) drink(w http.ResponseWriter, r *http.Request, id int64) error {
	d, err := s.st.Drink(id)
	if err != nil {
		return err
	}
	if d.Draft || d.Off { // discarded by somebody else, or on its way through the queue again: its own page tells
		p, err := s.st.Photo(d.PhotoID)
		if err != nil {
			return err
		}
		if p.State != store.StateReady {
			return seeOther(w, r, photoURL(d.PhotoID))
		}
	}
	all, err := s.st.Drinks()
	if err != nil {
		return err
	}
	where, err := s.st.Places()
	if err != nil {
		return err
	}
	v := view{Title: drinkTitle(d), Class: "docked bleed", Dock: "-", Drink: &d, Spirit: spiritOf(d), Spots: spots(where)}
	if d.Draft {
		v.Title, v.Class, v.Saved = "Sett inn", "docked task", s.saved(r)
		v.Known = known(d, all)
	}
	render(w, http.StatusOK, "drink", v)
	return nil
}

// known lists the bottles that a new photo may be of: all the words of one name are in the other, and the age does not differ.
// It is only a question. Two bottles of the same are common, so a new bottle takes no extra tap.
func known(d store.Drink, all []store.Drink) []store.Drink {
	words := func(d store.Drink) []string { return match.Words(label.Reading{Producer: d.Maker, Wine: d.Name}) }
	within := func(a, b []string) bool {
		return len(a) > 0 && !slices.ContainsFunc(a, func(w string) bool { return !slices.Contains(b, w) })
	}
	mine := words(d)
	shared := func(o store.Drink) (n int) {
		for _, w := range words(o) {
			if slices.Contains(mine, w) {
				n++
			}
		}
		return n
	}
	var out []store.Drink
	for _, o := range all {
		theirs := words(o)
		if o.Level > 0 && (within(mine, theirs) || within(theirs, mine)) && (o.Age == d.Age || o.Age == 0 || d.Age == 0) {
			out = append(out, o)
		}
	}
	slices.SortStableFunc(out, func(a, b store.Drink) int { // the most words in common first, then the fewest others
		return cmp.Or(cmp.Compare(shared(b), shared(a)), cmp.Compare(len(words(a)), len(words(b))))
	})
	// Two of the same are asked about once, but only when it does not matter which one it is.
	out = slices.CompactFunc(out, func(a, b store.Drink) bool {
		return strings.EqualFold(a.Maker+" "+a.Name, b.Maker+" "+b.Name) && a.Place == b.Place && a.Level == b.Level
	})
	return out[:min(len(out), 2)]
}

// sameDrink drops the new photo of a bottle that is in the list, and leads to that bottle. The photo is kept as discarded.
func (s *server) sameDrink(w http.ResponseWriter, r *http.Request, id int64) error {
	d, err := s.st.Drink(id)
	if err != nil {
		return err
	}
	other, err := number(r.PostFormValue("flaske"))
	if err != nil {
		return err
	}
	if o, err := s.st.Drink(other); err != nil {
		return err
	} else if o.Draft {
		return store.ErrInvalid
	}
	if !d.Draft { // placed by somebody else in the meantime
		return seeOther(w, r, drinkURL(id))
	}
	if err := s.st.Discard(d.PhotoID); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	return seeOther(w, r, drinkURL(other))
}

// removeDrink is for a bottle that was put in by mistake. It leads to its photo, which has the way back.
func (s *server) removeDrink(w http.ResponseWriter, r *http.Request, id int64) error {
	d, err := s.st.Drink(id)
	if err != nil {
		return err
	}
	if err := s.st.RemoveDrink(id); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	return seeOther(w, r, photoURL(d.PhotoID))
}

func (s *server) placeDrink(w http.ResponseWriter, r *http.Request, id int64) error {
	if err := s.st.PlaceDrink(id, r.PostFormValue("place")); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	s.worker.Wake() // a new wine in a box has no type yet
	return seeOther(w, r, drinkURL(id))
}

// setBox saves what a box of wine cost, how large it is and when it was opened. What is not in the form stays.
func (s *server) setBox(w http.ResponseWriter, r *http.Request, id int64) error {
	d, err := s.st.Drink(id)
	if err != nil {
		return err
	}
	if r.PostForm.Has("price") {
		if d.Price, err = kroner(r.PostFormValue("price")); err != nil {
			return err
		}
	}
	if r.PostForm.Has("size") {
		if d.Size, err = strconv.Atoi(r.PostFormValue("size")); err != nil {
			return store.ErrInvalid
		}
	}
	// The form sends the day along with the price. Only a day that was changed there is one that somebody gave, and an old
	// page must not take away what the other one did in the meantime.
	if r.PostForm.Has("opened") && r.PostFormValue("opened") != r.PostFormValue("was") {
		d.Opened = time.Time{}
		if day := r.PostFormValue("opened"); day != "" {
			if d.Opened, err = time.ParseInLocation(time.DateOnly, day, time.Local); err != nil {
				return store.ErrInvalid
			}
		}
	}
	if err := s.st.SetBox(id, d.Price, d.Size, d.Opened); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	return seeOther(w, r, drinkURL(id))
}

// boxes are the boxes of wine as cards for the question about food, the open ones first.
func (s *server) boxes() (out []card, err error) {
	list, err := s.st.Boxes()
	if err != nil {
		return nil, err
	}
	for _, d := range list {
		c, err := s.boxCard(d)
		if err != nil {
			return nil, err
		}
		if d.Open() {
			out = slices.Insert(out, 0, c)
		} else {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *server) boxCard(d store.Drink) (card, error) {
	origin, _, err := s.st.Origin(d.Wine())
	return card{Bottle: store.Bottle{Wine: d.Wine(), PhotoID: d.PhotoID}, Type: typeOf(d.Wine(), origin), Price: d.PerBottle(), Box: &d}, err
}

func (s *server) levelDrink(w http.ResponseWriter, r *http.Request, id int64) error {
	level, err := strconv.Atoi(r.PostFormValue("level"))
	if err != nil {
		return store.ErrInvalid
	}
	if err := s.st.SetLevel(id, level); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	if level == 0 { // how was the wine in the box?
		d, err := s.st.Drink(id)
		if err != nil {
			return err
		}
		if p, err := s.st.Photo(d.PhotoID); err != nil {
			return err
		} else if p.Tasting != 0 {
			return seeOther(w, r, tastingURL(p.Tasting))
		}
	}
	return seeOther(w, r, drinkURL(id))
}

func (s *server) editDrink(w http.ResponseWriter, r *http.Request, id int64) error {
	d := label.Drink{Maker: r.PostFormValue("maker"), Name: r.PostFormValue("name"), Kind: r.PostFormValue("kind")}
	var err error
	if v := strings.TrimSpace(r.PostFormValue("age")); v != "" {
		if d.Age, err = strconv.Atoi(v); err != nil {
			return store.ErrInvalid
		}
	}
	if v := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(r.PostFormValue("alcohol")), "%")); v != "" {
		if d.Alcohol, err = strconv.ParseFloat(strings.Replace(v, ",", ".", 1), 64); err != nil {
			return store.ErrInvalid
		}
	}
	size := 0
	if r.PostForm.Has("size") {
		if v := strings.TrimSpace(r.PostFormValue("size")); v != "" {
			if size, err = strconv.Atoi(v); err != nil {
				return store.ErrInvalid
			}
		}
	} else if now, err := s.st.Drink(id); err != nil { // a page from before there was a size
		return err
	} else if !now.Boxed() {
		size = now.Size
	}
	if err := s.st.EditDrink(id, d, size); err != nil {
		return err
	}
	s.worker.Wake() // a wine in a box may have another name now
	return seeOther(w, r, drinkURL(id))
}

// isWine and notWine move an intake photo between the two halves, when the model was wrong.
func (s *server) isWine(w http.ResponseWriter, r *http.Request, id int64) error {
	d, err := s.st.Drink(id)
	if err != nil {
		return err
	}
	if err := s.st.IsWine(id); errors.Is(err, store.ErrConflict) {
		return seeOther(w, r, drinkURL(id))
	} else if err != nil {
		return err
	}
	return seeOther(w, r, photoURL(d.PhotoID)+"?ny=1")
}

func (s *server) notWine(w http.ResponseWriter, r *http.Request, id int64) error {
	kind := ""
	if r.PostFormValue("boks") != "" {
		kind = label.Boxed
	}
	err := s.st.NotWine(id, kind)
	if err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	if err == nil && kind == "" {
		if err := s.readDrink(r, id); err != nil {
			log.Printf("web: photo %d, drink: %v", id, err)
		}
	}
	return seeOther(w, r, photoURL(id)) // leads on to the new page
}

// readDrink reads the label once more, as that of a bottle that is not wine. When it fails, the words that were read as a wine stay.
func (s *server) readDrink(r *http.Request, photo int64) error {
	image, err := s.st.Image(photo)
	if err != nil {
		return err
	}
	ctx, stop := context.WithTimeout(r.Context(), patience)
	defer stop()
	d, err := s.worker.Drink(ctx, image)
	if err != nil || d.Maker+d.Name == "" {
		return err
	}
	return s.st.SuggestDrink(photo, d)
}
