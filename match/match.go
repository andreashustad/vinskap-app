// Package match compares a new label reading with the bottles in the cabinet. Pure functions, no I/O.
// The rules are in docs/SPEC.md, section 7.
package match

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"vinskap/label"
)

// Bottle is one physical bottle in the cabinet.
type Bottle struct {
	ID        int64
	Shelf     int
	Confirmed label.Reading  // what the owner confirmed
	Read      *label.Reading // what the model read at intake, nil after manual entry
}

// Candidate is one group of interchangeable bottles on one shelf.
type Candidate struct {
	BottleIDs []int64 // lowest ID first
	Shelf     int
	Wine      label.Reading // the confirmed text
	Score     float64
}

// Result is the outcome of a search. Certain is true only when Candidates has exactly one entry
// and rules 1 to 5 under "Certain" hold. Rules 6 to 9 need time and history and belong to package store.
type Result struct {
	Certain    bool
	Guess      bool        // no wine reached the threshold: the candidates only share a word
	Candidates []Candidate // best first
}

// threshold is the lowest score that puts a wine on the list. Two of three words on each side (0.67) must be
// listed. Two Riojas that share only "Gran Reserva" (2 of 3 against 2 of 4 words, 0.57) and two wines that share
// only the producer (0.5 at most) must not, or every such pair in the cabinet would block each other.
const threshold = 0.6

// maxGuesses limits the list that is shown when no wine reaches the threshold.
const maxGuesses = 5

// How the vintage of a reading fits a bottle, best first.
const (
	agrees = iota
	unsure
	conflict
)

var folds = func() map[rune]string {
	m := map[rune]string{'ß': "ss", 'æ': "ae", 'œ': "oe", 'þ': "th"}
	for _, group := range strings.Fields("aàáâãäåāăą cçćĉċč dďđð eèéêëēĕėęě gĝğġģ hĥħ iìíîïĩīĭįı jĵ kķ lĺļľŀł nñńņň " +
		"oòóôõöøōŏő rŕŗř sśŝşšș tţťŧț uùúûüũūŭůűų wŵ yýÿŷ zźżž") {
		for _, r := range group[1:] {
			m[r] = group[:1]
		}
	}
	return m
}()

// Legal phrases, in folded text. A longer phrase stands before its own beginning.
var legal = func() *strings.Replacer {
	var pairs []string
	for _, phrase := range []string{
		"denominazione di origine controllata e garantita", "denominazione di origine controllata", "denominazione di origine protetta",
		"denominacion de origen calificada", "denominacion de origen protegida", "denominacion de origen",
		"appellation d origine controlee", "appellation d origine protegee",
		"indicazione geografica tipica", "indicazione geografica protetta", "indication geographique protegee",
	} {
		pairs = append(pairs, phrase, " ")
	}
	return strings.NewReplacer(pairs...)
}()

// Articles, prepositions and legal words. "Appellation Saint-Chinian Contrôlée" has the name in the middle.
var stop = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("le la les un une de du des au aux et en sur sous el los las una del con il lo gli di della dello dei degli " +
		"delle da in os as do dos das em der die den dem ein eine von vom zu zur zum und im am an auf aus the of and from by on " +
		"appellation controlee protegee doc docg doca dop aoc aop igt igp") {
		m[w] = true
	}
	return m
}()

