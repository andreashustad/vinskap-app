package web

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"vinskap/label"
	"vinskap/store"
)

func tastingURL(id int64) string { return "/drukket/" + strconv.FormatInt(id, 10) }

// rater is one person with the score of one wine. A tap on a glass is a form of its own, so that one tap saves.
type rater struct {
	store.Person
	store.Score
	Tasting int64
	Home    bool // the question on the front page: the answer leads back there
}

// raters gives everyone with access a row, also those who have not answered.
func raters(people []store.Person, t store.Tasting, home bool) []rater {
	var out []rater
	for _, p := range people {
		out = append(out, rater{p, t.Scores[p.ID], t.ID, home})
	}
	return out
}

// short fits a name over a narrow column: "Kari Anne" is "Kari A.".
func short(name string) string {
	first, rest, more := strings.Cut(name, " ")
	if !more {
		return first
	}
	return first + " " + string([]rune(rest)[:1]) + "."
}

var months = []string{"jan", "feb", "mars", "april", "mai", "juni", "juli", "aug", "sept", "okt", "nov", "des"}

// date says when in a few letters: "I dag", "I går", "20. des", "20. des 2025".
func date(at, now time.Time) string {
	day := func(t time.Time) string { return t.Format(time.DateOnly) }
	switch day(at) {
	case day(now):
		return "I dag"
	case day(now.AddDate(0, 0, -1)):
		return "I går"
	}
	s := strconv.Itoa(at.Day()) + ". " + months[at.Month()-1]
	if at.Year() != now.Year() {
		s += " " + strconv.Itoa(at.Year())
	}
	return s
}

// when is the day and the time: "20.12. 18:30", "20.12.2025 18:30".
func when(at, now time.Time) string {
	if at.Year() != now.Year() {
		return at.Format("02.01.2006 15:04")
	}
	return at.Format("02.01. 15:04")
}

// row is one line about something that was drunk: a bottle, or a wine with everything that was said about it.
type row struct {
	ID     int64 // the page it leads to
	Bottle store.Bottle
	When   string
	Marks  []mark
	Quotes []quote
}

// mark is the score of one person, "" without one.
type mark struct {
	Name, Text string
	Top        bool
}

type quote struct{ Name, Text string }

// decimal writes a score or an average: "4", "4,3".
func decimal(v float64) string {
	return strings.TrimSuffix(strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1), ",0")
}

func quotes(people []store.Person, t store.Tasting) (out []quote) {
	for _, p := range people {
		if words := t.Scores[p.ID].Words; words != "" {
			out = append(out, quote{p.Name, words})
		}
	}
	return out
}

func rowOf(people []store.Person, t store.Tasting) row {
	r := row{ID: t.ID, Bottle: t.Bottle, When: date(t.At, time.Now()), Quotes: quotes(people, t)}
	if t.Place != "" || t.Event == 0 { // at home goes without saying
		r.When += ", " + whereDrunk(t)
	}
	for _, p := range people {
		m := mark{Name: p.Name, Top: t.Scores[p.ID].Score == 5}
		if n := t.Scores[p.ID].Score; n != 0 {
			m.Text = strconv.Itoa(n)
		}
		r.Marks = append(r.Marks, m)
	}
	return r
}

func rowsOf(people []store.Person, list []store.Tasting) (out []row) {
	for _, t := range list {
		out = append(out, rowOf(people, t))
	}
	return out
}

// wineRow is a wine with its averages and the last words about it.
func wineRow(people []store.Person, v store.Verdict) row {
	last := date(v.At, time.Now())
	if strings.HasPrefix(last, "I ") {
		last = strings.ToLower(last)
	}
	last = strings.ReplaceAll(last, " ", "\u00a0") // the day on one line
	r := row{ID: v.ID, Bottle: v.Bottle, When: "Drukket én gang, " + last, Quotes: quotes(people, v.Quote)}
	if v.Times > 1 {
		r.When = "Drukket " + strconv.Itoa(v.Times) + " ganger, sist " + last
	}
	for _, p := range people {
		m := mark{Name: p.Name, Top: v.Average[p.ID] == 5}
		if a := v.Average[p.ID]; a != 0 {
			m.Text = decimal(a)
		}
		r.Marks = append(r.Marks, m)
	}
	return r
}

