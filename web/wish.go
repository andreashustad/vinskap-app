package web

import (
	"net/http"

	"vinskap/store"
)

// wish is one line on the shopping list, or a wine that belongs there.
type wish struct {
	store.Wish
	Given string // what they thought of it
	Price int
	Shop  bool // with a link to the shop
}

func (s *server) wishes(w http.ResponseWriter, r *http.Request, _ int64) error {
	open, done, err := s.st.Wishes()
	if err != nil {
		return err
	}
	gone, err := s.st.RunOut()
	if err != nil {
		return err
	}
	verdicts, err := s.st.Verdicts()
	if err != nil {
		return err
	}
	people, err := s.st.People()
	if err != nil {
		return err
	}
	said, err := s.st.Said()
	if err != nil {
		return err
	}
	v := view{Title: "Handleliste", Class: "docked", Dock: "handleliste", Wanted: len(open)}
	for _, x := range open {
		line := wish{Wish: x, Shop: true, Price: said(x.Bottle.Wine).Price}
		if on, ok := s.st.VerdictOn(verdicts, x.Bottle.Wine); ok {
			line.Given = given(people, on)
		}
		v.Buy = append(v.Buy, line)
	}
	for _, x := range done {
		v.Bought = append(v.Bought, wish{Wish: x})
	}
	for _, x := range gone {
		v.Gone = append(v.Gone, wish{Wish: store.Wish{Bottle: x.Bottle, Tasting: x.ID}, Given: given(people, x)})
	}
	render(w, r, http.StatusOK, "wishes", v)
	return nil
}

// addWish puts a bottle, a wine from somewhere else or words on the list, and goes back to where the button was.
func (s *server) addWish(w http.ResponseWriter, r *http.Request, _ int64) error {
	ids := map[string]int64{}
	for _, name := range []string{"flaske", "drukket", "kvittering"} {
		if value := r.PostFormValue(name); value != "" {
			id, err := number(value)
			if err != nil {
				return err
			}
			ids[name] = id
		}
	}
	if err := s.st.AddWish(ids["flaske"], ids["drukket"], r.PostFormValue("tekst")); err != nil {
		return err
	}
	to := "/handleliste"
	switch {
	case r.PostFormValue("liste") != "":
	case ids["kvittering"] != 0:
		to = eventURL(ids["kvittering"]) + "#kjop"
	case ids["flaske"] != 0:
		to = wineURL(ids["flaske"]) + "#kjop"
	case ids["drukket"] != 0:
		to = tastingURL(ids["drukket"]) + "#kjop"
	}
	return seeOther(w, r, to)
}

func crossOff(done bool) handler {
	return func(s *server, w http.ResponseWriter, r *http.Request, id int64) error {
		if err := s.st.CrossOff(id, done); err != nil {
			return err
		}
		return seeOther(w, r, "/handleliste")
	}
}
