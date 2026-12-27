package web

import (
	"net/http"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

// spiritCount is one type in the lexicon and the bottles of it that are not empty.
type spiritCount struct {
	Spirit *guide.Spirit
	Drinks []store.Drink
}

type spiritGroup struct {
	Name  string
	Types []spiritCount
}

// spiritOf is the type of a bottle under Annet, or nil. A box of wine is none.
func spiritOf(d store.Drink) *guide.Spirit {
	if d.Boxed() {
		return nil
	}
	return guide.SpiritOf(label.Drink{Maker: d.Maker, Name: d.Name, Kind: d.Kind})
}

func (s *server) spirits(w http.ResponseWriter, r *http.Request, _ int64) error {
	all, err := s.st.Drinks()
	if err != nil {
		return err
	}
	have := map[string][]store.Drink{}
	for _, d := range all {
		if t := spiritOf(d); t != nil && d.Level > 0 {
			have[t.Slug] = append(have[t.Slug], d)
		}
	}
	v := view{Title: "Brennevinet", Class: "docked wide", Dock: "-"}
	types := guide.Spirits()
	for i := range types {
		t := &types[i]
		if len(v.Spirits) == 0 || v.Spirits[len(v.Spirits)-1].Name != t.Group {
			v.Spirits = append(v.Spirits, spiritGroup{Name: t.Group})
		}
		g := &v.Spirits[len(v.Spirits)-1]
		g.Types = append(g.Types, spiritCount{t, have[t.Slug]})
	}
	render(w, r, http.StatusOK, "spirits", v)
	return nil
}

func (s *server) spirit(w http.ResponseWriter, r *http.Request, _ int64) error {
	t := guide.SpiritBySlug(r.PathValue("slug"))
	if t == nil {
		return store.ErrNotFound
	}
	all, err := s.st.Drinks()
	if err != nil {
		return err
	}
	v := view{Title: capital(t.Name), Class: "docked", Dock: "-", Spirit: t}
	for _, d := range all {
		if spiritOf(d) == t && d.Level > 0 {
			v.Drinks = append(v.Drinks, d)
		}
	}
	render(w, r, http.StatusOK, "spirit", v)
	return nil
}
