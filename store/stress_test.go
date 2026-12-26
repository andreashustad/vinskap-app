package store

// Double submits, crashes, failed statements and a long random run. They are apart from store_test.go
// because each one drives the whole package instead of one action.

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"vinskap/label"
)

func TestDoubleSubmitInParallel(t *testing.T) {
	t.Parallel()
	type action func(i int) (int64, error)
	cases := []struct {
		name  string
		delta int // bottles in the cabinet, after against before
		setup func(t *testing.T, s *Store) action
	}{
		{"AddPhoto", 0, func(t *testing.T, s *Store) action {
			hash, image, thumb := img(1)
			return func(int) (int64, error) {
				id, created, err := s.AddPhoto(In, hash, image, thumb)
				if err == nil && !created {
					err = ErrConflict
				}
				return id, err
			}
		}},
		{"Fail", 0, func(t *testing.T, s *Store) action {
			photo := upload(t, s, In, 1)
			claim(t, s, photo)
			t.Cleanup(func() {
				if p := getPhoto(t, s, photo); p.Attempts != 1 {
					t.Errorf("attempts = %d, want 1", p.Attempts)
				}
			})
			return func(int) (int64, error) { return 0, s.Fail(photo) }
		}},
		{"Finish with a certain match", -1, func(t *testing.T, s *Store) action {
			intake(t, s, 1, muga, 3)
			intake(t, s, 2, muga, 3)
			photo := upload(t, s, Out, 3)
			claim(t, s, photo)
			return func(int) (int64, error) { return s.Finish(photo, muga, "fake-model", "{}") }
		}},
		{"Discard", 0, func(t *testing.T, s *Store) action {
			photo, _ := read(t, s, In, 1, muga)
			return func(int) (int64, error) { return 0, s.Discard(photo) }
		}},
		{"ConfirmIn", 1, func(t *testing.T, s *Store) action {
			photo, _ := read(t, s, In, 1, muga)
			return func(i int) (int64, error) { return s.ConfirmIn(photo, muga, 1+i) }
		}},
		{"AddAnother", 1, func(t *testing.T, s *Store) action {
			_, _, in := intake(t, s, 1, muga, 3)
			return func(int) (int64, error) { return s.AddAnother(in, "token-1") }
		}},
		{"RemoveBottle", -1, func(t *testing.T, s *Store) action {
			_, bottle, _ := intake(t, s, 1, muga, 3)
			intake(t, s, 2, muga, 3)
			return func(int) (int64, error) { return s.RemoveBottle(bottle) }
		}},
		{"RemoveByPhoto, different candidates", -1, func(t *testing.T, s *Store) action {
			_, a, _ := intake(t, s, 1, muga, 3)
			_, b, _ := intake(t, s, 2, muga18, 3)
			photo, _ := read(t, s, Out, 3, muga)
			return func(i int) (int64, error) { return s.RemoveByPhoto(photo, []int64{a, b}[i%2]) }
		}},
		{"Undo", -1, func(t *testing.T, s *Store) action {
			_, _, in := intake(t, s, 1, muga, 3)
			return func(int) (int64, error) { return s.Undo(in) }
		}},
		{"Undo of a removal", 1, func(t *testing.T, s *Store) action {
			intake(t, s, 1, muga, 3)
			_, out := read(t, s, Out, 2, muga)
			return func(int) (int64, error) { return s.Undo(out) }
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, _ := open(t)
			act := tc.setup(t, s)
			had := len(inCabinet(t, s))

			const n = 8
			ids, errs := make([]int64, n), make([]error, n)
			var wg sync.WaitGroup
			start := make(chan struct{})
			for i := range n {
				wg.Go(func() {
					<-start
					ids[i], errs[i] = act(i)
				})
			}
			close(start)
			wg.Wait()

			won := 0
			for i, err := range errs {
				switch {
				case err == nil:
					won++
				case !errors.Is(err, ErrConflict):
					t.Errorf("submit %d: %v", i, err)
				}
				if ids[i] != ids[0] {
					t.Errorf("submit %d points to %d, submit 0 to %d: every submit must lead to the same receipt", i, ids[i], ids[0])
				}
			}
			if won != 1 {
				t.Errorf("%d of %d submits succeeded, want exactly 1", won, n)
			}
			if got := len(inCabinet(t, s)) - had; got != tc.delta {
				t.Errorf("the cabinet changed by %d bottles, want %d", got, tc.delta)
			}
			check(t, s)
		})
	}

	t.Run("shelf page against photo page", func(t *testing.T) {
		t.Parallel()
		s, _ := open(t)
		_, bottle, _ := intake(t, s, 1, muga, 3)
		intake(t, s, 2, muga18, 3)
		photo, _ := read(t, s, Out, 3, muga)
		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Go(func() { _, errs[0] = s.RemoveBottle(bottle) })
		wg.Go(func() { _, errs[1] = s.RemoveByPhoto(photo, bottle) })
		wg.Wait()
		if (errs[0] == nil) == (errs[1] == nil) {
			t.Errorf("errors = %v, want exactly one removal", errs)
		}
		if n := len(inCabinet(t, s)); n != 1 {
			t.Errorf("%d bottles left, want 1", n)
		}
		check(t, s)
	})
}

