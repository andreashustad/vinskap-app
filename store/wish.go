package store

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"vinskap/label"
)

// Verdict is what they thought of a wine, all the bottles and vintages of it together.
type Verdict struct {
	Tasting                   // the newest. Its vintage is 0 when the bottles had different ones
	Times   int               // how many were drunk
	Average map[int64]float64 // by person, of the scores that were given
	Quote   Tasting           // the newest with words
	All     []Tasting         // each of them, newest first
	key     string
}

// Low is the lowest average among these people, so that a wine one of them dislikes is not the best. Somebody who has not
// said anything does not count. 0 is a wine without a score.
func (v Verdict) Low(people []Person) (low float64) {
	for _, p := range people {
		if a := v.Average[p.ID]; a > 0 && (low == 0 || a < low) {
			low = a
		}
	}
	return low
}

// Verdicts lists the wines that were drunk, the one drunk last first.
func (s *Store) Verdicts() ([]Verdict, error) {
	list, err := s.Tastings()
	if err != nil {
		return nil, err
	}
	var out []Verdict
	given := map[string]map[int64][]int{}
	for _, t := range list {
		key := s.anyYear(t.Bottle.Wine)
		if nameless(t.Bottle.Wine) { // not read, or only a year: that is no reason to be the same wine
			key = "#" + strconv.FormatInt(t.ID, 10)
		}
		i := slices.IndexFunc(out, func(v Verdict) bool { return v.key == key })
		if i < 0 {
			i = len(out)
			out = append(out, Verdict{Tasting: t, Average: map[int64]float64{}, key: key})
			given[key] = map[int64][]int{}
		}
		v := &out[i]
		v.Times++
		v.All = append(v.All, t)
		if t.Bottle.Wine.Vintage != v.Bottle.Wine.Vintage {
			v.Bottle.Wine.Vintage = 0
		}
		words := false
		for person, score := range t.Scores {
			given[key][person] = append(given[key][person], score.Score)
			words = words || score.Words != ""
		}
		if words && v.Quote.ID == 0 {
			v.Quote = t
		}
	}
	for _, v := range out {
		for person, scores := range given[v.key] {
			sum := 0
			for _, n := range scores {
				sum += n
			}
			v.Average[person] = float64(sum) / float64(len(scores))
		}
	}
	return out, nil
}

// VerdictOn finds a wine in the list from Verdicts, whatever its vintage.
func (s *Store) VerdictOn(list []Verdict, wine label.Reading) (Verdict, bool) {
	key := s.anyYear(wine)
	i := slices.IndexFunc(list, func(v Verdict) bool { return v.key == key })
	if i < 0 {
		return Verdict{}, false
	}
	return list[i], true
}

// Wish is something to buy: a wine they know, or words that somebody typed.
type Wish struct {
	ID      int64
	Who     string
	Bottle  Bottle // the wine and its photo. No ID when it was drunk somewhere else
	Tasting int64  // where it was drunk somewhere else
	Words   string
	At      time.Time
	Done    time.Time // zero while it is on the list
	event   int64     // the intake that crossed it off, or 0
}

const (
	maxWish  = 100
	liked    = 4                   // the lowest average of a wine worth buying again
	doneTime = 14 * 24 * time.Hour // how long something that was crossed off can be put back
)

