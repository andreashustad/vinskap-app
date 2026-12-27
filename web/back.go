package web

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"strconv"
	"time"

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
	_, query := receiptOf(r)
	if _, err := s.st.Bottle(bottle); err != nil {
		return err // before the upload is read
	}
	id, _, ok := s.receive(w, r,
		func(hash [sha256.Size]byte) (int64, error) { return s.st.BackByUpload(bottle, hash) },
		func(hash [sha256.Size]byte, photo, thumb []byte, _ time.Time) (int64, bool, error) {
			id, err := s.st.AddBack(bottle, hash, photo, thumb)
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
	bottle, err := s.st.Bottle(b.BottleID)
	if err != nil {
		return err
	}
	event, query := receiptOf(r)
	v := view{Title: "Baksiden", Class: "task", Back: wineURL(bottle.ID), Label: &b, Bottle: bottle, Query: query, ModelOK: s.worker.ModelOK()}
	if event != 0 {
		v.Back = eventURL(event)
	}
	if bottle.InCabinet {
		v.AddBack = addBackURL(bottle.ID) + query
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

// label returns the newest photo of the back label of a bottle, or nil.
func (s *server) label(bottle int64) (*store.Back, error) {
	b, err := s.st.BackOf(bottle)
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
