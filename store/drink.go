package store

import (
	"database/sql"
	"fmt"
	"math"
	"slices"
	"time"

	"vinskap/label"
)

// Drink is a bottle that is not wine. It has no vintage and no shelf: it stands in a place with a name of its own, and
// is emptied over months. It is not in the history, because every change can be made again the other way.
type Drink struct {
	ID      int64
	PhotoID int64
	label.Drink
	Place string
	Level int  // 3 full, 2 half, 1 nearly empty, 0 empty
	Draft bool // read by the model, but nobody has said where it stands
	Off   bool // put in by mistake, and taken off the list
	Since time.Time

	Size float64 // in centilitres, 0 when nobody has said. A half bottle is 37.5

	// Only for a box of wine.
	Opened  time.Time // zero while nobody has opened it
	Price   int       // of the whole box in kroner, 0 when nobody has said
	region  string    // as it was read
	vintage int
}

const (
	FullLevel = 3
	perBottle = 75 // centilitres
	maxSize   = 2000
	boxSize   = 300 // of a box, until somebody says otherwise
)

// Boxed tells whether it is a box of wine.
func (d Drink) Boxed() bool { return d.Kind == label.Boxed }

// Wine is what a box has in it, with the area and the vintage from its label.
func (d Drink) Wine() label.Reading {
	return label.Reading{Producer: d.Maker, Wine: d.Name, Region: d.region, Vintage: d.vintage}
}

// Open tells whether there is an open box to drink from.
func (d Drink) Open() bool {
	return d.Boxed() && d.Level > 0 && (d.Level < FullLevel || !d.Opened.IsZero())
}

// PerBottle is the price of a box divided by the bottles in it, so that it can be held against the price of a bottle.
func (d Drink) PerBottle() int { return int(math.Round(float64(d.Price*perBottle) / d.Size)) }

// off holds for a bottle that was put in by mistake: its photo is among the discarded ones. It keeps all that was said about it.
const off = `EXISTS (SELECT 1 FROM photo WHERE photo.id = drink.photo_id AND photo.state = 'discarded')`

