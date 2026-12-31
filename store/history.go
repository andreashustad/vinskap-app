package store

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"vinskap/label"
)

type newEvent struct {
	kind                  Kind
	bottle, photo, undoes int64
	auto                  bool
	before, token         string
	person                int64 // when it is not the person of the store
}

// record appends one event. The bottle change that it describes must be in the same transaction.
func (s *Store) record(tx *sql.Tx, e newEvent) (int64, error) {
	res, err := tx.Exec(`INSERT INTO event (at, kind, bottle_id, photo_id, auto, undoes, "before", token, person_id)
		VALUES (?, ?, ?, nullif(?, 0), ?, nullif(?, 0), nullif(?, ''), nullif(?, ''), nullif(?, 0))`,
		s.now().UnixMilli(), e.kind, e.bottle, e.photo, e.auto, e.undoes, e.before, e.token, cmp.Or(e.person, s.actor))
	if err != nil {
		return 0, err
	}
	event, err := res.LastInsertId()
	if err != nil || e.kind != KindOut {
		return event, err
	}
	_, err = tx.Exec(`INSERT INTO tasting (event_id, at) VALUES (?, ?)`, event, s.now().UnixMilli())
	return written(event, err)
}

// written returns the new event only when the last statement of the action went through.
// An ErrConflict from that statement must not carry the ID of an event that is rolled back.
func written(event int64, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	return event, nil
}

// setInCabinet moves one bottle in or out. ErrConflict means that it already was there.
func setInCabinet(tx *sql.Tx, bottle int64, in bool) error {
	return change(tx, "bottle", bottle, `UPDATE bottle SET in_cabinet = ? WHERE id = ? AND in_cabinet = ?`, in, bottle, !in)
}

