// Package store owns the database: the photo queue, the bottles and the event history.
// Every action is one transaction, and every state change names the state it expects to find.
// The rules are in docs/SPEC.md, sections 3, 4, 5 and 7.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite"

	"vinskap/label"
	"vinskap/match"
)

// The web layer picks the page to show from these three. Use errors.Is.
var (
	ErrNotFound = errors.New("store: not found")
	// ErrConflict means that the action was already done, or that the row changed first.
	// Actions that return an event then return the event that the first action made, when there is one.
	ErrConflict = errors.New("store: already done or changed by someone else")
	ErrInvalid  = errors.New("store: invalid input")
	ErrFull     = errors.New("store: too many photos today")
)

type Direction string

const (
	In  Direction = "in"
	Out Direction = "out"
)

type State string

const (
	StateQueued    State = "queued"    // waits for the model
	StateReading   State = "reading"   // the worker holds it
	StateReady     State = "ready"     // waits for the owner, with or without a reading
	StateDone      State = "done"      // led to one event that is not undone
	StateDiscarded State = "discarded" // kept, but out of the way
)

type Kind string

const (
	KindIn   Kind = "in"
	KindOut  Kind = "out"
	KindUndo Kind = "undo"
	KindEdit Kind = "edit"
)

// Reading is what the model read from one photo. It is written once.
type Reading struct {
	Wine  label.Reading
	Model string
	Raw   string // the answer as received, at most 8 KB
	At    time.Time
}

type Photo struct {
	ID        int64
	Direction Direction
	State     State
	Shelf     int // 0 until a shelf is chosen
	Attempts  int // bad answers from the model
	NoAuto    bool
	CreatedAt time.Time
	Reading   *Reading // nil until the model has answered
	Doubt     []string // words that a second reading of the photo did not find
	Event     int64    // the event that the photo led to and that is not undone, or 0
	Tasting   int64    // the wine from somewhere else that the photo shows, or 0: such a photo never becomes a bottle
	Drink     int64    // the bottle that is not wine, or 0: neither does this
}

type Bottle struct {
	ID        int64
	Wine      label.Reading  // what the owner confirmed
	Read      *label.Reading // what the model read from the intake photo, nil when it read nothing
	Shelf     int
	Where     string // the name of the shelf
	PhotoID   int64  // the intake photo, shared by "one more" bottles
	InCabinet bool
	Keep      bool // saved for an occasion
}

// Values are the confirmed values of a bottle before an edit.
type Values struct {
	Wine  label.Reading
	Shelf int
	Where string // the name of the shelf, as it is now
}

type Event struct {
	ID       int64
	At       time.Time
	Kind     Kind
	Bottle   Bottle // as it is now
	PhotoID  int64  // the photo that caused the event, or 0
	Auto     bool   // the app removed the bottle without a tap
	Undoes   int64  // for an undo: the event that it reversed
	UndoneBy int64  // the undo that reversed this event, or 0
	Before   *Values
	CanUndo  bool
	Newest   bool   // for an edit: nothing about the bottle was corrected after it
	Who      string // the name of the person who did it. Empty as long as only one person uses the app
}

// Candidate is one group of interchangeable bottles on one shelf.
type Candidate struct {
	Bottle Bottle // the bottle that a tap removes
	Count  int    // bottles in the group
}

// Job is one photo for the model.
type Job struct {
	ID        int64
	Direction Direction
	Tasting   bool // a wine from somewhere else, not for the cabinet
	Image     []byte
}

type Store struct {
	db    *sql.DB
	actor int64 // the person that events and photos are written for, see As
	// Tests replace these three.
	now      func() time.Time
	find     func(label.Reading, []match.Bottle) match.Result
	groupKey func(label.Reading) string
}

var schemaVersion = len(changes)

// typeSchema came with version 2. The key is the group key of the confirmed text, so equal bottles share a row.
const typeSchema = `
CREATE TABLE wine_type (
	key        TEXT PRIMARY KEY,
	kind       TEXT NOT NULL,
	country    TEXT NOT NULL,
	created_at INTEGER NOT NULL
);
`

// doubtSchema came with version 3: what a second reading of the same photo did not find.
const doubtSchema = `
CREATE TABLE doubt (
	photo_id INTEGER PRIMARY KEY REFERENCES photo (id),
	words    TEXT NOT NULL
);
`

// personSchema came with version 4: who may use the app from the internet, and who did what. Rows without a person are
// from someone who was not logged in, in an app without an owner.
const personSchema = `
CREATE TABLE person (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	email      TEXT NOT NULL UNIQUE,
	name       TEXT NOT NULL,
	admin      INTEGER NOT NULL CHECK (admin IN (0, 1)),
	active     INTEGER NOT NULL CHECK (active IN (0, 1)),
	created_at INTEGER NOT NULL
);
CREATE TRIGGER person_kept BEFORE DELETE ON person BEGIN SELECT RAISE(ABORT, 'a person is never deleted'); END;
ALTER TABLE event ADD COLUMN person_id INTEGER REFERENCES person (id);
ALTER TABLE photo ADD COLUMN person_id INTEGER REFERENCES person (id);
`