func drinks(q queryer, where string, args ...any) ([]Drink, error) {
	rows, err := q.Query(`SELECT id, photo_id, maker, name, kind, age, alcohol, coalesce((SELECT p.name FROM place p WHERE p.id = place_id), ''), coalesce(level, 0), level IS NULL, level_at,
		coalesce(opened, 0), coalesce(price, 0), coalesce(size, 0), coalesce(region, ''), coalesce(vintage, 0), level IS NOT NULL AND `+off+` FROM drink LEFT JOIN reading USING (photo_id) WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Drink
	for rows.Next() {
		var (
			d             Drink
			since, opened int64
		)
		if err := rows.Scan(&d.ID, &d.PhotoID, &d.Maker, &d.Name, &d.Kind, &d.Age, &d.Alcohol, &d.Place, &d.Level, &d.Draft, &since,
			&opened, &d.Price, &d.Size, &d.region, &d.vintage, &d.Off); err != nil {
			return nil, err
		}
		d.Since = time.UnixMilli(since)
		if opened != 0 {
			d.Opened = time.UnixMilli(opened)
		}
		if d.Boxed() && d.Size == 0 {
			d.Size = boxSize
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func drink(q queryer, id int64) (Drink, error) {
	list, err := drinks(q, `id = ?`, id)
	if err == nil && len(list) == 0 {
		err = fmt.Errorf("%w: drink %d", ErrNotFound, id)
	}
	if err != nil {
		return Drink{}, err
	}
	return list[0], nil
}

func (s *Store) Drink(id int64) (Drink, error) { return drink(s.db, id) }

// Drinks lists every bottle that has a place, also the empty ones.
func (s *Store) Drinks() ([]Drink, error) {
	return drinks(s.db, `level IS NOT NULL AND NOT `+off+` ORDER BY id`)
}

// Boxes lists the boxes of wine that are not empty.
func (s *Store) Boxes() ([]Drink, error) {
	return drinks(s.db, `level > 0 AND NOT `+off+` AND kind = ? ORDER BY id`, label.Boxed)
}

// SuggestDrink keeps what the model read from an intake photo that is not of a wine. Nothing is in the list until PlaceDrink.
func (s *Store) SuggestDrink(photo int64, d label.Drink) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) { return 0, s.suggest(tx, photo, d) })
	return err
}

func (s *Store) suggest(tx *sql.Tx, photo int64, d label.Drink) error {
	p, err := photoByID(tx, photo)
	if err != nil {
		return err
	}
	if p.Direction != In || p.Tasting != 0 {
		return fmt.Errorf("%w: photo %d is not an intake photo", ErrInvalid, photo)
	}
	if p.State == StateDone {
		return fmt.Errorf("%w: photo %d is %s", ErrConflict, photo, p.State)
	}
	_, err = tx.Exec(`INSERT INTO drink (photo_id, maker, name, kind, age, alcohol, level_at) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (photo_id) DO UPDATE SET maker = excluded.maker, name = excluded.name, kind = excluded.kind, age = excluded.age,
		alcohol = excluded.alcohol WHERE level IS NULL`,
		photo, clean(d.Maker), clean(d.Name), d.Kind, d.Age, d.Alcohol, s.now().UnixMilli())
	return err
}

// NotWine turns a photo that was read as a wine into a drink. Without a kind, it is for the person to choose.
func (s *Store) NotWine(photo int64, kind string) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		p, err := photoByID(tx, photo)
		if err != nil {
			return 0, err
		}
		if p.State != StateReady || p.Drink != 0 {
			return 0, fmt.Errorf("%w: photo %d is %s", ErrConflict, photo, p.State)
		}
		var d label.Drink
		if p.Reading != nil {
			w := p.Reading.Wine
			d = label.Drink{Maker: w.Producer, Name: clean(w.Wine + " " + w.Cuvee)}
		}
		d.Kind = kind
		return 0, s.suggest(tx, photo, d)
	})
	return err
}

// ForgetDrink drops a suggestion from an earlier attempt, when the photo is read again and turns out to be of a wine.
func (s *Store) ForgetDrink(photo int64) error {
	_, err := s.db.Exec(`DELETE FROM drink WHERE photo_id = ? AND level IS NULL`, photo)
	return err
}

// IsWine takes the suggestion back, so that the photo is an ordinary intake of a wine.
func (s *Store) IsWine(id int64) error {
	return change(s.db, "drink", id, `DELETE FROM drink WHERE id = ? AND level IS NULL`, id)
}

// PlaceDrink says where a bottle stands. The first time, it also puts the bottle in the list and finishes its photo.
func (s *Store) PlaceDrink(id int64, place string) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		d, err := drink(tx, id)
		if err != nil {
			return 0, err
		}
		if d.Maker == "" && d.Name == "" || d.Kind == "" {
			return 0, fmt.Errorf("%w: a bottle needs a name and a kind", ErrInvalid)
		}
		at, err := placeForDrink(tx, place)
		if err != nil {
			return 0, err
		}
		if !d.Draft {
			_, err := tx.Exec(`UPDATE drink SET place_id = ? WHERE id = ?`, at, id)
			return 0, err
		}
		if _, err := tx.Exec(`UPDATE drink SET place_id = ?, level = ?, level_at = ? WHERE id = ?`, at, FullLevel, s.now().UnixMilli(), id); err != nil {
			return 0, err
		}
		if d.Boxed() { // it may be what they wanted to buy
			if err := s.bought(tx, d.Wine(), 0); err != nil {
				return 0, err
			}
		}
		return 0, movePhoto(tx, d.PhotoID, StateReady, StateDone)
	})
	return err
}

// SetLevel says how much is left. An empty bottle leaves the list, and comes back with another level.
// The first change from full is when a box was opened, unless somebody has said another day. An empty box was drunk: it gets a
// row among the tastings, with its photo as for a wine from somewhere else. That row goes away when the box was not empty after
// all, but never with a score.
func (s *Store) SetLevel(id int64, level int) error {
	if level < 0 || level > FullLevel {
		return fmt.Errorf("%w: level", ErrInvalid)
	}
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		d, err := drink(tx, id)
		if err != nil || !d.Draft && d.Level == level { // a second tap must not move the date
			return 0, err
		}
		if d.Off {
			return 0, fmt.Errorf("%w: drink %d is off the list", ErrConflict, id)
		}
		now := s.now().UnixMilli()
		opened := int64(0)
		switch {
		case !d.Opened.IsZero() && (level < FullLevel || said(d.Opened)):
			opened = d.Opened.UnixMilli()
		case level < FullLevel:
			opened = now
		}
		if err := change(tx, "drink", id, `UPDATE drink SET level = ?, level_at = ?, opened = nullif(?, 0) WHERE id = ? AND level IS NOT NULL`,
			level, now, opened, id); err != nil {
			return 0, err
		}
		if d.Level == 0 { // not empty after all
			if err := standsAgain(tx, d.PhotoID); err != nil {
				return 0, err
			}
		}
		if !d.Boxed() {
			return 0, nil
		}
		if level == 0 {
			err = drunk(tx, d, now)
		} else if d.Level == 0 {
			err = notDrunk(tx, d)
		}
		return 0, err
	})
	return err
}

// said tells whether a person gave the day that a box was opened: it comes from a form as a day, without a time.
func said(opened time.Time) bool {
	return opened.Equal(time.Date(opened.Year(), opened.Month(), opened.Day(), 0, 0, 0, 0, time.Local))
}

// drunk gives an empty box its row among the tastings.
func drunk(tx *sql.Tx, d Drink, at int64) error {
	w := d.Wine()
	_, err := tx.Exec(`INSERT INTO tasting (photo_id, at, place, producer, wine, region, vintage) VALUES (?, ?, 'hjemme', ?, ?, ?, nullif(?, 0))
		ON CONFLICT (photo_id) DO UPDATE SET at = excluded.at`, d.PhotoID, at, w.Producer, w.Wine, w.Region, w.Vintage)
	return err
}

// notDrunk takes the row of a box away from the tastings, unless somebody has said something about it.
func notDrunk(tx *sql.Tx, d Drink) error {
	_, err := tx.Exec(`DELETE FROM tasting WHERE photo_id = ? AND NOT EXISTS (SELECT 1 FROM score WHERE tasting_id = tasting.id)
		AND NOT EXISTS (SELECT 1 FROM wish WHERE tasting_id = tasting.id)`, d.PhotoID)
	return err
}

// standsAgain brings back the place of a bottle that is not empty, or not off the list, after all: it may have been removed in the
// meantime.
func standsAgain(tx *sql.Tx, photo int64) error {
	place, err := idOrNone(tx.QueryRow(`UPDATE place SET other = 1 WHERE id = (SELECT place_id FROM drink WHERE photo_id = ? AND level > 0) RETURNING id`, photo))
	if err != nil || place == 0 {
		return err
	}
	return showPlace(tx, place)
}

// RemoveDrink takes a bottle that was put in by mistake off the list, by discarding its photo. Restore brings it back as it was.
func (s *Store) RemoveDrink(id int64) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		d, err := drink(tx, id)
		if err != nil {
			return 0, err
		}
		if d.Draft {
			return 0, fmt.Errorf("%w: drink %d has no place yet", ErrConflict, id)
		}
		if err := notDrunk(tx, d); err != nil {
			return 0, err
		}
		return 0, movePhoto(tx, d.PhotoID, StateDone, StateDiscarded)
	})
	return err
}

// SetBox keeps what a box of wine cost, its size in centilitres and the day it was opened. No price and no day take them away.
func (s *Store) SetBox(id int64, price int, size float64, opened time.Time) error {
	if price < 0 || price > maxPrice || !(size >= perBottle && size <= maxSize) || !opened.IsZero() && (opened.Year() < firstYear || opened.After(s.now())) {
		return fmt.Errorf("%w: box", ErrInvalid)
	}
	at := int64(0)
	if !opened.IsZero() {
		at = opened.UnixMilli()
	}
	return change(s.db, "drink", id, `UPDATE drink SET price = nullif(?, 0), size = ?, opened = nullif(?, 0) WHERE id = ? AND kind = ?`, price, size, at, id, label.Boxed)
}

// EditDrink corrects the text and the size, which is 0 when nobody knows. A box keeps its size, see SetBox. A bottle that becomes a
// box, or the other way, loses it.
func (s *Store) EditDrink(id int64, d label.Drink, size float64) error {
	d.Maker, d.Name = clean(d.Maker), clean(d.Name)
	size = math.Round(size*100) / 100 // the form takes two decimals
	if d.Maker == "" && d.Name == "" || !slices.Contains(label.DrinkKinds, d.Kind) && d.Kind != label.Boxed || d.Age < 0 || d.Age > 100 || !(d.Alcohol >= 0 && d.Alcohol <= 100) || !(size >= 0 && size <= maxSize) {
		return fmt.Errorf("%w: drink", ErrInvalid)
	}
	return change(s.db, "drink", id, `UPDATE drink SET maker = ?1, name = ?2, kind = ?3, age = ?4, alcohol = ?5,
		size = CASE WHEN ?3 <> ?6 THEN nullif(?7, 0) WHEN kind = ?6 THEN size END WHERE id = ?8`, d.Maker, d.Name, d.Kind, d.Age, d.Alcohol, label.Boxed, size, id)
}
