package web

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

const (
	maxUpload  = 20 << 20
	maxHead    = 70_000 // the metadata of a JPEG is in one piece of at most 64 KB, near the start
	uploadTime = 2 * time.Minute
	uploadWait = 30 * time.Second // for one of the places in Home.uploads
	patience   = 8 * time.Second  // how long the upload waits for the reading: a new label takes 3 to 4
)

func photoURL(id int64) string { return "/photo/" + strconv.FormatInt(id, 10) }
func eventURL(id int64) string { return "/event/" + strconv.FormatInt(id, 10) }

func number(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, store.ErrInvalid
	}
	return n, nil
}

func wineForm(r *http.Request) (w label.Reading, shelf int, err error) {
	if w, err = nameForm(r); err != nil {
		return w, 0, err
	}
	shelf, err = strconv.Atoi(r.PostFormValue("shelf"))
	if err != nil {
		return w, 0, store.ErrInvalid
	}
	return w, shelf, nil
}

func (s *server) home(w http.ResponseWriter, r *http.Request, _ int64) error {
	v := view{Title: "Vinskap", Name: s.about.Name, Class: "docked wide", Dock: "skapet", Admin: s.person.Admin, ModelOK: s.worker.ModelOK()}
	if err := s.fillWaiting(&v); err != nil {
		return err
	}
	if err := s.fillWines(&v, r.URL.Query().Get("sort"), r.URL.Query().Get("type")); err != nil {
		return err
	}
	if err := s.ask(&v); err != nil {
		return err
	}
	// Another app can link here with the dish filled in. The model is not asked before somebody taps: each question costs a little.
	v.Dish = oneDish(r.URL.Query().Get("rett"))
	v.LoginEnds = !s.until.IsZero() && time.Until(s.until) < 24*time.Hour
	render(w, r, http.StatusOK, "home", v)
	return nil
}

// unchanged tells whether a field still has what the page showed. An old page must not undo what somebody else has corrected in
// the meantime, so such a field keeps what is there now. A form without "was_" fields changes everything it has.
func unchanged(r *http.Request, field string) bool {
	return r.PostForm.Has("was_"+field) && r.PostFormValue("was_"+field) == r.PostFormValue(field)
}

// onto puts the fields that were changed on the page onto the wine as it is now.
func onto(r *http.Request, typed, now label.Reading) label.Reading {
	if unchanged(r, "producer") {
		typed.Producer = now.Producer
	}
	if unchanged(r, "wine") {
		typed.Wine = now.Wine
	}
	if unchanged(r, "cuvee") {
		typed.Cuvee = now.Cuvee
	}
	if unchanged(r, "region") {
		typed.Region = now.Region
	}
	if unchanged(r, "vintage") {
		typed.Vintage = now.Vintage
	}
	return typed
}

// fillWaiting puts what waits for a person or for the model on both halves of the front page. A late copy waits for the one who runs the system.
func (s *server) fillWaiting(v *view) error {
	if s.runs() {
		if err := s.fillBackup(v); err != nil {
			return err
		}
	}
	photos, err := s.st.Waiting()
	if err != nil {
		return err
	}
	for _, d := range []store.Direction{store.In, store.Out} {
		if w := waitingFor(photos, d); w.Count > 0 {
			v.Waiting = append(v.Waiting, w)
		}
	}
	v.Queued, v.First, err = s.st.Queued()
	return err
}

func notSaved(w http.ResponseWriter, r *http.Request, status int, why string, err error) {
	if err != nil {
		log.Printf("web: upload: %v", err)
	}
	render(w, r, status, "error", view{Title: "Bildet ble ikke lagret", Status: status, Message: why})
}

const diskTrouble = "Kunne ikke skrive til databasen. Prøv igjen om litt."

