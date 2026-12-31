package web

import (
	"cmp"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

// grapeCount is a grape with the number of bottles in the cabinet that are mostly made of it, and of those that may have some.
type grapeCount struct {
	Grape        *guide.Grape
	Count, Maybe int
}

// tale is one card at the table.
type tale struct {
	guide.Story
	Pictures []*guide.Grape
	Area     *guide.Area // for a story about an area, instead of the grapes
}

// areaCount is an area with the wines in the cabinet that come from it.
type areaCount struct {
	Area  *guide.Area
	Count int
	Cards []card
}

// grapeWines sorts the wines in the cabinet by grape, as far as the guide knows the type of wine.
func (s *server) grapeWines() (mostly, maybe map[string][]card, err error) {
	wines, err := s.st.Wines()
	if err != nil {
		return nil, nil, err
	}
	mostly, maybe = map[string][]card{}, map[string][]card{}
	for _, wine := range wines {
		c, err := s.cardOf(wine.Bottles)
		if err != nil {
			return nil, nil, err
		}
		main, also := guide.GrapesOf(c.Bottle.Wine, c.origin)
		for _, slug := range main {
			mostly[slug] = append(mostly[slug], c)
		}
		for _, slug := range also {
			maybe[slug] = append(maybe[slug], c)
		}
	}
	return mostly, maybe, nil
}

// grapeCounts is the whole lexicon with the bottles in the cabinet, from pale to dark.
func (s *server) grapeCounts() ([]grapeCount, error) {
	mostly, maybe, err := s.grapeWines()
	if err != nil {
		return nil, err
	}
	var out []grapeCount
	for _, g := range guide.Grapes() {
		out = append(out, grapeCount{&g, bottleCount(mostly[g.Slug]), bottleCount(maybe[g.Slug])})
	}
	return out, nil
}

func bottleCount(cards []card) (n int) {
	for _, c := range cards {
		n += c.Count
	}
	return n
}

// grapes is the lexicon: paintings with the most bottles first, or the wine in the glass from pale to dark.
func (s *server) grapes(w http.ResponseWriter, r *http.Request, _ int64) error {
	counts, err := s.grapeCounts()
	if err != nil {
		return err
	}
	v := view{Title: "Druene", Class: "docked wide", Dock: "-", Glass: r.URL.Query().Get("vis") == "glass", Grapes: counts}
	if !v.Glass {
		slices.SortStableFunc(v.Grapes, func(a, b grapeCount) int {
			return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(b.Maybe, a.Maybe))
		})
		if i := slices.IndexFunc(v.Grapes, func(g grapeCount) bool { return g.Count+g.Maybe == 0 }); i >= 0 {
			v.Grapes, v.More = v.Grapes[:i], v.Grapes[i:]
		}
	}
	render(w, r, http.StatusOK, "grapes", v)
	return nil
}

func (s *server) grape(w http.ResponseWriter, r *http.Request, _ int64) error {
	g := guide.GrapeBySlug(r.PathValue("slug"))
	if g == nil {
		return store.ErrNotFound
	}
	mostly, maybe, err := s.grapeWines()
	if err != nil {
		return err
	}
	render(w, r, http.StatusOK, "grape", view{Title: g.Name, Class: "docked", Dock: "-", Grape: g, Cards: mostly[g.Slug], Maybe: maybe[g.Slug]})
	return nil
}

// lore is what the lexicon has about a wine: its grapes, those it is mostly made of first, and its area.
func (s *server) lore(b store.Bottle) (grapes []grapeCount, area *guide.Area, err error) {
	origin, _, err := s.st.Origin(b.Wine)
	if err != nil {
		return nil, nil, err
	}
	main, also := guide.GrapesOf(b.Wine, origin)
	if len(main)+len(also) == 0 { // the front does not tell, but the back may
		back, err := newest(s.st.BackOf(b.ID))
		if err != nil {
			return nil, nil, err
		}
		if back != nil {
			main, _ = guide.GrapesOf(label.Reading{Wine: strings.Join(back.Label.Grapes, " ")}, label.Origin{})
		}
	}
	for _, slug := range slices.Concat(main, also) {
		grapes = append(grapes, grapeCount{Grape: guide.GrapeBySlug(slug)})
	}
	return grapes, guide.AreaOf(b.Wine, origin), nil
}

