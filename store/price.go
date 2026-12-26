package store

import (
	"database/sql"
	"fmt"

	"vinskap/label"
)

const (
	maxPrice = 99999
	lastYear = 2199
)

// Said is what somebody has said about a wine. Zero is nothing.
type Said struct {
	Price    int // in kroner
	From, To int // the years to drink it. From may be missing
}

// Said returns what is said about a wine. It is on the newest bottle that has it, also when that bottle is drunk: a wine
// that is bought again needs no new answer. Another vintage is another wine.
func (s *Store) Said() (func(label.Reading) Said, error) {
	rows, err := s.db.Query(`SELECT producer, wine, cuvee, region, coalesce(vintage, 0), coalesce(price, 0), coalesce(drink_from, 0), coalesce(drink_to, 0)
		FROM bottle WHERE price IS NOT NULL OR drink_to IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := map[string]Said{}
	for rows.Next() {
		var (
			w label.Reading
			b Said
		)
		if err := rows.Scan(&w.Producer, &w.Wine, &w.Cuvee, &w.Region, &w.Vintage, &b.Price, &b.From, &b.To); err != nil {
			return nil, err
		}
		key := s.groupKey(w)
		x := all[key]
		if b.Price != 0 {
			x.Price = b.Price
		}
		if b.To != 0 {
			x.From, x.To = b.From, b.To
		}
		all[key] = x
	}
	return func(w label.Reading) Said { return all[s.groupKey(w)] }, rows.Err()
}

// onWine changes every bottle of the wine of one bottle, also those that are drunk.
func (s *Store) onWine(bottle int64, update string, args ...any) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		list, err := bottles(tx, `b.id = ?`, bottle)
		if err != nil {
			return 0, err
		}
		if len(list) == 0 {
			return 0, fmt.Errorf("%w: bottle %d", ErrNotFound, bottle)
		}
		same, err := s.sameWine(tx, list[0].Wine, `1 = 1`)
		for _, b := range same {
			if _, err := tx.Exec(`UPDATE bottle SET `+update+` WHERE id = ?`, append(args[:len(args):len(args)], b.ID)...); err != nil {
				return 0, err
			}
		}
		return 0, err
	})
	return err
}

// SetPrice keeps the price of the wine of one bottle, on every bottle of that wine. 0 takes it away.
func (s *Store) SetPrice(bottle int64, kr int) error {
	if kr < 0 || kr > maxPrice {
		return fmt.Errorf("%w: price", ErrInvalid)
	}
	return s.onWine(bottle, `price = nullif(?, 0)`, kr)
}

// SetWindow keeps the years to drink the wine of one bottle, instead of those of the guide. Without the last year both go away.
func (s *Store) SetWindow(bottle int64, from, to int) error {
	year := func(y int) bool { return y == 0 || y >= 1900 && y <= lastYear }
	if !year(from) || !year(to) || from > to {
		return fmt.Errorf("%w: years", ErrInvalid)
	}
	return s.onWine(bottle, `drink_from = nullif(?, 0), drink_to = nullif(?, 0)`, from, to)
}
