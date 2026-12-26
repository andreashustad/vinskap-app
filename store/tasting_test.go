package store

import (
	"strings"
	"testing"
	"time"

	"vinskap/label"
)

func TestTastingOfABottle(t *testing.T) {
	t.Parallel()
	s, c := open(t)
	owner, err := s.SetOwner("a@example.com")
	ok(t, err)
	ok(t, s.SavePerson("Kari", "kari@example.com"))
	kari, err := s.PersonByEmail("kari@example.com")
	ok(t, err)
	hash, image, thumb := img(1)
	photo, _, err := s.AddPhoto(In, hash, image, thumb)
	ok(t, err)
	_, _, err = s.ClaimNext()
	ok(t, err)
	_, err = s.Finish(photo, muga, "m", "{}")
	ok(t, err)
	in, err := s.ConfirmIn(photo, muga, 1)
	ok(t, err)
	e, err := s.Event(in)
	ok(t, err)
	take := func() Tasting {
		t.Helper()
		event, err := s.RemoveBottle(e.Bottle.ID)
		ok(t, err)
		got, err := s.TastingOf(event)
		ok(t, err)
		return got
	}
	asked := func(want int) {
		t.Helper()
		if list, err := s.Unanswered(); err != nil || len(list) != want {
			t.Fatalf("asks about %d bottles, want %d (%v)", len(list), want, err)
		}
	}

	first := take()
	if !first.Open || first.Bottle.Wine != muga || first.Bottle.PhotoID != photo {
		t.Fatalf("a bottle that was just taken out: %+v", first)
	}
	asked(0) // it is not even open yet
	c.add(time.Hour)
	asked(1)
	ok(t, s.SetScore(first.ID, owner.ID, 4))
	_, err = s.Undo(first.Event)
	ok(t, err)
	wantErr(t, s.SetScore(first.ID, owner.ID, 5), ErrNotFound) // it was never drunk
	asked(0)

	second := take()
	if len(second.Scores) != 0 {
		t.Fatalf("the scores of the undone tasting came along: %+v", second)
	}
	c.add(time.Hour)
	for _, score := range []int{-1, 6} {
		wantErr(t, s.SetScore(second.ID, owner.ID, score), ErrInvalid)
	}
	wantErr(t, s.SetScore(second.ID, 99, 3), ErrInvalid)
	wantErr(t, s.SetScore(99, owner.ID, 3), ErrNotFound)
	wantErr(t, s.SetWords(second.ID, owner.ID, "fin"), ErrInvalid) // no score yet
	ok(t, s.SetScore(second.ID, owner.ID, 2))
	ok(t, s.SetScore(second.ID, owner.ID, 4)) // a slip of the finger
	asked(1)                                  // one answer is missing
	ok(t, s.SetScore(second.ID, kari.ID, 3))  // meant for the other one
	asked(0)
	ok(t, s.SetScore(second.ID, kari.ID, 0))
	ok(t, s.SetScore(second.ID, kari.ID, 0)) // two phones
	asked(1)
	c.add(askFor)
	asked(0) // nobody wants to be asked about last week
	c.add(-askFor)
	ok(t, s.SetWords(second.ID, owner.ID, " Trengte\nluft "))
	ok(t, s.SetScore(second.ID, kari.ID, 5))
	asked(0)
	got, err := s.Tasting(second.ID)
	ok(t, err)
	if got.Scores[owner.ID] != (Score{4, "Trengte luft"}) || got.Scores[kari.ID].Score != 5 || got.Open || !got.Drunk {
		t.Fatalf("after both answered: %+v", got)
	}
	ok(t, s.SetScore(second.ID, owner.ID, 0)) // words are not thrown away with a tap
	if got, err := s.Tasting(second.ID); err != nil || got.Scores[owner.ID].Words == "" {
		t.Fatalf("the words are gone: %+v, %v", got, err)
	}

	// The name and the day are corrected together or not at all. The bottle stays out, and the old name is in the history.
	hytta, long := "Hytta", strings.Repeat("x", maxName+1)
	wantErr(t, s.EditTasting(second.ID, barolo, &long, t0), ErrInvalid)
	wantErr(t, s.EditTasting(second.ID, label.Reading{Region: "Rioja"}, &hytta, t0), ErrInvalid)
	if now, err := s.Tasting(second.ID); err != nil || !now.At.Equal(got.At) || now.Place != "" || now.Bottle.Wine != muga {
		t.Fatalf("half of a correction was saved: %+v, %v", now, err)
	}
	ok(t, s.EditTasting(second.ID, barolo, &hytta, t0.AddDate(0, 0, -2)))
	now, err := s.Tasting(second.ID)
	ok(t, err)
	if now.Bottle.Wine != barolo || now.Bottle.InCabinet || now.Place != hytta || now.At.Day() != t0.Day()-2 || len(now.Scores) != 2 {
		t.Fatalf("after the correction: %+v", now)
	}
	events, err := s.Events(1)
	ok(t, err)
	if events[0].Kind != KindEdit || events[0].Before.Wine != muga {
		t.Fatalf("the correction is not in the history: %+v", events[0])
	}
	check(t, s)

	ok(t, s.CloseTasting(second.ID, false)) // a gift after all
	if list, err := s.Tastings(); err != nil || len(list) != 0 {
		t.Fatalf("a wine that was not drunk is in the list: %+v, %v", list, err)
	}
	if list, err := s.NotDrunk(); err != nil || len(list) != 1 || list[0].ID != second.ID {
		t.Fatalf("a wine that was not drunk cannot be found again: %+v, %v", list, err)
	}
	ok(t, s.SetScore(second.ID, owner.ID, 4))
	if list, err := s.Tastings(); err != nil || len(list) != 1 {
		t.Fatalf("a score does not bring it back: %+v, %v", list, err)
	}
	ok(t, s.RemovePerson(kari.ID))
	wantErr(t, s.SetScore(second.ID, kari.ID, 1), ErrInvalid)
}