// backSchema came with version 5. A row is written once and read once: vintage is null until the model has answered, and 0
// when no vintage is printed. The images are last, as in photo.
const backSchema = `
CREATE TABLE back (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	bottle_id   INTEGER NOT NULL REFERENCES bottle (id),
	upload_hash BLOB NOT NULL,
	attempts    INTEGER NOT NULL DEFAULT 0,
	model       TEXT NOT NULL DEFAULT '',
	raw         TEXT NOT NULL DEFAULT '',
	vintage     INTEGER,
	grapes      TEXT NOT NULL DEFAULT '[]',
	alcohol     REAL NOT NULL DEFAULT 0,
	created_at  INTEGER NOT NULL,
	person_id   INTEGER REFERENCES person (id),
	image       BLOB NOT NULL,
	thumb       BLOB NOT NULL,
	UNIQUE (bottle_id, upload_hash)
);
CREATE TRIGGER back_kept BEFORE DELETE ON back BEGIN SELECT RAISE(ABORT, 'a photo is never deleted'); END;
CREATE TRIGGER back_read_once BEFORE UPDATE ON back WHEN old.vintage IS NOT NULL BEGIN SELECT RAISE(ABORT, 'a reading is written once'); END;
`

// ownerSchema came with version 6: what was done before people existed, was done by the owner. This is the one time that
// the history is written to again, so its locks are taken off and put back in the same transaction.
const ownerSchema = `
DROP TRIGGER event_fixed;
DROP TRIGGER back_read_once;
UPDATE event SET person_id = (SELECT id FROM person WHERE admin = 1) WHERE person_id IS NULL;
UPDATE photo SET person_id = (SELECT id FROM person WHERE admin = 1) WHERE person_id IS NULL;
UPDATE back SET person_id = (SELECT id FROM person WHERE admin = 1) WHERE person_id IS NULL;
CREATE TRIGGER event_fixed BEFORE UPDATE ON event BEGIN SELECT RAISE(ABORT, 'the history is append-only'); END;
CREATE TRIGGER back_read_once BEFORE UPDATE ON back WHEN old.vintage IS NOT NULL BEGIN SELECT RAISE(ABORT, 'a reading is written once'); END;
`

// tastingSchema came with version 7: what was drunk, and what each person thought. Every bottle that is taken out has a
// row, written with its event. A wine from somewhere else has a photo instead, and its own name.
const tastingSchema = `
CREATE TABLE tasting (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	event_id INTEGER UNIQUE REFERENCES event (id),
	photo_id INTEGER UNIQUE REFERENCES photo (id),
	at       INTEGER NOT NULL,
	drunk    INTEGER CHECK (drunk IN (0, 1)), -- null until somebody has answered
	place    TEXT NOT NULL DEFAULT '',
	producer TEXT NOT NULL DEFAULT '',
	wine     TEXT NOT NULL DEFAULT '',
	cuvee    TEXT NOT NULL DEFAULT '',
	region   TEXT NOT NULL DEFAULT '',
	vintage  INTEGER,
	CHECK ((event_id IS NULL) <> (photo_id IS NULL))
);
CREATE TABLE score (
	tasting_id INTEGER NOT NULL REFERENCES tasting (id),
	person_id  INTEGER NOT NULL REFERENCES person (id),
	score      INTEGER NOT NULL CHECK (score BETWEEN 1 AND 5),
	words      TEXT NOT NULL DEFAULT '',
	at         INTEGER NOT NULL,
	PRIMARY KEY (tasting_id, person_id)
);
INSERT INTO tasting (event_id, at, drunk) SELECT id, at, 1 FROM event WHERE kind = 'out'; -- in the list, but nobody is asked about old bottles
`

// drinkSchema came with version 8: bottles that are not wine. level is null until somebody has said where the bottle stands.
const drinkSchema = `
CREATE TABLE drink (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	photo_id INTEGER NOT NULL UNIQUE REFERENCES photo (id),
	maker    TEXT NOT NULL,
	name     TEXT NOT NULL,
	kind     TEXT NOT NULL,
	age      INTEGER NOT NULL DEFAULT 0,
	alcohol  REAL NOT NULL DEFAULT 0,
	place    TEXT NOT NULL DEFAULT '',
	level    INTEGER CHECK (level BETWEEN 0 AND 3),
	level_at INTEGER NOT NULL
);
`

// useSchema came with version 9: how many questions a paid model service was asked each day, see TakeCall.
const useSchema = `
CREATE TABLE model_use (
	day   TEXT PRIMARY KEY,
	calls INTEGER NOT NULL
);
`

// priceSchema came with version 10: what a bottle cost in kroner, about. null until somebody has said it, see Prices.
const priceSchema = `
ALTER TABLE bottle ADD COLUMN price INTEGER CHECK (price > 0);
`

// keepSchema came with version 11: 1 for a bottle that is saved for an occasion, see SetKeep.
const keepSchema = `
ALTER TABLE bottle ADD COLUMN keep INTEGER NOT NULL DEFAULT 0 CHECK (keep IN (0, 1));
`

// windowSchema came with version 12: the years between which somebody in the house wants to drink a wine. null: ask the guide.
const windowSchema = `
ALTER TABLE bottle ADD COLUMN drink_from INTEGER;
ALTER TABLE bottle ADD COLUMN drink_to INTEGER;
`

// wishSchema came with version 13: what they want to buy. It is a wine that was in the cabinet, one that was drunk somewhere
// else, or words. done is null while it is on the list, and event_id is the intake that crossed it off.
const wishSchema = `
CREATE TABLE wish (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	at         INTEGER NOT NULL,
	person_id  INTEGER REFERENCES person (id),
	bottle_id  INTEGER REFERENCES bottle (id),
	tasting_id INTEGER REFERENCES tasting (id),
	words      TEXT NOT NULL DEFAULT '',
	done       INTEGER,
	event_id   INTEGER REFERENCES event (id),
	CHECK ((bottle_id IS NOT NULL) + (tasting_id IS NOT NULL) + (words <> '') = 1)
);
`

