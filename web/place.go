package web

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"vinskap/store"
)

// space is a place where wine can stand, on a page where a shelf is chosen. Only one of them is open.
type space struct {
	ID      int64
	Name    string
	Open    bool
	Same    int
	Shelves []shelfCount
}

type shelfCount struct {
	store.Shelf
	Same int
}

func spaces(all []store.Place) (out []space) {
	for _, p := range all {
		if !p.Wine {
			continue
		}
		one := space{ID: p.ID, Name: p.Name}
		for _, shelf := range p.Shelves {
			one.Shelves = append(one.Shelves, shelfCount{Shelf: shelf})
		}
		out = append(out, one)
	}
	return out
}

// choose puts the places and shelves on a page, with the number of bottles and how many of them are the wine of the page.
// The place of the chosen shelf is open, otherwise the one that was used last. A chosen shelf that is gone is not chosen.
func (s *server) choose(v *view) error {
	all, err := s.st.Places()
	if err != nil {
		return err
	}
	same, err := s.st.SameWine(store.Bottle{Wine: v.Wine})
	if err != nil {
		return err
	}
	last, err := s.st.LastPlace()
	if err != nil {
		return err
	}
	v.Spaces = spaces(all)
	chosen := v.Shelf
	v.Shelf = 0
	for i := range v.Spaces {
		p := &v.Spaces[i]
		for j := range p.Shelves {
			shelf := &p.Shelves[j]
			for _, b := range same {
				if b.Shelf == shelf.ID {
					shelf.Same++
					p.Same++
				}
			}
			if shelf.ID == chosen {
				v.Shelf, v.Where, last = chosen, shelf.Name, p.ID
			}
		}
	}
	open := max(0, slices.IndexFunc(v.Spaces, func(p space) bool { return p.ID == last }))
	if len(v.Spaces) > 0 {
		v.Spaces[open].Open = true
	}
	return nil
}

// inText is the name of a shelf inside a sentence. What somebody has named stays as it was written.
func inText(name string) string {
	if strings.HasPrefix(name, "Hylle ") || name == "Bunn" {
		return strings.ToLower(name)
	}
	return name
}

// shelfTag names the shelves of one wine in short: "Hylle 2 · 3", "Hylle 11 · Bunn".
func shelfTag(names []string) string {
	var parts []string
	before := ""
	for _, name := range names {
		at := strings.LastIndexByte(name, ' ') + 1
		if _, err := strconv.Atoi(name[at:]); err == nil && at > 0 && name[:at] == before {
			name = name[at:]
		} else {
			before = name[:at]
		}
		parts = append(parts, name)
	}
	return strings.Join(parts, " · ")
}

// holds and shelving describe a place in the list.
func holds(p store.Place) string {
	switch {
	case p.Wine && p.Other:
		return "Vin og annet"
	case p.Wine:
		return "Vin"
	}
	return "Annet"
}

func shelving(p store.Place) string {
	n, and := p.Numbered(), ""
	if n > 1 && p.Shelves[len(p.Shelves)-1].Own == "Bunn" {
		n, and = n-1, " og bunn"
	}
	switch {
	case !p.Wine || n == 0:
		return "uten hyller"
	case n == 1:
		return "1 hylle" + and
	}
	return strconv.Itoa(n) + " hyller" + and
}

// boards are the heights of the shelves in the drawing of a place, which is 64 high. More than twelve are too many to draw.
func boards(p store.Place) (out []int) {
	n := min(p.Numbered(), 12)
	for i := 1; i < n && p.Wine; i++ {
		out = append(out, 4+56*i/n)
	}
	return out
}

func (s *server) places(w http.ResponseWriter, r *http.Request, _ int64) error {
	all, err := s.st.Places()
	if err != nil {
		return err
	}
	render(w, r, http.StatusOK, "placelist", view{Title: "Steder", Class: "docked", Dock: "-", All: all})
	return nil
}

func (s *server) newPlace(w http.ResponseWriter, r *http.Request, _ int64) error {
	render(w, r, http.StatusOK, "place", view{Title: "Nytt sted", Class: "docked", Dock: "-", Here: store.Place{Wine: true}})
	return nil
}

func (s *server) place(w http.ResponseWriter, r *http.Request, id int64) error {
	all, err := s.st.Places()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(p store.Place) bool { return p.ID == id })
	if i < 0 {
		return store.ErrNotFound
	}
	render(w, r, http.StatusOK, "place", view{Title: all[i].Name, Class: "docked", Dock: "-", Here: all[i]})
	return nil
}

// savePlace makes a new place when there is no number in the address.
func (s *server) savePlace(w http.ResponseWriter, r *http.Request, id int64) error {
	holds := r.PostFormValue("innhold")
	p := store.Place{ID: id, Name: r.PostFormValue("navn"), Wine: holds == "vin" || holds == "begge", Other: holds == "annet" || holds == "begge"}
	shelves, err := strconv.Atoi(cmp.Or(strings.TrimSpace(r.PostFormValue("hyller")), "0"))
	if err != nil || !r.PostForm.Has("hyller") {
		shelves = -1 // refused by the store, with the same answer
	}
	for key, value := range r.PostForm {
		if n, found := strings.CutPrefix(key, "hylle"); found {
			if shelf, err := strconv.Atoi(n); err == nil {
				p.Shelves = append(p.Shelves, store.Shelf{ID: shelf, Own: value[0]})
			}
		}
	}
	if _, err := s.st.SavePlace(p, shelves); errors.Is(err, store.ErrInvalid) {
		render(w, r, http.StatusBadRequest, "error", view{Title: "Feil", Status: http.StatusBadRequest,
			Message: "Stedet ble ikke lagret. Det trenger et navn som ikke er i bruk, og 0 til 40 hyller. Navnet på en hylle kan ha 14 tegn."})
		return nil
	} else if err != nil {
		return err
	}
	return seeOther(w, r, "/steder")
}

func (s *server) removePlace(w http.ResponseWriter, r *http.Request, id int64) error {
	if err := s.st.RemovePlace(id); err != nil {
		return err
	}
	return seeOther(w, r, "/steder")
}