// A crash is simulated by copying the database files while the store is open and idle, as the disk would hold them
// after a power cut, and opening the copy. Every step of the script is a crash point.
func TestCrashBetweenAnyTwoSteps(t *testing.T) {
	t.Parallel()
	type run struct {
		s   *Store
		job int64 // the photo that the worker holds; a worker that starts again holds none
	}
	claimed := func(t testing.TB, r *run, want int64) int64 {
		t.Helper()
		if r.job == 0 {
			claim(t, r.s, want)
			r.job = want
		}
		if r.job != want {
			t.Fatalf("the worker holds photo %d, want %d", r.job, want)
		}
		r.job = 0
		return want
	}
	event := func(t testing.TB, got int64, err error, want int64) {
		t.Helper()
		ok(t, err)
		if got != want {
			t.Fatalf("event %d, want %d", got, want)
		}
	}
	finish := func(photo int64, w label.Reading, want int64) func(testing.TB, *run) {
		return func(t testing.TB, r *run) {
			got, err := r.s.Finish(claimed(t, r, photo), w, "fake-model", "{}")
			event(t, got, err, want)
		}
	}
	take := func(photo int64) func(testing.TB, *run) {
		return func(t testing.TB, r *run) { claim(t, r.s, photo); r.job = photo }
	}
	edited := label.Reading{Producer: "Vinory", Wine: "Barolo", Vintage: 2017}
	steps := []func(t testing.TB, r *run){
		func(t testing.TB, r *run) { upload(t, r.s, In, 1) },
		func(t testing.TB, r *run) { upload(t, r.s, In, 2) },
		take(1),
		finish(1, muga, 0),
		func(t testing.TB, r *run) { ok(t, r.s.SetShelf(2, 4)) },
		take(2),
		func(t testing.TB, r *run) { ok(t, r.s.Fail(claimed(t, r, 2))) },
		take(2),
		func(t testing.TB, r *run) { ok(t, r.s.Release(claimed(t, r, 2))) },
		take(2),
		finish(2, barolo, 0),
		func(t testing.TB, r *run) { id, err := r.s.ConfirmIn(1, muga, 3); event(t, id, err, 1) },
		func(t testing.TB, r *run) { id, err := r.s.ConfirmIn(2, barolo, 4); event(t, id, err, 2) },
		func(t testing.TB, r *run) { id, err := r.s.AddAnother(1, "token-1"); event(t, id, err, 3) },
		func(t testing.TB, r *run) { upload(t, r.s, Out, 3) },
		take(3),
		finish(3, muga, 4), // certain: bottle 1 leaves by itself
		func(t testing.TB, r *run) { id, err := r.s.Undo(4); event(t, id, err, 5) },
		func(t testing.TB, r *run) { id, err := r.s.RemoveByPhoto(3, 3); event(t, id, err, 6) },
		func(t testing.TB, r *run) { id, err := r.s.RemoveBottle(2); event(t, id, err, 7) },
		func(t testing.TB, r *run) { id, err := r.s.Undo(7); event(t, id, err, 8) },
		func(t testing.TB, r *run) { ok(t, r.s.Edit(2, edited, 5)) },
		func(t testing.TB, r *run) { upload(t, r.s, Out, 4) },
		func(t testing.TB, r *run) { ok(t, r.s.Discard(4)) },
		func(t testing.TB, r *run) { ok(t, r.s.Restore(4)) },
		take(4),
		finish(4, edited, 10), // certain again: the removal of bottle 2 was undone
	}
	// The clock follows the step number, so that a run that starts again writes the same times.
	play := func(t testing.TB, r *run, c *clock, from int, after func(i int)) {
		t.Helper()
		for i := from; i < len(steps); i++ {
			c.set(t0.Add(time.Duration(i) * time.Second))
			steps[i](t, r)
			if after != nil {
				after(i)
			}
		}
	}

	path := filepath.Join(t.TempDir(), "vinskap.db")
	s, c := openAt(t, path)
	copies := make([]string, len(steps))
	dumps := make([]string, len(steps))
	play(t, &run{s: s}, c, 0, func(i int) {
		copies[i] = filepath.Join(t.TempDir(), "vinskap.db")
		for _, ext := range []string{"", "-wal"} {
			data, err := os.ReadFile(path + ext)
			ok(t, err)
			ok(t, os.WriteFile(copies[i]+ext, data, 0o600))
		}
		dumps[i] = dump(t, s)
	})
	check(t, s)
	want := dumps[len(steps)-1]
	if strings.Count(want, "event [") != 10 || strings.Count(want, "photo [") != 4 || strings.Count(want, "reading [") != 4 {
		t.Fatalf("the script did not do what it says:\n%s", want)
	}

	for i := range steps {
		t.Run(fmt.Sprintf("after step %d", i), func(t *testing.T) {
			t.Parallel()
			s, c := openAt(t, copies[i])
			// A photo that was being read is queued again, and the worker has to claim it once more. Nothing else may differ.
			reopened, next := strings.Replace(dumps[i], "] reading ", "] queued ", 1), i+1
			if reopened != dumps[i] {
				next = i
			}
			if got := dump(t, s); got != reopened {
				t.Fatalf("the copy differs from the database it was taken from:\n%s\nwant:\n%s", got, reopened)
			}
			check(t, s)
			play(t, &run{s: s}, c, next, nil)
			if got := dump(t, s); got != want {
				t.Errorf("after the restart the run ended differently:\n%s\nwant:\n%s", got, want)
			}
			check(t, s)
		})
	}
}