// boxSchema came with version 14: a box of wine. opened is null while nobody has opened it, price is for the whole box in
// kroner, and size is in centilitres. Opened and price mean nothing for the other kinds, and size did not before version 18.
const boxSchema = `
ALTER TABLE drink ADD COLUMN opened INTEGER;
ALTER TABLE drink ADD COLUMN price INTEGER CHECK (price > 0);
ALTER TABLE drink ADD COLUMN size INTEGER NOT NULL DEFAULT 300 CHECK (size > 0);
`

// placeSchema came with version 15: the places and their shelves, which were a list in the code. The numbers of the shelves are
// those that the bottles already have. A place under Annet was a text on each bottle.
const placeSchema = `
CREATE TABLE place (
	id    INTEGER PRIMARY KEY AUTOINCREMENT,
	name  TEXT NOT NULL,
	wine  INTEGER NOT NULL CHECK (wine IN (0, 1)),
	other INTEGER NOT NULL CHECK (other IN (0, 1)),
	gone  INTEGER NOT NULL DEFAULT 0 CHECK (gone IN (0, 1)),
	CHECK (wine + other > 0)
);
CREATE TABLE shelf (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	place_id INTEGER NOT NULL REFERENCES place (id),
	n        INTEGER NOT NULL CHECK (n >= 0), -- from the top, 0 is the place itself
	name     TEXT NOT NULL DEFAULT '',
	gone     INTEGER NOT NULL DEFAULT 0 CHECK (gone IN (0, 1)),
	UNIQUE (place_id, n)
);
CREATE TRIGGER place_kept BEFORE DELETE ON place BEGIN SELECT RAISE(ABORT, 'a place is never deleted'); END;
CREATE TRIGGER shelf_kept BEFORE DELETE ON shelf BEGIN SELECT RAISE(ABORT, 'a shelf is never deleted'); END;
INSERT INTO place (id, name, wine, other) VALUES (1, 'Vinskapet', 1, 0);
INSERT INTO shelf (id, place_id, n, name) VALUES (1, 1, 1, ''), (2, 1, 2, ''), (3, 1, 3, ''), (4, 1, 4, ''), (5, 1, 5, ''), (6, 1, 6, ''),
	(7, 1, 7, ''), (8, 1, 8, ''), (9, 1, 9, ''), (10, 1, 10, ''), (11, 1, 11, ''), (12, 1, 12, 'Bunn');
UPDATE place SET other = 1 WHERE EXISTS (SELECT 1 FROM drink WHERE lower(drink.place) = 'vinskapet');
INSERT INTO place (name, wine, other) SELECT d.place, 0, 1 FROM drink d WHERE d.place <> '' AND lower(d.place) <> 'vinskapet' GROUP BY d.place ORDER BY min(d.id);
INSERT INTO shelf (place_id, n) SELECT id, 0 FROM place WHERE id > 1;
ALTER TABLE drink ADD COLUMN place_id INTEGER REFERENCES place (id);
UPDATE drink SET place_id = (SELECT p.id FROM place p WHERE p.name = drink.place OR p.id = 1 AND lower(drink.place) = 'vinskapet') WHERE place <> '';
ALTER TABLE drink DROP COLUMN place;
`

// homeSchema came with version 16: what the home is called, and whether it can be used. There is one row.
const homeSchema = `
CREATE TABLE home (
	id     INTEGER PRIMARY KEY CHECK (id = 1),
	name   TEXT NOT NULL,
	ready  INTEGER NOT NULL CHECK (ready IN (0, 1)), -- 0 until somebody has said where the bottles are
	paused INTEGER NOT NULL CHECK (paused IN (0, 1))
);
INSERT INTO home VALUES (1, 'Hjemme', 1, 0);
`

// saidSchema came with version 17: 1 when a person has said what type of wine it is, and not the model.
const saidSchema = `
ALTER TABLE wine_type ADD COLUMN said INTEGER NOT NULL DEFAULT 0 CHECK (said IN (0, 1));
`

// sizeSchema came with version 18: the size of any bottle under Annet. null when nobody has said it. Before, all of them had that
// of a box.
const sizeSchema = `
ALTER TABLE drink RENAME COLUMN size TO box_size;
ALTER TABLE drink ADD COLUMN size INTEGER CHECK (size > 0);
UPDATE drink SET size = box_size WHERE kind = 'boxed wine';
ALTER TABLE drink DROP COLUMN box_size;
`

// halfSchema came with version 19: a size can have decimals, as the 37.5 of a half bottle.
const halfSchema = `
ALTER TABLE drink RENAME COLUMN size TO whole_size;
ALTER TABLE drink ADD COLUMN size REAL CHECK (size > 0);
UPDATE drink SET size = whole_size;
ALTER TABLE drink DROP COLUMN whole_size;
`

// drinkBackSchema came with version 20: a bottle under Annet can have a photo of its back label too. vintage is null until the model
// has answered, here as well. The new columns are behind the images, so they are read for one row at a time.
const drinkBackSchema = `
ALTER TABLE back ALTER COLUMN bottle_id DROP NOT NULL;
ALTER TABLE back ADD COLUMN drink_id INTEGER REFERENCES drink (id) CHECK ((bottle_id IS NULL) <> (drink_id IS NULL));
ALTER TABLE back ADD COLUMN size REAL NOT NULL DEFAULT 0;
ALTER TABLE back ADD COLUMN age INTEGER NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX back_of_drink ON back (drink_id, upload_hash);
`

// changes holds what each version added, in order: a database of version n needs those from n on.
var changes = []string{schema, typeSchema, doubtSchema, personSchema, backSchema, ownerSchema, tastingSchema, drinkSchema, useSchema,
	priceSchema, keepSchema, windowSchema, wishSchema, boxSchema, placeSchema, homeSchema, saidSchema, sizeSchema, halfSchema, drinkBackSchema}