// A wine from somewhere else uses the queue, and must never end up in the cabinet or be in the way of it.
func TestTastingElsewhere(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	add := func(n int) (photo, tasting int64) {
		t.Helper()
		hash, image, thumb := img(n)
		photo, created, err := s.AddTasting(hash, image, thumb, time.Time{})
		ok(t, err)
		p, err := s.Photo(photo)
		ok(t, err)
		if !created || p.Tasting == 0 {
			t.Fatalf("photo %d: created %v, tasting %d", n, created, p.Tasting)
		}
		if again, created, err := s.AddTasting(hash, image, thumb, time.Time{}); again != photo || created || err != nil {
			t.Fatalf("the same upload again: %d %v %v", again, created, err)
		}
		return photo, p.Tasting
	}
	claim := func() {
		t.Helper()
		if job, found, err := s.ClaimNext(); err != nil || !found || !job.Tasting {
			t.Fatalf("claimed %+v, %v, %v", job, found, err)
		}
	}
	name := func(tasting int64, want label.Reading) {
		t.Helper()
		if got, err := s.Tasting(tasting); err != nil || got.Bottle.Wine != want || got.Open {
			t.Fatalf("%+v, %v, want %v", got, err, want)
		}
	}

	photo, read := add(1)
	claim()
	_, err := s.Finish(photo, barolo, "m", "{}")
	ok(t, err)
	name(read, barolo)
	if p, err := s.Photo(photo); err != nil || p.State != StateDone {
		t.Fatalf("%+v, %v", p, err)
	}

	photo, typed := add(2) // the name was typed while the model was off
	ok(t, s.EditTasting(typed, muga, nil, time.Time{}))
	claim()
	_, err = s.Finish(photo, barolo, "m", "{}")
	ok(t, err)
	name(typed, muga)

	photo, failed := add(3)
	for range maxAttempts {
		claim()
		ok(t, s.Fail(photo))
	}
	if list, err := s.Waiting(); err != nil || len(list) != 0 {
		t.Fatalf("waits as an intake: %+v, %v", list, err)
	}
	_, err = s.ConfirmIn(photo, muga, 1)
	wantErr(t, err, ErrInvalid)

	// It does not stop an automatic removal, as an intake that waits does.
	in := func(n int) {
		t.Helper()
		hash, image, thumb := img(n)
		p, _, err := s.AddPhoto(In, hash, image, thumb)
		ok(t, err)
		_, _, err = s.ClaimNext()
		ok(t, err)
		_, err = s.Finish(p, cynanque, "m", "{}")
		ok(t, err)
		_, err = s.ConfirmIn(p, cynanque, 2)
		ok(t, err)
	}
	in(4)
	hash, image, thumb := img(5)
	out, _, err := s.AddPhoto(Out, hash, image, thumb)
	ok(t, err)
	_, _, err = s.ClaimNext()
	ok(t, err)
	if event, err := s.Finish(out, cynanque, "m", "{}"); err != nil || event == 0 {
		t.Fatalf("the bottle was not removed: %d, %v", event, err)
	}

	wantErr(t, s.EditTasting(failed, label.Reading{Region: "Rioja"}, nil, time.Time{}), ErrInvalid)
	ok(t, s.EditTasting(failed, muga, nil, time.Time{}))
	name(failed, muga)
	if p, err := s.Photo(photo); err != nil || p.State != StateDone {
		t.Fatalf("%+v, %v", p, err)
	}
	if n := must(s.Places())[0].Wines(); n != 0 {
		t.Fatalf("%d bottles in the cabinet", n)
	}
}

