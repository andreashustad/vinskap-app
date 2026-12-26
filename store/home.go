package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Home is a household with its own bottles, photos and people. It is one database file and nothing else, so no query can
// reach the bottles of another home. The first one is the file that the app is started with. The others are in the folder
// "homes" beside it, as 2.db, 3.db and so on.
type Home struct {
	Name   string
	Ready  bool // somebody has said where the bottles are
	Paused bool // nobody gets in
}

const maxHome = 24 // it is the title of the front page

// Summary is what the one who runs the system may know about a home: that it is there and is used, never what is in it.
type Summary struct {
	Home
	People []Person
	Used   time.Time // the last photo or event, zero before the first
	Size   int64     // of the database, in bytes
	Calls  int       // questions to a hosted model today
	Made   time.Time // when the first person came
}

func (s *Store) Home() (h Home, err error) {
	err = s.db.QueryRow(`SELECT name, ready, paused FROM home`).Scan(&h.Name, &h.Ready, &h.Paused)
	return h, err
}

// NameHome changes what the home is called.
func (s *Store) NameHome(name string) error {
	name = clean(name)
	if name == "" || utf8.RuneCountInString(name) > maxHome {
		return fmt.Errorf("%w: the name of the home", ErrInvalid)
	}
	_, err := s.db.Exec(`UPDATE home SET name = ?`, name)
	return err
}

// SetUp is the first thing that happens in a new home: its first place gets a name and shelves.
func (s *Store) SetUp(place string, shelves int) error {
	if h, err := s.Home(); err != nil || h.Ready {
		return err
	}
	if _, err := s.SavePlace(Place{ID: 1, Name: place, Wine: true}, shelves); err != nil {
		return err
	}
	_, err := s.db.Exec(`UPDATE home SET ready = 1`)
	return err
}

// Pause closes the home for everyone in it, or opens it again.
func (s *Store) Pause(paused bool) error {
	_, err := s.db.Exec(`UPDATE home SET paused = ?`, paused)
	return err
}

func (s *Store) Summary() (out Summary, err error) {
	if out.Home, err = s.Home(); err != nil {
		return out, err
	}
	if out.People, err = s.People(); err != nil {
		return out, err
	}
	if out.Calls, err = s.CallsToday(); err != nil {
		return out, err
	}
	var used, made int64
	err = s.db.QueryRow(`SELECT max(coalesce((SELECT max(created_at) FROM photo), 0), coalesce((SELECT max(at) FROM event), 0)),
		(SELECT page_count FROM pragma_page_count) * (SELECT page_size FROM pragma_page_size),
		(SELECT coalesce(min(created_at), 0) FROM person)`).Scan(&used, &out.Size, &made)
	out.Made = time.UnixMilli(made)
	if used != 0 {
		out.Used = time.UnixMilli(used)
	}
	return out, err
}

// HomeFile is the database of one home.
type HomeFile struct {
	ID   int
	Path string
}

// HomeFiles lists the homes that belong to the database of the first one, which comes first.
func HomeFiles(db string) ([]HomeFile, error) {
	out := []HomeFile{{1, db}}
	files, err := os.ReadDir(filepath.Join(filepath.Dir(db), "homes"))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	for _, f := range files { // the copies from before a migration are called 2.db.version-15
		name, found := strings.CutSuffix(f.Name(), ".db")
		if id, err := strconv.Atoi(name); found && err == nil && id > 1 && strconv.Itoa(id) == name {
			out = append(out, HomeFile{id, filepath.Join(filepath.Dir(db), "homes", f.Name())})
		}
	}
	slices.SortFunc(out, func(a, b HomeFile) int { return a.ID - b.ID })
	return out, nil
}

// NewHome makes the database of one more home beside db, with one person who owns it. Whether the address is free is for the
// caller to know: the other homes are other files.
func NewHome(db, name, person, address string) (file HomeFile, st *Store, err error) {
	files, err := HomeFiles(db)
	if err != nil {
		return file, nil, err
	}
	file.ID = files[len(files)-1].ID + 1
	file.Path = filepath.Join(filepath.Dir(db), "homes", strconv.Itoa(file.ID)+".db")
	if _, err := os.Lstat(file.Path); !errors.Is(err, os.ErrNotExist) {
		return file, nil, fmt.Errorf("store: %s is in the way", file.Path)
	}
	// It gets its number when it is complete. A file that was left half made is no home, and nobody has used it.
	half := filepath.Join(filepath.Dir(file.Path), "new.db")
	clear := func() {
		for _, part := range []string{"", "-wal", "-shm"} {
			os.Remove(half + part)
		}
	}
	clear()
	defer clear()
	if st, err = Open(half); err != nil {
		return file, nil, err
	}
	if err = errors.Join(st.found(name, person, address), st.Close()); err != nil { // Close moves the -wal file into it
		return file, nil, err
	}
	if err = os.Rename(half, file.Path); err != nil {
		return file, nil, err
	}
	st, err = Open(file.Path)
	return file, st, err
}

// found gives a new database its name and its owner. "Bunn" is a shelf in the cabinet that the app was made for.
func (s *Store) found(name, person, address string) error {
	if err := s.NameHome(name); err != nil {
		return err
	}
	if _, err := s.SetOwner(address); err != nil {
		return err
	}
	if err := s.SavePerson(person, address); err != nil {
		return err
	}
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		_, err := tx.Exec(`UPDATE home SET ready = 0; UPDATE shelf SET name = ''`)
		return 0, err
	})
	return err
}

// BackupHomes writes a copy of every home: the first one in dir, as Backup does, and the others in dir/homes/2 and so on. One
// that fails does not stop the rest.
func BackupHomes(db, dir string, day time.Time, keep int) (files []string, err error) {
	homes, err := HomeFiles(db) // with an error, the first one is there all the same
	for _, h := range homes {
		to := BackupDir(dir, h.ID)
		if h.ID > 1 {
			if _, missing := os.Stat(dir); missing != nil { // a disk that is not mounted, see Backup
				return files, missing
			}
			if made := os.MkdirAll(to, 0o700); made != nil {
				err = errors.Join(err, made)
				continue
			}
		}
		file, failed := Backup(h.Path, to, day, keep)
		if failed != nil {
			err = errors.Join(err, fmt.Errorf("home %d: %w", h.ID, failed))
		}
		if file != "" {
			files = append(files, file)
		}
	}
	return files, err
}

// BackupDir is where the copies of a home are, in the folder for all of them.
func BackupDir(dir string, home int) string {
	if dir == "" || home == 1 {
		return dir
	}
	return filepath.Join(dir, "homes", strconv.Itoa(home))
}