const schema = `
CREATE TABLE photo (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	direction   TEXT NOT NULL CHECK (direction IN ('in', 'out')),
	upload_hash BLOB NOT NULL,
	state       TEXT NOT NULL CHECK (state IN ('queued', 'reading', 'ready', 'done', 'discarded')),
	shelf       INTEGER,
	attempts    INTEGER NOT NULL DEFAULT 0,
	no_auto     INTEGER NOT NULL DEFAULT 0,
	created_at  INTEGER NOT NULL,
	-- Last on purpose: SQLite reads through a row from the start, and a search by state must not read the images.
	image       BLOB NOT NULL,
	thumb       BLOB NOT NULL,
	UNIQUE (upload_hash, direction)
);
CREATE TABLE reading (
	photo_id   INTEGER PRIMARY KEY REFERENCES photo (id),
	model      TEXT NOT NULL,
	raw        TEXT NOT NULL,
	producer   TEXT NOT NULL,
	wine       TEXT NOT NULL,
	cuvee      TEXT NOT NULL,
	region     TEXT NOT NULL,
	vintage    INTEGER,
	created_at INTEGER NOT NULL
);
CREATE TABLE bottle (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	producer   TEXT NOT NULL,
	wine       TEXT NOT NULL,
	cuvee      TEXT NOT NULL,
	region     TEXT NOT NULL,
	vintage    INTEGER,
	shelf      INTEGER NOT NULL,
	photo_id   INTEGER REFERENCES photo (id),
	in_cabinet INTEGER NOT NULL CHECK (in_cabinet IN (0, 1))
);
CREATE TABLE event (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	at        INTEGER NOT NULL,
	kind      TEXT NOT NULL CHECK (kind IN ('in', 'out', 'undo', 'edit')),
	bottle_id INTEGER NOT NULL REFERENCES bottle (id),
	photo_id  INTEGER REFERENCES photo (id),
	auto      INTEGER NOT NULL DEFAULT 0,
	undoes    INTEGER UNIQUE REFERENCES event (id),
	"before"  TEXT,
	token     TEXT UNIQUE,
	CHECK ((kind = 'undo') = (undoes IS NOT NULL)),
	CHECK ((kind = 'edit') = ("before" IS NOT NULL))
);
-- Without it, the history page compares every event with every other.
CREATE INDEX event_bottle ON event (bottle_id);
CREATE TRIGGER photo_kept BEFORE DELETE ON photo BEGIN SELECT RAISE(ABORT, 'a photo is never deleted'); END;
CREATE TRIGGER reading_kept BEFORE DELETE ON reading BEGIN SELECT RAISE(ABORT, 'a reading is never deleted'); END;
CREATE TRIGGER reading_fixed BEFORE UPDATE ON reading BEGIN SELECT RAISE(ABORT, 'a reading is written once'); END;
CREATE TRIGGER event_kept BEFORE DELETE ON event BEGIN SELECT RAISE(ABORT, 'the history is append-only'); END;
CREATE TRIGGER event_fixed BEFORE UPDATE ON event BEGIN SELECT RAISE(ABORT, 'the history is append-only'); END;
`

// Open opens the database and creates it when it is missing: the directory with mode 0700, the file with 0600.
func Open(path string) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// SQLite gives the -wal and -shm files the mode of this file.
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	// A database restored from a backup can be readable for others.
	if err := errors.Join(f.Chmod(0o600), f.Close()); err != nil {
		return nil, err
	}
	pragmas := url.Values{"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(FULL)", "foreign_keys(ON)"}}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: path, RawQuery: pragmas.Encode()}).String())
	if err != nil {
		return nil, err
	}
	// One connection: the pragmas always apply, writes never compete, and a transaction sees no other.
	db.SetMaxOpenConns(1)
	if err := migrate(db, path); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	// Nothing is being read yet: a photo in that state is a leftover from a crash.
	if _, err := db.Exec(`UPDATE photo SET state = 'queued' WHERE state = 'reading'`); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	return &Store{db: db, now: time.Now, find: match.Find, groupKey: match.GroupKey}, nil
}

