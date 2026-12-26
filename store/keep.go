package store

import (
	"database/sql"
	"fmt"
	"slices"

	"vinskap/label"
)

// sameWine lists the bottles of one wine, among those that the where clause leaves. It is a constant from this package.
func (s *Store) sameWine(q queryer, w label.Reading, where string) ([]Bottle, error) {
	list, err := bottles(q, where)
	key := s.groupKey(w)
	return slices.DeleteFunc(list, func(b Bottle) bool { return s.groupKey(b.Wine) != key }), err
}

// isKept tells whether a wine is saved for an occasion: one of its bottles is enough.
func isKept(list []Bottle) bool {
	return slices.ContainsFunc(list, func(b Bottle) bool { return b.Keep })
}

// Kept tells whether these bottles of one wine are saved for an occasion.
func (w Wine) Kept() bool { return isKept(w.Bottles) }

// SetKeep saves a wine for an occasion, or no longer: every bottle of it in the cabinet, and those that come in later.
// It stops nobody. The pages say it, and the wine is not suggested. When the last bottle is gone, so is the mark.
func (s *Store) SetKeep(bottle int64, keep bool) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		list, err := bottles(tx, `b.id = ?`, bottle)
		if err != nil {
			return 0, err
		}
		if len(list) == 0 {
			return 0, fmt.Errorf("%w: bottle %d", ErrNotFound, bottle)
		}
		if !list[0].InCabinet {
			return 0, fmt.Errorf("%w: bottle %d is not in the cabinet", ErrConflict, bottle)
		}
		same, err := s.sameWine(tx, list[0].Wine, `b.in_cabinet = 1`)
		for _, b := range same {
			if _, err := tx.Exec(`UPDATE bottle SET keep = ? WHERE id = ?`, keep, b.ID); err != nil {
				return 0, err
			}
		}
		return 0, err
	})
	return err
}
