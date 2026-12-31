package store

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"vinskap/label"
	"vinskap/match"
)

const (
	maxAttempts = 3
	autoWindow  = 30 * time.Second // rule 6: a reading that comes later gives a list
	recentOut   = 10 * time.Minute // rule 7: the same wine left the cabinet this recently
)

// PhotoByUpload returns the photo that the same upload in the same direction made before, or 0.
func (s *Store) PhotoByUpload(d Direction, uploadHash [sha256.Size]byte) (int64, error) {
	return photoByUpload(s.db, d, uploadHash)
}

func photoByUpload(q queryer, d Direction, uploadHash [sha256.Size]byte) (int64, error) {
	return idOrNone(q.QueryRow(`SELECT id FROM photo WHERE upload_hash = ? AND direction = ?`, uploadHash[:], d))
}

func idOrNone(row *sql.Row) (id int64, err error) {
	if err = row.Scan(&id); errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return id, err
}

// AddPhoto saves an upload and puts it in the queue. uploadHash is the SHA-256 of the bytes as they were uploaded.
// The same upload in the same direction returns the photo that exists, with created false.
func (s *Store) AddPhoto(d Direction, uploadHash [sha256.Size]byte, image, thumb []byte) (id int64, created bool, err error) {
	return s.addPhoto(d, uploadHash, image, thumb, nil)
}

// PhotosPerDay is the most photos that one home can add in a day, front and back labels together. They are never deleted, and the
// disk is shared with the other homes. It is more than somebody who starts with a full cellar takes, like the limit of the model.
const PhotosPerDay = 1000

func (s *Store) roomToday(tx *sql.Tx) error {
	year, month, day := s.now().Date()
	from := time.Date(year, month, day, 0, 0, 0, 0, s.now().Location()).UnixMilli()
	var n int
	err := tx.QueryRow(`SELECT (SELECT count(*) FROM photo WHERE created_at >= ?1) + (SELECT count(*) FROM back WHERE created_at >= ?1)`, from).Scan(&n)
	if err == nil && n >= PhotosPerDay {
		err = ErrFull
	}
	return err
}

// addPhoto lets more be written in the same transaction as a new photo, so that a crash cannot separate them.
func (s *Store) addPhoto(d Direction, uploadHash [sha256.Size]byte, image, thumb []byte, more func(tx *sql.Tx, photo int64) error) (id int64, created bool, err error) {
	if d != In && d != Out || len(image) == 0 || len(image) > maxImage || len(thumb) == 0 || len(thumb) > maxImage {
		return 0, false, fmt.Errorf("%w: photo", ErrInvalid)
	}
	id, err = s.tx(func(tx *sql.Tx) (int64, error) {
		if existing, err := photoByUpload(tx, d, uploadHash); err != nil || existing != 0 {
			return existing, err
		}
		if err := s.roomToday(tx); err != nil {
			return 0, err
		}
		res, err := tx.Exec(`INSERT INTO photo (direction, upload_hash, image, thumb, state, created_at, person_id)
			VALUES (?, ?, ?, ?, 'queued', ?, nullif(?, 0))`, d, uploadHash[:], image, thumb, s.now().UnixMilli(), s.actor)
		if err != nil {
			return 0, err
		}
		created = true
		photo, err := res.LastInsertId()
		if err == nil && more != nil {
			err = more(tx, photo)
		}
		return photo, err
	})
	return id, created && err == nil, err
}

// ClaimNext hands the oldest queued photo to the worker. found is false when the queue is empty.
// There is one worker, so a photo that is still being read is a leftover from a crash or a stopped call:
// it goes back to the queue first, and its attempts stay as they were.
func (s *Store) ClaimNext() (job Job, found bool, err error) {
	_, err = s.tx(func(tx *sql.Tx) (int64, error) {
		if _, err := tx.Exec(`UPDATE photo SET state = 'queued' WHERE state = 'reading'`); err != nil {
			return 0, err
		}
		err := tx.QueryRow(`SELECT id, direction, EXISTS (SELECT 1 FROM tasting t WHERE t.photo_id = photo.id), image
			FROM photo WHERE state = 'queued' ORDER BY id LIMIT 1`).Scan(&job.ID, &job.Direction, &job.Tasting, &job.Image)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		return 0, change(tx, "photo", job.ID, `UPDATE photo SET state = 'reading' WHERE id = ? AND state = 'queued'`, job.ID)
	})
	if err != nil {
		return Job{}, false, err
	}
	return job, job.ID != 0, nil
}

