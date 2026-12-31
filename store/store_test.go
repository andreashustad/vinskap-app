package store

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"vinskap/label"
	"vinskap/match"
)

var t0 = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

var (
	muga     = label.Reading{Producer: "Muga", Wine: "Reserva", Region: "Rioja", Vintage: 2019}
	muga18   = label.Reading{Producer: "Muga", Wine: "Reserva", Region: "Rioja", Vintage: 2018}
	barolo   = label.Reading{Producer: "Vinory", Wine: "Barolo", Cuvee: "Bussia", Vintage: 2017}
	cynanque = label.Reading{Producer: "Mas de Cynanque", Wine: "Plein Grès"}
)

func fakeKey(w label.Reading) string {
	return strings.ToLower(w.Producer+"|"+w.Wine+"|"+w.Cuvee) + "|" + strconv.Itoa(w.Vintage)
}

// fakeFind stands in for match.Find. Bottles of the same producer are candidates, grouped by text and shelf.
// It is certain when one group remains and its text equals the reading.
func fakeFind(r label.Reading, cabinet []match.Bottle) match.Result {
	var res match.Result
	at := map[string]int{}
	for _, b := range cabinet {
		if !strings.EqualFold(b.Confirmed.Producer, r.Producer) {
			continue
		}
		k := fakeKey(b.Confirmed) + "@" + strconv.Itoa(b.Shelf)
		i, seen := at[k]
		if !seen {
			i = len(res.Candidates)
			at[k] = i
			res.Candidates = append(res.Candidates, match.Candidate{Shelf: b.Shelf, Wine: b.Confirmed, Score: 1})
		}
		res.Candidates[i].BottleIDs = append(res.Candidates[i].BottleIDs, b.ID)
	}
	res.Certain = len(res.Candidates) == 1 && fakeKey(res.Candidates[0].Wine) == fakeKey(r)
	return res
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func (c *clock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

func openAt(t testing.TB, path string) (*Store, *clock) {
	t.Helper()
	s, err := Open(path)
	ok(t, err)
	c := &clock{t: t0}
	s.now, s.find, s.groupKey = c.now, fakeFind, fakeKey
	t.Cleanup(func() { s.Close() })
	return s, c
}

func open(t testing.TB) (*Store, *clock) {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "vinskap.db"))
}

func ok(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func wantErr(t testing.TB, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func img(n int) (hash [sha256.Size]byte, image, thumb []byte) {
	image = fmt.Appendf(nil, "image %d", n)
	return sha256.Sum256(image), image, fmt.Appendf(nil, "thumb %d", n)
}

func upload(t testing.TB, s *Store, d Direction, n int) int64 {
	t.Helper()
	hash, image, thumb := img(n)
	id, _, err := s.AddPhoto(d, hash, image, thumb)
	ok(t, err)
	return id
}

func claim(t testing.TB, s *Store, want int64) {
	t.Helper()
	job, found, err := s.ClaimNext()
	ok(t, err)
	if !found || job.ID != want {
		t.Fatalf("ClaimNext = photo %d (found %v), want photo %d", job.ID, found, want)
	}
}

// read takes upload n through the queue with the given reading.
func read(t testing.TB, s *Store, d Direction, n int, r label.Reading) (photo, event int64) {
	t.Helper()
	photo = upload(t, s, d, n)
	claim(t, s, photo)
	event, err := s.Finish(photo, r, "fake-model", "{}")
	ok(t, err)
	return photo, event
}

// intake puts one confirmed bottle on a shelf.
func intake(t testing.TB, s *Store, n int, w label.Reading, shelf int) (photo, bottle, event int64) {
	t.Helper()
	photo, _ = read(t, s, In, n, w)
	event, err := s.ConfirmIn(photo, w, shelf)
	ok(t, err)
	return photo, getEvent(t, s, event).Bottle.ID, event
}

func getEvent(t testing.TB, s *Store, id int64) Event {
	t.Helper()
	e, err := s.Event(id)
	ok(t, err)
	return e
}

func getPhoto(t testing.TB, s *Store, id int64) Photo {
	t.Helper()
	p, err := s.Photo(id)
	ok(t, err)
	return p
}

func getBottle(t testing.TB, s *Store, id int64) Bottle {
	t.Helper()
	b, err := s.Bottle(id)
	ok(t, err)
	return b
}

// ints runs a query that returns one integer column.
func ints(t testing.TB, s *Store, query string) []int64 {
	t.Helper()
	rows, err := s.db.Query(query)
	ok(t, err)
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var v int64
		ok(t, rows.Scan(&v))
		out = append(out, v)
	}
	ok(t, rows.Err())
	return out
}

func inCabinet(t testing.TB, s *Store) []int64 {
	t.Helper()
	return ints(t, s, `SELECT id FROM bottle WHERE in_cabinet = 1 ORDER BY id`)
}

func wantCabinet(t testing.TB, s *Store, want ...int64) {
	t.Helper()
	if got := inCabinet(t, s); !slices.Equal(got, want) {
		t.Fatalf("cabinet = %v, want %v", got, want)
	}
}

// dump is every row of every table, for comparing two databases or two moments.
func dump(t testing.TB, s *Store) string {
	t.Helper()
	var b strings.Builder
	for _, table := range []string{"photo", "reading", "bottle", "event", "place", "shelf", "drink"} {
		rows, err := s.db.Query(`SELECT * FROM ` + table + ` ORDER BY 1`)
		ok(t, err)
		cols, err := rows.Columns()
		ok(t, err)
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			ok(t, rows.Scan(ptrs...))
			fmt.Fprintf(&b, "%s %v\n", table, vals)
		}
		ok(t, rows.Err())
		ok(t, rows.Close())
	}
	return b.String()
}

// check replays the event history and compares it with the cabinet and the photo states.
func check(t testing.TB, s *Store) {
	t.Helper()
	events, err := s.Events(0)
	ok(t, err)
	byID := map[int64]Event{}
	in := map[int64]bool{}
	active := map[int64]int{}
	undoable := map[int64]int{}
	for i := len(events) - 1; i >= 0; i-- {
		e := events[i]
		b := e.Bottle.ID
		byID[e.ID] = e
		switch e.Kind {
		case KindIn:
			if in[b] {
				t.Errorf("event %d puts bottle %d in twice", e.ID, b)
			}
			in[b] = true
		case KindOut:
			if !in[b] {
				t.Errorf("event %d takes out bottle %d, which is not in the cabinet", e.ID, b)
			}
			delete(in, b)
		case KindUndo:
			u, found := byID[e.Undoes]
			if !found || u.Bottle.ID != b || u.UndoneBy != e.ID || in[b] != (u.Kind == KindIn) {
				t.Errorf("event %d undoes event %d wrongly: %+v", e.ID, e.Undoes, u)
			}
			if in[b] = u.Kind == KindOut; !in[b] {
				delete(in, b)
			}
		case KindEdit:
			if e.Before == nil { // a bottle that is out can be corrected too, from its page under Drukket
				t.Errorf("event %d edits bottle %d wrongly", e.ID, b)
			}
		default:
			t.Errorf("event %d has kind %q", e.ID, e.Kind)
		}
		moves := e.Kind == KindIn || e.Kind == KindOut
		if moves && e.UndoneBy == 0 && e.PhotoID != 0 {
			active[e.PhotoID]++
		}
		if e.CanUndo {
			undoable[b]++
			if !moves || e.UndoneBy != 0 || undoable[b] > 1 {
				t.Errorf("event %d must not be undoable", e.ID)
			}
		}
	}
	var replayed []int64
	for b := range in {
		replayed = append(replayed, b)
	}
	slices.Sort(replayed)
	if got := inCabinet(t, s); !slices.Equal(got, replayed) {
		t.Errorf("cabinet = %v, replay of the events gives %v", got, replayed)
	}

	// Every bottle in the cabinet stands on a shelf that the pages show.
	places, err := s.Places()
	ok(t, err)
	total := 0
	for _, p := range places {
		if p.Wine {
			total += p.Wines()
		}
	}
	if total != len(replayed) {
		t.Errorf("the places have %d bottles of wine, want %d", total, len(replayed))
	}

	for _, id := range ints(t, s, `SELECT id FROM photo ORDER BY id`) {
		p := getPhoto(t, s, id)
		if n := active[id]; n > 1 || (p.State == StateDone) != (n == 1) || (n == 1) != (p.Event != 0) {
			t.Errorf("photo %d is %s with %d active events (Event = %d)", id, p.State, n, p.Event)
		}
		if (p.State == StateQueued || p.State == StateReading) && p.Reading != nil {
			t.Errorf("photo %d is %s but has a reading", id, p.State)
		}
	}
}

// nineteen makes the table of the back labels what it was before version 20.
const nineteen = `DROP INDEX back_of_drink; ALTER TABLE back DROP COLUMN drink_id; ALTER TABLE back DROP COLUMN size; ALTER TABLE back DROP COLUMN age;
	ALTER TABLE back ALTER COLUMN bottle_id SET NOT NULL; PRAGMA user_version = 19;`

// Before version 20 only a wine had a back label. The photos and what was read stay, and a bottle that is not wine gets its own.
func TestBacksOfOldBottles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "v.db")
	s, err := Open(path)
	ok(t, err)
	_, bottle, _ := intake(t, s, 1, muga, 3)
	for seed := range 2 {
		_, err := s.AddBack(bottle, [32]byte{byte(seed)}, []byte("image"), []byte("thumb"))
		ok(t, err)
	}
	ok(t, s.FinishBack(1, label.Back{Vintage: 2020, Grapes: []string{"Tempranillo"}, Alcohol: 14}, "m", "raw"))
	rows := func(s *Store) (out string) {
		ok(t, s.db.QueryRow(`SELECT group_concat(concat_ws('|', id, bottle_id, hex(upload_hash), attempts, model, raw, coalesce(vintage, 'null'), grapes, alcohol, created_at, image, thumb), ';') FROM back`).Scan(&out))
		return out
	}
	before := rows(s)
	_, err = s.db.Exec(nineteen)
	ok(t, err)
	if _, err := s.db.Exec(`INSERT INTO back (upload_hash, created_at, image, thumb) VALUES ('', 0, '', '')`); err == nil {
		t.Fatal("this is not how it was before")
	}
	ok(t, s.Close())
	s, err = Open(path)
	ok(t, err)
	defer s.Close()
	if got := rows(s); got != before {
		t.Errorf("before %s\nafter %s", before, got)
	}
	if b, err := s.Back(1); err != nil || b.BottleID != bottle || b.DrinkID != 0 || b.Label.Size != 0 {
		t.Errorf("%+v, %v", b, err)
	}
	for _, bad := range []string{
		`INSERT INTO back (upload_hash, created_at, image, thumb) VALUES ('x', 0, '', '')`,                                            // of nothing
		`INSERT INTO back (bottle_id, upload_hash, created_at, image, thumb) SELECT 1, upload_hash, 0, '', '' FROM back WHERE id = 1`, // twice
		`DELETE FROM back`, `UPDATE back SET vintage = 1999 WHERE id = 1`,
	} {
		if _, err := s.db.Exec(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}

// Before version 18 every bottle under Annet had the size of a box. Only the boxes keep it.
func TestSizeOfOldBottles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "v.db")
	s, err := Open(path)
	ok(t, err)
	upload(t, s, In, 1)
	upload(t, s, In, 2)
	_, err = s.db.Exec(nineteen + `ALTER TABLE drink DROP COLUMN size; ALTER TABLE drink ADD COLUMN size INTEGER NOT NULL DEFAULT 300 CHECK (size > 0);
		INSERT INTO drink (photo_id, maker, name, kind, level, level_at) VALUES (1, 'Talisker', '', 'whisky', 3, 1);
		INSERT INTO drink (photo_id, maker, name, kind, level, level_at, size, price) VALUES (2, 'Concha y Toro', '', 'boxed wine', 3, 1, 500, 430);
		PRAGMA user_version = 17;`)
	ok(t, err)
	ok(t, s.Close())
	s, err = Open(path)
	ok(t, err)
	defer s.Close()
	list, err := s.Drinks()
	if ok(t, err); len(list) != 2 || list[0].Size != 0 || list[1].Size != 500 || list[1].Price != 430 {
		t.Errorf("%+v", list)
	}
}