// stories is the lexicon for the table: one story per card, about the grapes of one wine, about one grape, or about
// every grape that is in the cabinet, or in the whole lexicon when nothing there has a story. The stories about the area come after those about the grapes.
func (s *server) stories(w http.ResponseWriter, r *http.Request, _ int64) error {
	v := view{Title: "Historier", Back: "/druer"}
	var slugs []string
	var areas []*guide.Area
	everything := false
	of := func(b store.Bottle) error {
		grapes, area, err := s.lore(b)
		for _, g := range grapes {
			slugs = append(slugs, g.Grape.Slug)
		}
		if area != nil && !slices.Contains(areas, area) {
			areas = append(areas, area)
		}
		return err
	}
	switch q := r.URL.Query(); {
	case q.Get("vin") != "":
		id, err := number(q.Get("vin"))
		if err != nil {
			return store.ErrNotFound
		}
		b, err := s.st.Bottle(id)
		if err != nil {
			return err
		}
		if err := of(b); err != nil {
			return err
		}
		v.Back = wineURL(id)
	case q.Get("drukket") != "":
		id, err := number(q.Get("drukket"))
		if err != nil {
			return store.ErrNotFound
		}
		t, err := s.st.Tasting(id)
		if err != nil {
			return err
		}
		if err := of(t.Bottle); err != nil {
			return err
		}
		v.Back = tastingURL(id)
	case q.Get("drue") != "":
		slugs = []string{q.Get("drue")}
		v.Back = "/drue/" + q.Get("drue")
	case q.Get("omrade") != "":
		if a := guide.AreaBySlug(q.Get("omrade")); a != nil {
			areas = append(areas, a)
		}
		v.Back = "/omrade/" + q.Get("omrade")
	default:
		everything = true
		switch from := q.Get("fra"); from {
		case "omrader", "ord", "brennevin":
			v.Back = "/" + from
		case "glass":
			v.Back = "/druer?vis=glass"
		}
		wines, err := s.st.Wines()
		if err != nil {
			return err
		}
		for _, wine := range wines {
			for _, b := range wine.Bottles { // any of them can have the photo of the back
				if err := of(b); err != nil {
					return err
				}
			}
		}
		if len(slugs)+len(areas) == 0 { // a new home has no wine yet: the whole lexicon
			for _, a := range guide.Areas() {
				areas = append(areas, &a)
			}
			for _, g := range guide.Grapes() {
				slugs = append(slugs, g.Slug)
			}
		}
	}
	told := map[string]bool{} // two grapes can share a story
	for _, slug := range slugs {
		g := guide.GrapeBySlug(slug)
		if g == nil {
			continue
		}
		for _, story := range g.Stories {
			if told[story.Title] {
				continue
			}
			told[story.Title] = true
			t := tale{Story: story, Pictures: []*guide.Grape{g}}
			if other := guide.GrapeBySlug(story.With); other != nil {
				t.Pictures = append(t.Pictures, other)
			}
			v.Stories = append(v.Stories, t)
		}
	}
	for _, a := range areas {
		for _, story := range a.Stories {
			v.Stories = append(v.Stories, tale{Story: story, Area: a})
		}
	}
	if len(v.Stories) == 0 {
		return store.ErrNotFound
	}
	if everything { // not the same first card every time
		rand.Shuffle(len(v.Stories), func(i, j int) { v.Stories[i], v.Stories[j] = v.Stories[j], v.Stories[i] })
	}
	render(w, r, http.StatusOK, "stories", v)
	return nil
}

// areaWines is every area with its wines in the cabinet, the most bottles first.
func (s *server) areaWines() ([]areaCount, error) {
	wines, err := s.st.Wines()
	if err != nil {
		return nil, err
	}
	out := make([]areaCount, len(guide.Areas()))
	for i, a := range guide.Areas() {
		out[i].Area = guide.AreaBySlug(a.Slug)
	}
	for _, wine := range wines {
		c, err := s.cardOf(wine.Bottles)
		if err != nil {
			return nil, err
		}
		area := guide.AreaOf(c.Bottle.Wine, c.origin)
		i := slices.IndexFunc(out, func(a areaCount) bool { return a.Area == area })
		if i < 0 {
			continue
		}
		out[i].Cards, out[i].Count = append(out[i].Cards, c), out[i].Count+c.Count
	}
	slices.SortStableFunc(out, func(a, b areaCount) int { return cmp.Compare(b.Count, a.Count) })
	return out, nil
}

// split puts the areas in the cabinet first and the others apart. When there are none in the cabinet, all of them come first.
func split(all []areaCount) (here, others []areaCount) {
	if i := slices.IndexFunc(all, func(a areaCount) bool { return a.Count == 0 }); i > 0 {
		return all[:i], all[i:]
	}
	return all, nil
}

func (s *server) areas(w http.ResponseWriter, r *http.Request, _ int64) error {
	all, err := s.areaWines()
	if err != nil {
		return err
	}
	v := view{Title: "Områdene", Class: "docked wide", Dock: "-"}
	v.Areas, v.Others = split(all)
	render(w, r, http.StatusOK, "areas", v)
	return nil
}

func (s *server) area(w http.ResponseWriter, r *http.Request, _ int64) error {
	all, err := s.areaWines()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(a areaCount) bool { return a.Area.Slug == r.PathValue("slug") })
	if i < 0 {
		return store.ErrNotFound
	}
	v := view{Title: all[i].Area.Name, Class: "docked", Dock: "-", Area: all[i].Area, Cards: all[i].Cards}
	for _, slug := range v.Area.Grapes {
		v.Grapes = append(v.Grapes, grapeCount{Grape: guide.GrapeBySlug(slug)})
	}
	render(w, r, http.StatusOK, "area", v)
	return nil
}

func (s *server) terms(w http.ResponseWriter, r *http.Request, _ int64) error {
	all, err := s.areaWines()
	if err != nil {
		return err
	}
	v := view{Title: "Ordene på etiketten", Class: "docked", Dock: "-", Terms: guide.Terms()}
	v.Areas, v.Others = split(all)
	render(w, r, http.StatusOK, "terms", v)
	return nil
}