// receive takes the photo out of an upload. It is read into memory and never written to a temporary file.
// known returns the photo that the same file made before, or 0. Only a file that is not known is decoded, and goes to add.
// When ok is false the answer is already sent.
func (s *server) receive(w http.ResponseWriter, r *http.Request, known func(hash [sha256.Size]byte) (int64, error),
	add func(hash [sha256.Size]byte, photo, thumb []byte, taken time.Time) (int64, bool, error)) (id int64, created, ok bool) {
	// The server's own timeouts are made for small requests. Errors only mean that a test recorder has no deadlines.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(uploadTime))
	_ = rc.SetWriteDeadline(time.Now().Add(uploadTime + 30*time.Second))

	wait, stop := context.WithTimeout(r.Context(), uploadWait)
	defer stop()
	select {
	case s.uploads <- struct{}{}:
		defer func() { <-s.uploads }()
	case <-wait.Done():
		notSaved(w, r, http.StatusServiceUnavailable, "Det kommer for mange bilder på en gang. Vent litt, og prøv igjen.", nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+maxHead+64<<10) // room for the multipart frame
	data, head, hash, err := fileParts(r)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge) || len(data) > maxUpload:
		notSaved(w, r, http.StatusRequestEntityTooLarge, "Bildet er større enn 20 MB.", nil)
		return
	case err != nil || len(data) == 0:
		notSaved(w, r, http.StatusBadRequest, "Opplastingen kom ikke fram. Prøv igjen.", nil)
		return
	}
	if id, err = known(hash); err != nil {
		notSaved(w, r, http.StatusInternalServerError, diskTrouble, err)
		return
	} else if id != 0 {
		return id, false, true
	}
	photo, thumb, err := shrink(data)
	if errors.Is(err, errNotPhoto) {
		notSaved(w, r, http.StatusBadRequest, "Fila er ikke et bilde i JPEG eller PNG, eller bildet har for høy oppløsning (over 25 megapiksler).", nil)
		return
	} else if err != nil {
		notSaved(w, r, http.StatusInternalServerError, "Bildet kunne ikke behandles. Prøv igjen.", err)
		return
	}
	if id, created, err = add(hash, photo, thumb, taken(head)); errors.Is(err, store.ErrFull) {
		notSaved(w, r, http.StatusTooManyRequests, fmt.Sprintf("Det er kommet %d bilder i dag, og flere tar appen ikke imot på en dag. Prøv igjen i morgen.", store.PhotosPerDay), nil)
		return
	} else if err != nil {
		notSaved(w, r, http.StatusInternalServerError, diskTrouble, err)
		return
	}
	return id, created, true
}

// knownAs and adder are what receive needs for a photo of a front label.
func (s *server) knownAs(d store.Direction) func([sha256.Size]byte) (int64, error) {
	return func(hash [sha256.Size]byte) (int64, error) { return s.st.PhotoByUpload(d, hash) }
}

func (s *server) adder(d store.Direction) func(hash [sha256.Size]byte, photo, thumb []byte, taken time.Time) (int64, bool, error) {
	return func(hash [sha256.Size]byte, photo, thumb []byte, _ time.Time) (int64, bool, error) {
		return s.st.AddPhoto(d, hash, photo, thumb)
	}
}

func (s *server) upload(w http.ResponseWriter, r *http.Request, _ int64) error {
	direction := store.Direction(r.PathValue("direction"))
	add := s.adder(direction)
	if direction == "ute" { // a wine that was never in the cabinet
		direction, add = store.In, s.st.AddTasting
	}
	if direction != store.In && direction != store.Out {
		return store.ErrNotFound
	}
	id, created, ok := s.receive(w, r, s.knownAs(direction), add)
	if !ok {
		return nil
	}
	// From here on the photo is safe, and every answer leads to its page.
	s.worker.Wake()
	s.await(r, id)
	to := photoURL(id) + "?ny=1"
	if !created {
		to += "&allerede=1" // the same file again: its receipt must not look like a new bottle
	}
	return seeOther(w, r, to)
}

// fileParts reads an upload. A page that made the photo smaller sends two things about the file it came from, before the photo:
// "original", its hash, and for a wine from somewhere else "head", its first bytes. Otherwise the photo is that file itself.
// A wrong hash can only point at another photo in the home of the one who sends it.
func fileParts(r *http.Request) (photo, head []byte, hash [sha256.Size]byte, err error) {
	parts, err := r.MultipartReader()
	if err != nil {
		return nil, nil, hash, err
	}
	smaller := false
	for {
		part, err := parts.NextPart()
		if err == io.EOF {
			return nil, nil, hash, nil
		} else if err != nil {
			return nil, nil, hash, err
		}
		switch part.FormName() {
		case "original":
			text, err := io.ReadAll(io.LimitReader(part, 2*sha256.Size+1))
			if err != nil {
				return nil, nil, hash, err
			}
			if len(text) != 2*sha256.Size {
				return nil, nil, hash, store.ErrInvalid
			}
			if _, err := hex.Decode(hash[:], text); err != nil {
				return nil, nil, hash, err
			}
			smaller = true
		case "head":
			if head, err = io.ReadAll(io.LimitReader(part, maxHead)); err != nil {
				return nil, nil, hash, err
			}
		case "photo":
			if photo, err = io.ReadAll(io.LimitReader(part, maxUpload+1)); !smaller {
				head, hash = photo, sha256.Sum256(photo)
			}
			return photo, head, hash, err
		}
	}
}