// Before version 19 a size was a whole number. All that was said stays, and a half bottle can be said.
func TestSizeWithDecimals(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "v.db")
	s, err := Open(path)
	ok(t, err)
	for n := range 3 {
		upload(t, s, In, n+1)
	}
	_, err = s.db.Exec(nineteen + `ALTER TABLE drink DROP COLUMN size; ALTER TABLE drink ADD COLUMN size INTEGER CHECK (size > 0);
		INSERT INTO drink (photo_id, maker, name, kind, level, level_at, size) VALUES (1, 'Talisker', '', 'whisky', 3, 1, 70), (2, 'Linie', '', 'aquavit', 3, 1, null);
		INSERT INTO drink (photo_id, maker, name, kind, level, level_at, size, price) VALUES (3, 'Concha y Toro', '', 'boxed wine', 3, 1, 225, 299);
		PRAGMA user_version = 18;`)
	ok(t, err)
	ok(t, s.Close())
	s, err = Open(path)
	ok(t, err)
	defer s.Close()
	var kind string
	if ok(t, s.db.QueryRow(`SELECT type FROM pragma_table_info('drink') WHERE name = 'size'`).Scan(&kind)); kind != "REAL" {
		t.Error("the column is", kind)
	}
	sizes := func() map[string]float64 {
		list, err := s.Drinks()
		ok(t, err)
		out := map[string]float64{}
		for _, d := range list {
			out[d.Maker] = d.Size
			if d.Boxed() && d.PerBottle() != 100 { // 99.67
				t.Error("the price of a bottle:", d.PerBottle())
			}
		}
		return out
	}
	if got, want := sizes(), (map[string]float64{"Talisker": 70, "Linie": 0, "Concha y Toro": 225}); !maps.Equal(got, want) {
		t.Errorf("after the change %v, want %v", got, want)
	}
	ok(t, s.EditDrink(1, label.Drink{Maker: "Talisker", Kind: "whisky"}, 37.5))
	if got := sizes()["Talisker"]; got != 37.5 {
		t.Error(got)
	}
	for _, size := range []float64{-1, 2000.5, math.NaN(), math.Inf(1)} {
		if err := s.EditDrink(1, label.Drink{Maker: "Talisker", Kind: "whisky"}, size); !errors.Is(err, ErrInvalid) {
			t.Error(size, err)
		}
		if err := s.SetBox(3, 299, size, time.Time{}); !errors.Is(err, ErrInvalid) {
			t.Error("box", size, err)
		}
	}
}

func TestOpen(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "share", "vinskap")
	path := filepath.Join(dir, "vinskap.db")
	s, err := Open(path)
	ok(t, err)
	upload(t, s, In, 1)

	for file, want := range map[string]os.FileMode{dir: 0o700, path: 0o600, path + "-wal": 0o600, path + "-shm": 0o600} {
		info, err := os.Stat(file)
		ok(t, err)
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s has mode %o, want %o", file, got, want)
		}
	}
	for pragma, want := range map[string]string{"journal_mode": "wal", "synchronous": "2", "foreign_keys": "1", "user_version": "20"} {
		var got string
		ok(t, s.db.QueryRow(`PRAGMA `+pragma).Scan(&got))
		if got != want {
			t.Errorf("PRAGMA %s = %s, want %s", pragma, got, want)
		}
	}
	if n := s.db.Stats().MaxOpenConnections; n != 1 {
		t.Errorf("the pool allows %d connections, want 1", n)
	}
	if s.now == nil || s.find == nil || s.groupKey == nil {
		t.Error("the clock and the match functions must default to the real ones")
	}
	ok(t, s.Close())

	ok(t, os.Chmod(path, 0o644)) // as after a restore from a backup
	s, err = Open(path)
	ok(t, err)
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("a readable database keeps its mode after Open: %v, %v", info.Mode(), err)
	}
	if _, err := s.Photo(1); err != nil {
		t.Errorf("the photo is gone after a reopen: %v", err)
	}
	// A database from an older version gets the new tables and keeps its data.
	const eighteen = nineteen + `ALTER TABLE drink DROP COLUMN size; ALTER TABLE drink ADD COLUMN size INTEGER CHECK (size > 0); PRAGMA user_version = 18;`
	const seventeen = eighteen + `ALTER TABLE drink DROP COLUMN size; ALTER TABLE drink ADD COLUMN size INTEGER NOT NULL DEFAULT 300 CHECK (size > 0); PRAGMA user_version = 17;`
	const sixteen = seventeen + `ALTER TABLE wine_type DROP COLUMN said; PRAGMA user_version = 16;`
	const fifteen = sixteen + `DROP TABLE home; PRAGMA user_version = 15;`
	const fourteen = fifteen + `ALTER TABLE drink ADD COLUMN place TEXT NOT NULL DEFAULT ''; UPDATE drink SET place = coalesce((SELECT p.name FROM place p WHERE p.id = place_id), '');
		PRAGMA foreign_keys = OFF; ALTER TABLE drink DROP COLUMN place_id; DROP TABLE shelf; DROP TABLE place; PRAGMA foreign_keys = ON; PRAGMA user_version = 14;`
	const thirteen = fourteen + `ALTER TABLE drink DROP COLUMN opened; ALTER TABLE drink DROP COLUMN price; ALTER TABLE drink DROP COLUMN size; PRAGMA user_version = 13;`
	const twelve = thirteen + `DROP TABLE wish; PRAGMA user_version = 12;`
	const eleven = twelve + `ALTER TABLE bottle DROP COLUMN drink_from; ALTER TABLE bottle DROP COLUMN drink_to; PRAGMA user_version = 11;`
	const ten = eleven + `ALTER TABLE bottle DROP COLUMN keep; PRAGMA user_version = 10;`
	const nine = ten + `ALTER TABLE bottle DROP COLUMN price; PRAGMA user_version = 9;`
	const eight = nine + `DROP TABLE model_use; PRAGMA user_version = 8;`
	const six = eight + `DROP TABLE drink; DROP TABLE score; DROP TABLE tasting; PRAGMA user_version = 6;`
	const four = six + `DROP TABLE back; PRAGMA user_version = 4;`
	const three = four + `PRAGMA foreign_keys = OFF; DROP TRIGGER person_kept; ALTER TABLE event DROP COLUMN person_id;
		ALTER TABLE photo DROP COLUMN person_id; DROP TABLE person; PRAGMA foreign_keys = ON; PRAGMA user_version = 3;`
	// Each change makes a copy of the database as it was. This is what each copy must not have yet.
	newer := map[int]string{19: "drink_id", 16: "said", 15: "home", 14: "place_id", 13: "opened", 12: "wish", 11: "drink_to", 10: "keep", 9: "price", 8: "model_use", 4: "back", 3: "person", 2: "doubt", 1: "wine_type"}
	copies := func() (names []string) {
		t.Helper()
		files, err := filepath.Glob(path + ".version-*")
		ok(t, err)
		for _, f := range files {
			names = append(names, strings.TrimPrefix(f, path+".version-"))
		}
		slices.Sort(names)
		return names
	}
	ok(t, errors.Join(os.WriteFile(path+".version-old", nil, 0o600), os.WriteFile(path+"2.version-3", nil, 0o600))) // not made by the app
	last := ""
	for _, old := range []string{nineteen, seventeen, sixteen, fifteen, fourteen, thirteen, twelve, eleven, ten, nine, eight, four, three, three + `DROP TABLE doubt; PRAGMA user_version = 2`, three + `DROP TABLE doubt; DROP TABLE wine_type; PRAGMA user_version = 1`} {
		_, err = s.db.Exec(old)
		ok(t, err)
		var version int
		ok(t, s.db.QueryRow(`PRAGMA user_version`).Scan(&version))
		ok(t, s.Close())
		s, err = Open(path)
		ok(t, err)
		file := path + ".version-" + strconv.Itoa(version)
		before, err := sql.Open("sqlite", file)
		ok(t, err)
		var is, photos, there int
		ok(t, before.QueryRow(`SELECT (SELECT user_version FROM pragma_user_version), (SELECT count(*) FROM photo),
			(SELECT count(*) FROM sqlite_master WHERE name = ?1) + (SELECT count(*) FROM pragma_table_info('bottle') WHERE name = ?1)
			+ (SELECT count(*) FROM pragma_table_info('wine_type') WHERE name = ?1) + (SELECT count(*) FROM pragma_table_info('back') WHERE name = ?1) + (SELECT count(*) FROM pragma_table_info('drink') WHERE name = ?1 AND ?1 <> 'price')`, newer[version]).Scan(&is, &photos, &there))
		ok(t, before.Close())
		if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 || is != version || photos != 1 || there != 0 {
			t.Errorf("the copy of version %d: version %d, %d photos, %q there: %d, %v", version, is, photos, newer[version], there, err)
		}
		// This copy and the one before it stay, also when the numbers go down. So does what the app did not make.
		want := []string{strconv.Itoa(version), "old"}
		if last != "" {
			want = append(want, last)
		}
		slices.Sort(want)
		if got := copies(); !slices.Equal(got, want) {
			t.Errorf("the copies after a change from version %d: %q, want %q", version, got, want)
		}
		last = strconv.Itoa(version)
		ok(t, s.SetOrigin(muga, label.Origin{Kind: "red"}))
		if o, known, err := s.Origin(muga); err != nil || !known || o != (label.Origin{Kind: "red"}) { // the answer of the model, and not of a person
			t.Errorf("the type after the migration: %+v, %v", o, err)
		}
		ok(t, s.SetDoubt(1, []string{"Kalkstein"}))
		if _, err := s.TakeCall(1); err != nil {
			t.Error(err)
		}
		if _, err := s.Said(); err != nil {
			t.Error(err)
		}
		if _, _, err := s.Wishes(); err != nil {
			t.Error(err)
		}
		if _, err := s.Boxes(); err != nil {
			t.Error(err)
		}
		_, err = s.SetOwner("a@example.com")
		ok(t, err)
		if p, err := s.Photo(1); err != nil || !slices.Equal(p.Doubt, []string{"Kalkstein"}) {
			t.Errorf("the photo after the migration: %v, %v", p.Doubt, err)
		}
	}
	// Without a copy nothing is changed.
	_, err = s.db.Exec(eight)
	ok(t, err)
	ok(t, s.Close())
	ok(t, os.MkdirAll(path+".version-8/in-the-way", 0o700))
	if s, err := Open(path); err == nil {
		s.Close()
		t.Fatal("the database was changed without a copy")
	}
	if got := copies(); !slices.Equal(got, []string{"1", "2", "8", "old"}) {
		t.Errorf("a change that failed deleted a copy: %q", got)
	}
	if _, err := os.Stat(path + "2.version-3"); err != nil {
		t.Error("a file of another database:", err)
	}
	ok(t, os.RemoveAll(path+".version-8"))
	raw, err := sql.Open("sqlite", path)
	ok(t, err)
	var still int
	ok(t, errors.Join(raw.QueryRow(`PRAGMA user_version`).Scan(&still), raw.Close()))
	if still != 8 {
		t.Errorf("version %d after a copy that failed", still)
	}
	s, err = Open(path)
	ok(t, err)
	// What was done before people existed becomes the owner's, and the history is locked again afterwards.
	_, err = s.db.Exec(`INSERT INTO bottle (id, producer, wine, cuvee, region, shelf, in_cabinet) VALUES (1, 'Muga', '', '', '', 1, 1);
		INSERT INTO event (at, kind, bottle_id) VALUES (1, 'in', 1), (2, 'out', 1);` + six + `PRAGMA user_version = 5`)
	ok(t, err)
	ok(t, s.Close())
	s, err = Open(path)
	ok(t, err)
	var owned, orphans int
	ok(t, s.db.QueryRow(`SELECT count(*) FILTER (WHERE person_id = (SELECT id FROM person WHERE admin = 1)), count(*) FILTER (WHERE person_id IS NULL)
		FROM (SELECT person_id FROM event UNION ALL SELECT person_id FROM photo)`).Scan(&owned, &orphans))
	if owned < 2 || orphans != 0 {
		t.Errorf("after the migration %d rows are the owner's and %d are nobody's", owned, orphans)
	}
	if _, err := s.db.Exec(`UPDATE event SET person_id = NULL`); err == nil {
		t.Error("the history can be changed after the migration")
	}
	if list, err := s.Tastings(); err != nil || len(list) != 1 || list[0].Open || list[0].Bottle.Wine.Producer != "Muga" {
		t.Errorf("a bottle that was already out: %+v, %v", list, err)
	}
	// The shelves keep their numbers, and the places that were texts become rows. An empty bottle and a suggestion are there too.
	_, err = s.db.Exec(fourteen + `INSERT INTO photo (id, direction, upload_hash, state, created_at, image, thumb)
			SELECT column1, 'in', column1, 'done', 0, '', '' FROM (VALUES (101), (102), (103), (104), (105), (106));
		INSERT INTO bottle (id, producer, wine, cuvee, region, shelf, in_cabinet) VALUES (2, 'Muga', '', '', '', 12, 1), (3, 'Muga', '', '', '', 4, 1);
		INSERT INTO drink (photo_id, maker, name, kind, place, level, level_at) VALUES (101, 'A', '', 'gin', 'Fryseren', 3, 0), (102, 'B', '', 'gin', 'Barskapet', 2, 0),
			(103, 'C', '', 'gin', 'Fryseren', 0, 0), (104, 'D', '', 'gin', '', NULL, 0), (105, 'E', '', 'gin', 'vinskapet', 1, 0), (106, 'F', '', 'gin', 'Bod på Ås', 1, 0)`)
	ok(t, err)
	ok(t, s.Close())
	s, err = Open(path)
	ok(t, err)
	places, err := s.Places()
	ok(t, err)
	var got []string
	for _, p := range places {
		got = append(got, fmt.Sprintf("%s %t %t %d %d %d", p.Name, p.Wine, p.Other, p.Numbered(), p.Wines(), p.Drinks))
	}
	if want := []string{"Vinskapet true true 12 3 1", "Fryseren false true 0 0 1", "Barskapet false true 0 0 1", "Bod på Ås false true 0 0 1"}; !slices.Equal(got, want) {
		t.Errorf("the places after the migration: %q", got)
	}
	if a, b := getBottle(t, s, 2), getBottle(t, s, 3); a.Shelf != 12 || a.Where != "Bunn" || b.Shelf != 4 || b.Where != "Hylle 4" {
		t.Errorf("the bottles after the migration: %+v, %+v", a, b)
	}
	stand := ""
	for _, d := range must(s.Drinks()) {
		stand += d.Maker + d.Place + " "
	}
	if stand != "AFryseren BBarskapet CFryseren EVinskapet FBod på Ås " {
		t.Error("the other bottles after the migration:", stand)
	}
	if h, err := s.Home(); err != nil || h != (Home{Name: "Hjemme", Ready: true}) {
		t.Errorf("a cabinet that was in use is not asked where the bottles are: %+v, %v", h, err)
	}
	_, err = s.db.Exec(fmt.Sprint(`PRAGMA user_version = `, schemaVersion+1))
	ok(t, err)
	ok(t, s.Close())
	if s, err := Open(path); err == nil {
		s.Close()
		t.Error("Open accepted a database with a newer schema version")
	}
}