// Release puts a claimed photo back in the queue because the model was unavailable. It costs no attempt.
func (s *Store) Release(photo int64) error {
	return change(s.db, "photo", photo, `UPDATE photo SET state = 'queued' WHERE id = ? AND state = 'reading'`, photo)
}

// Fail records a bad answer or a timeout. The third one makes the photo ready without a reading.
func (s *Store) Fail(photo int64) error {
	return change(s.db, "photo", photo, `UPDATE photo SET attempts = attempts + 1,
		state = CASE WHEN attempts + 1 >= ? THEN 'ready' ELSE 'queued' END WHERE id = ? AND state = 'reading'`, maxAttempts, photo)
}

// Finish stores what the model read from a claimed photo. For an out photo with a certain match it also removes
// the bottle, in the same transaction, and returns the out event. Otherwise the event is 0 and the photo waits for the owner.
// ErrConflict means that the photo was discarded or finished in the meantime: the result is dropped.
func (s *Store) Finish(photo int64, r label.Reading, model, raw string) (event int64, err error) {
	now := s.now()
	r = cleanWine(r)
	if !validVintage(r.Vintage, now.Year()) {
		r.Vintage = 0
	}
	if len(raw) > maxRaw {
		cut := maxRaw
		for cut > maxRaw-utf8.UTFMax && !utf8.RuneStart(raw[cut]) {
			cut-- // not through the middle of a character
		}
		raw = raw[:cut]
	}
	return s.tx(func(tx *sql.Tx) (int64, error) {
		p, err := photoByID(tx, photo)
		if err != nil {
			return 0, err
		}
		if p.State != StateReading {
			return p.Event, fmt.Errorf("%w: photo %d is %s, the reading is dropped", ErrConflict, photo, p.State)
		}
		if _, err := tx.Exec(`INSERT INTO reading (photo_id, model, raw, producer, wine, cuvee, region, vintage, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, nullif(?, 0), ?)`,
			photo, clean(model), raw, r.Producer, r.Wine, r.Cuvee, r.Region, r.Vintage, now.UnixMilli()); err != nil {
			return 0, err
		}
		to := StateReady
		var event int64
		if p.Tasting != 0 { // nothing to confirm: there is no shelf to choose. A name that was typed in the meantime stays
			if t, err := tasting(tx, `t.id = ?`, p.Tasting); err != nil {
				return 0, err
			} else if w := t.Bottle.Wine; w.Producer == "" && w.Wine == "" && w.Cuvee == "" {
				if err := nameTasting(tx, photo, r); err != nil {
					return 0, err
				}
			}
			to = StateDone
		}
		if p.Direction == Out {
			bottle, err := s.certain(tx, p, r, now)
			if err != nil {
				return 0, err
			}
			if bottle != 0 {
				if err := setInCabinet(tx, bottle, false); err != nil {
					return 0, err
				}
				var person int64 // the worker removes the bottle for the one who took the photo
				if err := tx.QueryRow(`SELECT coalesce(person_id, 0) FROM photo WHERE id = ?`, photo).Scan(&person); err != nil {
					return 0, err
				}
				if event, err = s.record(tx, newEvent{kind: KindOut, bottle: bottle, photo: photo, auto: true, person: person}); err != nil {
					return 0, err
				}
				to = StateDone
			}
		}
		return written(event, movePhoto(tx, photo, StateReading, to))
	})
}