// await gives the model a moment, so that the photo page can show the reading at once.
func (s *server) await(r *http.Request, id int64) {
	s.until8(r, func() bool {
		p, err := s.st.Photo(id)
		return err != nil || p.State != store.StateQueued && p.State != store.StateReading
	})
}

// stored sends a photo. For a year the phone shows the one it has at once. When that is more than a day old, it also asks in the
// background whether it is still the same: after a restored backup a number can belong to another photo.
func stored(load func(*store.Store, int64) ([]byte, error)) handler {
	return func(s *server, w http.ResponseWriter, r *http.Request, id int64) error {
		data, err := load(s.st, id)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=86400, stale-while-revalidate=31536000")
		w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(data)))
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
		return nil
	}
}

// saved is the bottle that was just confirmed, shown above the next waiting photo.
func (s *server) saved(r *http.Request) *store.Event {
	if n, err := number(r.URL.Query().Get("lagret")); err == nil {
		if e, err := s.st.Event(n); err == nil {
			return &e
		}
	}
	return nil
}

// photo shows the next step for one photo. It never changes anything.
func (s *server) photo(w http.ResponseWriter, r *http.Request, id int64) error {
	p, err := s.st.Photo(id)
	if err != nil {
		return err
	}
	if p.Tasting != 0 && p.Drink == 0 { // the photo of a box that was emptied has both
		return seeOther(w, r, tastingURL(p.Tasting))
	}
	if p.Drink != 0 && (p.State == store.StateReady || p.State == store.StateDone) {
		to := drinkURL(p.Drink)
		if n, err := number(r.URL.Query().Get("lagret")); err == nil {
			to += "?lagret=" + strconv.FormatInt(n, 10)
		}
		return seeOther(w, r, to)
	}
	if p.State == store.StateDone && p.Event != 0 {
		to := eventURL(p.Event)
		if r.URL.Query().Get("allerede") != "" {
			to += "?allerede=1"
		}
		return seeOther(w, r, to)
	}
	v := view{Title: "Sett inn", Class: "task", Photo: p, Shelf: p.Shelf, Ny: r.URL.Query().Get("ny") != "",
		ModelOK: s.worker.ModelOK()}
	if p.Direction == store.Out {
		v.Title = "Ta ut"
	}
	v.Saved = s.saved(r)
	switch p.State {
	case store.StateQueued, store.StateReading:
		v.Typing = p.Direction == store.In && r.URL.Query().Get("selv") != ""
		v.Refresh = v.ModelOK && !v.Typing
	case store.StateReady:
		if p.Reading != nil {
			v.Wine = p.Reading.Wine
		}
		if p.Direction == store.Out {
			if v.Candidates, err = s.st.Candidates(id); err != nil {
				return err
			}
			photos, err := s.st.Waiting()
			if err != nil {
				return err
			}
			v.Blocking = waitingFor(photos, store.In)
			if v.Drinks, err = s.st.Drinks(); err != nil {
				return err
			}
			v.Known = known(store.Drink{Drink: label.Drink{Maker: v.Wine.Producer, Name: join(v.Wine.Wine, v.Wine.Cuvee)}}, v.Drinks)
		} else {
			if v.Similar, err = s.st.Similar(id); err != nil {
				return err
			}
			som, _ := number(r.URL.Query().Get("som"))
			if i := slices.IndexFunc(v.Similar, func(b store.Bottle) bool { return b.ID == som }); i >= 0 {
				v.Wine, v.Same, v.Similar = v.Similar[i].Wine, true, nil
			}
		}
	}
	if err = s.choose(&v); err != nil {
		return err
	}
	if p.Direction == store.Out {
		v.ForID = p.ID
	}
	// No camera on a page that refreshes itself: it could reload while the camera is open.
	if p.Direction == store.In && v.Shelf != 0 && !v.Refresh && (p.State == store.StateQueued || p.State == store.StateReading) {
		v.Class, v.Dock = "docked task", "-"
	}
	render(w, r, http.StatusOK, "photo", v)
	return nil
}