// migrate brings a database from an older version up to this one. It writes a copy beside it first, such as
// vinskap.db.version-8, and changes nothing when that fails. Of those copies, the two newest stay.
func migrate(db *sql.DB, path string) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	switch {
	case version == schemaVersion:
		return nil
	case version < 0 || version > schemaVersion:
		return fmt.Errorf("schema version %d, this program knows version %d", version, schemaVersion)
	}
	made := path + ".version-" + strconv.Itoa(version)
	if version > 0 {
		if err := copyTo(db, made); err != nil {
			return fmt.Errorf("copy before the change from version %d: %w", version, err)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(strings.Join(changes[version:], "") + `PRAGMA user_version = ` + strconv.Itoa(schemaVersion)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	dropOldCopies(path, made)
	return nil
}

// dropOldCopies deletes the copies from before earlier changes, all but the newest of them. made is the one from this change. The
// numbers do not tell the age: a database that was restored is changed again from an old version. A copy that cannot be deleted
// must not stop the app, and gets another chance with the next change.
func dropOldCopies(path, made string) {
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return
	}
	var earlier []os.FileInfo
	for _, e := range entries {
		number, found := strings.CutPrefix(e.Name(), filepath.Base(path)+".version-")
		if _, err := strconv.Atoi(number); !found || err != nil || e.Name() == filepath.Base(made) || !e.Type().IsRegular() {
			continue
		}
		if info, err := e.Info(); err == nil {
			earlier = append(earlier, info)
		}
	}
	slices.SortFunc(earlier, func(a, b os.FileInfo) int { return b.ModTime().Compare(a.ModTime()) })
	for _, old := range earlier[min(1, len(earlier)):] {
		os.Remove(filepath.Join(filepath.Dir(path), old.Name()))
	}
}

func (s *Store) Close() error {
	return s.db.Close()
}

// queryer is a transaction, or the database itself for a single statement.
type queryer interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// tx runs one action as a transaction. Inside fn, use only the transaction: the one connection is taken.
// The id that fn returns survives an ErrConflict, so that a repeated action can name the first event.
func (s *Store) tx(fn func(tx *sql.Tx) (int64, error)) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	id, err := fn(tx)
	if errors.Is(err, ErrConflict) {
		return id, err
	}
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// change runs an UPDATE that must hit exactly one row. Zero rows means that the row is missing,
// or that it is not in the state that the WHERE clause expects.
func change(q queryer, table string, id int64, query string, args ...any) error {
	res, err := q.Exec(query, args...)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 1 {
		return err
	}
	var found bool
	if err := q.QueryRow(`SELECT EXISTS (SELECT 1 FROM `+table+` WHERE id = ?)`, id).Scan(&found); err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("%w: %s %d", ErrNotFound, table, id)
	}
	return fmt.Errorf("%w: %s %d", ErrConflict, table, id)
}

const (
	maxText  = 200
	maxRaw   = 8 << 10
	maxToken = 64
	maxImage = 8 << 20 // far above a 1400 px JPEG; the upload limits are in package web
)

// clean makes a text field safe to store: valid UTF-8, no control characters, single spaces, at most 200 characters.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxText {
		s = strings.TrimSpace(string(r[:maxText]))
	}
	return s
}

// cleanWine also drops a vintage that is repeated in the name. The full answer of the model stays in reading.raw.
func cleanWine(w label.Reading) label.Reading {
	w = label.Reading{Producer: clean(w.Producer), Wine: clean(w.Wine), Cuvee: clean(w.Cuvee), Region: clean(w.Region), Vintage: w.Vintage}
	if w.Vintage != 0 && w.Producer != "" { // without a producer the year may be the only name
		w.Wine, w.Cuvee = withoutYear(w.Wine, w.Vintage), withoutYear(w.Cuvee, w.Vintage)
	}
	return w
}

func withoutYear(s string, year int) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(s), func(w string) bool { return w == strconv.Itoa(year) }), " ")
}

func validVintage(v, year int) bool {
	return v == 0 || v >= 1900 && v <= year
}

// named checks what the owner typed or accepted. A wine needs a name and a possible vintage.
func (s *Store) named(w label.Reading) (label.Reading, error) {
	w = cleanWine(w)
	switch {
	case w.Producer == "" && w.Wine == "" && w.Cuvee == "":
		return w, fmt.Errorf("%w: a bottle needs a name", ErrInvalid)
	case !validVintage(w.Vintage, s.now().Year()):
		return w, fmt.Errorf("%w: vintage %d", ErrInvalid, w.Vintage)
	}
	return w, nil
}

// active holds for an event l that put a bottle in or took it out and that is not undone.
const active = `l.kind IN ('in', 'out') AND NOT EXISTS (SELECT 1 FROM event x WHERE x.undoes = l.id)`

const photoQuery = `SELECT p.id, p.direction, p.state, coalesce(p.shelf, 0), p.attempts, p.no_auto, p.created_at,
	r.photo_id IS NOT NULL, coalesce(r.model, ''), coalesce(r.raw, ''), coalesce(r.producer, ''), coalesce(r.wine, ''),
	coalesce(r.cuvee, ''), coalesce(r.region, ''), coalesce(r.vintage, 0), coalesce(r.created_at, 0),
	coalesce((SELECT max(l.id) FROM event l WHERE l.photo_id = p.id AND ` + active + `), 0),
	coalesce((SELECT d.words FROM doubt d WHERE d.photo_id = p.id), ''),
	coalesce((SELECT t.id FROM tasting t WHERE t.photo_id = p.id), 0), coalesce((SELECT k.id FROM drink k WHERE k.photo_id = p.id), 0)
	FROM photo p LEFT JOIN reading r ON r.photo_id = p.id WHERE `

