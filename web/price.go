package web

import (
	"cmp"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"vinskap/store"
)

var amount = regexp.MustCompile(`^[0-9]{1,5}([.,][0-9]{1,2})?$`)

// kroner reads a price as people write it: "130", "129,90", or nothing. A thousand with a dot is refused, not misread.
func kroner(s string) (int, error) {
	s = strings.Join(strings.Fields(s), "")
	if s == "" {
		return 0, nil
	}
	if !amount.MatchString(s) {
		return 0, store.ErrInvalid
	}
	kr, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return int(math.Round(kr)), err
}

// prices is one field for each wine in the cabinet. Those without a price come first.
func (s *server) prices(w http.ResponseWriter, r *http.Request, _ int64) error {
	cards, err := s.cards()
	if err != nil {
		return err
	}
	slices.SortStableFunc(cards, func(a, b card) int {
		return cmp.Or(cmp.Compare(min(a.Price, 1), min(b.Price, 1)), byName(a, b))
	})
	render(w, r, http.StatusOK, "prices", view{Title: "Priser", Class: "docked", Dock: "-", Cards: cards})
	return nil
}

// setPrices saves the fields that were changed: "p7" is the price of the wine of bottle 7, and "w7" what the page showed.
// So two people can fill in the same page, and nobody clears what the other one wrote.
func (s *server) setPrices(w http.ResponseWriter, r *http.Request, _ int64) error {
	changed := map[int64]int{}
	for field := range r.PostForm {
		id, is := strings.CutPrefix(field, "p")
		if !is || strings.TrimSpace(r.PostFormValue(field)) == strings.TrimSpace(r.PostFormValue("w"+id)) {
			continue
		}
		bottle, err := number(id)
		if err != nil {
			return err
		}
		if changed[bottle], err = kroner(r.PostFormValue(field)); err != nil {
			return err
		}
	}
	for bottle, kr := range changed {
		if err := s.st.SetPrice(bottle, kr); err != nil {
			return err
		}
	}
	switch {
	case r.PostFormValue("stille") != "": // app.js saves a field when it is left
		w.WriteHeader(http.StatusNoContent)
		return nil
	case r.PostFormValue("kvittering") != "":
		event, err := number(r.PostFormValue("kvittering"))
		if err != nil {
			return err
		}
		return seeOther(w, r, eventURL(event))
	case r.PostFormValue("vin") != "":
		bottle, err := number(r.PostFormValue("vin"))
		if err != nil {
			return err
		}
		return seeOther(w, r, wineURL(bottle))
	}
	return seeOther(w, r, "/?sort=pris")
}
