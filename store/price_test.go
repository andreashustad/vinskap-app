package store

import (
	"testing"

	"vinskap/label"
)

func TestPrices(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	in := func(n int, w label.Reading, shelf int) (event, bottle int64) {
		t.Helper()
		hash, image, thumb := img(n)
		p, _, err := s.AddPhoto(In, hash, image, thumb)
		ok(t, err)
		_, _, err = s.ClaimNext()
		ok(t, err)
		_, err = s.Finish(p, w, "m", "{}")
		ok(t, err)
		event, err = s.ConfirmIn(p, w, shelf)
		ok(t, err)
		e, err := s.Event(event)
		ok(t, err)
		return event, e.Bottle.ID
	}
	costs := func(w label.Reading, want int) {
		t.Helper()
		said, err := s.Said()
		ok(t, err)
		if got := said(w).Price; got != want {
			t.Fatalf("%v costs %d, want %d", w, got, want)
		}
	}
	younger := muga
	younger.Vintage++

	_, one := in(1, muga, 1)
	event, two := in(2, muga, 2)
	_, other := in(3, barolo, 3)
	costs(muga, 0)
	ok(t, s.SetPrice(two, 300)) // for the wine, not for the bottle
	costs(muga, 300)
	costs(barolo, 0)
	costs(younger, 0)

	third, err := s.AddAnother(event, "token") // one more needs no answer
	ok(t, err)
	costs(muga, 300)
	e, err := s.Event(third)
	ok(t, err)
	ok(t, s.Edit(e.Bottle.ID, younger, 2)) // it was another vintage, so nobody has said what that one costs
	costs(younger, 0)
	ok(t, s.SetPrice(e.Bottle.ID, 350))
	costs(younger, 350)
	costs(muga, 300)

	ok(t, s.Edit(other, cynanque, 3))
	ok(t, s.SetPrice(other, 150))
	ok(t, s.Edit(other, barolo, 3)) // a corrected name keeps the price
	costs(barolo, 150)
	costs(cynanque, 0)

	for _, b := range []int64{one, two} { // drunk, and bought again
		_, err := s.RemoveBottle(b)
		ok(t, err)
	}
	in(4, muga, 1)
	costs(muga, 300)
	ok(t, s.SetPrice(one, 0))
	costs(muga, 0)

	// The years to drink it follow the same rules, and live beside the price.
	years := func(w label.Reading, from, to int) {
		t.Helper()
		said, err := s.Said()
		ok(t, err)
		if x := said(w); x.From != from || x.To != to {
			t.Fatalf("%v: %+v, want %d to %d", w, x, from, to)
		}
	}
	ok(t, s.SetPrice(other, 150))
	ok(t, s.SetWindow(other, 2028, 2035))
	years(barolo, 2028, 2035)
	years(muga, 0, 0)
	costs(barolo, 150)
	ok(t, s.SetWindow(other, 0, 2030)) // only the last year
	years(barolo, 0, 2030)
	ok(t, s.SetPrice(other, 0))
	years(barolo, 0, 2030)
	ok(t, s.SetWindow(other, 0, 0))
	years(barolo, 0, 0)
	for _, bad := range [][2]int{{2030, 2029}, {2030, 0}, {0, 1899}, {0, lastYear + 1}, {-1, 2030}} {
		wantErr(t, s.SetWindow(other, bad[0], bad[1]), ErrInvalid)
	}
	wantErr(t, s.SetWindow(99, 0, 2030), ErrNotFound)

	for _, bad := range []int{-1, maxPrice + 1} {
		wantErr(t, s.SetPrice(one, bad), ErrInvalid)
	}
	wantErr(t, s.SetPrice(99, 100), ErrNotFound)
	if n, err := s.Events(0); err != nil || len(n) != 10 {
		t.Fatalf("%d events, %v: a price is not history", len(n), err)
	}
}

// A bottle that was counted as the wrong wine must not bring along what was said about that one.
func TestCorrectedToAKnownWine(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	n := 0
	in := func(w label.Reading) int64 {
		t.Helper()
		n++
		hash, image, thumb := img(n)
		p, _, err := s.AddPhoto(In, hash, image, thumb)
		ok(t, err)
		event, err := s.ConfirmIn(p, w, 1)
		ok(t, err)
		e, err := s.Event(event)
		ok(t, err)
		return e.Bottle.ID
	}
	is := func(w label.Reading, want Said, keep bool) {
		t.Helper()
		said, err := s.Said()
		ok(t, err)
		same, err := s.SameWine(Bottle{Wine: w})
		ok(t, err)
		if got := said(w); got != want || isKept(same) != keep {
			t.Errorf("%v: %+v, saved %v, want %+v, %v", w, got, isKept(same), want, keep)
		}
	}
	say := func(bottle int64, x Said, keep bool) {
		t.Helper()
		ok(t, s.SetPrice(bottle, x.Price))
		ok(t, s.SetWindow(bottle, x.From, x.To))
		ok(t, s.SetKeep(bottle, keep))
	}
	dear, cheap := Said{500, 2028, 2040}, Said{200, 2024, 2026}
	say(in(barolo), dear, false)
	in(muga)
	wrong := in(muga)
	say(wrong, cheap, true)
	ok(t, s.Edit(wrong, barolo, 1))
	is(barolo, dear, false)
	is(muga, cheap, true)
	ok(t, s.Edit(wrong, muga, 1)) // and back again
	is(barolo, dear, false)
	is(muga, cheap, true)

	// Alone under a name that was read wrongly: what was said is about this bottle, and it is the newest answer.
	alone := in(cynanque)
	say(alone, Said{520, 2029, 2041}, true)
	ok(t, s.Edit(alone, barolo, 1))
	is(barolo, Said{520, 2029, 2041}, true)

	// All of them together to a new name: nothing is lost on the way. Together they count as one that was alone.
	young, old := label.Reading{Producer: "Buhl", Wine: "Riesling", Vintage: 2024}, label.Reading{Producer: "Buhl", Wine: "Riesling", Vintage: 2023}
	in(young)
	one := in(young)
	in(young)
	say(one, cheap, true)
	ok(t, s.EditAll(one, old, 1))
	is(old, cheap, true)
	is(young, Said{}, false)
	say(one, dear, false)
	ok(t, s.EditAll(one, muga, 1))
	is(muga, dear, true)

	// The one that goes first has no price of its own, and is there already when the next one comes.
	first := in(label.Reading{Producer: "Read wrongly"})
	priced := in(young)
	ok(t, s.SetPrice(priced, 210))
	in(young) // nor the one that goes last
	ok(t, s.Edit(first, young, 1))
	ok(t, s.EditAll(priced, old, 1))
	is(old, Said{Price: 210}, false)
}