// confirm is a shelf tap on an intake photo. Only a page that showed the text fields can save a bottle.
func (s *server) confirm(w http.ResponseWriter, r *http.Request, id int64) error {
	direct := r.PostFormValue("ny") != ""
	here := photoURL(id)
	if direct {
		here += "?ny=1"
	}
	if r.PostFormValue("fields") != "1" {
		shelf, err := strconv.Atoi(r.PostFormValue("shelf"))
		if err != nil {
			return store.ErrInvalid
		}
		if err := s.st.SetShelf(id, shelf); err != nil && !errors.Is(err, store.ErrConflict) {
			return err
		}
		return seeOther(w, r, here)
	}
	wine, shelf, err := wineForm(r)
	if err != nil {
		return err
	}
	event, err := s.st.ConfirmIn(id, wine, shelf)
	if err != nil {
		return conflict(w, r, event, photoURL(id), err)
	}
	s.worker.Wake() // the wine may be new
	if !direct {
		waiting, err := s.st.Waiting()
		if err != nil {
			log.Printf("web: %v", err) // the bottle is saved: show the receipt
		} else if next := waitingFor(waiting, store.In); next.Count > 0 {
			return seeOther(w, r, photoURL(next.First)+"?lagret="+strconv.FormatInt(event, 10))
		}
	}
	return seeOther(w, r, eventURL(event))
}

// conflict answers a repeated action: the receipt of the first one, or the current state of the thing.
func conflict(w http.ResponseWriter, r *http.Request, event int64, state string, err error) error {
	if !errors.Is(err, store.ErrConflict) {
		return err
	}
	if event != 0 {
		return seeOther(w, r, eventURL(event)+"?allerede=1")
	}
	return seeOther(w, r, state)
}

func (s *server) removeByPhoto(w http.ResponseWriter, r *http.Request, id int64) error {
	bottle, err := number(r.PostFormValue("bottle"))
	if err != nil {
		return err
	}
	event, err := s.st.RemoveByPhoto(id, bottle)
	if err != nil {
		return conflict(w, r, event, photoURL(id), err)
	}
	return seeOther(w, r, eventURL(event))
}

// keep saves a wine for an occasion, or no longer.
func (s *server) keep(w http.ResponseWriter, r *http.Request, id int64) error {
	if err := s.st.SetKeep(id, r.PostFormValue("spar") == "1"); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	return seeOther(w, r, wineURL(id))
}

func (s *server) removeBottle(w http.ResponseWriter, r *http.Request, id int64) error {
	event, err := s.st.RemoveBottle(id)
	if err != nil {
		return conflict(w, r, event, "/bottle/"+strconv.FormatInt(id, 10), err)
	}
	return seeOther(w, r, eventURL(event))
}

func (s *server) discard(w http.ResponseWriter, r *http.Request, id int64) error {
	if err := s.st.Discard(id); errors.Is(err, store.ErrConflict) {
		return seeOther(w, r, photoURL(id))
	} else if err != nil {
		return err
	}
	to := "/"
	switch til := r.PostFormValue("til"); til { // the bottle is easier to find without the photo
	case "":
	case "hylle":
		to = "/?sort=hylle"
	case "annet":
		to = "/annet"
	default:
		drink, err := number(til)
		if err != nil {
			return err
		}
		to = drinkURL(drink)
	}
	return seeOther(w, r, to)
}

// requeue serves "Hent tilbake" and "Les på nytt".
func requeue(action func(*store.Store, int64) error) handler {
	return func(s *server, w http.ResponseWriter, r *http.Request, id int64) error {
		if err := action(s.st, id); err != nil && !errors.Is(err, store.ErrConflict) {
			return err
		}
		s.worker.Wake()
		return seeOther(w, r, photoURL(id))
	}
}