// The copies above are taken between actions. Here a second process works at full speed and is killed at a moment
// that nobody chose, most often inside a transaction. Whatever it reported as done must be there afterwards.
func TestKilledProcessLosesNothingItReported(t *testing.T) {
	if path := os.Getenv("VINSKAP_KILL_TEST_DB"); path != "" {
		workUntilKilled(path)
	}
	t.Parallel()
	for _, reports := range []int{1, 3, 8, 14, 23, 37} {
		t.Run(fmt.Sprint(reports, " reports"), func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "vinskap.db")
			cmd := exec.Command(os.Args[0], "-test.run=^TestKilledProcessLosesNothingItReported$")
			cmd.Env = append(os.Environ(), "VINSKAP_KILL_TEST_DB="+path)
			stdout, err := cmd.StdoutPipe()
			ok(t, err)
			ok(t, cmd.Start())
			var photos, events []int64
			lines := bufio.NewScanner(stdout)
			for len(photos)+len(events) < reports && lines.Scan() {
				var what string
				var id int64
				if _, err := fmt.Sscan(lines.Text(), &what, &id); err != nil || what != "photo" && what != "event" {
					t.Errorf("the other process said %q", lines.Text())
					break
				}
				if what == "photo" {
					photos = append(photos, id)
				} else {
					events = append(events, id)
				}
			}
			ok(t, cmd.Process.Kill())
			cmd.Wait()
			if len(photos)+len(events) < reports {
				t.Fatalf("the other process stopped by itself after %d reports", len(photos)+len(events))
			}

			s, _ := openAt(t, path)
			check(t, s)
			for _, id := range photos {
				if image, err := s.Image(id); err != nil || len(image) == 0 {
					t.Errorf("photo %d was reported as saved and is gone: %v", id, err)
				}
			}
			for _, id := range events {
				if _, err := s.Event(id); err != nil {
					t.Errorf("event %d was reported and is gone: %v", id, err)
				}
			}
			// The queue works again, and what was left in it is read once.
			for {
				job, found, err := s.ClaimNext()
				ok(t, err)
				if !found {
					break
				}
				_, err = s.Finish(job.ID, cynanque, "fake-model", "{}")
				ok(t, err)
			}
			if n := ints(t, s, `SELECT count(*) FROM photo WHERE state IN ('queued', 'reading')`)[0]; n != 0 {
				t.Errorf("%d photos are stuck in the queue", n)
			}
			check(t, s)
		})
	}
}

