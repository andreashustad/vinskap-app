package web

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"vinskap/label"
	"vinskap/store"
)

// receiptOf keeps the way back to the receipt of an intake, so that the next bottle is one tap away.
func receiptOf(r *http.Request) (event int64, query string) {
	event, err := number(r.URL.Query().Get("kvittering"))
	if err != nil {
		return 0, ""
	}
	return event, "?kvittering=" + strconv.FormatInt(event, 10)
}

func backURL(id int64) string        { return "/back/" + strconv.FormatInt(id, 10) }
func wineURL(id int64) string        { return "/wine/" + strconv.FormatInt(id, 10) }
func addBackURL(bottle int64) string { return "/bottle/" + strconv.FormatInt(bottle, 10) + "/back" }

// addBack takes the photo of the back label of one bottle.
func (s *server) addBack(w http.ResponseWriter, r *http.Request, bottle int64) error {
	if _, err := s.st.Bottle(bottle); err != nil {
		return err // before the upload is read
	}
	return s.receiveBack(w, r, bottle, s.st.BackByUpload, s.st.AddBack)
}

// addDrinkBack does the same for a bottle that is not wine.
func (s *server) addDrinkBack(w http.ResponseWriter, r *http.Request, drink int64) error {
	if d, err := s.st.Drink(drink); err != nil {
		return err
	} else if addDrinkBackURL(d) == "" {
		return store.ErrNotFound
	}
	return s.receiveBack(w, r, drink, s.st.DrinkBackByUpload, s.st.AddDrinkBack)
}

func (s *server) receiveBack(w http.ResponseWriter, r *http.Request, of int64, known func(int64, [sha256.Size]byte) (int64, error),
	add func(int64, [sha256.Size]byte, []byte, []byte) (int64, error)) error {
	_, query := receiptOf(r)
	id, _, ok := s.receive(w, r,
		func(hash [sha256.Size]byte) (int64, error) { return known(of, hash) },
		func(hash [sha256.Size]byte, photo, thumb []byte, _ time.Time) (int64, bool, error) {
			id, err := add(of, hash, photo, thumb)
			return id, true, err
		})
	if !ok {
		return nil
	}
	s.worker.Wake()
	s.until8(r, func() bool {
		b, err := s.st.Back(id)
		return err != nil || b.Read || b.Failed
	})
	return seeOther(w, r, backURL(id)+query)
}

// back shows what the model read, next to what is saved. It never changes anything.
func (s *server) back(w http.ResponseWriter, r *http.Request, id int64) error {
	b, err := s.st.Back(id)
	if err != nil {
		return err
	}
	event, query := receiptOf(r)
	v := view{Title: "Baksiden", Class: "task", Label: &b, Query: query, ModelOK: s.worker.ModelOK()}
	if b.DrinkID != 0 {
		d, err := s.st.Drink(b.DrinkID)
		if err != nil {
			return err
		}
		v.Drink, v.Back, v.AddBack, v.Changes = &d, drinkURL(d.ID), addDrinkBackURL(d), backChanges(d, b)
	} else {
		if v.Bottle, err = s.st.Bottle(b.BottleID); err != nil {
			return err
		}
		v.Back = wineURL(b.BottleID)
		if event != 0 {
			v.Back = eventURL(event)
		}
		if v.Bottle.InCabinet {
			v.AddBack = addBackURL(b.BottleID) + query
		}
	}
	v.Refresh = !b.Read && !b.Failed && v.ModelOK
	render(w, r, http.StatusOK, "back", v)
	return nil
}

// useBack saves the vintage from the back label on the bottle. The value comes from the reading, not from the form.
func (s *server) useBack(w http.ResponseWriter, r *http.Request, id int64) error {
	b, err := s.st.Back(id)
	if err != nil {
		return err
	}
	bottle, err := s.st.Bottle(b.BottleID)
	if err != nil {
		return err
	}
	if b.Label.Vintage == 0 {
		return store.ErrInvalid
	}
	bottle.Wine.Vintage = b.Label.Vintage
	if err := s.st.Edit(bottle.ID, bottle.Wine, bottle.Shelf); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	s.worker.Wake()
	if event, _ := receiptOf(r); event != 0 {
		return seeOther(w, r, eventURL(event))
	}
	return seeOther(w, r, wineURL(bottle.ID))
}