// The day comes from the photo when that can be right, and can be corrected.
func TestTastingDay(t *testing.T) {
	t.Parallel()
	s, c := open(t)
	var first int64
	for i, x := range []struct{ taken, want time.Time }{
		{t0.AddDate(0, 0, -14), t0.AddDate(0, 0, -14)},
		{time.Time{}, t0},
		{t0.Add(time.Minute), t0},     // a clock that is wrong
		{time.UnixMilli(0).UTC(), t0}, // a clock that was never set
	} {
		hash, image, thumb := img(i)
		photo, _, err := s.AddTasting(hash, image, thumb, x.taken)
		ok(t, err)
		p, err := s.Photo(photo)
		ok(t, err)
		if got, err := s.Tasting(p.Tasting); err != nil || !got.At.Equal(x.want) {
			t.Fatalf("taken %v: at %v (%v), want %v", x.taken, got.At, err, x.want)
		}
		if i == 0 {
			first = p.Tasting
		}
	}
	if list, err := s.Tastings(); err != nil || len(list) != 4 || list[3].ID != first {
		t.Fatalf("the oldest is not last: %+v, %v", list, err)
	}

	day := func(at time.Time) time.Time {
		y, m, d := at.Local().Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
	}
	at := func(want time.Time) {
		t.Helper()
		if got, err := s.Tasting(first); err != nil || !got.At.Equal(want) {
			t.Fatalf("at %v (%v), want %v", got.At, err, want)
		}
	}
	ok(t, s.EditTasting(first, label.Reading{}, nil, day(t0.AddDate(0, 0, -3))))
	at(t0.AddDate(0, 0, -3)) // the same time of the day
	c.add(-time.Minute)
	ok(t, s.EditTasting(first, label.Reading{}, nil, day(t0)))
	at(t0.Add(-time.Minute)) // not later than now
	for _, bad := range []time.Time{day(t0.AddDate(0, 0, 1)), day(time.UnixMilli(0))} {
		wantErr(t, s.EditTasting(first, label.Reading{}, nil, bad), ErrInvalid)
	}
	wantErr(t, s.EditTasting(99, label.Reading{}, nil, day(t0)), ErrNotFound)
	at(t0.Add(-time.Minute))
}