// workUntilKilled is the other process of TestKilledProcessLosesNothingItReported. It reports each photo and event
// on standard output after the store has returned, and never stops by itself.
func workUntilKilled(path string) {
	must := func(err error) {
		if err != nil {
			fmt.Println("error", err)
			os.Exit(2)
		}
	}
	s, err := Open(path)
	must(err)
	s.find, s.groupKey = fakeFind, fakeKey
	for n := 0; ; n++ {
		w := label.Reading{Producer: fmt.Sprint("Producer ", n), Wine: "Reserva", Vintage: 2019}
		hash, image, thumb := img(n)
		in, _, err := s.AddPhoto(In, hash, image, thumb)
		must(err)
		fmt.Println("photo", in)
		_, _, err = s.ClaimNext()
		must(err)
		_, err = s.Finish(in, w, "fake-model", "{}")
		must(err)
		event, err := s.ConfirmIn(in, w, 3)
		must(err)
		fmt.Println("event", event)
		event, err = s.AddAnother(event, fmt.Sprint("token-", n))
		must(err)
		fmt.Println("event", event)

		out, _, err := s.AddPhoto(Out, hash, image, thumb)
		must(err)
		fmt.Println("photo", out)
		_, _, err = s.ClaimNext()
		must(err)
		event, err = s.Finish(out, w, "fake-model", "{}") // certain: both bottles are one group
		must(err)
		if event == 0 {
			must(errors.New("no automatic removal"))
		}
		fmt.Println("event", event)
		event, err = s.Undo(event)
		must(err)
		fmt.Println("event", event)
		candidates, err := s.Candidates(out)
		must(err)
		event, err = s.RemoveByPhoto(out, candidates[0].Bottle.ID)
		must(err)
		fmt.Println("event", event)
	}
}