func (s *server) shelf(w http.ResponseWriter, r *http.Request, id int64) error {
	n := int(id)
	v := view{Class: "docked", Dock: "skapet", Shelf: n}
	err := s.choose(&v)
	if err != nil {
		return err
	}
	if v.Shelf == 0 {
		return store.ErrNotFound
	}
	v.Title = v.Where
	if v.Wines, err = s.st.WinesOnShelf(n); err != nil {
		return err
	}
	if photo, err := number(r.URL.Query().Get("photo")); err == nil {
		if p, err := s.st.Photo(photo); err == nil && p.Direction == store.Out && p.State == store.StateReady {
			v.ForID, v.Class, v.Dock = p.ID, "", ""
		}
	}
	render(w, r, http.StatusOK, "shelf", v)
	return nil
}

func (s *server) bottle(w http.ResponseWriter, r *http.Request, id int64) error {
	b, err := s.st.Bottle(id)
	if err != nil {
		return err
	}
	same, err := s.st.SameWine(b)
	if err != nil {
		return err
	}
	v := view{Title: "Rett flaske", Bottle: b, Count: len(same), Wine: b.Wine, Shelf: b.Shelf}
	if v.Kind, v.Country, err = s.typeNow(b.Wine); err != nil {
		return err
	}
	if err := s.choose(&v); err != nil {
		return err
	}
	render(w, r, http.StatusOK, "bottle", v)
	return nil
}

// typeNow is the type and the country of a wine as the pages show them, in Norwegian.
func (s *server) typeNow(w label.Reading) (kind, country string, err error) {
	origin, _, err := s.st.Origin(w)
	kind, country = guide.Kind(origin), guide.Country(origin)
	if e := guide.For(w, origin); e != nil {
		kind, country = cmp.Or(e.Kind, kind), cmp.Or(e.Country, country)
	}
	return kind, country, err
}

func (s *server) edit(w http.ResponseWriter, r *http.Request, id int64) error {
	wine, shelf, err := wineForm(r)
	if err != nil {
		return err
	}
	b, err := s.st.Bottle(id)
	if err != nil {
		return err
	}
	kind, country, err := s.typeNow(b.Wine)
	if err != nil {
		return err
	}
	typed := r.PostForm.Has("type") && !(unchanged(r, "type") && unchanged(r, "land"))
	if !unchanged(r, "type") {
		kind = r.PostFormValue("type")
	}
	if !unchanged(r, "land") {
		country = r.PostFormValue("land")
	}
	said, ok := guide.Said(kind, country)
	if !ok {
		return store.ErrInvalid
	}
	if wine = onto(r, wine, b.Wine); unchanged(r, "shelf") {
		shelf = b.Shelf
	}
	edit := s.st.Edit
	if r.PostFormValue("alle") != "" {
		edit = s.st.EditAll
	}
	if err := edit(id, wine, shelf); err != nil {
		return conflict(w, r, 0, "/bottle/"+strconv.FormatInt(id, 10), err)
	}
	if typed {
		if b, err = s.st.Bottle(id); err != nil { // by its new name
			return err
		}
		if err := s.st.SayOrigin(b.Wine, said); err != nil {
			return err
		}
	}
	s.worker.Wake() // the name may be new
	if event, err := number(r.PostFormValue("kvittering")); err == nil {
		return seeOther(w, r, eventURL(event))
	}
	return seeOther(w, r, wineURL(id))
}