func TestShelves(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	photo, _ := read(t, s, In, 1, muga)
	_, bottle, _ := intake(t, s, 2, barolo, 12)
	for _, shelf := range []int{0, 13, -1} {
		before := dump(t, s)
		wantErr(t, s.SetShelf(photo, shelf), ErrInvalid)
		_, err := s.ConfirmIn(photo, muga, shelf)
		wantErr(t, err, ErrInvalid)
		wantErr(t, s.Edit(bottle, barolo, shelf), ErrInvalid)
		if dump(t, s) != before {
			t.Errorf("shelf %d changed the database", shelf)
		}
	}
}

// names lists the places as "Name: shelf=bottles ...", which is what the pages show.
func names(t testing.TB, s *Store) string {
	t.Helper()
	places, err := s.Places()
	ok(t, err)
	var out []string
	for _, p := range places {
		line := p.Name + ":"
		for _, shelf := range p.Shelves {
			line += fmt.Sprintf(" %s=%d", shelf.Name, shelf.Count)
		}
		out = append(out, line)
	}
	return strings.Join(out, "; ")
}

func TestPlaces(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	want := func(what, list string) {
		t.Helper()
		if got := names(t, s); got != list {
			t.Errorf("%s:\n got %s\nwant %s", what, got, list)
		}
		check(t, s)
	}
	save := func(id int64, name string, shelves int, named ...Shelf) int64 {
		t.Helper()
		id, err := s.SavePlace(Place{ID: id, Name: name, Wine: true, Shelves: named}, shelves)
		ok(t, err)
		return id
	}
	shelf := func(place int64, n int) int {
		t.Helper()
		for _, p := range must(s.Places()) {
			for _, shelf := range p.Shelves {
				if p.ID == place && shelf.N == n {
					return shelf.ID
				}
			}
		}
		t.Fatalf("place %d has no shelf %d", place, n)
		return 0
	}
	save(1, "Skapet", 2)
	want("ten shelves less", "Skapet: Hylle 1=0 Hylle 2=0")
	save(1, "Skapet", 12)
	if shelf(1, 12) != 12 || shelf(1, 3) != 3 {
		t.Error("a shelf that comes back has another number")
	}
	save(1, "Skapet", 2)
	cellar := save(0, " Kjelleren ", 0)
	want("a place without shelves needs no longer names", "Skapet: Hylle 1=0 Hylle 2=0; Kjelleren: Kjelleren=0")
	fridge := save(0, "Kjøleskapet", 2)
	want("two with shelves do", "Skapet: Skapet 1=0 Skapet 2=0; Kjelleren: Kjelleren=0; Kjøleskapet: Kjøleskapet 1=0 Kjøleskapet 2=0")
	door := shelf(fridge, 2)
	save(fridge, "Kjøleskapet", 2, Shelf{ID: door, Own: " Døra "}, Shelf{ID: 1, Own: "ours"})
	want("a shelf with a name, and not one of another place", "Skapet: Skapet 1=0 Skapet 2=0; Kjelleren: Kjelleren=0; Kjøleskapet: Kjøleskapet 1=0 Kjøleskapet, Døra=0")

	// What is occupied stays, and a refused change leaves everything as it was.
	_, bottle, in := intake(t, s, 1, muga, door)
	_, old, _ := intake(t, s, 2, barolo, shelf(cellar, 0))
	if last, err := s.LastPlace(); err != nil || last != cellar {
		t.Errorf("the last place is %d, %v", last, err)
	}
	before := dump(t, s)
	for name, tc := range map[string]struct {
		place   Place
		shelves int
		want    error
	}{
		"no name":            {Place{Name: " ", Wine: true}, 1, ErrInvalid},
		"long name":          {Place{Name: strings.Repeat("x", maxName+1), Wine: true}, 1, ErrInvalid},
		"name in use":        {Place{Name: "KJØLESKAPET", Wine: true}, 1, ErrInvalid},
		"renamed to another": {Place{ID: cellar, Name: "Skapet", Wine: true}, 0, ErrInvalid},
		"for nothing":        {Place{Name: "Bod"}, 1, ErrInvalid},
		"fewer than none":    {Place{Name: "Bod", Wine: true}, -1, ErrInvalid},
		"too many":           {Place{Name: "Bod", Wine: true}, maxShelves + 1, ErrInvalid},
		"long shelf":         {Place{ID: fridge, Name: "Ny", Wine: true, Shelves: []Shelf{{ID: door, Own: strings.Repeat("x", maxShelfName+1)}}}, 2, ErrInvalid},
		"unknown":            {Place{ID: 99, Name: "Bod", Wine: true}, 1, ErrNotFound},
		"bottle on a shelf":  {Place{ID: fridge, Name: "Ny", Wine: true}, 1, ErrOccupied},
		"wine in it":         {Place{ID: fridge, Name: "Ny", Other: true}, 2, ErrOccupied},
	} {
		if _, err := s.SavePlace(tc.place, tc.shelves); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
	wantErr(t, s.RemovePlace(fridge), ErrOccupied)
	wantErr(t, s.RemovePlace(99), ErrNotFound)
	if dump(t, s) != before {
		t.Error("a refused change of a place changed the database")
	}

	// A place that gets shelves keeps what stood there without one, until it is moved.
	save(cellar, "Kjelleren", 1)
	want("shelves for the cellar", "Skapet: Skapet 1=0 Skapet 2=0; Kjelleren: Kjelleren=1 Kjelleren 1=0; Kjøleskapet: Kjøleskapet 1=0 Kjøleskapet, Døra=1")
	ok(t, s.Edit(old, barolo, shelf(cellar, 1)))
	want("the bottle moved", "Skapet: Skapet 1=0 Skapet 2=0; Kjelleren: Kjelleren 1=1; Kjøleskapet: Kjøleskapet 1=0 Kjøleskapet, Døra=1")

	// Taken out, the shelf and then the place removed: no bottle can go there, the history still names it, and undo brings it back.
	out, err := s.RemoveBottle(bottle)
	ok(t, err)
	save(fridge, "Kjøleskapet", 1)
	ok(t, s.RemovePlace(fridge))
	want("the fridge is gone", "Skapet: Skapet 1=0 Skapet 2=0; Kjelleren: Kjelleren 1=1")
	if e := getEvent(t, s, out); e.Bottle.Where != "Kjøleskapet, Døra" {
		t.Errorf("the history calls it %q", e.Bottle.Where)
	}
	photo, _ := read(t, s, In, 3, muga18)
	wantErr(t, s.SetShelf(photo, door), ErrInvalid)
	_, err = s.ConfirmIn(photo, muga18, door)
	wantErr(t, err, ErrInvalid)
	wantErr(t, s.Edit(old, barolo, door), ErrInvalid)
	ok(t, s.RemovePlace(1))
	wantErr(t, s.RemovePlace(cellar), ErrOccupied)
	_, err = s.Undo(out)
	ok(t, err)
	want("undo brings the shelf back", "Kjelleren: Kjelleren 1=1; Kjøleskapet: Kjøleskapet 1=0 Kjøleskapet, Døra=1")

	// So does one more of a bottle that is out.
	_, err = s.RemoveBottle(bottle)
	ok(t, err)
	ok(t, s.RemovePlace(fridge))
	_, err = s.AddAnother(in, "token")
	ok(t, err)
	want("one more brings it back too", "Kjelleren: Kjelleren 1=1; Kjøleskapet: Kjøleskapet 1=0 Kjøleskapet, Døra=1")

	// Its name was taken in the meantime, and it had been turned into one for other bottles.
	out, err = s.RemoveBottle(inCabinet(t, s)[1])
	ok(t, err)
	_, err = s.SavePlace(Place{ID: fridge, Name: "Kjøleskapet", Other: true}, 2)
	ok(t, err)
	wantErr(t, s.SetShelf(photo, door), ErrInvalid) // the shelf is there, but not for wine
	ok(t, s.RemovePlace(fridge))
	_, err = s.ConfirmIn(photo, muga18, door) // the shelf was never removed, only its place
	wantErr(t, err, ErrInvalid)
	save(0, "kjøleskapet", 0)
	_, err = s.Undo(out)
	ok(t, err)
	want("two fridges", "Kjelleren: Kjelleren 1=1; Kjøleskapet 2: Kjøleskapet 2 1=0 Kjøleskapet 2, Døra=1; kjøleskapet: kjøleskapet=0")

	// The last place for wine stays, also when it is empty.
	alone, _ := open(t)
	wantErr(t, alone.RemovePlace(1), ErrOccupied)
	_, err = alone.SavePlace(Place{ID: 1, Name: "Vinskapet", Other: true}, 12)
	wantErr(t, err, ErrOccupied)

	// Bottles that are not wine hold on to their place too, and an empty one brings it back when it was not empty.
	gin := upload(t, alone, In, 1)
	ok(t, alone.SuggestDrink(gin, label.Drink{Maker: "Vidda", Kind: "gin"}))
	claim(t, alone, gin)
	_, err = alone.Finish(gin, muga, "m", "{}")
	ok(t, err)
	ok(t, alone.PlaceDrink(1, "Bod"))
	bod := must(alone.Places())[1]
	if bod.Name != "Bod" || bod.Wine || !bod.Other || bod.Drinks != 1 {
		t.Errorf("a new name makes a place: %+v", bod)
	}
	wantErr(t, alone.RemovePlace(bod.ID), ErrOccupied)
	_, err = alone.SavePlace(Place{ID: bod.ID, Name: "Bod", Wine: true}, 0)
	wantErr(t, err, ErrOccupied)
	_, err = alone.SavePlace(Place{ID: bod.ID, Name: "Boden", Other: true}, 0)
	ok(t, err)
	ok(t, alone.SetLevel(1, 0))
	ok(t, alone.RemovePlace(bod.ID))
	if d, err := alone.Drink(1); err != nil || d.Place != "Boden" {
		t.Errorf("the empty bottle stood in %q, %v", d.Place, err)
	}
	ok(t, alone.SetLevel(1, 1))
	if list := must(alone.Places()); len(list) != 2 || list[1].Drinks != 1 {
		t.Errorf("not empty after all: %+v", list)
	}
	ok(t, alone.PlaceDrink(1, "VINSKAPET"))
	if list := must(alone.Places()); len(list) != 2 || !list[0].Wine || !list[0].Other || list[0].Drinks != 1 {
		t.Errorf("a gin in the wine cabinet: %+v", list)
	}
}

func TestAddPhoto(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	hash, image, thumb := img(1)

	first, created, err := s.AddPhoto(In, hash, image, thumb)
	ok(t, err)
	if !created {
		t.Error("the first upload was not reported as new")
	}
	again, created, err := s.AddPhoto(In, hash, []byte("other bytes"), thumb)
	ok(t, err)
	if again != first || created {
		t.Errorf("the same upload again gave photo %d (new %v), want photo %d", again, created, first)
	}
	out, created, err := s.AddPhoto(Out, hash, image, thumb)
	ok(t, err)
	if out == first || !created {
		t.Error("the same upload in the other direction must be a new photo")
	}
	if n := ints(t, s, `SELECT count(*) FROM photo`)[0]; n != 2 {
		t.Errorf("%d photos stored, want 2", n)
	}

	if p := getPhoto(t, s, first); p.State != StateQueued || p.Direction != In || !p.CreatedAt.Equal(t0) || p.Reading != nil || p.Event != 0 {
		t.Errorf("new photo = %+v", p)
	}
	if got, err := s.Image(first); err != nil || string(got) != string(image) {
		t.Errorf("Image = %q, %v", got, err)
	}
	if got, err := s.Thumb(first); err != nil || string(got) != string(thumb) {
		t.Errorf("Thumb = %q, %v", got, err)
	}
	_, err = s.Image(99)
	wantErr(t, err, ErrNotFound)
	_, err = s.Thumb(99)
	wantErr(t, err, ErrNotFound)
	_, err = s.Photo(99)
	wantErr(t, err, ErrNotFound)

	huge := make([]byte, maxImage+1)
	for name, add := range map[string]func() (int64, bool, error){
		"direction":   func() (int64, bool, error) { return s.AddPhoto("sideways", hash, image, thumb) },
		"empty image": func() (int64, bool, error) { return s.AddPhoto(In, hash, nil, thumb) },
		"empty thumb": func() (int64, bool, error) { return s.AddPhoto(In, hash, image, nil) },
		"huge image":  func() (int64, bool, error) { return s.AddPhoto(In, sha256.Sum256(huge), huge, thumb) },
		"huge thumb":  func() (int64, bool, error) { return s.AddPhoto(In, sha256.Sum256(huge), image, huge) },
	} {
		if _, _, err := add(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error = %v, want ErrInvalid", name, err)
		}
	}
}

// photoIn drives a new photo to a named state through the public API.
// It also returns a bottle that is in the cabinet, for the photo to remove.
func photoIn(t testing.TB, s *Store, d Direction, state string) (photo, bottle int64) {
	t.Helper()
	_, bottle, _ = intake(t, s, 100, muga, 3)
	photo = upload(t, s, d, 1)
	name, unread := strings.CutSuffix(state, "-unread")
	if name == "queued" {
		return photo, bottle
	}
	claim(t, s, photo)
	if name == "reading" {
		return photo, bottle
	}
	if unread {
		ok(t, s.Fail(photo))
		for range 2 {
			claim(t, s, photo)
			ok(t, s.Fail(photo))
		}
	} else {
		_, err := s.Finish(photo, cynanque, "fake-model", "{}") // matches nothing in the cabinet
		ok(t, err)
	}
	var err error
	switch {
	case name == "discarded":
		err = s.Discard(photo)
	case name == "done" && d == In:
		_, err = s.ConfirmIn(photo, cynanque, 4)
	case name == "done":
		_, err = s.RemoveByPhoto(photo, bottle)
	}
	ok(t, err)
	return photo, bottle
}

func TestPhotosPerDay(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	_, bottle, _ := intake(t, s, 1, muga, 3)
	fill := func(n int) {
		t.Helper()
		_, err := s.db.Exec(`WITH RECURSIVE i (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM i WHERE n < ?)
			INSERT INTO photo (direction, upload_hash, image, thumb, state, created_at) SELECT 'in', randomblob(32), x'00', x'00', 'discarded', ? FROM i`,
			n, s.now().UnixMilli())
		ok(t, err)
	}
	fill(PhotosPerDay - 3) // with the bottle, two are left
	_, err := s.AddBack(bottle, [32]byte{1}, []byte("image"), []byte("thumb"))
	ok(t, err)
	hash, image, thumb := img(2)
	last, _, err := s.AddPhoto(In, hash, image, thumb)
	ok(t, err)

	other, image, thumb := img(3)
	_, _, err = s.AddPhoto(Out, other, image, thumb)
	wantErr(t, err, ErrFull)
	_, _, err = s.AddTasting(other, image, thumb, time.Time{})
	wantErr(t, err, ErrFull)
	_, err = s.AddBack(bottle, [32]byte{2}, []byte("image"), []byte("thumb"))
	wantErr(t, err, ErrFull)
	if again, _, err := s.AddPhoto(In, hash, image, thumb); again != last || err != nil {
		t.Error("a photo that is there already:", again, err)
	}
	if n := ints(t, s, `SELECT count(*) FROM photo`)[0] + ints(t, s, `SELECT count(*) FROM back`)[0]; n != PhotosPerDay {
		t.Errorf("%d photos, want %d", n, PhotosPerDay)
	}

	tomorrow := s.now().AddDate(0, 0, 1)
	s.now = func() time.Time { return tomorrow }
	_, _, err = s.AddPhoto(Out, other, image, thumb)
	ok(t, err)
}

func TestPhotoTransitions(t *testing.T) {
	t.Parallel()
	ops := map[string]func(s *Store, photo, bottle int64) error{
		"ClaimNext": func(s *Store, photo, _ int64) error {
			job, found, err := s.ClaimNext()
			if err == nil && (!found || job.ID != photo) {
				return ErrConflict
			}
			return err
		},
		"Release": func(s *Store, photo, _ int64) error { return s.Release(photo) },
		"Fail":    func(s *Store, photo, _ int64) error { return s.Fail(photo) },
		"Finish": func(s *Store, photo, _ int64) error {
			_, err := s.Finish(photo, cynanque, "fake-model", "{}")
			return err
		},
		"SetShelf":  func(s *Store, photo, _ int64) error { return s.SetShelf(photo, 5) },
		"Discard":   func(s *Store, photo, _ int64) error { return s.Discard(photo) },
		"Restore":   func(s *Store, photo, _ int64) error { return s.Restore(photo) },
		"ReadAgain": func(s *Store, photo, _ int64) error { return s.ReadAgain(photo) },
		"ConfirmIn": func(s *Store, photo, _ int64) error {
			_, err := s.ConfirmIn(photo, cynanque, 5)
			return err
		},
		"RemoveByPhoto": func(s *Store, photo, bottle int64) error {
			_, err := s.RemoveByPhoto(photo, bottle)
			return err
		},
	}
	// Every combination that is not listed here must be refused and must change nothing.
	allowed := map[string]State{
		"in queued ClaimNext": StateReading, "in queued SetShelf": StateQueued, "in queued Discard": StateDiscarded,
		"in queued ConfirmIn": StateDone, "in reading ConfirmIn": StateDone, // the name was typed
		"in reading ClaimNext": StateReading, "in reading Release": StateQueued, "in reading Fail": StateQueued,
		"in reading Finish": StateReady, "in reading SetShelf": StateReading, "in reading Discard": StateDiscarded,
		"in ready SetShelf": StateReady, "in ready Discard": StateDiscarded, "in ready ConfirmIn": StateDone,
		"in ready-unread SetShelf": StateReady, "in ready-unread Discard": StateDiscarded,
		"in ready-unread ConfirmIn": StateDone, "in ready-unread ReadAgain": StateQueued,
		"in discarded Restore": StateReady, "in discarded-unread Restore": StateQueued,

		"out queued ClaimNext": StateReading, "out queued Discard": StateDiscarded,
		"out reading ClaimNext": StateReading, "out reading Release": StateQueued, "out reading Fail": StateQueued,
		"out reading Finish": StateReady, "out reading Discard": StateDiscarded,
		"out ready Discard": StateDiscarded, "out ready RemoveByPhoto": StateDone,
		"out ready-unread Discard": StateDiscarded, "out ready-unread RemoveByPhoto": StateDone,
		"out ready-unread ReadAgain": StateQueued,
		"out discarded Restore":      StateReady, "out discarded-unread Restore": StateQueued,
	}
	used := map[string]bool{}
	for _, d := range []Direction{In, Out} {
		for _, from := range []string{"queued", "reading", "ready", "ready-unread", "done", "discarded", "discarded-unread"} {
			for op, run := range ops {
				name := fmt.Sprintf("%s %s %s", d, from, op)
				to, allow := allowed[name]
				used[name] = true
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					s, _ := open(t)
					photo, bottle := photoIn(t, s, d, from)
					before := dump(t, s)
					err := run(s, photo, bottle)
					if allow {
						ok(t, err)
						if got := getPhoto(t, s, photo).State; got != to {
							t.Errorf("state = %s, want %s", got, to)
						}
					} else {
						want := ErrConflict
						if d == Out && op == "ConfirmIn" || d == In && op == "RemoveByPhoto" {
							want = ErrInvalid
						}
						wantErr(t, err, want)
						if dump(t, s) != before {
							t.Error("a refused action changed the database")
						}
					}
					check(t, s)
				})
			}
		}
	}
	for name := range allowed {
		if !used[name] {
			t.Errorf("the table names %q, which no case covers", name)
		}
	}

	t.Run("unknown photo", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		_, bottle := photoIn(t, s, In, "done")
		before := dump(t, s)
		for op, run := range ops {
			if op == "ClaimNext" {
				continue
			}
			if err := run(s, 999, bottle); !errors.Is(err, ErrNotFound) {
				t.Errorf("%s: error = %v, want ErrNotFound", op, err)
			}
		}
		if dump(t, s) != before {
			t.Error("an action on an unknown photo changed the database")
		}
	})
}