// A statement that fails in the middle of an action stands in for a crash inside a transaction:
// nothing of the action may stay behind, and the same action must work afterwards.
func TestFailedStatementUndoesTheWholeAction(t *testing.T) {
	t.Parallel()
	faults := map[string]string{
		"reading insert": `BEFORE INSERT ON reading`,
		"bottle insert":  `BEFORE INSERT ON bottle`,
		"bottle update":  `BEFORE UPDATE ON bottle`,
		"event insert":   `BEFORE INSERT ON event`,
		"photo update":   `BEFORE UPDATE ON photo`,
	}
	cases := []struct {
		name  string
		stops []string // the faults that must stop the action
		setup func(t *testing.T, s *Store) func() error
	}{
		{"ClaimNext", []string{"photo update"}, func(t *testing.T, s *Store) func() error {
			upload(t, s, In, 1)
			return func() error { _, _, err := s.ClaimNext(); return err }
		}},
		{"Finish in", []string{"reading insert", "photo update"}, func(t *testing.T, s *Store) func() error {
			photo := upload(t, s, In, 1)
			claim(t, s, photo)
			return func() error { _, err := s.Finish(photo, muga, "fake-model", "{}"); return err }
		}},
		{"Finish out, certain", []string{"reading insert", "bottle update", "event insert", "photo update"}, func(t *testing.T, s *Store) func() error {
			intake(t, s, 1, muga, 3)
			photo := upload(t, s, Out, 2)
			claim(t, s, photo)
			return func() error {
				event, err := s.Finish(photo, muga, "fake-model", "{}")
				if err == nil && event == 0 {
					t.Error("no automatic removal")
				}
				return err
			}
		}},
		{"ConfirmIn", []string{"bottle insert", "event insert", "photo update"}, func(t *testing.T, s *Store) func() error {
			photo, _ := read(t, s, In, 1, muga)
			return func() error { _, err := s.ConfirmIn(photo, muga, 3); return err }
		}},
		{"AddAnother", []string{"bottle insert", "event insert"}, func(t *testing.T, s *Store) func() error {
			_, _, in := intake(t, s, 1, muga, 3)
			return func() error { _, err := s.AddAnother(in, "token-1"); return err }
		}},
		{"RemoveByPhoto", []string{"bottle update", "event insert", "photo update"}, func(t *testing.T, s *Store) func() error {
			_, bottle, _ := intake(t, s, 1, muga, 3)
			photo, _ := read(t, s, Out, 2, cynanque)
			return func() error { _, err := s.RemoveByPhoto(photo, bottle); return err }
		}},
		{"RemoveBottle", []string{"bottle update", "event insert"}, func(t *testing.T, s *Store) func() error {
			_, bottle, _ := intake(t, s, 1, muga, 3)
			return func() error { _, err := s.RemoveBottle(bottle); return err }
		}},
		{"Undo of an intake", []string{"bottle update", "event insert", "photo update"}, func(t *testing.T, s *Store) func() error {
			_, _, in := intake(t, s, 1, muga, 3)
			return func() error { _, err := s.Undo(in); return err }
		}},
		{"Undo of a removal by photo", []string{"bottle update", "event insert", "photo update"}, func(t *testing.T, s *Store) func() error {
			intake(t, s, 1, muga, 3)
			_, out := read(t, s, Out, 2, muga)
			return func() error { _, err := s.Undo(out); return err }
		}},
		{"Edit", []string{"bottle update", "event insert"}, func(t *testing.T, s *Store) func() error {
			_, bottle, _ := intake(t, s, 1, muga, 3)
			return func() error { return s.Edit(bottle, muga18, 4) }
		}},
	}
	for _, tc := range cases {
		for fault, when := range faults {
			t.Run(tc.name+", "+fault, func(t *testing.T) {
				t.Parallel()
				s, _ := open(t)
				act := tc.setup(t, s)
				before := dump(t, s)
				_, err := s.db.Exec(`CREATE TRIGGER fault ` + when + ` BEGIN SELECT RAISE(ABORT, 'injected fault'); END`)
				ok(t, err)

				err = act()
				stopped := err != nil
				if stopped && (!strings.Contains(err.Error(), "injected fault") || errors.Is(err, ErrConflict) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalid)) {
					t.Fatalf("error = %v, want the injected fault as an untyped error", err)
				}
				must := false
				for _, f := range tc.stops {
					must = must || f == fault
				}
				if must && !stopped {
					t.Fatal("the action succeeded although one of its statements failed")
				}
				if stopped && dump(t, s) != before {
					t.Fatal("a failed action left changes behind")
				}

				_, err = s.db.Exec(`DROP TRIGGER fault`)
				ok(t, err)
				if stopped {
					ok(t, act())
				}
				if dump(t, s) == before {
					t.Error("the action changed nothing when it succeeded")
				}
				check(t, s)
			})
		}
	}
}