// latest returns the newest in or out event of a bottle that is not undone: the only one that can be undone.
func latest(tx *sql.Tx, bottle int64) (id int64, kind Kind, err error) {
	err = tx.QueryRow(`SELECT l.id, l.kind FROM event l WHERE l.bottle_id = ? AND `+active+` ORDER BY l.id DESC LIMIT 1`, bottle).Scan(&id, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return id, kind, err
}

// ConfirmIn puts the bottle on an intake photo in the cabinet, with the text that the owner saw and accepted.
// A name that was typed does not wait for the model: a reading that arrives afterwards is dropped.
// On a photo that is already confirmed it returns that event with ErrConflict.
func (s *Store) ConfirmIn(photo int64, wine label.Reading, shelf int) (event int64, err error) {
	wine, err = s.named(wine)
	if err != nil {
		return 0, err
	}
	return s.tx(func(tx *sql.Tx) (int64, error) {
		p, err := photoByID(tx, photo)
		if err != nil {
			return 0, err
		}
		if p.Drink != 0 { // somebody said in the meantime that it is not wine
			return 0, fmt.Errorf("%w: photo %d is a drink", ErrConflict, photo)
		}
		if p.Direction != In || p.Tasting != 0 {
			return 0, fmt.Errorf("%w: photo %d is not an intake photo", ErrInvalid, photo)
		}
		if p.State != StateReady && p.State != StateQueued && p.State != StateReading {
			return p.Event, fmt.Errorf("%w: photo %d is %s", ErrConflict, photo, p.State)
		}
		if err := usable(tx, shelf); err != nil {
			return 0, err
		}
		same, err := s.sameWine(tx, wine, `b.in_cabinet = 1`)
		if err != nil {
			return 0, err
		}
		res, err := tx.Exec(`INSERT INTO bottle (producer, wine, cuvee, region, vintage, shelf, photo_id, in_cabinet, keep)
			VALUES (?, ?, ?, ?, nullif(?, 0), ?, ?, 1, ?)`, wine.Producer, wine.Wine, wine.Cuvee, wine.Region, wine.Vintage, shelf, photo, isKept(same))
		if err != nil {
			return 0, err
		}
		bottle, err := res.LastInsertId()
		if err != nil {
			return 0, err
		}
		event, err := s.record(tx, newEvent{kind: KindIn, bottle: bottle, photo: photo})
		if err := errors.Join(err, s.bought(tx, wine, event)); err != nil {
			return 0, err
		}
		return written(event, movePhoto(tx, photo, p.State, StateDone))
	})
}

// AddAnother puts one more of the same bottle on the same shelf. intake is the in event of the bottle to copy,
// token is the one-time token of the form. A token that was used returns the event it made, with ErrConflict.
// The new event has no photo, so undoing it leaves the shared photo alone.
func (s *Store) AddAnother(intake int64, token string) (event int64, err error) {
	if token == "" || len(token) > maxToken {
		return 0, fmt.Errorf("%w: token", ErrInvalid)
	}
	return s.tx(func(tx *sql.Tx) (int64, error) {
		var used int64
		err := tx.QueryRow(`SELECT id FROM event WHERE token = ?`, token).Scan(&used)
		if err == nil {
			return used, fmt.Errorf("%w: the form was already used", ErrConflict)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		var (
			kind   Kind
			bottle int64
			undone bool
		)
		err = tx.QueryRow(`SELECT e.kind, e.bottle_id, EXISTS (SELECT 1 FROM event u WHERE u.undoes = e.id) FROM event e WHERE e.id = ?`,
			intake).Scan(&kind, &bottle, &undone)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return 0, fmt.Errorf("%w: event %d", ErrNotFound, intake)
		case err != nil:
			return 0, err
		case kind != KindIn:
			return 0, fmt.Errorf("%w: event %d is not an intake", ErrInvalid, intake)
		case undone:
			return 0, fmt.Errorf("%w: event %d was undone", ErrConflict, intake)
		}
		list, err := bottles(tx, `b.id = ?`, bottle)
		if err != nil {
			return 0, err
		}
		wine := list[0].Wine
		same, err := s.sameWine(tx, wine, `b.in_cabinet = 1`)
		if err != nil {
			return 0, err
		}
		res, err := tx.Exec(`INSERT INTO bottle (producer, wine, cuvee, region, vintage, shelf, photo_id, in_cabinet, keep)
			SELECT producer, wine, cuvee, region, vintage, shelf, photo_id, 1, ? FROM bottle WHERE id = ?`, isKept(same), bottle)
		if err != nil {
			return 0, err
		}
		copied, err := res.LastInsertId()
		if err != nil {
			return 0, err
		}
		event, err := s.record(tx, newEvent{kind: KindIn, bottle: copied, token: token})
		if err != nil {
			return 0, err
		}
		if err := bringBack(tx, copied); err != nil {
			return 0, err
		}
		return written(event, s.bought(tx, wine, event))
	})
}

// RemoveByPhoto takes out the bottle that the owner picked for an out photo, and finishes the photo.
// On a photo that already removed a bottle it returns that event with ErrConflict.
func (s *Store) RemoveByPhoto(photo, bottle int64) (event int64, err error) {
	return s.tx(func(tx *sql.Tx) (int64, error) {
		p, err := photoByID(tx, photo)
		if err != nil {
			return 0, err
		}
		if p.Direction != Out {
			return 0, fmt.Errorf("%w: photo %d is not an out photo", ErrInvalid, photo)
		}
		if p.State != StateReady {
			return p.Event, fmt.Errorf("%w: photo %d is %s", ErrConflict, photo, p.State)
		}
		if err := setInCabinet(tx, bottle, false); err != nil {
			return 0, err
		}
		event, err := s.record(tx, newEvent{kind: KindOut, bottle: bottle, photo: photo})
		if err != nil {
			return 0, err
		}
		return written(event, movePhoto(tx, photo, StateReady, StateDone))
	})
}

// RemoveBottle takes out a bottle that the owner picked on a shelf page.
// On a bottle that is already out it returns the event that took it out, with ErrConflict.
func (s *Store) RemoveBottle(bottle int64) (event int64, err error) {
	return s.tx(func(tx *sql.Tx) (int64, error) {
		if err := setInCabinet(tx, bottle, false); errors.Is(err, ErrConflict) {
			// A bottle whose intake was undone has no such event.
			id, kind, lerr := latest(tx, bottle)
			if lerr != nil {
				return 0, lerr
			}
			if kind != KindOut {
				id = 0
			}
			return id, err
		} else if err != nil {
			return 0, err
		}
		return s.record(tx, newEvent{kind: KindOut, bottle: bottle})
	})
}

// Undo reverses an in or out event, and returns the undo event. Only the newest event of a bottle that is not
// undone can be reversed: ErrConflict otherwise, with the earlier undo event when the event was already undone.
// The photo that caused the event is open again, and will never remove a bottle by itself.
func (s *Store) Undo(event int64) (undo int64, err error) {
	return s.tx(func(tx *sql.Tx) (int64, error) {
		var (
			kind                    Kind
			bottle, photo, undoneBy int64
		)
		err := tx.QueryRow(`SELECT e.kind, e.bottle_id, coalesce(e.photo_id, 0), coalesce((SELECT u.id FROM event u WHERE u.undoes = e.id), 0)
			FROM event e WHERE e.id = ?`, event).Scan(&kind, &bottle, &photo, &undoneBy)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return 0, fmt.Errorf("%w: event %d", ErrNotFound, event)
		case err != nil:
			return 0, err
		case kind != KindIn && kind != KindOut:
			return 0, fmt.Errorf("%w: event %d is an %s and cannot be undone", ErrInvalid, event, kind)
		case undoneBy != 0:
			return undoneBy, fmt.Errorf("%w: event %d was already undone", ErrConflict, event)
		}
		newest, _, err := latest(tx, bottle)
		if err != nil {
			return 0, err
		}
		if newest != event {
			return 0, fmt.Errorf("%w: bottle %d has the newer event %d", ErrConflict, bottle, newest)
		}
		if err := setInCabinet(tx, bottle, kind == KindOut); err != nil {
			return 0, err
		}
		if kind == KindOut {
			if err := bringBack(tx, bottle); err != nil {
				return 0, err
			}
		}
		undo, err := s.record(tx, newEvent{kind: KindUndo, bottle: bottle, undoes: event})
		if err != nil || photo == 0 {
			return undo, err
		}
		// On 2026-12-23 "Én til" saved photos without a reading. Such a photo joins the queue now.
		return written(undo, change(tx, "photo", photo, `UPDATE photo SET no_auto = 1, state = CASE
			WHEN attempts < ? AND NOT EXISTS (SELECT 1 FROM reading WHERE photo_id = photo.id) THEN 'queued' ELSE 'ready' END
			WHERE id = ? AND state = 'done'`, maxAttempts, photo))
	})
}

