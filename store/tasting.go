package store

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"vinskap/label"
)

// askAfter is how long after a bottle is taken out the front page asks how it was. Before that it is hardly open.
const askAfter = time.Hour

// askFor is how long after that it stops asking. The wine is still in the list, for a late answer.
const askFor = 7 * 24 * time.Hour

// firstYear is the first year a wine can have been drunk in. An earlier one is a slip, or a camera without a clock.
const firstYear = 2000

// Score is what one person thought of a wine.
type Score struct {
	Score int // 1 to 5
	Words string
}

// Tasting is a wine that was drunk: a bottle from the cabinet, or one from somewhere else that only has a photo.
type Tasting struct {
	ID     int64
	At     time.Time
	Event  int64  // the event that took the bottle out, 0 for a wine from somewhere else
	Bottle Bottle // from somewhere else: only the wine and the photo
	Open   bool   // nobody has said yet whether it was drunk
	Drunk  bool   // false only when somebody said that it was not
	Place  string
	Scores map[int64]Score // by person
}

// kept leaves out the bottles that went back into the cabinet with "Angre".
const kept = `NOT EXISTS (SELECT 1 FROM event x WHERE x.undoes = t.event_id)`

// tastings loads tastings, newest first. The where clause is a constant from this package.
func tastings(q queryer, where string, args ...any) ([]Tasting, error) {
	rows, err := q.Query(`SELECT t.id, t.at, coalesce(t.event_id, 0), t.drunk IS NULL, coalesce(t.drunk, 1), t.place,
		coalesce(b.id, 0), coalesce(b.producer, t.producer), coalesce(b.wine, t.wine), coalesce(b.cuvee, t.cuvee), coalesce(b.region, t.region),
		coalesce(b.vintage, t.vintage, 0), coalesce(b.shelf, 0), coalesce(b.photo_id, t.photo_id, 0), coalesce(b.in_cabinet, 0)
		FROM tasting t LEFT JOIN event e ON e.id = t.event_id LEFT JOIN bottle b ON b.id = e.bottle_id
		WHERE `+kept+` AND `+where+` ORDER BY t.at DESC, t.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Tasting
	at := map[int64]int{}
	for rows.Next() {
		var (
			t    Tasting
			when int64
			b    = &t.Bottle
		)
		if err := rows.Scan(&t.ID, &when, &t.Event, &t.Open, &t.Drunk, &t.Place, &b.ID, &b.Wine.Producer, &b.Wine.Wine, &b.Wine.Cuvee,
			&b.Wine.Region, &b.Wine.Vintage, &b.Shelf, &b.PhotoID, &b.InCabinet); err != nil {
			return nil, err
		}
		t.At, t.Scores = time.UnixMilli(when), map[int64]Score{}
		at[t.ID] = len(out)
		out = append(out, t)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(out) == 0 {
		return nil, err
	}
	only := int64(0)
	if len(out) == 1 {
		only = out[0].ID
	}
	scores, err := q.Query(`SELECT tasting_id, person_id, score, words FROM score WHERE ?1 = 0 OR tasting_id = ?1`, only)
	if err != nil {
		return nil, err
	}
	defer scores.Close()
	for scores.Next() {
		var (
			tasting, person int64
			s               Score
		)
		if err := scores.Scan(&tasting, &person, &s.Score, &s.Words); err != nil {
			return nil, err
		}
		if i, ok := at[tasting]; ok {
			out[i].Scores[person] = s
		}
	}
	return out, scores.Err()
}

func tasting(q queryer, where string, id int64) (Tasting, error) {
	list, err := tastings(q, where, id)
	if err == nil && len(list) == 0 {
		err = fmt.Errorf("%w: tasting", ErrNotFound)
	}
	if err != nil {
		return Tasting{}, err
	}
	return list[0], nil
}

// Tasting returns one wine that was drunk. It is not found when the bottle went back into the cabinet.
func (s *Store) Tasting(id int64) (Tasting, error) { return tasting(s.db, `t.id = ?`, id) }

// TastingOf returns the tasting of the bottle that an event took out.
func (s *Store) TastingOf(event int64) (Tasting, error) {
	return tasting(s.db, `t.event_id = ?`, event)
}

// Tastings lists what was drunk, newest first, also the bottles that nobody has said anything about.
func (s *Store) Tastings() ([]Tasting, error) { return tastings(s.db, `t.drunk IS NOT 0`) }

// NotDrunk lists what somebody said was not drunk, newest first: a gift, a broken bottle, a wine that was taken off the list.
func (s *Store) NotDrunk() ([]Tasting, error) { return tastings(s.db, `t.drunk = 0`) }

// Earlier lists what was drunk of a wine, of any vintage, and got a score, newest first.
func (s *Store) Earlier(wine label.Reading) ([]Tasting, error) {
	list, err := s.Tastings()
	key := s.anyYear(wine)
	return slices.DeleteFunc(list, func(t Tasting) bool { return len(t.Scores) == 0 || s.anyYear(t.Bottle.Wine) != key }), err
}

// Unanswered lists the bottles that were taken out a while ago, but not long ago, and that nobody is finished with.
func (s *Store) Unanswered() ([]Tasting, error) {
	return tastings(s.db, `t.drunk IS NULL AND t.at <= ? AND t.at > ?`, s.now().Add(-askAfter).UnixMilli(), s.now().Add(-askFor).UnixMilli())
}

// AddTasting saves the photo of a wine from somewhere else and puts it in the queue, see AddPhoto. It never becomes a bottle.
// taken is when the photo was taken, and so when the wine was drunk. When it is not known, or cannot be right, that is now.
func (s *Store) AddTasting(uploadHash [sha256.Size]byte, image, thumb []byte, taken time.Time) (photo int64, created bool, err error) {
	return s.addPhoto(In, uploadHash, image, thumb, func(tx *sql.Tx, photo int64) error {
		at := s.now()
		if taken.Year() >= firstYear && taken.Before(at) {
			at = taken
		}
		_, err := tx.Exec(`INSERT INTO tasting (photo_id, at, drunk) VALUES (?, ?, 1)`, photo, at.UnixMilli())
		return err
	})
}

// onTasting changes a tasting that can be seen: one whose bottle went back into the cabinet is not found.
func (s *Store) onTasting(id int64, do func(tx *sql.Tx, t Tasting) error) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		t, err := tasting(tx, `t.id = ?`, id)
		if err != nil {
			return 0, err
		}
		return 0, do(tx, t)
	})
	return err
}

// SetScore keeps what a person thought, and replaces an earlier score. The wine is finished when everyone with access has
// one. A score on a wine that was marked as not drunk brings it back.
// 0 takes a score away, such as one on the wrong person, and the question is open again. It never takes words along.
func (s *Store) SetScore(id, person int64, score int) error {
	if score < 0 || score > 5 {
		return fmt.Errorf("%w: score", ErrInvalid)
	}
	return s.onTasting(id, func(tx *sql.Tx, _ Tasting) error {
		if score == 0 {
			res, err := tx.Exec(`DELETE FROM score WHERE tasting_id = ? AND person_id = ? AND words = ''`, id, person)
			if err != nil {
				return err
			}
			if n, err := res.RowsAffected(); err != nil || n == 0 {
				return err
			}
			_, err = tx.Exec(`UPDATE tasting SET drunk = NULL WHERE id = ? AND drunk = 1 AND event_id IS NOT NULL`, id)
			return err
		}
		res, err := tx.Exec(`INSERT INTO score (tasting_id, person_id, score, at) SELECT ?, id, ?, ? FROM person WHERE id = ? AND active = 1
			ON CONFLICT (tasting_id, person_id) DO UPDATE SET score = excluded.score, at = excluded.at`, id, score, s.now().UnixMilli(), person)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, fmt.Errorf("%w: person %d", ErrInvalid, person))
		}
		_, err = tx.Exec(`UPDATE tasting SET drunk = 1 WHERE id = ? AND (drunk = 0 OR NOT EXISTS (SELECT 1 FROM person p WHERE p.active = 1
			AND NOT EXISTS (SELECT 1 FROM score s WHERE s.tasting_id = tasting.id AND s.person_id = p.id)))`, id)
		return err
	})
}

// SetWords keeps a few words next to the score of a person. Without a score there is nothing to put them on.
func (s *Store) SetWords(id, person int64, words string) error {
	return s.onTasting(id, func(tx *sql.Tx, t Tasting) error {
		if _, scored := t.Scores[person]; !scored {
			return fmt.Errorf("%w: no score", ErrInvalid)
		}
		_, err := tx.Exec(`UPDATE score SET words = ? WHERE tasting_id = ? AND person_id = ?`, clean(words), id, person)
		return err
	})
}

// CloseTasting says whether the wine was drunk, so that nobody is asked again. The scores are kept.
func (s *Store) CloseTasting(id int64, drunk bool) error {
	return s.onTasting(id, func(tx *sql.Tx, _ Tasting) error {
		_, err := tx.Exec(`UPDATE tasting SET drunk = ? WHERE id = ?`, drunk, id)
		return err
	})
}

// EditTasting corrects the name, the place and the day of a wine that was drunk: all of it or nothing. An empty name, no
// place and no day leave what is there. An empty place means at home, or simply out for a wine from somewhere else.
// A new name for a bottle from the cabinet is in the history, as when it is corrected there.
func (s *Store) EditTasting(id int64, wine label.Reading, place *string, day time.Time) error {
	now := s.now()
	if !day.IsZero() && (day.Year() < firstYear || day.After(now)) {
		return fmt.Errorf("%w: day", ErrInvalid)
	}
	rename := wine != label.Reading{}
	if rename {
		var err error
		if wine, err = s.named(wine); err != nil {
			return err
		}
	}
	return s.onTasting(id, func(tx *sql.Tx, t Tasting) error {
		if !day.IsZero() {
			at := time.Date(day.Year(), day.Month(), day.Day(), t.At.Hour(), t.At.Minute(), t.At.Second(), t.At.Nanosecond(), t.At.Location())
			if at.After(now) { // today, by the clock of another day
				at = now
			}
			if _, err := tx.Exec(`UPDATE tasting SET at = ? WHERE id = ?`, at.UnixMilli(), id); err != nil {
				return err
			}
		}
		if place != nil {
			where := clean(*place)
			if utf8.RuneCountInString(where) > maxName {
				return fmt.Errorf("%w: place", ErrInvalid)
			}
			if _, err := tx.Exec(`UPDATE tasting SET place = ? WHERE id = ?`, where, id); err != nil {
				return err
			}
		}
		if !rename {
			return nil
		}
		if t.Event != 0 {
			return s.rewrite(tx, t.Bottle, wine, t.Bottle.Shelf)
		}
		if err := nameTasting(tx, t.Bottle.PhotoID, wine); err != nil {
			return err
		}
		// The model gave up on the photo, and now it needs no answer.
		_, err := tx.Exec(`UPDATE photo SET state = 'done' WHERE id = ? AND state = 'ready'`, t.Bottle.PhotoID)
		return err
	})
}

func nameTasting(tx *sql.Tx, photo int64, w label.Reading) error {
	_, err := tx.Exec(`UPDATE tasting SET producer = ?, wine = ?, cuvee = ?, region = ?, vintage = nullif(?, 0) WHERE photo_id = ?`,
		w.Producer, w.Wine, w.Cuvee, w.Region, w.Vintage, photo)
	return err
}