func TestRandomOperationsKeepHistoryAndCabinetEqual(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "vinskap.db")
	s, c := openAt(t, path)
	rng := rand.New(rand.NewPCG(20261222, 1))
	wines := []label.Reading{muga, muga18, barolo, cynanque}
	wine := func() label.Reading { return wines[rng.IntN(len(wines))] }

	images := map[int64][]byte{}
	readings := map[int64]Reading{}
	var photos, bottles, events int64 // the highest ids so far
	var job int64                     // the photo that the worker holds
	want := 0                         // bottles in the cabinet
	auto := 0

	// pick names a recent row most of the time, and now and then any row, none, or one that does not exist.
	pick := func(highest int64) int64 {
		if highest == 0 || rng.IntN(10) == 0 {
			return rng.Int64N(highest + 2)
		}
		return highest - rng.Int64N(min(highest, 8))
	}
	typed := func(err error) {
		t.Helper()
		if err != nil && !errors.Is(err, ErrConflict) && !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrInvalid) {
			t.Fatalf("untyped error: %v", err)
		}
	}
	moved := func(err error, delta int) {
		t.Helper()
		typed(err)
		if err == nil {
			want += delta
		}
	}

	// waiting names a photo from the list on the home page most of the time.
	waiting := func() int64 {
		t.Helper()
		list, err := s.Waiting()
		ok(t, err)
		if len(list) == 0 || rng.IntN(5) == 0 {
			return pick(photos)
		}
		return list[rng.IntN(len(list))].ID
	}
	take := func() {
		t.Helper()
		next, found, err := s.ClaimNext()
		ok(t, err)
		job = 0
		if found {
			job = next.ID
		}
	}

	add := func(d Direction, n int) {
		t.Helper()
		hash, image, thumb := img(n)
		id, created, err := s.AddPhoto(d, hash, image, thumb)
		ok(t, err)
		if _, known := images[id]; created == known {
			t.Fatalf("photo %d reported as new = %v", id, created)
		}
		images[id] = image
	}
	finish := func(id int64, w label.Reading) {
		t.Helper()
		event, err := s.Finish(id, w, "fake-model", "{}")
		typed(err)
		if err == nil {
			readings[id] = *getPhoto(t, s, id).Reading
		}
		if err == nil && event != 0 {
			want--
			auto++
		}
	}

	const rounds = 600
	for i := range rounds {
		if rng.IntN(8) == 0 {
			c.add(time.Duration(rng.IntN(900)) * time.Second)
		} else {
			c.add(time.Duration(rng.IntN(4)) * time.Second)
		}
		switch rng.IntN(24) {
		case 0, 1, 2, 3:
			n := i
			if i > 0 && rng.IntN(5) == 0 {
				n = rng.IntN(i) // the same upload once more
			}
			add([]Direction{In, Out}[rng.IntN(2)], n)
		case 4:
			take() // and the worker dies, or is slow: the photo stays claimed
		case 5, 6, 7, 8, 9: // the model answers, now and then for a photo that the worker no longer holds
			if job == 0 {
				take()
			}
			id := job
			if id == 0 || rng.IntN(8) == 0 {
				id = pick(photos)
			}
			job = 0
			switch rng.IntN(6) {
			case 0:
				typed(s.Release(id))
			case 1:
				typed(s.Fail(id))
			default:
				finish(id, wine())
			}
		case 22, 23:
			// A calm moment: the model is on, the owner confirms what waits, then photographs a bottle out.
			for take(); job != 0; take() {
				finish(job, wine())
			}
			list, err := s.Waiting()
			ok(t, err)
			for _, p := range list {
				if p.Direction == In {
					_, err := s.ConfirmIn(p.ID, wine(), 1+rng.IntN(3))
					moved(err, 1)
				}
			}
			w := wine()
			if in := inCabinet(t, s); len(in) > 0 {
				w = getBottle(t, s, in[rng.IntN(len(in))]).Wine
			}
			add(Out, rounds+i)
			take()
			finish(job, w)
			job = 0
		case 10:
			typed(s.SetShelf(pick(photos), rng.IntN(14)))
		case 11:
			typed(s.Discard(waiting()))
		case 12:
			typed(s.Restore(pick(photos)))
		case 13:
			typed(s.ReadAgain(waiting()))
		case 14, 15, 16:
			_, err := s.ConfirmIn(waiting(), wine(), 1+rng.IntN(3))
			moved(err, 1)
		case 17:
			_, err := s.AddAnother(pick(events), fmt.Sprint("token-", rng.IntN(i+1)))
			moved(err, 1)
		case 18:
			_, err := s.RemoveByPhoto(waiting(), pick(bottles))
			moved(err, -1)
		case 19:
			_, err := s.RemoveBottle(pick(bottles))
			moved(err, -1)
		case 20:
			undo, err := s.Undo(pick(events))
			typed(err)
			if err == nil {
				if getEvent(t, s, getEvent(t, s, undo).Undoes).Kind == KindIn {
					want--
				} else {
					want++
				}
			}
		case 21:
			typed(s.Edit(pick(bottles), wine(), 1+rng.IntN(3)))
			if _, err := s.Candidates(pick(photos)); err != nil {
				typed(err)
			}
		}

		// One action moves at most one bottle, and exactly the one it reported.
		if got := len(inCabinet(t, s)); got != want {
			t.Fatalf("round %d: %d bottles in the cabinet, want %d", i, got, want)
		}
		photos = ints(t, s, `SELECT coalesce(max(id), 0) FROM photo`)[0]
		bottles = ints(t, s, `SELECT coalesce(max(id), 0) FROM bottle`)[0]
		events = ints(t, s, `SELECT coalesce(max(id), 0) FROM event`)[0]
		if i%50 == 0 {
			check(t, s)
		}
		if t.Failed() {
			t.Fatalf("stopped in round %d", i)
		}
	}
	history, err := s.Events(0)
	ok(t, err)
	kinds := map[Kind]int{}
	for _, e := range history {
		kinds[e.Kind]++
	}
	t.Logf("%d rounds: %d photos, %d bottles, events %v, %d automatic removals, %d bottles left", rounds, photos, bottles, kinds, auto, want)
	if auto == 0 || kinds[KindIn] < 20 || kinds[KindOut] < 10 || kinds[KindUndo] < 5 || kinds[KindEdit] < 5 {
		t.Error("the run was too tame to prove much")
	}

	// Everything must still hold after a clean restart.
	ok(t, s.Close())
	s, _ = openAt(t, path)
	check(t, s)
	if n := ints(t, s, `SELECT count(*) FROM photo`)[0]; int(n) != len(images) {
		t.Errorf("%d photos stored, %d uploaded", n, len(images))
	}
	for id, image := range images {
		got, err := s.Image(id)
		if err != nil || string(got) != string(image) {
			t.Errorf("photo %d: image %q, %v", id, got, err)
		}
	}
	if n := ints(t, s, `SELECT count(*) FROM reading`)[0]; int(n) != len(readings) {
		t.Errorf("%d readings stored, %d accepted", n, len(readings))
	}
	for id, first := range readings {
		if p := getPhoto(t, s, id); p.Reading == nil || *p.Reading != first {
			t.Errorf("photo %d: the reading changed from %+v to %+v", id, first, p.Reading)
		}
	}
}