// given says what they thought of a wine: "Dere ga den 4 og 3", "Kari ga den 4". Empty without a score.
func given(people []store.Person, v store.Verdict) string {
	var who, scores []string
	for _, p := range people {
		if a := v.Average[p.ID]; a != 0 {
			who, scores = append(who, p.Name), append(scores, decimal(a))
		}
	}
	switch len(who) {
	case 0:
		return ""
	case 1:
		return who[0] + " ga den " + scores[0]
	}
	last := len(scores) - 1
	return "Dere ga den " + strings.Join(scores[:last], ", ") + " og " + scores[last]
}

func whereDrunk(t store.Tasting) string {
	if t.Event == 0 {
		return cmp.Or(t.Place, "ute")
	}
	return cmp.Or(t.Place, "hjemme")
}

// ask puts the question about the bottle that was taken out last on the front page.
func (s *server) ask(v *view) error {
	open, err := s.st.Unanswered()
	if err != nil || len(open) == 0 {
		return err
	}
	people, err := s.st.People()
	if err != nil || len(people) == 0 {
		return err // without people there is nobody to ask
	}
	v.Tasting, v.Raters, v.Count = &open[0], raters(people, open[0], true), len(open)-1
	return nil
}

func (s *server) tastings(w http.ResponseWriter, r *http.Request, _ int64) error {
	list, err := s.st.Tastings()
	if err != nil {
		return err
	}
	people, err := s.st.People()
	if err != nil {
		return err
	}
	open, _, err := s.st.Wishes()
	if err != nil {
		return err
	}
	not, err := s.st.NotDrunk()
	if err != nil {
		return err
	}
	v := view{Title: "Drukket", Class: "docked", Dock: "drukket", People: people, Total: len(list), Wanted: len(open), Rest: rowsOf(people, not),
		Sorts: []sorting{{"nyeste", "Nyeste"}}, Sort: "nyeste"}
	if len(people) > 1 {
		v.Sorts = append(v.Sorts, sorting{"begge", "Best likt"})
	}
	for _, p := range people {
		v.Sorts = append(v.Sorts, sorting{strconv.FormatInt(p.ID, 10), p.Name})
	}
	if sort := r.URL.Query().Get("sort"); slices.ContainsFunc(v.Sorts, func(s sorting) bool { return s.Key == sort }) {
		v.Sort = sort
	}
	if v.Sort == "nyeste" {
		list, v.Cut = first(r, list)
		v.Rows = rowsOf(people, list)
		render(w, r, http.StatusOK, "tastings", v)
		return nil
	}
	// By score there is one line per wine. The one drunk last comes first, and stays so among equals.
	wines, err := s.st.Verdicts()
	if err != nil {
		return err
	}
	rank := func(v store.Verdict) (low, sum float64) { // among equals, more people who liked it is better
		for _, p := range people {
			sum += v.Average[p.ID]
		}
		return v.Low(people), sum
	}
	if person, err := strconv.ParseInt(v.Sort, 10, 64); err == nil {
		rank = func(v store.Verdict) (float64, float64) { return v.Average[person], 0 }
	}
	slices.SortStableFunc(wines, func(a, b store.Verdict) int {
		lowA, sumA := rank(a)
		lowB, sumB := rank(b)
		return cmp.Or(cmp.Compare(lowB, lowA), cmp.Compare(sumB, sumA))
	})
	wines, v.Cut = first(r, wines)
	for _, wine := range wines {
		v.Rows = append(v.Rows, wineRow(people, wine))
	}
	render(w, r, http.StatusOK, "tastings", v)
	return nil
}

