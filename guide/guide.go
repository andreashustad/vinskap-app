// Package guide knows what is typical for some types of wine. It describes the type, never one bottle.
package guide

import (
	"maps"
	"slices"
	"strings"

	"vinskap/label"
	"vinskap/match"
)

// Level runs from 1, low, to 5, high. Zero is not shown.
type Level int

// Entry is one type of wine. Texts are in Norwegian, an empty one is not shown.
type Entry struct {
	Name    string // as in "Typisk for Barolo"
	Kind    string
	Country string
	Region  string
	Grapes  string
	Ageing  string
	Taste   string
	Food    string
	Serve   string
	From    int          // years after the vintage when it is ready. 0 when no source says it
	To      int          // and when it should be drunk
	Body    Level        // fylde
	Acid    Level        // friskhet
	Tannin  Level        // garvestoffer
	Main    []string     // slugs of the grapes that a wine of this type is mostly made of
	Also    []string     // slugs of other grapes that may be in it
	Single  bool         // one product, not a type of wine. Its words also count when the model calls them the producer
	words   []string     // all of them must be on the label
	any     []string     // and all the words of at least one of these, when there are any
	not     []string     // none of them may be
	origin  label.Origin // what the model must have said about the wine. An empty field is not asked for
}

// For finds the entry for a wine, or nil. The first match counts, so the narrow types stand before the wide ones.
// The producer does not count: Marchesi di Barolo also makes Barbaresco. Apart from the entries that ask for it,
// the opinion of the model is ignored, because it took a Barbera d'Asti for a sparkling wine. What a person has said is not: an
// entry of another kind or country is not for that wine.
func For(w label.Reading, o label.Origin) *Entry {
	whole := match.Words(w)
	w.Producer = ""
	name := match.Words(w)
	for i, e := range entries {
		words := name
		if e.Single {
			words = whole
		}
		has := func(word string) bool { return slices.Contains(words, word) }
		all := func(words []string) bool {
			return !slices.ContainsFunc(words, func(word string) bool { return !has(word) })
		}
		if !all(e.words) || slices.ContainsFunc(e.not, has) ||
			len(e.any) > 0 && !slices.ContainsFunc(e.any, func(name string) bool { return all(strings.Fields(name)) }) ||
			e.origin.Kind != "" && e.origin.Kind != o.Kind || e.origin.Country != "" && e.origin.Country != o.Country ||
			o.Sure && (differs(e.Kind, Kind(o)) || differs(e.Country, Country(o))) {
			continue
		}
		return &entries[i]
	}
	return nil
}

func differs(a, b string) bool { return a != "" && b != "" && a != b }

// Grape is one entry in the lexicon. Texts are in Norwegian and written for this app.
type Grape struct {
	Slug    string // in the address, and the name of its colors in app.css
	Name    string
	Say     string // how to say it, the stressed syllable in capitals
	Home    string // "blå drue fra Piemonte"
	Lead    string // the grape in one sentence
	Notes   string // three or four aromas, for the list
	See     string
	Smell   string
	Taste   string
	Body    Level
	Acid    Level
	Tannin  Level
	Serve   string
	Food    string
	Plate   string // who painted the picture in static/plates. Empty when there is no free one: the glass is shown instead
	Stories []Story
	label   []string // its names on a label, in the words of package match. Empty when a label never says it
}

// Story is one thing to tell at the table. Source is shown with it.
type Story struct {
	Title, Text, Source string
	With                string // slug of another grape that belongs in the picture. It tells the same story
}

// Grapes lists the lexicon from the palest wine to the darkest.
func Grapes() []Grape { return grapes }

// GrapeBySlug returns a grape, or nil.
func GrapeBySlug(slug string) *Grape {
	for i := range grapes {
		if grapes[i].Slug == slug {
			return &grapes[i]
		}
	}
	return nil
}

// GrapesOf returns the slugs of the grapes that a wine is mostly made of, and of those that may be in it. The type of wine
// decides. For a type that is not in the guide, the grapes that the label names count. The producer does not count.
func GrapesOf(w label.Reading, o label.Origin) (mostly, maybe []string) {
	if e := For(w, o); e != nil {
		return e.Main, e.Also
	}
	w.Producer = ""
	words := match.Words(w)
	for _, g := range grapes {
		if slices.ContainsFunc(g.label, func(name string) bool {
			return !slices.ContainsFunc(strings.Fields(name), func(word string) bool { return !slices.Contains(words, word) })
		}) {
			mostly = append(mostly, g.Slug)
		}
	}
	return mostly, nil
}

