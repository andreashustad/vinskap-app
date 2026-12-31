package store

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBackup(t *testing.T) {
	t.Parallel()
	path, dir := filepath.Join(t.TempDir(), "v.db"), t.TempDir()
	s, _ := openAt(t, path)
	_, bottle, _ := intake(t, s, 1, muga, 3) // still in the -wal file: a plain copy of v.db would miss it
	day := time.Date(2026, 12, 30, 16, 45, 0, 0, time.Local)
	other := filepath.Join(dir, "vinskap-notes.db")
	ok(t, os.WriteFile(other, []byte("mine"), 0o600))

	cut, writing := filepath.Join(dir, ".vinskap-1.tmp"), filepath.Join(dir, ".vinskap-2.tmp") // by a power cut, and by another copy right now
	ok(t, errors.Join(os.WriteFile(cut, nil, 0o600), os.WriteFile(writing, nil, 0o600), os.Chtimes(cut, day, time.Now().Add(-2*time.Hour))))

	var last string
	for i := range 4 { // over New Year
		file, err := Backup(path, dir, day.AddDate(0, 0, i), 2)
		ok(t, err)
		last = file
	}
	_, err := Backup(path, dir, day.AddDate(0, 0, 3), 2) // twice on one day is one copy
	ok(t, err)
	left, err := filepath.Glob(filepath.Join(dir, "*"))
	ok(t, err)
	hidden, err := filepath.Glob(filepath.Join(dir, ".*"))
	ok(t, err)
	if len(left) != 4 || !slices.Equal(hidden, []string{writing}) || filepath.Base(last) != "vinskap-2027-01-02.db" {
		t.Errorf("left: %v %v", left, hidden)
	}
	if info, err := os.Stat(last); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", info, err)
	}

	// The copy is a working cabinet, and the original still is too.
	restored, _ := openAt(t, last)
	wantCabinet(t, restored, bottle)
	check(t, restored)
	intake(t, restored, 2, barolo, 4)
	intake(t, s, 2, barolo, 4)

	// The other homes have their copies apart, and a file that is not one of them is left alone.
	second, theirs, err := NewHome(path, "Hos Ola", "Ola", "ola@example.com")
	ok(t, err)
	defer theirs.Close()
	third, more, err := NewHome(path, "Hos Kari", "Kari", "kari@example.com")
	ok(t, err)
	ok(t, more.Close())
	homes := filepath.Dir(second.Path)
	for _, name := range []string{"2.db.version-15", "1.db", "02.db", "x.db", "vinskap-2026-01-01.db"} {
		ok(t, os.WriteFile(filepath.Join(homes, name), []byte("mine"), 0o600))
	}
	files, err := HomeFiles(path)
	ok(t, err)
	if !slices.Equal(files, []HomeFile{{1, path}, second, third}) || second.ID != 2 || third.ID != 3 {
		t.Errorf("the homes: %v", files)
	}
	intake(t, theirs, 1, barolo, 5)
	all := t.TempDir()
	copies, err := BackupHomes(path, all, day, 2)
	ok(t, err)
	if len(copies) != 3 || copies[0] != filepath.Join(all, "vinskap-2026-12-30.db") || copies[1] != filepath.Join(all, "homes", "2", "vinskap-2026-12-30.db") {
		t.Errorf("the copies: %v", copies)
	}
	ola, _ := openAt(t, copies[1])
	if h, err := ola.Home(); err != nil || h.Name != "Hos Ola" || len(inCabinet(t, ola)) != 1 {
		t.Errorf("the copy of the second home: %+v, %v", h, err)
	}
	if _, err := BackupHomes(path, filepath.Join(all, "missing"), day, 2); err == nil {
		t.Error("a disk that is not mounted gave no error")
	}
	ok(t, os.WriteFile(third.Path, []byte("this is not a database, only text that is long enough"), 0o600))
	if copies, err := BackupHomes(path, all, day.AddDate(0, 0, 1), 2); err == nil || len(copies) != 2 {
		t.Errorf("one broken home: %v, %v", copies, err)
	}

	// A home that cannot be finished leaves nothing that counts as one, also after a crash.
	ok(t, os.WriteFile(filepath.Join(homes, "new.db"), []byte("half a database, from a crash"), 0o600))
	if _, _, err := NewHome(path, strings.Repeat("x", 25), "Siv", "siv@example.com"); err == nil {
		t.Error("a name that is too long made a home")
	}
	if now, err := HomeFiles(path); err != nil || len(now) != 3 {
		t.Errorf("after a home that failed: %v, %v", now, err)
	}
	if left, _ := filepath.Glob(filepath.Join(homes, "new.db*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	// With the other homes out of reach, the first one is copied all the same.
	ok(t, os.Rename(homes, homes+"-away"))
	ok(t, os.WriteFile(homes, nil, 0o600))
	if copies, err := BackupHomes(path, all, day.AddDate(0, 0, 2), 2); err == nil || len(copies) != 1 {
		t.Errorf("without the folder of homes: %v, %v", copies, err)
	}
	ok(t, errors.Join(os.Remove(homes), os.Rename(homes+"-away", homes)))

	// Typed by hand, a path is often relative.
	here, err := os.Getwd()
	ok(t, err)
	from, err := filepath.Rel(here, path)
	ok(t, err)
	to, err := filepath.Rel(here, t.TempDir())
	ok(t, err)
	if file, err := Backup(from, to, day, 1); err != nil {
		t.Error("relative paths:", err)
	} else if _, err := os.Stat(file); err != nil {
		t.Error(err)
	}

	// Anything wrong leaves the good copies alone.
	broken := filepath.Join(t.TempDir(), "broken.db")
	ok(t, os.WriteFile(broken, []byte("this is not a database, only text that is long enough"), 0o600))
	for name, try := range map[string][2]string{
		"no such folder, as when the disk is not mounted": {path, filepath.Join(dir, "missing")},
		"no database":     {filepath.Join(dir, "none.db"), dir},
		"broken database": {broken, dir},
	} {
		if _, err := Backup(try[0], try[1], day.AddDate(1, 0, 0), 1); err == nil {
			t.Error(name, "gave no error")
		}
	}
	if _, err := Backup(path, dir, day, 0); err == nil {
		t.Error("keeping no copies must be refused")
	}
	if now, _ := filepath.Glob(filepath.Join(dir, "*.db")); len(now) != 3 {
		t.Errorf("after the failures: %v", now)
	}
	if _, err := os.Stat(filepath.Join(dir, "none.db")); err == nil {
		t.Error("a missing database was created")
	}
}
