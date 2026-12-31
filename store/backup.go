package store

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Backup writes a complete copy of the database at path to dir, named by day, and keeps the newest copies there.
// The app may run meanwhile. dir must exist: on a disk that is not mounted it does not, and a copy that ends up on
// the wrong disk is worse than an error.
func Backup(path, dir string, day time.Time, keep int) (file string, err error) {
	// A file: address cannot hold a relative path: SQLite takes the first folder for the name of a computer.
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return "", err
	}
	if info, err := os.Stat(dir); err != nil {
		return "", err
	} else if !info.IsDir() || keep < 1 {
		return "", fmt.Errorf("%w: backup to %s, keep %d", ErrInvalid, dir, keep)
	}
	if _, err := os.Stat(path); err != nil {
		return "", err // SQLite would create an empty database
	}
	src, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=busy_timeout(5000)"}).String())
	if err != nil {
		return "", err
	}
	defer src.Close()
	file = filepath.Join(dir, "vinskap-"+day.Format(time.DateOnly)+".db")
	if err := copyTo(src, file); err != nil {
		return "", err
	}

	copies, err := filepath.Glob(filepath.Join(dir, "vinskap-????-??-??.db"))
	if err != nil {
		return file, err
	}
	slices.Sort(copies) // the names sort by day
	var failed error
	for _, old := range copies[:max(0, len(copies)-keep)] {
		failed = errors.Join(failed, os.Remove(old))
	}
	return file, failed
}

// copyTo writes a complete copy under another name and renames it when it is checked: a failed copy never replaces a good one.
func copyTo(src *sql.DB, file string) error {
	dir := filepath.Dir(file)
	// What a power cut left behind. A copy that is being written now is younger.
	left, _ := filepath.Glob(filepath.Join(dir, ".vinskap-*.tmp")) // the only error is a bad pattern
	for _, old := range left {
		if info, err := os.Stat(old); err == nil && time.Since(info.ModTime()) > time.Hour {
			os.Remove(old)
		}
	}
	f, err := os.CreateTemp(dir, ".vinskap-*.tmp") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := src.Exec(`VACUUM INTO ?`, f.Name()); err != nil {
		return err
	}
	if err := checkCopy(src, f.Name()); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}

// checkCopy reads the whole copy. The history only grows, so a complete copy is never far behind the original.
func checkCopy(src *sql.DB, file string) error {
	copied, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: file, RawQuery: "mode=ro"}).String())
	if err != nil {
		return err
	}
	defer copied.Close()
	var state string
	if err := copied.QueryRow(`PRAGMA integrity_check`).Scan(&state); err != nil {
		return err
	}
	const newest = `SELECT coalesce(max(id), 0) FROM event`
	var before, now int64
	if err := errors.Join(copied.QueryRow(newest).Scan(&before), src.QueryRow(newest).Scan(&now)); err != nil {
		return err
	}
	if state != "ok" || before == 0 && now > 0 {
		return fmt.Errorf("the copy is not complete: %s, event %d of %d", state, before, now)
	}
	return nil
}