// wishes loads the list, newest first. A wish that an intake crossed off is back when that intake is undone.
func wishes(q queryer) ([]Wish, error) {
	rows, err := q.Query(`SELECT w.id, w.at, coalesce(p.name, ''), w.words, coalesce(w.tasting_id, 0),
		CASE WHEN EXISTS (SELECT 1 FROM event x WHERE x.undoes = w.event_id) THEN 0 ELSE coalesce(w.done, 0) END,
		coalesce(b.id, 0), coalesce(b.producer, t.producer, ''), coalesce(b.wine, t.wine, ''), coalesce(b.cuvee, t.cuvee, ''),
		coalesce(b.region, t.region, ''), coalesce(b.vintage, t.vintage, 0), coalesce(b.photo_id, t.photo_id, 0), coalesce(w.event_id, 0)
		FROM wish w LEFT JOIN person p ON p.id = w.person_id LEFT JOIN bottle b ON b.id = w.bottle_id LEFT JOIN tasting t ON t.id = w.tasting_id
		ORDER BY w.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Wish
	for rows.Next() {
		var (
			w        Wish
			at, done int64
			b        = &w.Bottle
		)
		if err := rows.Scan(&w.ID, &at, &w.Who, &w.Words, &w.Tasting, &done, &b.ID, &b.Wine.Producer, &b.Wine.Wine, &b.Wine.Cuvee,
			&b.Wine.Region, &b.Wine.Vintage, &b.PhotoID, &w.event); err != nil {
			return nil, err
		}
		w.At = time.UnixMilli(at)
		if done != 0 {
			w.Done = time.UnixMilli(done)
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// nameless tells whether nothing says which wine it is. A year or an area does not.
func nameless(w label.Reading) bool { return w.Producer == "" && w.Wine == "" && w.Cuvee == "" }

// is tells whether a wish is for this wine, in any vintage.
func (s *Store) is(w Wish, wine label.Reading) bool {
	return !nameless(wine) && !nameless(w.Bottle.Wine) && s.anyYear(w.Bottle.Wine) == s.anyYear(wine)
}

// inBox tells whether a wine is the one in a box. The area on a box is as the model read it, and nobody confirmed it, so it
// does not count: the same box can be read with "Loire" one time and with "Muscadet" the next.
func (s *Store) inBox(wine, box label.Reading) bool {
	wine.Region, box.Region = "", ""
	return !nameless(wine) && s.anyYear(wine) == s.anyYear(box)
}

// Wishes lists what they want to buy, and what was crossed off lately.
func (s *Store) Wishes() (open, done []Wish, err error) {
	list, err := wishes(s.db)
	for _, w := range list {
		if w.Done.IsZero() {
			open = append(open, w)
		} else if s.now().Sub(w.Done) < doneTime {
			done = append(done, w)
		}
	}
	return open, done, err
}

// Wished tells whether a wine is on the list. tasting is where it was drunk somewhere else, or 0.
func (s *Store) Wished(wine label.Reading, tasting int64) (bool, error) {
	open, _, err := s.Wishes()
	return slices.ContainsFunc(open, func(w Wish) bool { return s.is(w, wine) || tasting != 0 && w.Tasting == tasting }), err
}

// AddWish puts one thing on the list: the wine of a bottle, a wine from somewhere else, or words. What is there already is not
// added again.
func (s *Store) AddWish(bottle, drunk int64, words string) error {
	words = clean(words)
	if utf8.RuneCountInString(words) > maxWish {
		return fmt.Errorf("%w: wish", ErrInvalid)
	}
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		var wine label.Reading
		switch {
		case bottle != 0:
			list, err := bottles(tx, `b.id = ?`, bottle)
			if err != nil {
				return 0, err
			}
			if len(list) == 0 {
				return 0, fmt.Errorf("%w: bottle %d", ErrNotFound, bottle)
			}
			wine, drunk, words = list[0].Wine, 0, ""
		case drunk != 0:
			// A bottle from the cabinet is asked for by its own number, which keeps the name when it is corrected.
			t, err := tasting(tx, `t.id = ?`, drunk)
			if err != nil {
				return 0, err
			}
			wine, words = t.Bottle.Wine, ""
			if t.Event != 0 {
				bottle, drunk = t.Bottle.ID, 0
			}
		case words == "":
			return 0, fmt.Errorf("%w: wish", ErrInvalid)
		}
		list, err := wishes(tx)
		if err != nil {
			return 0, err
		}
		for _, w := range list {
			if w.Done.IsZero() && (s.is(w, wine) || drunk != 0 && w.Tasting == drunk || words != "" && strings.EqualFold(w.Words, words)) {
				return 0, nil
			}
		}
		_, err = tx.Exec(`INSERT INTO wish (at, person_id, bottle_id, tasting_id, words) VALUES (?, nullif(?, 0), nullif(?, 0), nullif(?, 0), ?)`,
			s.now().UnixMilli(), s.actor, bottle, drunk, words)
		return 0, err
	})
	return err
}

// CrossOff takes something off the list by hand, or puts it back.
func (s *Store) CrossOff(id int64, done bool) error {
	at := int64(0)
	if done {
		at = s.now().UnixMilli()
	}
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		res, err := tx.Exec(`UPDATE wish SET done = nullif(?, 0), event_id = NULL WHERE id = ?`, at, id)
		if err != nil {
			return 0, err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return 0, errors.Join(err, fmt.Errorf("%w: wish %d", ErrNotFound, id))
		}
		return 0, nil
	})
	return err
}

// bought crosses a wine off the list when a bottle of it comes in, whatever the vintage. It is in the transaction of the intake.
// A box has no event.
func (s *Store) bought(tx *sql.Tx, wine label.Reading, event int64) error {
	list, err := wishes(tx)
	if err != nil {
		return err
	}
	for _, w := range list {
		if w.Done.IsZero() && (s.is(w, wine) || event == 0 && s.inBox(w.Bottle.Wine, wine)) {
			if _, err := tx.Exec(`UPDATE wish SET done = ?, event_id = nullif(?, 0) WHERE id = ?`, s.now().UnixMilli(), event, w.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// renamed does for a corrected name what bought did for the name at the intake. A bottle that came after the wish crosses it off
// under its right name. What it crossed off under the wrong name is wanted again, unless another bottle of that came too. It runs
// before any of the bottles in together gets the new name, because a wish for one of them follows it.
func (s *Store) renamed(tx *sql.Tx, b Bottle, wine label.Reading, together []Bottle) error {
	// Another year, another area, or an area that is also in the name: still the same wine.
	same := func(a, b label.Reading) bool { return s.anyYear(a) == s.anyYear(b) || s.inBox(a, b) }
	if same(b.Wine, wine) {
		return nil
	}
	const intake = `SELECT id FROM event WHERE bottle_id = ?1 AND kind = 'in'`
	var in, at int64
	if err := tx.QueryRow(`SELECT id, at FROM event WHERE id = (`+intake+`)`, b.ID).Scan(&in, &at); err != nil {
		return err
	}
	list, err := wishes(tx)
	if err != nil {
		return err
	}
	changes := func(id int64) bool { return slices.ContainsFunc(together, func(t Bottle) bool { return t.ID == id }) }
	for _, w := range list {
		switch {
		case changes(w.Bottle.ID):
		case w.Done.IsZero() && s.is(w, wine) && w.At.UnixMilli() < at:
			if _, err := tx.Exec(`UPDATE wish SET done = ?, event_id = ? WHERE id = ?`, s.now().UnixMilli(), in, w.ID); err != nil {
				return err
			}
		case !w.Done.IsZero() && w.event == in && !same(w.Bottle.Wine, wine):
			came, err := bottles(tx, `EXISTS (SELECT 1 FROM event l WHERE l.bottle_id = b.id AND l.kind = 'in' AND l.at > ? AND `+active+`)`, w.At.UnixMilli())
			if err != nil {
				return err
			}
			other := int64(0)
			if i := slices.IndexFunc(came, func(o Bottle) bool { return !changes(o.ID) && s.is(w, o.Wine) }); i >= 0 {
				other = came[i].ID
			}
			if _, err := tx.Exec(`UPDATE wish SET event_id = (`+intake+`), done = CASE WHEN ?1 = 0 THEN NULL ELSE done END WHERE id = ?2`, other, w.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Gone tells whether no bottle of a wine is left, of any vintage.
func (s *Store) Gone(wine label.Reading) (bool, error) {
	have, _, err := cabinet(s.db)
	return !slices.ContainsFunc(have, func(b Bottle) bool { return s.anyYear(b.Wine) == s.anyYear(wine) }), err
}

// maxGone is how many wines RunOut lists, so that the page is a list to buy from after some years too.
const maxGone = 10

// RunOut lists the wines that they liked and that are gone, the best first. Not those that are on the list, or were crossed
// off after the last bottle was drunk: they are on their way.
func (s *Store) RunOut() ([]Verdict, error) {
	list, err := s.Verdicts()
	if err != nil {
		return nil, err
	}
	people, err := s.People()
	if err != nil {
		return nil, err
	}
	have, _, err := cabinet(s.db)
	if err != nil {
		return nil, err
	}
	boxes, err := s.Boxes()
	if err != nil {
		return nil, err
	}
	wanted, err := wishes(s.db)
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(v Verdict) bool {
		return nameless(v.Bottle.Wine) || v.Low(people) < liked ||
			slices.ContainsFunc(have, func(b Bottle) bool { return s.anyYear(b.Wine) == v.key }) ||
			slices.ContainsFunc(boxes, func(d Drink) bool { return s.inBox(v.Bottle.Wine, d.Wine()) }) ||
			slices.ContainsFunc(wanted, func(w Wish) bool { return s.is(w, v.Bottle.Wine) && (w.Done.IsZero() || w.Done.After(v.At)) })
	})
	slices.SortStableFunc(list, func(a, b Verdict) int { return cmp.Compare(b.Low(people), a.Low(people)) })
	return list[:min(len(list), maxGone)], nil
}