func (s *server) receipt(w http.ResponseWriter, r *http.Request, id int64) error {
	e, err := s.st.Event(id)
	if err != nil {
		return err
	}
	count, err := s.st.CountLike(e.Bottle)
	if err != nil {
		return err
	}
	v := view{Title: "Kvittering", Class: "docked bleed receipt", Dock: "-", Event: e, Count: count, Already: r.URL.Query().Get("allerede") != ""}
	if was := e.Before; was != nil {
		v.Revert = e.Newest && e.Bottle.InCabinet && (was.Wine != e.Bottle.Wine || was.Shelf != e.Bottle.Shelf)
	}
	if e.Undoes != 0 {
		original, err := s.st.Event(e.Undoes)
		if err != nil {
			return err
		}
		v.Original = &original
	}
	if e.Kind == store.KindOut && e.UndoneBy == 0 {
		t, err := s.st.TastingOf(e.ID)
		if err != nil {
			return err
		}
		v.Tasting, v.Keep, v.Sure = &t, e.Bottle.Keep, r.URL.Query().Get("angre") != "" && len(t.Scores) > 0
		if v.Last, err = s.st.Gone(e.Bottle.Wine); err != nil {
			return err
		}
		same, err := s.st.SameWine(e.Bottle)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(same, func(b store.Bottle) bool { return b.Shelf == e.Bottle.Shelf }); i >= 0 {
			v.Next = same[i].ID
		}
		if v.Listed, err = s.st.Wished(e.Bottle.Wine, 0); err != nil {
			return err
		}
		if v.Grapes, v.Area, err = s.lore(t.Bottle); err != nil {
			return err
		}
	}
	if e.Kind == store.KindIn && e.UndoneBy == 0 {
		v.Token = rand.Text()
		said, err := s.st.Said()
		if err != nil {
			return err
		}
		v.Price = said(e.Bottle.Wine).Price
		if v.Label, err = newest(s.st.BackOf(e.Bottle.ID)); err != nil {
			return err
		}
		if e.Bottle.InCabinet {
			v.AddBack = addBackURL(e.Bottle.ID) + "?kvittering=" + strconv.FormatInt(e.ID, 10)
			if r.URL.Query().Get("lest") != "" {
				if v.Similar, err = s.st.Others(e.Bottle); err != nil {
					return err
				}
			}
			if year := e.Bottle.Wine.Vintage; year != 0 && r.URL.Query().Get("aar") == strconv.Itoa(year) {
				if year > 1900 {
					v.Years = []int{year - 1}
				}
				if year < time.Now().Year() {
					v.Years = append(v.Years, year+1)
				}
			}
		}
	}
	render(w, r, http.StatusOK, "receipt", v)
	return nil
}

func (s *server) undo(w http.ResponseWriter, r *http.Request, id int64) error {
	original, err := s.st.Event(id)
	if err != nil {
		return err
	}
	if original.Kind == store.KindOut && r.PostFormValue("sikker") == "" {
		// The scores go out of sight with the undo, and there is no way back.
		if t, err := s.st.TastingOf(id); err == nil && len(t.Scores) > 0 {
			return seeOther(w, r, eventURL(id)+"?angre=1")
		}
	}
	undo, err := s.st.Undo(id)
	if err != nil {
		return conflict(w, r, undo, eventURL(id), err)
	}
	s.worker.Wake() // a photo that was never read is in the queue now
	if original.PhotoID != 0 {
		return seeOther(w, r, photoURL(original.PhotoID))
	}
	return seeOther(w, r, eventURL(id))
}

func (s *server) another(w http.ResponseWriter, r *http.Request, id int64) error {
	event, err := s.st.AddAnother(id, r.PostFormValue("token"))
	if err != nil {
		return conflict(w, r, event, eventURL(id), err)
	}
	return seeOther(w, r, eventURL(event))
}

// anotherPhoto is "Én til på hylle N" with the camera. The label is always read: the next bottle on a shelf is often
// another wine. The same wine is saved at once, anything else gets the ordinary intake page with the shelf chosen.
func (s *server) anotherPhoto(w http.ResponseWriter, r *http.Request, event int64) error {
	e, err := s.st.Event(event)
	if err != nil {
		return err
	}
	id, created, ok := s.receive(w, r, s.knownAs(store.In), s.adder(store.In))
	if !ok {
		return nil
	}
	if !created {
		return seeOther(w, r, photoURL(id)+"?ny=1&allerede=1")
	}
	// From here on the photo is safe. A shelf that could not be kept is chosen on the page instead.
	if err := s.st.SetShelf(id, e.Bottle.Shelf); err != nil {
		log.Printf("web: %v", err)
	}
	s.worker.Wake()
	s.await(r, id)
	p, err := s.st.Photo(id)
	if err != nil {
		return err
	}
	if p.State == store.StateReady && p.Reading != nil && p.Shelf != 0 && s.st.IsSame(p.Reading.Wine, e.Bottle) {
		saved, err := s.st.ConfirmIn(id, e.Bottle.Wine, e.Bottle.Shelf)
		if err != nil {
			return conflict(w, r, saved, photoURL(id), err)
		}
		to := eventURL(saved) + "?lest=1" // nobody has seen the text, so the receipt asks when the label fits another wine too
		if p.Reading.Wine.Vintage == 0 && e.Bottle.Wine.Vintage != 0 {
			to += "&aar=" + strconv.Itoa(e.Bottle.Wine.Vintage) // nor that year on this bottle
		}
		return seeOther(w, r, to)
	}
	return seeOther(w, r, photoURL(id)+"?ny=1")
}