func TestQueue(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	if _, found, err := s.ClaimNext(); err != nil || found {
		t.Fatalf("ClaimNext on an empty queue = %v, %v", found, err)
	}
	a, b, c := upload(t, s, In, 1), upload(t, s, Out, 2), upload(t, s, In, 3)
	ok(t, s.SetShelf(c, 7))

	job, found, err := s.ClaimNext()
	ok(t, err)
	if _, image, _ := img(1); !found || job.ID != a || string(job.Image) != string(image) {
		t.Fatalf("first job = photo %d, image %q", job.ID, job.Image)
	}
	if n, err := s.QueuedCount(); err != nil || n != 3 {
		t.Errorf("QueuedCount = %d, %v, want 3: a photo that is being read still waits for the model", n, err)
	}

	// A leftover in reading, as after a crash in the middle of a model call, comes back first and costs no attempt.
	claim(t, s, a)
	if p := getPhoto(t, s, a); p.Attempts != 0 || p.State != StateReading {
		t.Errorf("after a second claim: %+v", p)
	}
	ok(t, s.Release(a))
	if p := getPhoto(t, s, a); p.Attempts != 0 || p.State != StateQueued {
		t.Errorf("after Release: %+v", p)
	}

	// Two bad answers send the photo back, the third gives up without a reading.
	for attempt := 1; attempt <= 3; attempt++ {
		claim(t, s, a)
		ok(t, s.Fail(a))
		want := StateQueued
		if attempt == 3 {
			want = StateReady
		}
		if p := getPhoto(t, s, a); p.Attempts != attempt || p.State != want || p.Reading != nil {
			t.Fatalf("after bad answer %d: %+v", attempt, p)
		}
	}
	claim(t, s, b)
	_, err = s.Finish(b, cynanque, "fake-model", "{}")
	ok(t, err)
	claim(t, s, c)
	if p := getPhoto(t, s, c); p.Shelf != 7 {
		t.Errorf("the shelf chosen while queued is %d, want 7", p.Shelf)
	}

	// "Les på nytt" starts the count again and joins the queue.
	ok(t, s.ReadAgain(a))
	if p := getPhoto(t, s, a); p.Attempts != 0 || p.State != StateQueued {
		t.Errorf("after ReadAgain: %+v", p)
	}
	claim(t, s, a) // c was still reading and went back, but a was uploaded first
	_, err = s.Finish(a, muga, "fake-model", "{}")
	ok(t, err)
	claim(t, s, c)
	ok(t, s.Discard(c))
	if _, found, err := s.ClaimNext(); err != nil || found {
		t.Errorf("ClaimNext handed out a discarded photo: %v, %v", found, err)
	}

	waiting, err := s.Waiting()
	ok(t, err)
	if len(waiting) != 2 || waiting[0].ID != a || waiting[1].ID != b || waiting[0].Reading == nil {
		t.Errorf("Waiting = %+v, want photos %d and %d", waiting, a, b)
	}
	discarded, err := s.Discarded()
	ok(t, err)
	if len(discarded) != 1 || discarded[0].ID != c {
		t.Errorf("Discarded = %+v, want photo %d", discarded, c)
	}
	if n, err := s.QueuedCount(); err != nil || n != 0 {
		t.Errorf("QueuedCount = %d, %v, want 0", n, err)
	}
	check(t, s)
}

