package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"vinskap/label"
)

// Back is a photo of the back label of one bottle, with what the model read there. It never changes the bottle by itself.
type Back struct {
	ID       int64
	BottleID int64
	Read     bool // the model has answered
	Failed   bool // it gave no usable answer, and is not asked again
	Label    label.Back
	At       time.Time
}

const backQuery = `SELECT id, bottle_id, vintage IS NOT NULL, attempts >= ?1, coalesce(vintage, 0), grapes, alcohol, created_at FROM back `

func backs(q queryer, where string, id int64) ([]Back, error) {
	rows, err := q.Query(backQuery+where, maxAttempts, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Back
	for rows.Next() {
		var (
			b      Back
			grapes string
			at     int64
		)
		if err := rows.Scan(&b.ID, &b.BottleID, &b.Read, &b.Failed, &b.Label.Vintage, &grapes, &b.Label.Alcohol, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(grapes), &b.Label.Grapes); err != nil {
			return nil, fmt.Errorf("store: back %d: %w", b.ID, err)
		}
		b.At = time.UnixMilli(at)
		out = append(out, b)
	}
	return out, rows.Err()
}

func one(list []Back, err error) (Back, error) {
	if err == nil && len(list) == 0 {
		err = fmt.Errorf("%w: back label", ErrNotFound)
	}
	if err != nil {
		return Back{}, err
	}
	return list[0], nil
}

// BackByUpload returns the photo that the same upload for the same bottle made before, or 0.
func (s *Store) BackByUpload(bottle int64, uploadHash [sha256.Size]byte) (int64, error) {
	return backByUpload(s.db, bottle, uploadHash)
}

func backByUpload(q queryer, bottle int64, uploadHash [sha256.Size]byte) (int64, error) {
	return idOrNone(q.QueryRow(`SELECT id FROM back WHERE bottle_id = ? AND upload_hash = ?`, bottle, uploadHash[:]))
}

// AddBack saves a photo of the back label of a bottle. The same upload for the same bottle returns the one that exists.
func (s *Store) AddBack(bottle int64, uploadHash [sha256.Size]byte, image, thumb []byte) (int64, error) {
	if len(image) == 0 || len(image) > maxImage || len(thumb) == 0 || len(thumb) > maxImage {
		return 0, fmt.Errorf("%w: photo", ErrInvalid)
	}
	return s.tx(func(tx *sql.Tx) (int64, error) {
		if list, err := bottles(tx, `b.id = ?`, bottle); err != nil || len(list) == 0 {
			return 0, errors.Join(err, fmt.Errorf("%w: bottle %d", ErrNotFound, bottle))
		}
		if existing, err := backByUpload(tx, bottle, uploadHash); err != nil || existing != 0 {
			return existing, err
		}
		if err := s.roomToday(tx); err != nil {
			return 0, err
		}
		res, err := tx.Exec(`INSERT INTO back (bottle_id, upload_hash, created_at, person_id, image, thumb) VALUES (?, ?, ?, nullif(?, 0), ?, ?)`,
			bottle, uploadHash[:], s.now().UnixMilli(), s.actor, image, thumb)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	})
}

// Back returns one photo of a back label.
func (s *Store) Back(id int64) (Back, error) { return one(backs(s.db, `WHERE id = ?2`, id)) }

// BackOf returns the newest photo of the back label of a bottle.
func (s *Store) BackOf(bottle int64) (Back, error) {
	return one(backs(s.db, `WHERE bottle_id = ?2 ORDER BY id DESC LIMIT 1`, bottle))
}

func (s *Store) backBlob(column string, id int64) (data []byte, err error) {
	err = s.db.QueryRow(`SELECT `+column+` FROM back WHERE id = ?`, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("%w: back %d", ErrNotFound, id)
	}
	return data, err
}

// BackImage and BackThumb return the stored JPEG in both sizes.
func (s *Store) BackImage(id int64) ([]byte, error) { return s.backBlob("image", id) }
func (s *Store) BackThumb(id int64) ([]byte, error) { return s.backBlob("thumb", id) }

// BackToRead returns the oldest photo that still waits for the model. There is one worker, so nothing has to be claimed:
// a stopped call leaves the photo as it was.
func (s *Store) BackToRead() (id int64, image []byte, found bool, err error) {
	err = s.db.QueryRow(`SELECT id, image FROM back WHERE vintage IS NULL AND attempts < ? ORDER BY id LIMIT 1`, maxAttempts).Scan(&id, &image)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, false, nil
	}
	return id, image, err == nil, err
}

// FinishBack stores what the model read, once. A vintage of 0 means that none is printed.
func (s *Store) FinishBack(id int64, read label.Back, model, raw string) error {
	if !validVintage(read.Vintage, s.now().Year()) {
		read.Vintage = 0
	}
	if read.Grapes == nil {
		read.Grapes = []string{}
	}
	grapes, err := json.Marshal(read.Grapes)
	if err != nil {
		return err
	}
	return change(s.db, "back", id, `UPDATE back SET vintage = ?, grapes = ?, alcohol = ?, model = ?, raw = ? WHERE id = ? AND vintage IS NULL`,
		read.Vintage, string(grapes), read.Alcohol, model, raw, id)
}

// FailBack counts an answer that could not be used. After three, the photo is kept but not read again.
func (s *Store) FailBack(id int64) error {
	return change(s.db, "back", id, `UPDATE back SET attempts = attempts + 1 WHERE id = ? AND vintage IS NULL`, id)
}