// setVintage changes the year that "Én til" copied, from the receipt of that bottle.
func (s *server) setVintage(w http.ResponseWriter, r *http.Request, id int64) error {
	e, err := s.st.Event(id)
	if err != nil {
		return err
	}
	year, err := number(r.PostFormValue("vintage"))
	if err != nil || e.Kind != store.KindIn {
		return store.ErrInvalid
	}
	wine := e.Bottle.Wine
	wine.Vintage = int(year)
	if err := s.st.Edit(e.Bottle.ID, wine, e.Bottle.Shelf); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	s.worker.Wake() // the wine may be new
	return seeOther(w, r, eventURL(id))
}

// places groups the bottles of one wine by shelf.
func places(bottles []store.Bottle) []place {
	var out []place
	for _, b := range bottles {
		i := slices.IndexFunc(out, func(p place) bool { return p.Shelf == b.Shelf })
		if i < 0 {
			i = len(out)
			out = append(out, place{Shelf: b.Shelf, Where: b.Where, Take: b.ID})
		}
		out[i].Bottles = append(out[i].Bottles, b)
	}
	slices.SortFunc(out, func(a, b place) int { return cmp.Compare(a.Shelf, b.Shelf) })
	return out
}

var sorts = []sorting{{"antall", "Flest"}, {"hylle", "Hylle"}, {"moden", "Drikk nå"}, {"produsent", "Navn"}, {"pris", "Pris"}, {"sist", "Sist inn"}}

func byName(a, b card) int {
	return cmp.Compare(strings.ToLower(name(a.Bottle.Wine)), strings.ToLower(name(b.Bottle.Wine)))
}

// cardOf is one wine, from its bottles in the cabinet.
func (s *server) cardOf(bottles []store.Bottle) (card, error) {
	first := bottles[0]
	origin, _, err := s.st.Origin(first.Wine)
	c := card{Bottle: first, Count: len(bottles), origin: origin, Find: guide.Find(first.Wine, origin), Keep: store.Wine{Bottles: bottles}.Kept(), Type: typeOf(first.Wine, origin), last: bottles[len(bottles)-1].ID, places: places(bottles)}
	for _, p := range c.places {
		c.Shelves = append(c.Shelves, p.Where)
	}
	return c, err
}

func (s *server) cards() ([]card, error) {
	wines, err := s.st.Wines()
	if err != nil {
		return nil, err
	}
	said, err := s.st.Said()
	if err != nil {
		return nil, err
	}
	var out []card
	for _, wine := range wines {
		c, err := s.cardOf(wine.Bottles)
		if err != nil {
			return nil, err
		}
		x := said(c.Bottle.Wine)
		c.Price, c.Window = x.Price, windowOf(c.Bottle.Wine, c.origin, x, thisYear())
		out = append(out, c)
	}
	return out, nil
}