// words prepares a text: lower case, accents removed, punctuation to spaces, then the sorted set of words that
// tell wines apart.
func words(s string, vintage int) []string {
	var b strings.Builder
	for _, r := range s {
		r = unicode.ToLower(r)
		switch f, ok := folds[r]; {
		case ok:
			b.WriteString(f)
		case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf): // accents typed as separate marks, invisible characters
		case unicode.IsLetter(r), unicode.IsNumber(r):
			b.WriteRune(r)
		default:
			b.WriteByte(' ')
		}
	}
	year := strconv.Itoa(vintage)
	var out []string
	for _, w := range strings.Fields(legal.Replace(strings.Join(strings.Fields(b.String()), " "))) {
		// A single character tells wines apart only as a number: Bin 8, Faustino V.
		first, size := utf8.DecodeRuneInString(w)
		long := size < len(w) || unicode.IsNumber(first) || strings.ContainsRune("ivx", first)
		if long && !stop[w] && (w != year || vintage == 0) {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// letters returns the single letters that words drops and that may still be a name: Cuvée A is not Cuvée B. An elision
// (d'Asti), an abbreviation (S.A.) and the small words of the languages on the labels (e, y, o, a, à) are not names.
func letters(s string) []string {
	rs := []rune(s)
	at := func(i int) rune {
		if i < 0 || i >= len(rs) {
			return ' '
		}
		return rs[i]
	}
	part := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) }
	var out []string
	for i, r := range rs {
		if !unicode.IsLetter(r) || part(at(i-1)) || part(at(i+1)) || strings.ContainsRune("aeoyàIVXivx", r) ||
			strings.ContainsRune(".'’´`", at(i+1)) || at(i-1) == '.' {
			continue
		}
		out = append(out, string(unicode.ToLower(r)))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// text is one prepared label text. The lists are sorted sets.
type text struct {
	names   []string // from producer, wine and cuvee: the model moves names between those fields
	region  []string
	letters []string // of the names. They do not count in the score, but wines with other letters are not the same
}

// Words returns the prepared words of the name and the region.
func Words(r label.Reading) []string {
	t := prepare(r)
	return union(t.names, t.region)
}

func prepare(r label.Reading) text {
	names := r.Producer + " " + r.Wine + " " + r.Cuvee
	return text{words(names, r.Vintage), words(r.Region, r.Vintage), letters(names)}
}

func without(ws []string, drop ...[]string) []string {
	return slices.DeleteFunc(slices.Clone(ws), func(w string) bool {
		return slices.ContainsFunc(drop, func(d []string) bool { return slices.Contains(d, w) })
	})
}

// distance is the edit distance between two words.
func distance(a, b []rune) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i, x := range a {
		diagonal := row[0]
		row[0] = i + 1
		for j, y := range b {
			change := diagonal
			if x != y {
				change++
			}
			diagonal = row[j+1]
			row[j+1] = min(change, diagonal+1, row[j]+1)
		}
	}
	return row[len(b)]
}

// alike reports whether two words match, exactly or approximately.
func alike(x, y string) bool {
	if x == y {
		return true
	}
	a, b := []rune(x), []rune(y)
	if min(len(a), len(b)) < 5 || strings.ContainsFunc(x+y, unicode.IsNumber) {
		return false
	}
	return distance(a, b) <= max(len(a), len(b))/4
}

// pairs counts the words in common: the largest number of alike pairs that use each word once.
// The count does not depend on the order of the words.
func pairs(a, b []string) int {
	owner := make([]int, len(b)) // the word of a that holds b[j], -1 when free
	for j := range owner {
		owner[j] = -1
	}
	var place func(i int, seen []bool) bool
	place = func(i int, seen []bool) bool {
		for j := range b {
			if seen[j] || !alike(a[i], b[j]) {
				continue
			}
			seen[j] = true
			if owner[j] < 0 || place(owner[j], seen) {
				owner[j] = i
				return true
			}
		}
		return false
	}
	n := 0
	for i := range a {
		if place(i, make([]bool, len(b))) {
			n++
		}
	}
	return n
}

// dice counts the words in common and scores them: 2 x common / (words on one side + words on the other).
func dice(a, b []string) (common int, score float64) {
	if common = pairs(a, b); common == 0 {
		return 0, 0
	}
	return common, float64(2*common) / float64(len(a)+len(b))
}

// news is what the region of x tells that y does not. Region words are neutral, so they can hide a difference.
// wrong: a region word that x also has as a name and y has nowhere. Removing it made another wine look equal:
// "Marchesi di Barolo, Barbaresco, region Barbaresco" against the Barolo of that producer.
// added: a region word that y cannot account for. The model invents regions, so this is accepted on one side.
func news(x, y text) (wrong, added bool) {
	for _, w := range x.region {
		named := slices.Contains(x.names, w)
		switch {
		case slices.Contains(y.region, w):
		case !slices.Contains(y.names, w):
			wrong, added = wrong || named, true
		case named: // the name of y answers the name of x, not its region
			added = true
		}
	}
	return wrong, added
}

// compare scores a reading against one text of a bottle. listed: the text is a candidate, or one side holds all
// the words of the other (rule 2). same: the words are equal (rule 3). guess is the score for the list of
// guesses: the same score, or the score with the region words kept when nothing else is shared.
func compare(r, t text) (score, guess float64, listed, same bool) {
	a, b := without(r.names, r.region, t.region), without(t.names, r.region, t.region)
	n, score := dice(a, b)
	if n == 0 { // an empty set contains nothing and is contained in nothing
		_, guess = dice(union(r.names, r.region), union(t.names, t.region))
		return 0, guess, false, false
	}
	listed = score >= threshold || n == len(a) || n == len(b)
	wrongR, addedR := news(r, t)
	wrongT, addedT := news(t, r)
	// Beyond the spec: different regions on both sides are not the same wine, whatever the names say.
	same = len(a) >= 2 && slices.Equal(a, b) && slices.Equal(r.letters, t.letters) && !wrongR && !wrongT && !(addedR && addedT)
	return score, score, listed, same
}

func union(a, b []string) []string {
	u := slices.Concat(a, b)
	slices.Sort(u)
	return slices.Compact(u)
}

// vintage places a reading and a bottle in the vintage table of the spec.
func vintage(read int, b Bottle) int {
	confirmed := b.Confirmed.Vintage
	switch {
	case read != 0 && read == confirmed:
		return agrees
	case read != 0 && confirmed != 0:
		return conflict
	case read != 0:
		return unsure
	case b.Read != nil && b.Read.Vintage == 0:
		return agrees
	case b.Read == nil && confirmed == 0:
		return agrees
	}
	return unsure
}

// Find searches the cabinet for the bottle that the reading describes.
func Find(r label.Reading, cabinet []Bottle) Result {
	type group struct {
		key          string
		bottles      []Bottle
		score, guess float64 // the best of all its bottles, confirmed text or intake reading
		listed, same bool
		vintage      int // the worst of all its bottles
	}
	reading := prepare(r)
	groups := map[string]*group{}
	for _, b := range cabinet {
		key := GroupKey(b.Confirmed)
		g := groups[key]
		if g == nil {
			g = &group{key: key}
			g.score, g.guess, g.listed, g.same = compare(reading, prepare(b.Confirmed))
			groups[key] = g
		}
		g.bottles = append(g.bottles, b)
		g.vintage = max(g.vintage, vintage(r.Vintage, b))
		if b.Read != nil { // an earlier misreading helps the bottle onto the list, but never makes it certain
			score, guess, listed, _ := compare(reading, prepare(*b.Read))
			g.score, g.guess, g.listed = max(g.score, score), max(g.guess, guess), g.listed || listed
		}
	}
	// An empty page is worse than a few guesses: with no wine on the list, show those that share a word.
	guessing := !slices.ContainsFunc(slices.Collect(maps.Values(groups)), func(g *group) bool { return g.listed })

	type entry struct {
		Candidate
		g *group
	}
	var entries []entry
	for _, g := range groups {
		if guessing {
			g.score, g.listed = g.guess, g.guess > 0
		}
		if !g.listed {
			continue
		}
		slices.SortStableFunc(g.bottles, func(x, y Bottle) int { return cmp.Compare(x.ID, y.ID) })
		byShelf := map[int]int{} // shelf to index in entries
		for _, b := range g.bottles {
			i, ok := byShelf[b.Shelf]
			if !ok {
				i = len(entries)
				byShelf[b.Shelf] = i
				entries = append(entries, entry{Candidate{Shelf: b.Shelf, Wine: b.Confirmed, Score: g.score}, g})
			}
			entries[i].BottleIDs = append(entries[i].BottleIDs, b.ID)
		}
	}
	last := func(g *group) int {
		if g.vintage == conflict {
			return 1
		}
		return 0
	}
	// Key and shelf are unique for an entry, so the order is fixed.
	slices.SortFunc(entries, func(x, y entry) int {
		return cmp.Or(
			cmp.Compare(last(x.g), last(y.g)),
			cmp.Compare(y.g.score, x.g.score),
			cmp.Compare(x.g.vintage, y.g.vintage),
			cmp.Compare(x.g.key, y.g.key),
			cmp.Compare(x.Shelf, y.Shelf),
		)
	})

	if guessing {
		entries = entries[:min(len(entries), maxGuesses)]
	}

	res := Result{Guess: guessing}
	for _, e := range entries {
		res.Candidates = append(res.Candidates, e.Candidate)
	}
	// One entry means one listed group (rules 1 and 2) on one shelf (rule 5).
	res.Certain = !guessing && len(entries) == 1 && entries[0].g.same && entries[0].g.vintage == agrees
	return res
}

// GroupKey is equal for two confirmed texts exactly when their bottles are interchangeable.
func GroupKey(confirmed label.Reading) string {
	t := prepare(confirmed)
	// Words hold letters and digits only, so the separators cannot come from the text.
	key := strings.Join(without(t.names, t.region), " ") + "|" + strings.Join(t.region, " ") + "|" + strconv.Itoa(confirmed.Vintage)
	if len(t.letters) > 0 { // the keys of all other wines stay as they are stored in wine_type
		key += "|" + strings.Join(t.letters, " ")
	}
	return key
}