// photos loads photos in upload order. The where clause is a constant from this package.
func photos(q queryer, where string, args ...any) ([]Photo, error) {
	rows, err := q.Query(photoQuery+where+` ORDER BY p.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Photo
	for rows.Next() {
		var (
			p             Photo
			r             Reading
			read          bool
			created, when int64
			doubt         string
		)
		if err := rows.Scan(&p.ID, &p.Direction, &p.State, &p.Shelf, &p.Attempts, &p.NoAuto, &created,
			&read, &r.Model, &r.Raw, &r.Wine.Producer, &r.Wine.Wine, &r.Wine.Cuvee, &r.Wine.Region, &r.Wine.Vintage, &when,
			&p.Event, &doubt, &p.Tasting, &p.Drink); err != nil {
			return nil, err
		}
		p.CreatedAt = time.UnixMilli(created)
		p.Doubt = strings.Fields(doubt)
		if read {
			r.At = time.UnixMilli(when)
			p.Reading = &r
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func photoByID(q queryer, id int64) (Photo, error) {
	list, err := photos(q, `p.id = ?`, id)
	if err != nil {
		return Photo{}, err
	}
	if len(list) == 0 {
		return Photo{}, fmt.Errorf("%w: photo %d", ErrNotFound, id)
	}
	return list[0], nil
}

const bottleColumns = `b.id, b.producer, b.wine, b.cuvee, b.region, coalesce(b.vintage, 0), b.shelf, coalesce(b.photo_id, 0), b.in_cabinet, b.keep,
	r.photo_id IS NOT NULL, coalesce(r.producer, ''), coalesce(r.wine, ''), coalesce(r.cuvee, ''), coalesce(r.region, ''), coalesce(r.vintage, 0)`

// bottleScan returns the targets for bottleColumns and a function that completes the bottle after the scan.
func bottleScan(b *Bottle) (targets []any, done func()) {
	var (
		read bool
		r    label.Reading
	)
	targets = []any{&b.ID, &b.Wine.Producer, &b.Wine.Wine, &b.Wine.Cuvee, &b.Wine.Region, &b.Wine.Vintage, &b.Shelf, &b.PhotoID, &b.InCabinet, &b.Keep,
		&read, &r.Producer, &r.Wine, &r.Cuvee, &r.Region, &r.Vintage}
	return targets, func() {
		if read {
			b.Read = &r
		}
	}
}

// bottles loads bottles with their intake readings. The where clause is a constant from this package.
func bottles(q queryer, where string, args ...any) ([]Bottle, error) {
	rows, err := q.Query(`SELECT `+bottleColumns+` FROM bottle b LEFT JOIN reading r ON r.photo_id = b.photo_id WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Bottle
	for rows.Next() {
		var b Bottle
		targets, done := bottleScan(&b)
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		done()
		out = append(out, b)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(out) == 0 {
		return nil, err
	}
	names, err := shelfNames(q)
	for i := range out {
		out[i].Where = names[out[i].Shelf]
	}
	return out, err
}

// before is the stored form of Values. The names are part of the database and must not follow renames in package label.
type before struct {
	Producer string `json:"producer"`
	Wine     string `json:"wine"`
	Cuvee    string `json:"cuvee"`
	Region   string `json:"region"`
	Vintage  int    `json:"vintage"`
	Shelf    int    `json:"shelf"`
}

// events loads one event (id > 0) or the newest ones (limit > 0), newest first.
func events(q queryer, id int64, limit int) ([]Event, error) {
	if limit <= 0 {
		limit = -1
	}
	rows, err := q.Query(`SELECT e.id, e.at, e.kind, coalesce(e.photo_id, 0), e.auto, coalesce(e.undoes, 0), coalesce(e."before", ''),
		coalesce(u.id, 0),
		e.id = coalesce((SELECT max(l.id) FROM event l WHERE l.bottle_id = e.bottle_id AND `+active+`), 0),
		CASE WHEN (SELECT count(*) FROM person) > 1 THEN coalesce((SELECT p.name FROM person p WHERE p.id = e.person_id), '') ELSE '' END,
		e.id = (SELECT max(l.id) FROM event l WHERE l.bottle_id = e.bottle_id AND l.kind = 'edit') IS TRUE,
		`+bottleColumns+`
		FROM event e JOIN bottle b ON b.id = e.bottle_id LEFT JOIN reading r ON r.photo_id = b.photo_id
		LEFT JOIN event u ON u.undoes = e.id
		WHERE ?1 = 0 OR e.id = ?1 ORDER BY e.id DESC LIMIT ?2`, id, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var (
			e   Event
			at  int64
			old string
		)
		targets, done := bottleScan(&e.Bottle)
		if err := rows.Scan(append([]any{&e.ID, &at, &e.Kind, &e.PhotoID, &e.Auto, &e.Undoes, &old, &e.UndoneBy, &e.CanUndo, &e.Who, &e.Newest}, targets...)...); err != nil {
			return nil, err
		}
		done()
		e.At = time.UnixMilli(at)
		if old != "" {
			var v before
			if err := json.Unmarshal([]byte(old), &v); err != nil {
				return nil, fmt.Errorf("store: event %d: %w", e.ID, err)
			}
			e.Before = &Values{Wine: label.Reading{Producer: v.Producer, Wine: v.Wine, Cuvee: v.Cuvee, Region: v.Region, Vintage: v.Vintage}, Shelf: v.Shelf}
		}
		out = append(out, e)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(out) == 0 {
		return nil, err
	}
	names, err := shelfNames(q)
	for i := range out {
		out[i].Bottle.Where = names[out[i].Bottle.Shelf]
		if v := out[i].Before; v != nil {
			v.Where = names[v.Shelf]
		}
	}
	return out, err
}

// Photo returns one photo with its reading and the event that it led to.
func (s *Store) Photo(id int64) (Photo, error) {
	return photoByID(s.db, id)
}

func (s *Store) blob(column string, photo int64) ([]byte, error) {
	var data []byte
	err := s.db.QueryRow(`SELECT `+column+` FROM photo WHERE id = ?`, photo).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: photo %d", ErrNotFound, photo)
	}
	return data, err
}

// Image returns the stored JPEG, at most 1400 px.
func (s *Store) Image(photo int64) ([]byte, error) {
	return s.blob("image", photo)
}

// Thumb returns the stored JPEG, at most 640 px.
func (s *Store) Thumb(photo int64) ([]byte, error) {
	return s.blob("thumb", photo)
}

// Waiting lists the photos that wait for the owner, in upload order. A wine from somewhere else waits in its own list.
func (s *Store) Waiting() ([]Photo, error) {
	return photos(s.db, `p.state = 'ready' AND NOT EXISTS (SELECT 1 FROM tasting t WHERE t.photo_id = p.id)`)
}

// Discarded lists the discarded photos, in upload order.
func (s *Store) Discarded() ([]Photo, error) {
	return photos(s.db, `p.state = 'discarded'`)
}

// QueuedCount is the number of photos that wait for the model, the one being read included.
func (s *Store) QueuedCount() (int, error) {
	n, _, err := s.Queued()
	return n, err
}

// Queued also returns the photo that has waited the longest, or 0.
func (s *Store) Queued() (n int, first int64, err error) {
	err = s.db.QueryRow(`SELECT count(*), coalesce(min(id), 0) FROM photo WHERE state IN ('queued', 'reading')`).Scan(&n, &first)
	return n, first, err
}

func (s *Store) Bottle(id int64) (Bottle, error) {
	list, err := bottles(s.db, `b.id = ?`, id)
	if err != nil {
		return Bottle{}, err
	}
	if len(list) == 0 {
		return Bottle{}, fmt.Errorf("%w: bottle %d", ErrNotFound, id)
	}
	return list[0], nil
}

// BottlesOnShelf lists the bottles on one shelf, equal wines next to each other. The receipt of an old bottle may ask for a
// shelf that is no longer there.
func (s *Store) BottlesOnShelf(shelf int) ([]Bottle, error) {
	return bottles(s.db, `b.in_cabinet = 1 AND b.shelf = ? ORDER BY b.producer, b.wine, b.cuvee, b.vintage, b.id`, shelf)
}

// WinesOnShelf lists the bottles on one shelf as groups of interchangeable bottles.
func (s *Store) WinesOnShelf(shelf int) ([]Candidate, error) {
	list, err := s.BottlesOnShelf(shelf)
	if err != nil {
		return nil, err
	}
	var groups []Candidate
	at := map[string]int{}
	for _, b := range list {
		key := s.groupKey(b.Wine)
		i, seen := at[key]
		if !seen {
			i = len(groups)
			at[key] = i
			groups = append(groups, Candidate{Bottle: b})
		}
		groups[i].Count++
	}
	return groups, nil
}

// CountLike counts the bottles in the cabinet that are interchangeable with b and on the same shelf.
func (s *Store) CountLike(b Bottle) (int, error) {
	groups, err := s.WinesOnShelf(b.Shelf)
	if err != nil {
		return 0, err
	}
	for _, g := range groups {
		if s.groupKey(g.Bottle.Wine) == s.groupKey(b.Wine) {
			return g.Count, nil
		}
	}
	return 0, nil
}

// Event returns one event with its bottle, and whether it can be undone.
func (s *Store) Event(id int64) (Event, error) {
	list, err := events(s.db, id, 1)
	if err != nil {
		return Event{}, err
	}
	if id <= 0 || len(list) == 0 {
		return Event{}, fmt.Errorf("%w: event %d", ErrNotFound, id)
	}
	return list[0], nil
}

// Events returns the latest n events, newest first. Zero or less means all.
func (s *Store) Events(n int) ([]Event, error) {
	return events(s.db, 0, n)
}

// cabinet loads every bottle that is in the cabinet, lowest ID first, also in the form that package match takes.
func cabinet(q queryer) ([]Bottle, []match.Bottle, error) {
	list, err := bottles(q, `b.in_cabinet = 1 ORDER BY b.id`)
	if err != nil {
		return nil, nil, err
	}
	forMatch := make([]match.Bottle, len(list))
	for i, b := range list {
		forMatch[i] = match.Bottle{ID: b.ID, Shelf: b.Shelf, Confirmed: b.Wine, Read: b.Read}
	}
	return list, forMatch, nil
}

// Candidates searches the cabinet for the bottle on an out photo, best first. It never changes anything.
// A photo without a reading has no candidates.
func (s *Store) Candidates(photo int64) ([]Candidate, error) {
	var out []Candidate
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		p, err := photoByID(tx, photo)
		if err != nil || p.Direction != Out || p.Reading == nil {
			return 0, err
		}
		list, forMatch, err := cabinet(tx)
		if err != nil {
			return 0, err
		}
		byID := make(map[int64]Bottle, len(list))
		for _, b := range list {
			byID[b.ID] = b
		}
		for _, c := range s.find(p.Reading.Wine, forMatch).Candidates {
			var cand Candidate
			for _, id := range c.BottleIDs {
				b, in := byID[id]
				if !in {
					continue // package match named a bottle that is not in the cabinet
				}
				if cand.Count == 0 {
					cand.Bottle = b
				}
				cand.Count++
			}
			if cand.Count > 0 {
				out = append(out, cand)
			}
		}
		return 0, nil
	})
	return out, err
}