func (s *server) tasting(w http.ResponseWriter, r *http.Request, id int64) error {
	t, err := s.st.Tasting(id)
	if err != nil {
		return err
	}
	people, err := s.st.People()
	if err != nil {
		return err
	}
	same, err := s.st.SameWine(t.Bottle)
	if err != nil {
		return err
	}
	v := view{Title: title(t.Bottle.Wine), Class: "docked bleed", Dock: "-", Tasting: &t, Bottle: t.Bottle, Wine: t.Bottle.Wine,
		Raters: raters(people, t, false), Places: places(same), ModelOK: s.worker.ModelOK()}
	if v.Grapes, v.Area, err = s.lore(t.Bottle); err != nil {
		return err
	}
	if v.Listed, err = s.st.Wished(t.Bottle.Wine, t.ID); err != nil {
		return err
	}
	if t.Event == 0 {
		if v.Photo, err = s.st.Photo(t.Bottle.PhotoID); err != nil {
			return err
		}
		unread := v.Photo.State == store.StateQueued || v.Photo.State == store.StateReading
		if v.Refresh = unread && v.ModelOK; v.Refresh {
			v.Dock = "" // no camera on a page that refreshes itself
		}
	}
	render(w, r, http.StatusOK, "tasting", v)
	return nil
}

// score saves a tap on a glass, or the words of a person. Two people share a phone at the table, so each may answer for the other.
func (s *server) score(w http.ResponseWriter, r *http.Request, id int64) error {
	person, err := number(r.PostFormValue("person"))
	if err != nil {
		return err
	}
	if r.PostForm.Has("words") {
		err = s.st.SetWords(id, person, r.PostFormValue("words"))
	} else {
		var score int
		if score, err = strconv.Atoi(r.PostFormValue("score")); err != nil {
			return store.ErrInvalid
		}
		err = s.st.SetScore(id, person, score) // 0 takes it away
	}
	if err != nil {
		return err
	}
	if r.PostFormValue("hjem") != "" {
		t, err := s.st.Tasting(id)
		if err != nil {
			return err
		}
		if t.Open {
			return seeOther(w, r, "/")
		}
	}
	return seeOther(w, r, tastingURL(id)) // the last answer: show what was saved
}

func (s *server) closeTasting(w http.ResponseWriter, r *http.Request, id int64) error {
	drunk := r.PostFormValue("drukket") == "1"
	if err := s.st.CloseTasting(id, drunk); err != nil {
		return err
	}
	if r.PostFormValue("hjem") != "" {
		return seeOther(w, r, "/")
	}
	return seeOther(w, r, tastingURL(id)) // a score there takes a slip of the finger back
}

// editTasting saves the place and the day, and the name when one is typed: a photo that is not read yet has none.
func (s *server) editTasting(w http.ResponseWriter, r *http.Request, id int64) error {
	wine, err := nameForm(r)
	if err != nil {
		return err
	}
	t, err := s.st.Tasting(id)
	if err != nil {
		return err
	}
	wine = onto(r, wine, t.Bottle.Wine)
	var day time.Time
	if r.PostForm.Has("day") && !unchanged(r, "day") {
		if day, err = time.ParseInLocation(time.DateOnly, r.PostFormValue("day"), time.Local); err != nil || day.IsZero() {
			return store.ErrInvalid
		}
	}
	var place *string
	if r.PostForm.Has("place") && !unchanged(r, "place") {
		place = &r.PostForm["place"][0]
	}
	if err := s.st.EditTasting(id, wine, place, day); err != nil {
		return err
	}
	s.worker.Wake() // the name may be new
	return seeOther(w, r, tastingURL(id))
}

// nameForm reads the text fields of a wine.
func nameForm(r *http.Request) (w label.Reading, err error) {
	w = label.Reading{Producer: r.PostFormValue("producer"), Wine: r.PostFormValue("wine"),
		Cuvee: r.PostFormValue("cuvee"), Region: r.PostFormValue("region")}
	if v := strings.TrimSpace(r.PostFormValue("vintage")); v != "" {
		if w.Vintage, err = strconv.Atoi(v); err != nil || w.Vintage == 0 {
			return w, store.ErrInvalid
		}
	}
	return w, nil
}