// Find is what a wine can be searched by besides the words on its label: country, area, grapes and food, for its type.
func Find(w label.Reading, o label.Origin) string {
	parts := []string{Country(o)}
	if e := For(w, o); e != nil {
		parts = []string{e.Country, e.Region, e.Grapes, e.Food}
	}
	if a := AreaOf(w, o); a != nil {
		parts = append(parts, a.Name)
	}
	mostly, maybe := GrapesOf(w, o)
	for _, slug := range slices.Concat(mostly, maybe) {
		parts = append(parts, GrapeBySlug(slug).Name)
	}
	return strings.Join(parts, " ")
}

// Kind and Country translate the words of the model. What is not listed becomes empty.
func Kind(o label.Origin) string    { return kinds[o.Kind] }
func Country(o label.Origin) string { return countries[o.Country] }

// Kinds and Countries are the choices of a person who corrects a wine.
func Kinds() []string     { return slices.Sorted(maps.Values(kinds)) }
func Countries() []string { return slices.Sorted(maps.Values(countries)) }

// Said is the way back from those words. An empty one is not known, and any other word is refused.
func Said(kind, country string) (o label.Origin, ok bool) {
	key := func(of map[string]string, text string) string {
		for k, v := range of {
			if v == text {
				return k
			}
		}
		return ""
	}
	o = label.Origin{Kind: key(kinds, kind), Country: key(countries, country), Sure: true}
	return o, Kind(o) == kind && Country(o) == country
}

var kinds = map[string]string{"red": "Rødvin", "white": "Hvitvin", "rosé": "Rosévin", "sparkling": "Musserende vin",
	"fortified": "Sterkvin", "sweet": "Søtvin", "alcohol-free": "Alkoholfri"} // the last one is never the answer of the model

var countries = map[string]string{"Italy": "Italia", "Spain": "Spania", "France": "Frankrike", "Portugal": "Portugal", "Germany": "Tyskland",
	"Austria": "Østerrike", "Australia": "Australia", "New Zealand": "New Zealand", "USA": "USA", "Chile": "Chile", "Argentina": "Argentina",
	"South Africa": "Sør-Afrika", "Hungary": "Ungarn", "Greece": "Hellas", "Georgia": "Georgia", "England": "England",
	"Switzerland": "Sveits", "Slovenia": "Slovenia", "Croatia": "Kroatia", "Lebanon": "Libanon", "Norway": "Norge"}

// Planted says which grapes are common in the country of a wine whose type is not known, or nothing. It is about the country, and
// not about the bottle: the page says so. Such a wine has no entry, because an entry would hide the grapes that its label names.
// The figures are in docs/type-facts.txt. The order says nothing, because the sources are from different years.
func Planted(o label.Origin) string {
	if grapes := planted[from(o.Kind, o.Country)]; grapes != "" {
		return grapes + " er mye dyrket i " + Country(o)
	}
	return ""
}

// Serve is the usual temperature for the kind of a wine whose type is not known.
func Serve(o label.Origin) string { return serving[o.Kind] }

var planted = map[label.Origin]string{
	from("red", "Spain"):          "Tempranillo, Garnacha og Bobal",
	from("white", "Spain"):        "Airén, Macabeo og Verdejo",
	from("red", "Italy"):          "Sangiovese, Montepulciano og Merlot",
	from("white", "Italy"):        "Pinot Grigio, Glera, Catarratto og Trebbiano",
	from("red", "France"):         "Merlot, Grenache, Syrah og Cabernet Sauvignon",
	from("white", "France"):       "Chardonnay og Sauvignon Blanc", // Ugni Blanc covers more, for cognac and armagnac
	from("red", "USA"):            "Cabernet Sauvignon og Pinot Noir",
	from("red", "Australia"):      "Shiraz, Cabernet Sauvignon og Merlot",
	from("red", "Chile"):          "Cabernet Sauvignon, País, Carmenère og Merlot",
	from("white", "Chile"):        "Sauvignon Blanc og Chardonnay",
	from("red", "South Africa"):   "Cabernet Sauvignon, Shiraz og Pinotage",
	from("white", "South Africa"): "Chenin Blanc, Sauvignon Blanc og Colombard",
	from("red", "Argentina"):      "Malbec, Bonarda og Cabernet Sauvignon",
	from("white", "Germany"):      "Riesling, Müller-Thurgau og Grauburgunder",
}

// winefolly.com wine-serving-temperature. Other kinds are left out: sweet, fortified and pink wine vary too much.
var serving = map[string]string{"red": warm + ". Lett rødvin litt kaldere", "white": cool, "sparkling": cold}