func TestFinishStoresOneCleanReading(t *testing.T) {
	t.Parallel()
	s, c := open(t)
	photo := upload(t, s, In, 1)
	claim(t, s, photo)
	c.add(3 * time.Second)

	long := strings.Repeat("é", 300)
	raw := "a" + strings.Repeat("é", 5000) // 10001 bytes, and byte 8192 is in the middle of a letter
	_, err := s.Finish(photo, label.Reading{
		Producer: "  Mas\tde\x00 Cynanque \n",
		Wine:     long,
		Cuvee:    "\xffPlein\u0085Grès\x1b",
		Region:   " \r\n ",
		Vintage:  2027,
	}, " qwen3\x07-vl ", raw)
	ok(t, err)

	r := getPhoto(t, s, photo).Reading
	if r == nil {
		t.Fatal("no reading stored")
	}
	want := label.Reading{Producer: "Mas de Cynanque", Wine: strings.Repeat("é", 200), Cuvee: "Plein Grès"}
	if r.Wine != want {
		t.Errorf("reading = %+v, want %+v", r.Wine, want)
	}
	if r.Model != "qwen3 -vl" || !r.At.Equal(t0.Add(3*time.Second)) {
		t.Errorf("model = %q at %v", r.Model, r.At)
	}
	if len(r.Raw) != 8191 || !utf8.ValidString(r.Raw) || !strings.HasPrefix(raw, r.Raw) {
		t.Errorf("raw has %d bytes (valid %v), want the first 8191 bytes of the answer", len(r.Raw), utf8.ValidString(r.Raw))
	}

	// A vintage is kept from 1900 up to this year, anything else is "not read".
	for vintage, want := range map[int]int{1899: 0, 1900: 1900, 2026: 2026, -5: 0} {
		id, _ := read(t, s, In, 100+vintage, label.Reading{Producer: "Muga", Vintage: vintage})
		if got := getPhoto(t, s, id).Reading.Wine.Vintage; got != want {
			t.Errorf("vintage %d stored as %d, want %d", vintage, got, want)
		}
	}

	// A vintage repeated in the name is dropped, another year is part of the name.
	id, _ := read(t, s, In, 50, label.Reading{Producer: "Lagunilla", Wine: "Gran Reserva 2018", Cuvee: "2018", Vintage: 2018})
	if got := getPhoto(t, s, id).Reading.Wine; got.Wine != "Gran Reserva" || got.Cuvee != "" {
		t.Errorf("the vintage is still in the name: %+v", got)
	}
	id, _ = read(t, s, In, 51, label.Reading{Producer: "Torres", Wine: "1870", Vintage: 2018})
	if got := getPhoto(t, s, id).Reading.Wine; got.Wine != "1870" {
		t.Errorf("a year in the name is gone: %+v", got)
	}

	// A second answer for the same photo is dropped.
	before := dump(t, s)
	_, err = s.Finish(photo, muga, "other-model", "{}")
	wantErr(t, err, ErrConflict)
	if dump(t, s) != before {
		t.Error("a second Finish changed the database")
	}
	_, err = s.db.Exec(`UPDATE reading SET producer = 'x'`)
	if err == nil {
		t.Error("a stored reading could be edited")
	}
	_, err = s.db.Exec(`DELETE FROM reading`)
	if err == nil {
		t.Error("a stored reading could be deleted")
	}
}

func TestDiscardWhileReadingDropsLateResult(t *testing.T) {
	t.Parallel()
	for _, d := range []Direction{In, Out} {
		t.Run(string(d), func(t *testing.T) {
			t.Parallel()
			s, _ := open(t)
			_, bottle, _ := intake(t, s, 100, muga, 3)
			photo := upload(t, s, d, 1)
			claim(t, s, photo)
			ok(t, s.Discard(photo))

			before := dump(t, s)
			event, err := s.Finish(photo, muga, "fake-model", "{}")
			wantErr(t, err, ErrConflict)
			wantErr(t, s.Fail(photo), ErrConflict)
			wantErr(t, s.Release(photo), ErrConflict)
			if event != 0 || dump(t, s) != before {
				t.Fatal("a late result for a discarded photo changed the database")
			}
			wantCabinet(t, s, bottle)

			// The photo is kept, and after "Hent tilbake" it is read once.
			ok(t, s.Restore(photo))
			if p := getPhoto(t, s, photo); p.State != StateQueued || p.Reading != nil {
				t.Fatalf("restored photo = %+v", p)
			}
			claim(t, s, photo)
			_, err = s.Finish(photo, cynanque, "fake-model", "{}")
			ok(t, err)
			ok(t, s.Discard(photo))
			ok(t, s.Restore(photo))
			if p := getPhoto(t, s, photo); p.State != StateReady || p.Reading == nil {
				t.Errorf("a restored photo with a reading = %+v, want ready", p)
			}
			check(t, s)
		})
	}
}

func TestAutomaticRemovalRules(t *testing.T) {
	t.Parallel()
	type env struct {
		s      *Store
		c      *clock
		bottle int64 // the Muga 2019 on shelf 3
	}
	cases := []struct {
		name    string
		before  func(t *testing.T, e env) // before the out photo is uploaded
		during  func(t *testing.T, e env) // while the model reads the out photo
		wait    time.Duration             // from the upload to the reading
		removed bool
	}{
		{name: "certain", wait: time.Second, removed: true},

		{name: "rule 6: read 30 s after the upload", wait: 30 * time.Second, removed: true},
		{name: "rule 6: read later than 30 s after the upload", wait: 30*time.Second + time.Millisecond},
		{name: "rule 6: the clock went backwards", wait: -time.Second},

		{name: "rule 7: the same wine was taken out 10 minutes ago", before: func(t *testing.T, e env) {
			_, twin, _ := intake(t, e.s, 2, muga, 3)
			_, err := e.s.RemoveBottle(twin)
			ok(t, err)
			e.c.add(10*time.Minute - time.Second)
		}, wait: time.Second},
		{name: "rule 7: the same wine was taken out more than 10 minutes ago", before: func(t *testing.T, e env) {
			_, twin, _ := intake(t, e.s, 2, muga, 3)
			_, err := e.s.RemoveBottle(twin)
			ok(t, err)
			e.c.add(10 * time.Minute)
		}, wait: time.Second, removed: true},
		{name: "rule 7: the removal was undone", before: func(t *testing.T, e env) {
			out, err := e.s.RemoveBottle(e.bottle)
			ok(t, err)
			_, err = e.s.Undo(out)
			ok(t, err)
		}, wait: time.Second, removed: true},
		{name: "rule 7: another wine was taken out", before: func(t *testing.T, e env) {
			_, other, _ := intake(t, e.s, 2, barolo, 3)
			_, err := e.s.RemoveBottle(other)
			ok(t, err)
		}, wait: time.Second, removed: true},
		{name: "rule 7: the same wine under an edited name was taken out", before: func(t *testing.T, e env) {
			_, twin, _ := intake(t, e.s, 2, barolo, 3)
			ok(t, e.s.Edit(twin, muga, 3))
			_, err := e.s.RemoveBottle(twin)
			ok(t, err)
		}, wait: time.Second},

		{name: "rule 7: a wine that the reading may also be was taken out", before: func(t *testing.T, e env) {
			_, other, _ := intake(t, e.s, 2, muga18, 3)
			_, err := e.s.RemoveBottle(other)
			ok(t, err)
		}, wait: time.Second},

		{name: "rule 8: an intake photo is queued", during: func(t *testing.T, e env) {
			upload(t, e.s, In, 2)
		}, wait: time.Second},
		{name: "rule 8: an intake photo is being read", during: func(t *testing.T, e env) {
			// One worker never reads two photos at once, so this state is forced.
			_, err := e.s.db.Exec(`UPDATE photo SET state = 'reading' WHERE id = ?`, upload(t, e.s, In, 2))
			ok(t, err)
		}, wait: time.Second},
		{name: "rule 8: an intake photo waits for confirmation", before: func(t *testing.T, e env) {
			read(t, e.s, In, 2, barolo)
		}, wait: time.Second},
		{name: "rule 8: the intake photo was discarded", before: func(t *testing.T, e env) {
			photo, _ := read(t, e.s, In, 2, barolo)
			ok(t, e.s.Discard(photo))
		}, wait: time.Second, removed: true},
		{name: "rule 8: another out photo waits", before: func(t *testing.T, e env) {
			read(t, e.s, Out, 2, cynanque)
		}, wait: time.Second, removed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, c := open(t)
			_, bottle, _ := intake(t, s, 1, muga, 3)
			e := env{s, c, bottle}
			if tc.before != nil {
				tc.before(t, e)
			}
			had := inCabinet(t, s)
			photo := upload(t, s, Out, 50)
			claim(t, s, photo)
			if tc.during != nil {
				tc.during(t, e)
			}
			c.add(tc.wait)
			event, err := s.Finish(photo, muga, "fake-model", "{}")
			ok(t, err)

			p := getPhoto(t, s, photo)
			if p.Reading == nil {
				t.Fatal("the reading must be stored whether or not a bottle is removed")
			}
			if !tc.removed {
				if event != 0 || p.State != StateReady || p.Event != 0 || !slices.Equal(inCabinet(t, s), had) {
					t.Fatalf("a bottle was removed: event %d, photo %+v", event, p)
				}
				candidates, err := s.Candidates(photo)
				ok(t, err)
				if len(candidates) != 1 {
					t.Errorf("Candidates = %+v, want the one group as a list", candidates)
				}
				return
			}
			ev := getEvent(t, s, event)
			if p.State != StateDone || p.Event != event || ev.Kind != KindOut || !ev.Auto || ev.PhotoID != photo || ev.Bottle.ID != bottle {
				t.Fatalf("automatic removal: photo %+v, event %+v", p, ev)
			}
			if got := inCabinet(t, s); len(got) != len(had)-1 || slices.Contains(got, bottle) {
				t.Errorf("cabinet = %v, want %v without bottle %d", got, had, bottle)
			}
			check(t, s)
		})
	}

	// The only way to a second reading for a photo that already removed a bottle: the model gave up, the owner
	// picked the bottle, undid that, and asked for a new reading.
	t.Run("rule 9: a photo whose removal was undone", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		photo, bottle := photoIn(t, s, Out, "ready-unread") // the cabinet holds one Muga 2019
		out, err := s.RemoveByPhoto(photo, bottle)
		ok(t, err)
		_, err = s.Undo(out)
		ok(t, err)
		ok(t, s.ReadAgain(photo))
		claim(t, s, photo)
		event, err := s.Finish(photo, muga, "fake-model", "{}")
		ok(t, err)
		if p := getPhoto(t, s, photo); event != 0 || p.State != StateReady || !p.NoAuto {
			t.Fatalf("event %d, photo %+v", event, p)
		}
		wantCabinet(t, s, bottle)
	})
}