// Wine is all the bottles in the cabinet that are interchangeable except for the shelf, lowest ID first.
type Wine struct {
	Bottles []Bottle
}

// Wines lists everything in the cabinet, one entry per wine, in the order the wines first came in.
func (s *Store) Wines() ([]Wine, error) {
	list, _, err := cabinet(s.db)
	if err != nil {
		return nil, err
	}
	var wines []Wine
	at := map[string]int{}
	for _, b := range list {
		key := s.groupKey(b.Wine)
		i, seen := at[key]
		if !seen {
			i = len(wines)
			at[key] = i
			wines = append(wines, Wine{})
		}
		wines[i].Bottles = append(wines[i].Bottles, b)
	}
	return wines, nil
}

// SameWine lists the bottles in the cabinet of the same wine as b, on any shelf.
func (s *Store) SameWine(b Bottle) ([]Bottle, error) {
	wines, err := s.Wines()
	for _, w := range wines {
		if s.groupKey(w.Bottles[0].Wine) == s.groupKey(b.Wine) {
			return w.Bottles, err
		}
	}
	return nil, err
}

// Untyped returns a wine, in the cabinet or in a box, that has no answer of the model yet, and is not one to skip.
func (s *Store) Untyped(skip map[label.Reading]bool) (w label.Reading, found bool, err error) {
	wines, err := s.Wines()
	if err != nil {
		return w, false, err
	}
	var list []label.Reading
	for _, wine := range wines {
		list = append(list, wine.Bottles[0].Wine)
	}
	boxes, err := s.Boxes()
	if err != nil {
		return w, false, err
	}
	for _, box := range boxes {
		list = append(list, box.Wine())
	}
	for _, w := range list {
		if skip[w] {
			continue
		}
		if _, known, err := s.Origin(w); err != nil || !known {
			return w, err == nil, err
		}
	}
	return w, false, nil
}

