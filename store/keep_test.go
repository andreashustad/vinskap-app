package store

import (
	"testing"

	"vinskap/label"
)

func TestKeep(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	n := 0
	in := func(w label.Reading) (event, bottle int64) {
		t.Helper()
		n++
		hash, image, thumb := img(n)
		p, _, err := s.AddPhoto(In, hash, image, thumb)
		ok(t, err)
		event, err = s.ConfirmIn(p, w, 1) // typed, before the model got to it
		ok(t, err)
		e, err := s.Event(event)
		ok(t, err)
		return event, e.Bottle.ID
	}
	saved := func(want ...bool) {
		t.Helper()
		wines, err := s.Wines()
		ok(t, err)
		if len(wines) != len(want) {
			t.Fatalf("%d wines, want %d", len(wines), len(want))
		}
		for i, w := range wines {
			if w.Kept() != want[i] {
				t.Errorf("%v is saved: %v", w.Bottles[0].Wine, w.Kept())
			}
		}
	}
	event, one := in(muga)
	_, two := in(muga)
	in(barolo)
	saved(false, false)
	ok(t, s.SetKeep(two, true)) // the wine, not the bottle
	saved(true, false)
	_, three := in(muga)
	_, err := s.AddAnother(event, "token")
	ok(t, err)
	wines, err := s.Wines()
	ok(t, err)
	for _, b := range wines[0].Bottles {
		if !b.Keep {
			t.Errorf("bottle %d came in later, or was there, and has no mark", b.ID)
		}
	}
	out, err := s.RemoveBottle(three)
	ok(t, err)
	if e, err := s.Event(out); err != nil || !e.Bottle.Keep {
		t.Error("the receipt cannot say that the wine was saved:", err)
	}
	ok(t, s.SetKeep(one, false))
	saved(false, false)
	wantErr(t, s.SetKeep(three, true), ErrConflict) // it is not in the cabinet
	wantErr(t, s.SetKeep(99, true), ErrNotFound)

	// All gone, and bought again: nobody has said that these are saved.
	ok(t, s.SetKeep(one, true))
	for _, b := range wines[0].Bottles {
		if b.ID != three {
			_, err := s.RemoveBottle(b.ID)
			ok(t, err)
		}
	}
	_, again := in(muga)
	saved(false, false)
	_, err = s.RemoveBottle(again)
	ok(t, err)
	_, err = s.AddAnother(1, "one more of the first") // the first one had the mark when it was drunk
	ok(t, err)
	saved(false, false)
	if events, err := s.Events(0); err != nil || len(events) != 12 {
		t.Errorf("%d events, %v: the mark is not history", len(events), err)
	}
}

// The model is slow, and the owner types the name. What the model says afterwards must change nothing.
func TestTypedBeforeTheReading(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	hash, image, thumb := img(1)
	photo, _, err := s.AddPhoto(In, hash, image, thumb)
	ok(t, err)
	if n, first, err := s.Queued(); err != nil || n != 1 || first != photo {
		t.Fatal(n, first, err)
	}
	_, _, err = s.ClaimNext()
	ok(t, err)
	event, err := s.ConfirmIn(photo, muga, 2)
	ok(t, err)
	_, err = s.Finish(photo, barolo, "m", "{}")
	wantErr(t, err, ErrConflict)
	wantErr(t, s.SuggestDrink(photo, label.Drink{Kind: "whisky"}), ErrConflict)
	if e, err := s.Event(event); err != nil || e.Bottle.Wine != muga || e.Bottle.Read != nil {
		t.Fatalf("%+v, %v", e.Bottle, err)
	}
	if n, first, err := s.Queued(); err != nil || n != 0 || first != 0 {
		t.Fatal(n, first, err)
	}
	if again, err := s.ConfirmIn(photo, muga, 2); again != event {
		t.Errorf("the same form again: %d, %v", again, err)
	}
	_, err = s.Undo(event) // back in the queue, as every photo without a reading
	ok(t, err)
	if p, err := s.Photo(photo); err != nil || p.State != StateQueued {
		t.Errorf("%+v, %v", p, err)
	}
}