func TestFinishDistrustsTheMatcher(t *testing.T) {
	t.Parallel()
	results := map[string]func(cabinet []match.Bottle) match.Result{
		"a list": func(cabinet []match.Bottle) match.Result {
			return match.Result{Candidates: []match.Candidate{{BottleIDs: []int64{cabinet[0].ID}}}}
		},
		"certain with two groups": func(cabinet []match.Bottle) match.Result {
			return match.Result{Certain: true, Candidates: []match.Candidate{{BottleIDs: []int64{cabinet[0].ID}}, {BottleIDs: []int64{cabinet[1].ID}}}}
		},
		"certain with an empty group": func([]match.Bottle) match.Result {
			return match.Result{Certain: true, Candidates: []match.Candidate{{}}}
		},
		"certain without candidates": func([]match.Bottle) match.Result { return match.Result{Certain: true} },
		"certain with a bottle that is not in the cabinet": func([]match.Bottle) match.Result {
			return match.Result{Certain: true, Candidates: []match.Candidate{{BottleIDs: []int64{3}}}}
		},
		"certain with an unknown bottle": func([]match.Bottle) match.Result {
			return match.Result{Certain: true, Candidates: []match.Candidate{{BottleIDs: []int64{999}}}}
		},
	}
	for name, result := range results {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, c := open(t)
			intake(t, s, 1, muga, 3)
			intake(t, s, 2, barolo, 4)
			_, gone, _ := intake(t, s, 3, cynanque, 5)
			_, err := s.RemoveBottle(gone)
			ok(t, err)
			c.add(time.Hour)
			s.find = func(_ label.Reading, cabinet []match.Bottle) match.Result { return result(cabinet) }

			photo := upload(t, s, Out, 50)
			claim(t, s, photo)
			event, err := s.Finish(photo, muga, "fake-model", "{}")
			ok(t, err)
			if p := getPhoto(t, s, photo); event != 0 || p.State != StateReady || p.Reading == nil {
				t.Errorf("event %d, photo %+v", event, p)
			}
			wantCabinet(t, s, 1, 2)
			candidates, err := s.Candidates(photo)
			ok(t, err)
			for _, cand := range candidates {
				if !cand.Bottle.InCabinet || cand.Count < 1 {
					t.Errorf("Candidates offers %+v", cand)
				}
			}
			check(t, s)
		})
	}
}

func TestConfirmIn(t *testing.T) {
	t.Parallel()
	s, c := open(t)
	photo, _ := read(t, s, In, 1, label.Reading{Producer: "Mas de Cymarque", Wine: "Plein Grès", Region: "Languedoc"})
	c.add(time.Minute)

	before := dump(t, s)
	for name, w := range map[string]label.Reading{
		"no name":        {Region: "Rioja", Vintage: 2019},
		"blank name":     {Producer: " \t", Wine: "\x00"},
		"old vintage":    {Producer: "Muga", Vintage: 1899},
		"future vintage": {Producer: "Muga", Vintage: 2027},
	} {
		if _, err := s.ConfirmIn(photo, w, 3); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error = %v, want ErrInvalid", name, err)
		}
	}
	if dump(t, s) != before {
		t.Fatal("refused input changed the database")
	}

	event, err := s.ConfirmIn(photo, label.Reading{Producer: " Mas de\nCynanque ", Wine: "Plein Grès" + strings.Repeat("x", 300)}, 12)
	ok(t, err)
	e := getEvent(t, s, event)
	wantWine := label.Reading{Producer: "Mas de Cynanque", Wine: ("Plein Grès" + strings.Repeat("x", 300))[:201]} // 200 characters, è is two bytes
	if e.Kind != KindIn || e.PhotoID != photo || e.Auto || !e.At.Equal(t0.Add(time.Minute)) || !e.CanUndo {
		t.Errorf("event = %+v", e)
	}
	b := getBottle(t, s, e.Bottle.ID)
	if b.Wine != wantWine || b.Shelf != 12 || b.PhotoID != photo || !b.InCabinet {
		t.Errorf("bottle = %+v", b)
	}
	// What the model read stays as it was, next to what the owner confirmed.
	if b.Read == nil || b.Read.Producer != "Mas de Cymarque" || getPhoto(t, s, photo).Reading.Wine.Producer != "Mas de Cymarque" {
		t.Errorf("the reading changed: %+v", b.Read)
	}
	if p := getPhoto(t, s, photo); p.State != StateDone || p.Event != event {
		t.Errorf("photo = %+v", p)
	}

	// A double tap finds the photo done and gets the same receipt.
	again, err := s.ConfirmIn(photo, muga, 3)
	wantErr(t, err, ErrConflict)
	if again != event {
		t.Errorf("the repeated confirmation points to event %d, want %d", again, event)
	}
	wantCabinet(t, s, b.ID)
	check(t, s)
}

func TestRemove(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	_, first, _ := intake(t, s, 1, muga, 3)
	_, second, _ := intake(t, s, 2, muga18, 3)
	_, third, _ := intake(t, s, 3, barolo, 4)
	photo, auto := read(t, s, Out, 4, muga) // two vintages: a list
	if auto != 0 {
		t.Fatal("two vintages of one wine must give a list")
	}

	before := dump(t, s)
	candidates, err := s.Candidates(photo)
	ok(t, err)
	if len(candidates) != 2 || candidates[0].Bottle.ID != first || candidates[1].Bottle.ID != second || candidates[0].Bottle.PhotoID == 0 {
		t.Fatalf("Candidates = %+v", candidates)
	}
	if dump(t, s) != before {
		t.Fatal("Candidates changed the database")
	}

	// By shelf, with a double tap.
	out, err := s.RemoveBottle(second)
	ok(t, err)
	again, err := s.RemoveBottle(second)
	wantErr(t, err, ErrConflict)
	if e := getEvent(t, s, out); again != out || e.Kind != KindOut || e.PhotoID != 0 || e.Auto || e.Bottle.ID != second || e.Bottle.InCabinet {
		t.Fatalf("RemoveBottle twice = events %d and %d, %+v", out, again, e)
	}
	_, err = s.RemoveBottle(999)
	wantErr(t, err, ErrNotFound)

	// The photo still shows the bottle that just left through the shelf page: nothing may happen.
	before = dump(t, s)
	event, err := s.RemoveByPhoto(photo, second)
	wantErr(t, err, ErrConflict)
	if event != 0 || dump(t, s) != before {
		t.Fatal("removing a bottle that is already out changed the database")
	}
	_, err = s.RemoveByPhoto(photo, 999)
	wantErr(t, err, ErrNotFound)
	if got := getPhoto(t, s, photo).State; got != StateReady {
		t.Fatalf("photo is %s, want ready", got)
	}

	// By photo, with a double tap on two different candidates.
	event, err = s.RemoveByPhoto(photo, first)
	ok(t, err)
	again, err = s.RemoveByPhoto(photo, third)
	wantErr(t, err, ErrConflict)
	if e := getEvent(t, s, event); again != event || e.PhotoID != photo || e.Auto || e.Bottle.ID != first {
		t.Fatalf("RemoveByPhoto twice = events %d and %d, %+v", event, again, e)
	}
	wantCabinet(t, s, third)
	if p := getPhoto(t, s, photo); p.State != StateDone || p.Event != event {
		t.Errorf("photo = %+v", p)
	}
	check(t, s)
}

