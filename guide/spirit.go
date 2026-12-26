package guide

import (
	"slices"
	"strings"

	"vinskap/label"
	"vinskap/match"
)

// Spirit is a type of drink that is not wine. Texts are in Norwegian and written for this app, an empty one is not shown.
type Spirit struct {
	Slug    string // in the address
	Name    string // as in "Typisk for Islay-whisky"
	Group   string // the heading it stands under
	Lead    string // the type in one sentence
	Made    string
	Rules   string
	Taste   string
	Serve   string
	Keeps   string // how long an open bottle keeps
	Terms   []Term
	Stories []Story
	kinds   []string // of label.DrinkKinds. The model must have called the bottle one of them
	words   []string // names of the type on a label: all the words of one of them
	brands  []string // the same, for labels that only say who made it
	not     []string // none of these may be there
	last    []string // the same, when nothing else fits. An empty one fits every bottle of its kinds
}

// SpiritOf finds the type of a bottle, or nil. Unlike for wine, the maker counts, because many labels say nothing else. The name
// counts before the maker: William Grant & Sons makes Glenfiddich, and Highland Distillers is not a region.
func SpiritOf(d label.Drink) *Spirit {
	name, both := match.Words(label.Reading{Wine: d.Name}), match.Words(label.Reading{Producer: d.Maker, Wine: d.Name})
	has := func(words, any []string) bool {
		return slices.ContainsFunc(any, func(all string) bool {
			return !slices.ContainsFunc(strings.Fields(all), func(word string) bool { return !slices.Contains(words, word) })
		})
	}
	for _, fits := range []func(Spirit) bool{
		func(s Spirit) bool { return has(name, s.words) },
		func(s Spirit) bool { return has(name, s.brands) },
		func(s Spirit) bool { return has(both, s.words) },
		func(s Spirit) bool { return has(both, s.brands) },
		func(s Spirit) bool { return has(both, s.last) },
	} {
		for i, s := range spirits {
			if slices.Contains(s.kinds, d.Kind) && fits(s) && !has(both, s.not) {
				return &spirits[i]
			}
		}
	}
	return nil
}

// Spirits lists the lexicon, group by group.
func Spirits() []Spirit { return spirits }

// SpiritBySlug returns a type, or nil.
func SpiritBySlug(slug string) *Spirit {
	for i := range spirits {
		if spirits[i].Slug == slug {
			return &spirits[i]
		}
	}
	return nil
}