// certain returns the bottle that the app may remove by itself, or 0. Rules 1 to 5 of SPEC.md section 7 belong to
// package match; rules 6 to 9 need time and history and are checked here. When in doubt the answer is 0.
func (s *Store) certain(tx *sql.Tx, p Photo, r label.Reading, now time.Time) (int64, error) {
	// Rule 9, and rule 6: the bottle may have left through the shelf page while the photo waited.
	if age := now.Sub(p.CreatedAt); p.NoAuto || age < 0 || age > autoWindow {
		return 0, nil
	}
	// Rule 8: the bottle in hand may be one whose intake is not confirmed yet.
	var waiting int
	err := tx.QueryRow(`SELECT count(*) FROM photo WHERE direction = 'in' AND state IN ('queued', 'reading', 'ready')
		AND NOT EXISTS (SELECT 1 FROM tasting t WHERE t.photo_id = photo.id)`).Scan(&waiting)
	if err != nil || waiting > 0 {
		return 0, err
	}
	list, forMatch, err := cabinet(tx)
	if err != nil {
		return 0, err
	}
	res := s.find(r, forMatch)
	if !res.Certain || len(res.Candidates) != 1 || len(res.Candidates[0].BottleIDs) == 0 {
		return 0, nil
	}
	var bottle *Bottle
	for i := range list {
		if list[i].ID == res.Candidates[0].BottleIDs[0] {
			bottle = &list[i]
		}
	}
	if bottle == nil {
		return 0, nil // package match named a bottle that is not in the cabinet
	}
	// Rule 7: a second photo of a bottle that is already out must not remove its neighbour.
	gone, err := bottles(tx, `b.id IN (SELECT l.bottle_id FROM event l WHERE l.kind = 'out' AND l.at >= ? AND `+active+`)`,
		now.Add(-recentOut).UnixMilli())
	if err != nil {
		return 0, err
	}
	// Not only the same name: the bottle on the photo may be any of them that the reading fits.
	for _, g := range gone {
		if res := s.find(r, []match.Bottle{{ID: g.ID, Shelf: g.Shelf, Confirmed: g.Wine, Read: g.Read}}); len(res.Candidates) > 0 && !res.Guess {
			return 0, nil
		}
	}
	return bottle.ID, nil
}

// movePhoto changes the state of a photo that must be in the state from.
func movePhoto(tx *sql.Tx, photo int64, from, to State) error {
	return change(tx, "photo", photo, `UPDATE photo SET state = ? WHERE id = ? AND state = ?`, to, photo, from)
}

// SetShelf stores the shelf on an intake photo that is not confirmed yet. It may come before the reading.
func (s *Store) SetShelf(photo int64, shelf int) error {
	if err := usable(s.db, shelf); err != nil {
		return err
	}
	return change(s.db, "photo", photo, `UPDATE photo SET shelf = ? WHERE id = ? AND direction = 'in'
		AND state IN ('queued', 'reading', 'ready')`, shelf, photo)
}

// Discard puts a photo out of the way. The photo is kept, and a reading that arrives afterwards is dropped.
func (s *Store) Discard(photo int64) error {
	return change(s.db, "photo", photo, `UPDATE photo SET state = 'discarded' WHERE id = ?
		AND state IN ('queued', 'reading', 'ready')`, photo)
}

// Restore brings a discarded photo back: with the bottle under Annet that it had, otherwise to the owner when it has a reading,
// and to the queue without one.
func (s *Store) Restore(photo int64) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		if err := change(tx, "photo", photo, `UPDATE photo SET state = CASE
			WHEN EXISTS (SELECT 1 FROM drink WHERE photo_id = photo.id AND level IS NOT NULL) THEN 'done'
			WHEN EXISTS (SELECT 1 FROM reading WHERE photo_id = photo.id) THEN 'ready' ELSE 'queued' END
			WHERE id = ? AND state = 'discarded'`, photo); err != nil {
			return 0, err
		}
		empty, err := drinks(tx, `photo_id = ? AND level = 0 AND kind = ? AND NOT EXISTS (SELECT 1 FROM tasting t WHERE t.photo_id = drink.photo_id)`, photo, label.Boxed)
		if err != nil {
			return 0, err
		}
		for _, d := range empty { // it was drunk, and removing it took that away
			if err := drunk(tx, d, d.Since.UnixMilli()); err != nil {
				return 0, err
			}
		}
		return 0, standsAgain(tx, photo)
	})
	return err
}

// ReadAgain sends a photo that the model gave up on back to the queue, with a new set of attempts.
func (s *Store) ReadAgain(photo int64) error {
	return change(s.db, "photo", photo, `UPDATE photo SET state = 'queued', attempts = 0 WHERE id = ? AND state = 'ready'
		AND NOT EXISTS (SELECT 1 FROM reading WHERE photo_id = photo.id)`, photo)
}