func TestUndo(t *testing.T) {
	t.Parallel()
	undo := func(t *testing.T, s *Store, event int64) Event {
		t.Helper()
		id, err := s.Undo(event)
		ok(t, err)
		e := getEvent(t, s, id)
		if e.Kind != KindUndo || e.Undoes != event || e.CanUndo || getEvent(t, s, event).UndoneBy != id || getEvent(t, s, event).CanUndo {
			t.Fatalf("undo event = %+v", e)
		}
		return e
	}
	refuse := func(t *testing.T, s *Store, event int64, want error) {
		t.Helper()
		before := dump(t, s)
		id, err := s.Undo(event)
		wantErr(t, err, want)
		if id != 0 || dump(t, s) != before {
			t.Fatalf("a refused undo of event %d changed the database or named event %d", event, id)
		}
	}

	t.Run("out, undo, then undo of the intake", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		photo, bottle, in := intake(t, s, 1, muga, 3)
		out, err := s.RemoveBottle(bottle)
		ok(t, err)
		refuse(t, s, in, ErrConflict) // not past the newer removal
		if getEvent(t, s, in).CanUndo || !getEvent(t, s, out).CanUndo {
			t.Error("only the newest event of the bottle may be undoable")
		}
		first := undo(t, s, out)
		wantCabinet(t, s, bottle)

		// A double tap gets the same receipt, and an undo cannot be undone.
		again, err := s.Undo(out)
		wantErr(t, err, ErrConflict)
		if again != first.ID {
			t.Errorf("the repeated undo points to event %d, want %d", again, first.ID)
		}
		refuse(t, s, first.ID, ErrInvalid)
		refuse(t, s, 999, ErrNotFound)

		undo(t, s, in)
		wantCabinet(t, s)
		if p := getPhoto(t, s, photo); p.State != StateReady || !p.NoAuto || p.Event != 0 {
			t.Errorf("photo after undo of the intake = %+v", p)
		}
		_, err = s.RemoveBottle(bottle)
		wantErr(t, err, ErrConflict)
		wantErr(t, s.Edit(bottle, barolo, 4), ErrConflict)

		// The photo is open again: confirming it makes a new bottle.
		event, err := s.ConfirmIn(photo, muga18, 4)
		ok(t, err)
		wantCabinet(t, s, getEvent(t, s, event).Bottle.ID)
		check(t, s)
	})

	t.Run("automatic removal", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		_, bottle, _ := intake(t, s, 1, muga, 3)
		photo, out := read(t, s, Out, 2, muga)
		if out == 0 {
			t.Fatal("no automatic removal")
		}
		undo(t, s, out)
		wantCabinet(t, s, bottle)
		if p := getPhoto(t, s, photo); p.State != StateReady || !p.NoAuto || p.Event != 0 || p.Reading == nil {
			t.Fatalf("photo = %+v", p)
		}
		// The candidates for the same photo are open, and one tap removes again.
		candidates, err := s.Candidates(photo)
		ok(t, err)
		if len(candidates) != 1 || candidates[0].Bottle.ID != bottle {
			t.Fatalf("Candidates = %+v", candidates)
		}
		second, err := s.RemoveByPhoto(photo, bottle)
		ok(t, err)
		if e := getEvent(t, s, second); e.Auto || second == out || getPhoto(t, s, photo).Event != second {
			t.Errorf("second removal = %+v", e)
		}
		check(t, s)
	})

	t.Run("one more", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		photo, bottle, in := intake(t, s, 1, muga, 3)
		extra, err := s.AddAnother(in, "token-1")
		ok(t, err)
		e := undo(t, s, extra)
		wantCabinet(t, s, bottle)
		if p := getPhoto(t, s, photo); p.State != StateDone || p.NoAuto || p.Event != in || e.Bottle.PhotoID != photo {
			t.Errorf("undo of the extra bottle touched the photo: %+v", p)
		}
		// The form that made the extra bottle stays used.
		again, err := s.AddAnother(in, "token-1")
		wantErr(t, err, ErrConflict)
		if again != extra {
			t.Errorf("the used token points to event %d, want %d", again, extra)
		}
		// The other way round: the first bottle goes, the extra one stays.
		extra, err = s.AddAnother(in, "token-2")
		ok(t, err)
		undo(t, s, in)
		wantCabinet(t, s, getEvent(t, s, extra).Bottle.ID)
		_, err = s.AddAnother(in, "token-3")
		wantErr(t, err, ErrConflict)
		check(t, s)
	})

	t.Run("after an edit", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		_, bottle, _ := intake(t, s, 1, muga, 3)
		ok(t, s.Edit(bottle, muga18, 7))
		events, err := s.Events(1)
		ok(t, err)
		refuse(t, s, events[0].ID, ErrInvalid) // an edit is not undone, it is edited again

		out, err := s.RemoveBottle(bottle)
		ok(t, err)
		undo(t, s, out)
		if b := getBottle(t, s, bottle); !b.InCabinet || b.Wine != muga18 || b.Shelf != 7 {
			t.Errorf("bottle after undo = %+v, want the edited values", b)
		}

		photo, second, in := intake(t, s, 2, barolo, 4)
		ok(t, s.Edit(second, cynanque, 5))
		undo(t, s, in)
		wantCabinet(t, s, bottle)
		if p := getPhoto(t, s, photo); p.State != StateReady {
			t.Errorf("photo = %+v", p)
		}
		check(t, s)
	})

	t.Run("history and cabinet disagree", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		// The API cannot produce these states, so they are forced. The first stops at the bottle, the second at the
		// photo, after the bottle and the event are written: both must leave nothing behind.
		_, bottle, in := intake(t, s, 1, muga, 3)
		_, err := s.db.Exec(`UPDATE bottle SET in_cabinet = 0 WHERE id = ?`, bottle)
		ok(t, err)
		refuse(t, s, in, ErrConflict)

		photo, _, in := intake(t, s, 2, barolo, 4)
		_, err = s.db.Exec(`UPDATE photo SET state = 'ready' WHERE id = ?`, photo)
		ok(t, err)
		refuse(t, s, in, ErrConflict)
	})
}

func TestAddAnother(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	photo, bottle, in := intake(t, s, 1, muga, 3)
	ok(t, s.Edit(bottle, muga18, 7))

	event, err := s.AddAnother(in, "token-1")
	ok(t, err)
	e := getEvent(t, s, event)
	if e.Kind != KindIn || e.PhotoID != 0 || !e.CanUndo {
		t.Errorf("event = %+v", e)
	}
	if b := e.Bottle; b.ID == bottle || b.Wine != muga18 || b.Shelf != 7 || b.PhotoID != photo || !b.InCabinet {
		t.Errorf("the extra bottle = %+v, want a copy of the edited bottle", b)
	}
	again, err := s.AddAnother(in, "token-1")
	wantErr(t, err, ErrConflict)
	if again != event {
		t.Errorf("the used token points to event %d, want %d", again, event)
	}
	// One more of the extra bottle works too, and a removed first bottle does not stop it.
	_, err = s.RemoveBottle(bottle)
	ok(t, err)
	third, err := s.AddAnother(event, "token-2")
	ok(t, err)
	wantCabinet(t, s, e.Bottle.ID, getEvent(t, s, third).Bottle.ID)

	out, err := s.RemoveBottle(e.Bottle.ID)
	ok(t, err)
	before := dump(t, s)
	for name, tc := range map[string]struct {
		event int64
		token string
		want  error
	}{
		"empty token":   {in, "", ErrInvalid},
		"long token":    {in, strings.Repeat("x", 65), ErrInvalid},
		"out event":     {out, "token-9", ErrInvalid},
		"unknown event": {999, "token-9", ErrNotFound},
	} {
		if id, err := s.AddAnother(tc.event, tc.token); !errors.Is(err, tc.want) || id != 0 {
			t.Errorf("%s: event %d, error = %v, want %v", name, id, err, tc.want)
		}
	}
	if dump(t, s) != before {
		t.Error("a refused extra bottle changed the database")
	}
	check(t, s)
}

// Some photos from the first day are done without ever being read. Undo must send them to the model.
func TestUndoOfAPhotoThatWasNeverRead(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	_, bottle, _ := intake(t, s, 1, muga, 3)
	photo := upload(t, s, In, 2)
	_, err := s.db.Exec(`UPDATE photo SET state = 'done' WHERE id = ?`, photo)
	ok(t, err)
	_, err = s.db.Exec(`INSERT INTO bottle (producer, wine, cuvee, region, shelf, photo_id, in_cabinet) VALUES ('Muga', '', '', '', 3, ?, 1)`, photo)
	ok(t, err)
	res, err := s.db.Exec(`INSERT INTO event (at, kind, bottle_id, photo_id) VALUES (1, 'in', (SELECT max(id) FROM bottle), ?)`, photo)
	ok(t, err)
	event, err := res.LastInsertId()
	ok(t, err)
	check(t, s)
	_, err = s.Undo(event)
	ok(t, err)
	if p := getPhoto(t, s, photo); p.State != StateQueued {
		t.Errorf("the photo is %s after the undo, want queued", p.State)
	}
	wantCabinet(t, s, bottle)
	check(t, s)
}

func TestEdit(t *testing.T) {
	t.Parallel()
	s, c := open(t)
	_, bottle, _ := intake(t, s, 1, muga, 3)
	c.add(time.Hour)

	ok(t, s.Edit(bottle, label.Reading{Producer: " Muga ", Wine: "Reserva", Region: "Rioja", Vintage: 2019}, 3))
	if events, err := s.Events(0); err != nil || len(events) != 1 {
		t.Fatalf("an edit that changes nothing wrote an event: %+v, %v", events, err)
	}

	ok(t, s.Edit(bottle, muga18, 12))
	events, err := s.Events(1)
	ok(t, err)
	e := events[0]
	if e.Kind != KindEdit || e.Bottle.ID != bottle || e.CanUndo || !e.At.Equal(t0.Add(time.Hour)) {
		t.Errorf("event = %+v", e)
	}
	if e.Before == nil || e.Before.Wine != muga || e.Before.Shelf != 3 {
		t.Errorf("Before = %+v, want the old values", e.Before)
	}
	if b := getBottle(t, s, bottle); b.Wine != muga18 || b.Shelf != 12 || b.Read == nil || *b.Read != muga {
		t.Errorf("bottle = %+v", b)
	}

	// All equal bottles at once: only the one that was opened moves, and each has its own line in the history.
	_, twin, _ := intake(t, s, 2, muga18, 5)
	_, drunk, _ := intake(t, s, 3, muga18, 5)
	_, _, _ = intake(t, s, 4, barolo, 5)
	_, err = s.RemoveBottle(drunk)
	ok(t, err)
	ok(t, s.EditAll(bottle, muga, 6))
	if a, b, c := getBottle(t, s, bottle), getBottle(t, s, twin), getBottle(t, s, drunk); a.Wine != muga || a.Shelf != 6 || b.Wine != muga || b.Shelf != 5 || c.Wine != muga18 {
		t.Errorf("all of them: %+v, %+v, %+v", a, b, c)
	}
	events, err = s.Events(3)
	ok(t, err)
	if events[0].Kind != KindEdit || events[1].Kind != KindEdit || events[2].Kind != KindOut || events[0].Before.Where == "" {
		t.Errorf("the history of all of them: %+v", events)
	}

	before := dump(t, s)
	wantErr(t, s.EditAll(bottle, muga, 99), ErrInvalid) // all of it or nothing
	wantErr(t, s.EditAll(bottle, barolo, 99), ErrInvalid)
	wantErr(t, s.Edit(bottle, label.Reading{Vintage: 2019}, 3), ErrInvalid)
	wantErr(t, s.Edit(bottle, label.Reading{Producer: "Muga", Vintage: 2027}, 3), ErrInvalid)
	wantErr(t, s.Edit(999, muga, 3), ErrNotFound)
	_, err = s.Bottle(999)
	wantErr(t, err, ErrNotFound)
	_, err = s.Event(999)
	wantErr(t, err, ErrNotFound)
	if dump(t, s) != before {
		t.Error("a refused edit changed the database")
	}
	check(t, s)
}

func TestReadsForThePages(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	_, a, _ := intake(t, s, 1, muga, 3)
	_, b, in := intake(t, s, 2, barolo, 3)
	_, _, _ = intake(t, s, 3, cynanque, 12)
	extra, err := s.AddAnother(in, "token-1")
	ok(t, err)
	out, err := s.RemoveBottle(a)
	ok(t, err)
	undo, err := s.Undo(out)
	ok(t, err)

	all, err := s.Events(0)
	ok(t, err)
	var ids []int64
	for _, e := range all {
		ids = append(ids, e.ID)
	}
	if !slices.Equal(ids, []int64{undo, out, extra, 3, 2, 1}) {
		t.Errorf("Events(0) = %v, want every event, newest first", ids)
	}
	latest, err := s.Events(2)
	ok(t, err)
	if len(latest) != 2 || !reflect.DeepEqual(latest, all[:2]) {
		t.Errorf("Events(2) = %+v", latest)
	}
	if e := getEvent(t, s, out); !reflect.DeepEqual(e, all[1]) || e.UndoneBy != undo || e.CanUndo {
		t.Errorf("Event(%d) = %+v", out, e)
	}

	if shelves := must(s.Places())[0].Shelves; shelves[2].Count != 3 || shelves[11].Count != 1 {
		t.Errorf("the shelves = %+v", shelves)
	}
	shelf, err := s.BottlesOnShelf(3)
	ok(t, err)
	var onShelf []int64
	for _, bottle := range shelf {
		onShelf = append(onShelf, bottle.ID)
	}
	slices.Sort(onShelf)
	if !slices.Equal(onShelf, []int64{a, b, getEvent(t, s, extra).Bottle.ID}) {
		t.Errorf("BottlesOnShelf(3) = %v", onShelf)
	}
	wines, err := s.WinesOnShelf(3)
	ok(t, err)
	if len(wines) != 2 || wines[0].Count+wines[1].Count != 3 {
		t.Errorf("WinesOnShelf(3) = %+v, want two groups with three bottles", wines)
	}
	if n, err := s.CountLike(getBottle(t, s, b)); err != nil || n != 2 {
		t.Errorf("CountLike = %d, %v, want 2", n, err)
	}
	if empty, err := s.BottlesOnShelf(5); err != nil || len(empty) != 0 {
		t.Errorf("BottlesOnShelf(5) = %v, %v", empty, err)
	}

	// Interchangeable bottles are one candidate.
	photo, auto := read(t, s, Out, 9, label.Reading{Producer: "vinory"})
	candidates, err := s.Candidates(photo)
	ok(t, err)
	if auto != 0 || len(candidates) != 1 || candidates[0].Bottle.ID != b || candidates[0].Count != 2 {
		t.Errorf("Candidates = %+v", candidates)
	}
	_, err = s.Candidates(999)
	wantErr(t, err, ErrNotFound)
	unread := upload(t, s, Out, 10)
	if c, err := s.Candidates(unread); err != nil || len(c) != 0 {
		t.Errorf("Candidates without a reading = %v, %v", c, err)
	}
}