// backFacts is what the model read, in one line.
func backFacts(b *store.Back) string {
	if b.DrinkID != 0 {
		facts := drinkFacts(store.Drink{Drink: label.Drink{Age: b.Label.Age, Alcohol: b.Label.Alcohol}, Size: b.Label.Size})
		return cmp.Or(facts, "Ingen størrelse, alder eller prosent")
	}
	parts := []string{"Ingen årgang"}
	if b.Label.Vintage != 0 {
		parts[0] = "Årgang " + year(b.Label.Vintage)
	}
	if len(b.Label.Grapes) > 0 {
		parts = append(parts, strings.Join(b.Label.Grapes, ", "))
	}
	if b.Label.Alcohol != 0 {
		parts = append(parts, quantity(b.Label.Alcohol, "%"))
	}
	return strings.Join(parts, " · ")
}

// backChange is something that the back label of a bottle under Annet says, and that is not saved. Old is empty when nothing is.
type backChange struct{ Field, Old, New string }

// backChanges compares the label with what is saved.
func backChanges(d store.Drink, b store.Back) (out []backChange) {
	if addDrinkBackURL(d) == "" {
		return nil
	}
	for _, c := range []backChange{{"size", quantity(d.Size, "cl"), quantity(b.Label.Size, "cl")}, {"alcohol", quantity(d.Alcohol, "%"), quantity(b.Label.Alcohol, "%")},
		{"age", quantity(float64(d.Age), "år"), quantity(float64(b.Label.Age), "år")}} {
		if c.New != "" && c.New != c.Old {
			out = append(out, c)
		}
	}
	return out
}

// missing are the changes that fill something in. They have one button together, because none of them takes anything away.
func missing(list []backChange) string {
	var out []string
	for _, c := range list {
		if c.Old == "" {
			out = append(out, c.New)
		}
	}
	return strings.Join(out, " og ")
}

// useDrinkBack saves what the back label says and nobody has, or replaces the one value that was tapped. The values come from the
// reading, not from the form.
func (s *server) useDrinkBack(w http.ResponseWriter, r *http.Request, id int64) error {
	b, err := s.st.Back(id)
	if err != nil {
		return err
	}
	d, err := s.st.Drink(b.DrinkID)
	if err != nil {
		return err
	}
	field, left := r.PostFormValue("felt"), false
	for _, c := range backChanges(d, b) {
		if field != c.Field && (field != "" || c.Old != "") {
			left = true
			continue
		}
		switch c.Field {
		case "size":
			d.Size = b.Label.Size
		case "alcohol":
			d.Alcohol = b.Label.Alcohol
		case "age":
			d.Age = b.Label.Age
		}
	}
	if err := s.st.EditDrink(d.ID, d.Drink, d.Size); err != nil {
		return err
	}
	if left {
		return seeOther(w, r, backURL(id))
	}
	return seeOther(w, r, drinkURL(d.ID))
}

// addDrinkBackURL is empty for a box, where the label is about the wine in it, and for a bottle that is not in the list.
func addDrinkBackURL(d store.Drink) string {
	if d.Boxed() || d.Draft || d.Off {
		return ""
	}
	return drinkURL(d.ID) + "/back"
}

// newest makes nil of a back label that is not there.
func newest(b store.Back, err error) (*store.Back, error) {
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	return &b, err
}

// until8 gives the model a moment, so that the next page can show the reading at once.
func (s *server) until8(r *http.Request, done func() bool) {
	if !s.worker.ModelOK() && !s.worker.CheckModel(r.Context()) {
		return
	}
	timeout := time.After(patience)
	for s.worker.ModelOK() && !done() { // ModelOK turns false when the worker loses the model
		select {
		case <-r.Context().Done():
			return
		case <-timeout:
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
}