// Edit corrects the text or the shelf of a bottle in the cabinet and records the old values.
// An edit that changes nothing writes no event.
func (s *Store) Edit(bottle int64, wine label.Reading, shelf int) error {
	return s.edit(bottle, wine, shelf, false)
}

// EditAll also gives the new text to every other bottle in the cabinet of the same wine. Those stay on their shelves.
func (s *Store) EditAll(bottle int64, wine label.Reading, shelf int) error {
	return s.edit(bottle, wine, shelf, true)
}

func (s *Store) edit(bottle int64, wine label.Reading, shelf int, all bool) error {
	wine, err := s.named(wine)
	if err != nil {
		return err
	}
	_, err = s.tx(func(tx *sql.Tx) (int64, error) {
		list, err := bottles(tx, `b.id = ?`, bottle)
		if err != nil {
			return 0, err
		}
		if len(list) == 0 {
			return 0, fmt.Errorf("%w: bottle %d", ErrNotFound, bottle)
		}
		old := list[0]
		if !old.InCabinet {
			return 0, fmt.Errorf("%w: bottle %d is not in the cabinet", ErrConflict, bottle)
		}
		same := []Bottle{old}
		if all {
			if same, err = s.sameWine(tx, old.Wine, `b.in_cabinet = 1`); err != nil {
				return 0, err
			}
		}
		for _, b := range same {
			if err := s.renamed(tx, b, wine, same); err != nil {
				return 0, err
			}
		}
		for _, b := range same {
			to := b.Shelf
			if b.ID == bottle {
				to = shelf
			}
			if err := s.rewrite(tx, b, wine, to, same...); err != nil {
				return 0, err
			}
		}
		return 0, nil
	})
	return err
}

// rewrite gives a bottle other text or another shelf, and records the old values when anything is different.
// together are the bottles that get the same text in the same action.
func (s *Store) rewrite(tx *sql.Tx, old Bottle, wine label.Reading, shelf int, together ...Bottle) error {
	if old.Wine == wine && old.Shelf == shelf {
		return nil
	}
	if old.Shelf != shelf {
		if err := usable(tx, shelf); err != nil {
			return err
		}
	}
	was, err := json.Marshal(before{old.Wine.Producer, old.Wine.Wine, old.Wine.Cuvee, old.Wine.Region, old.Wine.Vintage, old.Shelf})
	if err != nil {
		return err
	}
	if err := change(tx, "bottle", old.ID, `UPDATE bottle SET producer = ?, wine = ?, cuvee = ?, region = ?, vintage = nullif(?, 0), shelf = ?
		WHERE id = ? AND in_cabinet = ?`, wine.Producer, wine.Wine, wine.Cuvee, wine.Region, wine.Vintage, shelf, old.ID, old.InCabinet); err != nil {
		return err
	}
	if err := s.leave(tx, old, wine, together); err != nil {
		return err
	}
	// What a person said about the type follows the wine to its new name, unless that one has an answer already.
	if _, err := tx.Exec(`INSERT OR IGNORE INTO wine_type (key, kind, country, created_at, said)
		SELECT ?, kind, country, created_at, said FROM wine_type WHERE key = ? AND said = 1`, s.groupKey(wine), s.groupKey(old.Wine)); err != nil {
		return err
	}
	_, err = s.record(tx, newEvent{kind: KindEdit, bottle: old.ID, before: string(was)})
	return err
}

// leave takes the price, the years and the mark off a bottle that was counted as the wrong wine, when the right one is there
// already: they were said about the wine that it leaves. A bottle that was alone under its name keeps them, and so do bottles
// that leave it together.
func (s *Store) leave(tx *sql.Tx, old Bottle, wine label.Reading, together []Bottle) error {
	from, to := s.groupKey(old.Wine), s.groupKey(wine)
	if from == to {
		return nil
	}
	others, err := bottles(tx, `b.id <> ?`, old.ID)
	if err != nil {
		return err
	}
	var left, there, keep bool
	for _, b := range others {
		if slices.ContainsFunc(together, func(t Bottle) bool { return t.ID == b.ID }) {
			continue
		}
		switch s.groupKey(b.Wine) {
		case from:
			left = true
		case to:
			there, keep = true, keep || b.InCabinet && b.Keep
		}
	}
	if !left || !there {
		return nil
	}
	_, err = tx.Exec(`UPDATE bottle SET price = NULL, drink_from = NULL, drink_to = NULL, keep = ? WHERE id = ?`, keep, old.ID)
	return err
}