// SetOrigin keeps the answer of the model for a wine. An empty answer is kept too, so that it is asked once.
func (s *Store) SetOrigin(w label.Reading, o label.Origin) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO wine_type (key, kind, country, created_at) VALUES (?, ?, ?, ?)`,
		s.groupKey(w), o.Kind, o.Country, s.now().UnixMilli())
	return err
}

// SayOrigin keeps what a person says about a wine, for every bottle of it. It replaces the answer of the model for good.
func (s *Store) SayOrigin(w label.Reading, o label.Origin) error {
	_, err := s.db.Exec(`INSERT INTO wine_type (key, kind, country, created_at, said) VALUES (?, ?, ?, ?, 1)
		ON CONFLICT (key) DO UPDATE SET kind = excluded.kind, country = excluded.country, created_at = excluded.created_at, said = 1`,
		s.groupKey(w), o.Kind, o.Country, s.now().UnixMilli())
	return err
}

// Origin returns what a person or the model said about a wine. known is false when nobody has been asked.
func (s *Store) Origin(w label.Reading) (o label.Origin, known bool, err error) {
	err = s.db.QueryRow(`SELECT kind, country, said FROM wine_type WHERE key = ?`, s.groupKey(w)).Scan(&o.Kind, &o.Country, &o.Sure)
	if errors.Is(err, sql.ErrNoRows) {
		return o, false, nil
	}
	return o, err == nil, err
}

// IsSame tells whether a reading is surely the wine of b, by the same rules as an automatic removal.
func (s *Store) IsSame(read label.Reading, b Bottle) bool {
	return s.find(read, []match.Bottle{{ID: b.ID, Shelf: b.Shelf, Confirmed: b.Wine, Read: b.Read}}).Certain
}

// Similar lists the wines in the cabinet that may be the one on an intake photo, saved under another name, best
// first. It is empty when a wine with exactly the name of the reading is there already: those are counted together.
func (s *Store) Similar(photo int64) ([]Bottle, error) {
	var out []Bottle
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		p, err := photoByID(tx, photo)
		if err != nil || p.Direction != In || p.Reading == nil {
			return 0, err
		}
		_, out, err = s.known(tx, p.Reading.Wine)
		return 0, err
	})
	return out, err
}

// known looks for a reading in the cabinet: a wine with exactly that name, otherwise the wines that Similar lists.
func (s *Store) known(q queryer, read label.Reading) (same bool, similar []Bottle, err error) {
	list, forMatch, err := cabinet(q)
	if err != nil {
		return false, nil, err
	}
	byID := make(map[int64]Bottle, len(list))
	for _, b := range list {
		if s.groupKey(b.Wine) == s.groupKey(read) {
			return true, nil, nil
		}
		byID[b.ID] = b
	}
	found := s.find(read, forMatch)
	if found.Guess {
		return false, nil, nil
	}
	return false, s.each(found, read.Vintage, byID), nil
}

// each returns one bottle of every wine that was found, without those of another vintage than the one that was read:
// taking over a name must never change that.
func (s *Store) each(found match.Result, vintage int, byID map[int64]Bottle) (out []Bottle) {
	seen := map[string]bool{}
	for _, c := range found.Candidates {
		key := s.groupKey(c.Wine)
		if seen[key] || vintage != 0 && c.Wine.Vintage != vintage {
			continue
		}
		seen[key] = true
		if b, in := byID[c.BottleIDs[0]]; in {
			out = append(out, b)
		}
	}
	return out
}

// anyYear is equal for two wines that differ in the vintage at most.
func (s *Store) anyYear(w label.Reading) string {
	w.Vintage = 0
	return s.groupKey(w)
}

// Others lists the other wines in the cabinet that the photo of b may show. A special cuvée whose name was not read looks
// like the ordinary wine. Another vintage of the same wine is not another wine.
func (s *Store) Others(b Bottle) ([]Bottle, error) {
	if b.Read == nil {
		return nil, nil
	}
	list, forMatch, err := cabinet(s.db)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]Bottle, len(list))
	for _, other := range list {
		byID[other.ID] = other
	}
	found := s.find(*b.Read, forMatch)
	if found.Guess {
		return nil, nil
	}
	return slices.DeleteFunc(s.each(found, b.Read.Vintage, byID), func(o Bottle) bool { return s.anyYear(o.Wine) == s.anyYear(b.Wine) }), nil
}

// IsNew tells whether nothing in the cabinet has the name of the reading or looks like it. Only then is there no
// confirmed name to hold the reading against.
func (s *Store) IsNew(read label.Reading) (bool, error) {
	same, similar, err := s.known(s.db, cleanWine(read))
	return !same && len(similar) == 0, err
}

// SetDoubt keeps the words that a second reading of a photo did not find. No words clears them.
func (s *Store) SetDoubt(photo int64, words []string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO doubt (photo_id, words) VALUES (?, ?)`, photo, strings.Join(words, " "))
	return err
}