func TestHistoryCannotBeRewritten(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	intake(t, s, 1, muga, 3)
	upload(t, s, Out, 2) // nothing refers to this photo yet
	before := dump(t, s)
	for _, stmt := range []string{
		`DELETE FROM photo WHERE id = 2`,
		`DELETE FROM event`,
		`UPDATE event SET kind = 'out'`,
		`UPDATE photo SET state = 'gone'`,
		`UPDATE bottle SET in_cabinet = 2`,
		`INSERT INTO event (at, kind, bottle_id) VALUES (0, 'undo', 1)`,
		`INSERT INTO event (at, kind, bottle_id) VALUES (0, 'in', 999)`,
	} {
		if _, err := s.db.Exec(stmt); err == nil {
			t.Errorf("the database accepted %s", stmt)
		}
	}
	if dump(t, s) != before {
		t.Error("a refused statement changed the database")
	}
}

func TestPeople(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	owner, err := s.SetOwner(" Owner@Example.com ")
	ok(t, err)
	if !owner.Admin || owner.Email != "owner@example.com" || owner.Name != "owner" {
		t.Errorf("owner = %+v", owner)
	}
	// As long as one person uses the app, the history does not repeat the name.
	_, bottle, in := intake(t, s.As(owner.ID), 1, muga, 3)
	if who := getEvent(t, s, in).Who; who != "" {
		t.Errorf("who = %q with one person", who)
	}

	ok(t, s.SavePerson("Kari", "kari@example.com"))
	kari, err := s.PersonByEmail("KARI@example.com")
	ok(t, err)
	if kari.Admin || kari.Name != "Kari" {
		t.Errorf("kari = %+v", kari)
	}
	for _, bad := range [][2]string{{"", "x@example.com"}, {"X", ""}, {"X", "x"}, {"X", "X <x@example.com>"}, {"X", "x@example.com, y@example.com"},
		{strings.Repeat("x", 41), "x@example.com"}} {
		wantErr(t, s.SavePerson(bad[0], bad[1]), ErrInvalid)
	}

	// Each event has the name of the one who did it. When the app removes a bottle by itself, that is the one with the camera.
	if who := getEvent(t, s, in).Who; who != "owner" {
		t.Errorf("who = %q, want owner", who)
	}
	_, out := read(t, s.As(kari.ID), Out, 9, muga)
	if e := getEvent(t, s, out); !e.Auto || e.Who != "Kari" || e.Bottle.ID != bottle {
		t.Errorf("removed: %+v", e)
	}
	undo, err := s.As(owner.ID).Undo(out)
	ok(t, err)
	if who := getEvent(t, s, undo).Who; who != "owner" {
		t.Errorf("undo: %q", who)
	}

	// The Kelvin sign and the dotted capital I become a plain k and i in lower case.
	for _, alike := range []string{"\u212aari@example.com", "kar\u0130@example.com"} {
		_, err = s.PersonByEmail(alike)
		wantErr(t, err, ErrNotFound)
	}

	// Without access, but still in the history. Back again under a new name.
	ok(t, s.RemovePerson(kari.ID))
	_, err = s.PersonByEmail("kari@example.com")
	wantErr(t, err, ErrNotFound)
	if who := getEvent(t, s, out).Who; who != "Kari" {
		t.Errorf("a removed person: %q", who)
	}
	ok(t, s.SavePerson("Kari N", "Kari@example.com"))
	if again, err := s.PersonByEmail("kari@example.com"); err != nil || again.ID != kari.ID || again.Name != "Kari N" {
		t.Errorf("again = %+v, %v", again, err)
	}
	wantErr(t, s.RemovePerson(owner.ID), ErrConflict)
	wantErr(t, s.RemovePerson(99), ErrNotFound)

	// Another owner in the settings: there is one at a time. A new name for the owner does not take the role away.
	ok(t, s.SavePerson("Eier", "owner@example.com"))
	if p, err := s.PersonByEmail("owner@example.com"); err != nil || !p.Admin || p.Name != "Eier" {
		t.Errorf("owner = %+v, %v", p, err)
	}
	_, err = s.SetOwner("kari@example.com")
	ok(t, err)
	people, err := s.People()
	ok(t, err)
	if len(people) != 2 || people[0].Email != "kari@example.com" || !people[0].Admin || people[0].Name != "Kari N" || people[1].Admin {
		t.Errorf("people = %+v", people)
	}
}

func TestBackLabel(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	_, bottle, _ := intake(t, s, 1, muga, 3)
	_, other, _ := intake(t, s, 2, barolo, 3)
	add := func(bottle int64, seed byte) int64 {
		t.Helper()
		id, err := s.AddBack(bottle, [32]byte{seed}, []byte("image"), []byte("thumb"))
		ok(t, err)
		return id
	}
	first := add(bottle, 1)
	if again := add(bottle, 1); again != first {
		t.Error("the same upload made another photo:", again)
	}
	second := add(other, 1) // the same picture for another bottle is another photo
	_, err := s.AddBack(99, [32]byte{1}, []byte("image"), []byte("thumb"))
	wantErr(t, err, ErrNotFound)
	_, err = s.AddBack(bottle, [32]byte{2}, nil, []byte("thumb"))
	wantErr(t, err, ErrInvalid)
	_, err = s.BackOf(99)
	wantErr(t, err, ErrNotFound)

	// Read once, oldest first. What is not printed stays apart from what is not read yet.
	job, found, err := s.BackToRead()
	if ok(t, err); job.ID != first || !found || job.Drink || string(job.Image) != "image" {
		t.Errorf("%+v, %v", job, found)
	}
	ok(t, s.FinishBack(first, label.Back{Vintage: 3000, Alcohol: 12.5}, "m", "raw"))
	if b, err := s.Back(first); err != nil || !b.Read || b.Label.Vintage != 0 || b.Label.Alcohol != 12.5 || len(b.Label.Grapes) != 0 {
		t.Errorf("%+v, %v", b, err)
	}
	wantErr(t, s.FinishBack(first, label.Back{Vintage: 2020}, "m", "raw"), ErrConflict)
	if b := getBottle(t, s, bottle); b.Wine != muga {
		t.Errorf("a reading changed the bottle: %+v", b.Wine)
	}

	// Three bad answers, and it rests. The photo is still there.
	for range maxAttempts {
		if job, found, _ := s.BackToRead(); job.ID != second || !found {
			t.Fatal(job.ID, found)
		}
		ok(t, s.FailBack(second))
	}
	if _, found, err := s.BackToRead(); found || err != nil {
		t.Error("read a fourth time", err)
	}
	if b, err := s.BackOf(other); err != nil || b.Read || !b.Failed {
		t.Errorf("%+v, %v", b, err)
	}
	if _, err := s.db.Exec(`DELETE FROM back`); err == nil {
		t.Error("a photo was deleted")
	}

	// A bottle that is not wine has its own, also with the same number and the same picture. A suggestion has none: it can go away.
	photo, _ := read(t, s, In, 3, barolo)
	ok(t, s.SuggestDrink(photo, label.Drink{Maker: "Talisker", Kind: "whisky"}))
	_, err = s.AddDrinkBack(1, [32]byte{1}, []byte("whisky"), []byte("thumb"))
	wantErr(t, err, ErrInvalid)
	ok(t, s.PlaceDrink(1, "Bar"))
	_, err = s.AddDrinkBack(99, [32]byte{1}, []byte("whisky"), []byte("thumb"))
	wantErr(t, err, ErrNotFound)
	whisky, err := s.AddDrinkBack(1, [32]byte{1}, []byte("whisky"), []byte("thumb"))
	ok(t, err)
	if again, err := s.AddDrinkBack(1, [32]byte{1}, []byte("whisky"), []byte("thumb")); err != nil || again != whisky || whisky == first {
		t.Error(again, whisky, first, err)
	}
	if id, err := s.DrinkBackByUpload(1, [32]byte{1}); err != nil || id != whisky {
		t.Error(id, err)
	}
	if job, found, err := s.BackToRead(); err != nil || !found || !job.Drink || job.ID != whisky || string(job.Image) != "whisky" {
		t.Errorf("%+v, %v", job, err)
	}
	ok(t, s.FinishBack(whisky, label.Back{Size: 37.5, Age: 10, Alcohol: 45.8}, "m", "raw"))
	if b, err := s.BackOfDrink(1); err != nil || b.ID != whisky || b.DrinkID != 1 || b.BottleID != 0 || !b.Read || b.Label.Size != 37.5 || b.Label.Age != 10 || b.Label.Alcohol != 45.8 {
		t.Errorf("%+v, %v", b, err)
	}
	if b, err := s.BackOf(bottle); err != nil || b.ID != first {
		t.Errorf("the wine has the back of the whisky: %+v, %v", b, err)
	}
	if d, err := s.Drink(1); err != nil || d.Size != 0 || d.Age != 0 {
		t.Errorf("a reading changed the bottle: %+v, %v", d, err)
	}

	// The newest photo counts.
	third := add(bottle, 3)
	ok(t, s.FinishBack(third, label.Back{Vintage: 2020, Grapes: []string{"Carignan"}}, "m", "raw"))
	if b, err := s.BackOf(bottle); err != nil || b.ID != third || b.Label.Vintage != 2020 || !slices.Equal(b.Label.Grapes, []string{"Carignan"}) {
		t.Errorf("%+v, %v", b, err)
	}
}

// The limit is what stands between a fault and a bill: it holds in parallel and after a restart, and ends with the day.
func TestCallLimit(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "v.db")
	s, err := Open(path)
	ok(t, err)
	take := func(limit int) bool {
		t.Helper()
		took, err := s.TakeCall(limit)
		ok(t, err)
		return took
	}
	if take(0) || take(-1) {
		t.Error("took a call with no limit to take from")
	}
	var took atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if ok, err := s.TakeCall(5); ok && err == nil {
				took.Add(1)
			}
		})
	}
	wg.Wait()
	if n, err := s.CallsToday(); took.Load() != 5 || n != 5 || err != nil {
		t.Errorf("20 at once: %d allowed, %d counted, %v", took.Load(), n, err)
	}
	ok(t, s.Close())
	s, err = Open(path)
	ok(t, err)
	defer s.Close()
	if take(5) {
		t.Error("a restart gave a new limit")
	}
	ok(t, s.ReturnCall())
	if !take(5) || take(5) {
		t.Error("one call was given back, so one is free")
	}
	s.now = func() time.Time { return time.Now().AddDate(0, 0, 1) }
	ok(t, s.ReturnCall()) // the day changed under way: nothing to give back
	if n, err := s.CallsToday(); n != 0 || err != nil || !take(1) || take(1) {
		t.Errorf("the next day starts with %d, %v", n, err)
	}
}
