package match

import (
	"slices"
	"strconv"
	"strings"

	"vinskap/label"
)

// countryWords are read into the region field from "Product of France" on one photo and left out on the next.
var countryWords = strings.Fields("italy italia spain espana france germany deutschland austria osterreich portugal australia " +
	"product produce producto produit prodotto")

// Doubt returns the words of the first reading that a second reading of the same photo does not have, as they were read.
// Words that are almost equal count as equal, and it does not matter in which field a word stands. Words that only the
// second reading has are left out: on real photos they were small print such as "Az. Agr.". A second reading without
// any text says nothing.
func Doubt(first, second label.Reading) []string {
	known := Words(second)
	if len(known) == 0 {
		return nil
	}
	var out []string
	missing := func(text string, skip []string) {
		for _, token := range strings.Fields(text) {
			doubtful := slices.ContainsFunc(words(token, first.Vintage), func(w string) bool {
				return !slices.Contains(skip, w) && !slices.ContainsFunc(known, func(k string) bool { return alike(w, k) })
			})
			if token = strings.Trim(token, ".,;:"); doubtful && !slices.Contains(out, token) {
				out = append(out, token)
			}
		}
	}
	missing(first.Producer+" "+first.Wine+" "+first.Cuvee, nil)
	missing(first.Region, countryWords)
	if first.Vintage != 0 && second.Vintage != 0 && first.Vintage != second.Vintage {
		out = append(out, strconv.Itoa(first.Vintage))
	}
	return out
}