// fillWines puts the wine list on the home page. A sort or a type that does not exist counts as none.
func (s *server) fillWines(v *view, sort, only string) error {
	cards, err := s.cards()
	if err != nil {
		return err
	}
	v.Kinds, v.Sorts, v.Sort = len(cards), sorts, sorts[0].Key
	if slices.ContainsFunc(sorts, func(s sorting) bool { return s.Key == sort }) {
		v.Sort = sort
	}
	count := map[wineType]int{}
	for _, c := range cards {
		count[c.Type] += c.Count
		v.Total += c.Count
		if c.Price == 0 {
			v.NoPrice++
		}
	}
	start := 0
	for _, t := range types {
		if n := count[t]; n > 0 {
			v.Types = append(v.Types, typeCount{t, n, start})
			start += n
			if t.Key == only {
				v.Type = only
			}
		}
	}
	if v.Type != "" {
		cards = slices.DeleteFunc(cards, func(c card) bool { return c.Type.Key != v.Type })
	}
	slices.SortStableFunc(cards, func(a, b card) int {
		switch v.Sort {
		case "moden":
			return soonest(a, b)
		case "pris": // cheapest first, no price last
			return cmp.Or(cmp.Compare(uint(a.Price-1), uint(b.Price-1)), byName(a, b))
		case "produsent", "hylle":
			return byName(a, b)
		case "sist":
			return cmp.Compare(b.last, a.last)
		}
		return cmp.Or(cmp.Compare(b.Count, a.Count), byName(a, b))
	})
	if v.Sort != "hylle" {
		v.Groups = []group{{Cards: cards}}
		return nil
	}
	all, err := s.st.Places()
	if err != nil {
		return err
	}
	for _, space := range spaces(all) {
		for _, shelf := range space.Shelves {
			g := group{Shelf: shelf.ID, Where: shelf.Name}
			for _, c := range cards {
				for _, p := range c.places {
					if p.Shelf == shelf.ID {
						c.Bottle, c.Count, c.Shelves = p.Bottles[0], len(p.Bottles), []string{p.Where}
						g.Cards = append(g.Cards, c)
						g.Count += c.Count
					}
				}
			}
			if g.Count > 0 || v.Type == "" { // with a type chosen, an empty group is not a free shelf
				v.Groups = append(v.Groups, g)
			}
		}
	}
	return nil
}

// wine shows one bottle, and where the others of the same wine are.
func (s *server) wine(w http.ResponseWriter, r *http.Request, id int64) error {
	b, err := s.st.Bottle(id)
	if err != nil {
		return err
	}
	same, err := s.st.SameWine(b)
	if err != nil {
		return err
	}
	origin, _, err := s.st.Origin(b.Wine)
	if err != nil {
		return err
	}
	v := view{Title: title(b.Wine), Class: "docked bleed", Dock: "-", Bottle: b, Places: places(same),
		Guide: guide.For(b.Wine, origin), Kind: guide.Kind(origin), Country: guide.Country(origin), Planted: guide.Planted(origin), Serve: guide.Serve(origin), Told: origin.Sure}
	if v.Label, err = newest(s.st.BackOf(id)); err != nil {
		return err
	}
	if v.People, err = s.st.People(); err != nil {
		return err
	}
	earlier, err := s.st.Earlier(b.Wine)
	if err != nil {
		return err
	}
	v.Rows = rowsOf(v.People, earlier)
	if len(v.Rows) > 3 { // "Ta ut" must not be far away
		v.Rows, v.Rest = v.Rows[:2], v.Rows[2:]
	}
	if v.Listed, err = s.st.Wished(b.Wine, 0); err != nil {
		return err
	}
	if b.InCabinet {
		v.AddBack = addBackURL(id)
		v.Keep = store.Wine{Bottles: same}.Kept()
	}
	said, err := s.st.Said()
	if err != nil {
		return err
	}
	v.Price, v.Window = said(b.Wine).Price, windowOf(b.Wine, origin, said(b.Wine), thisYear())
	if v.Grapes, v.Area, err = s.lore(b); err != nil {
		return err
	}
	for i, p := range v.Places {
		if b.InCabinet && p.Shelf == b.Shelf {
			v.Places[i].Take = b.ID
		}
	}
	render(w, r, http.StatusOK, "wine", v)
	return nil
}

const listed = 100 // how much of a long list is shown before "Vis alle"

// first cuts a long list, unless the request asks for all of it.
func first[T any](r *http.Request, list []T) (shown []T, cut bool) {
	if len(list) <= listed || r.URL.Query().Get("alle") != "" {
		return list, false
	}
	return list[:listed], true
}

func (s *server) history(w http.ResponseWriter, r *http.Request, _ int64) error {
	n := listed + 1 // one more tells that there is more
	if r.URL.Query().Get("alle") != "" {
		n = 0
	}
	events, err := s.st.Events(n)
	if err != nil {
		return err
	}
	discarded, err := s.st.Discarded()
	if err != nil {
		return err
	}
	v := view{Title: "Siste", Class: "docked", Dock: "-", Discarded: discarded}
	v.Events, v.Cut = first(r, events)
	render(w, r, http.StatusOK, "history", v)
	return nil
}
