package store

import (
	"strings"
	"testing"
	"time"

	"vinskap/label"
)

// The shopping list looks after itself: a wine that they liked is offered when it is gone, and crossed off when it comes in.
func TestShoppingList(t *testing.T) {
	t.Parallel()
	s, c := open(t)
	owner, err := s.SetOwner("a@example.com")
	ok(t, err)
	ok(t, s.SavePerson("Kari", "kari@example.com"))
	kari, err := s.PersonByEmail("kari@example.com")
	ok(t, err)
	lists := func(open, done, gone int) {
		t.Helper()
		o, d, err := s.Wishes()
		ok(t, err)
		g, err := s.RunOut()
		ok(t, err)
		if len(o) != open || len(d) != done || len(g) != gone {
			t.Fatalf("%d on the list, %d crossed off, %d gone, want %d, %d, %d", len(o), len(d), len(g), open, done, gone)
		}
	}
	take := func(bottle int64) int64 {
		t.Helper()
		event, err := s.RemoveBottle(bottle)
		ok(t, err)
		got, err := s.TastingOf(event)
		ok(t, err)
		c.add(time.Minute)
		return got.ID
	}

	_, first, _ := intake(t, s, 1, muga, 1)
	_, second, _ := intake(t, s, 2, muga18, 1)
	_, other, _ := intake(t, s, 3, barolo, 1)
	drunk := take(first)
	ok(t, s.SetScore(drunk, owner.ID, 5))
	lists(0, 0, 0) // another year of it is left
	last := take(second)
	ok(t, s.SetScore(last, owner.ID, 4))
	ok(t, s.SetScore(take(other), owner.ID, 5))
	lists(0, 0, 2)
	bad, err := s.RunOut()
	ok(t, err)
	if bad[0].Bottle.Wine != barolo || bad[1].Times != 2 || bad[1].Average[owner.ID] != 4.5 || bad[1].Bottle.Wine.Vintage != 0 {
		t.Fatalf("the best is not first, or two years are not one wine: %+v", bad)
	}
	ok(t, s.SetScore(last, kari.ID, 2))
	lists(0, 0, 1) // one of them does not want it again
	ok(t, s.SetScore(last, kari.ID, 5))

	ok(t, s.As(kari.ID).AddWish(second, 0, ""))
	ok(t, s.AddWish(first, 0, "")) // another year of the same wine
	ok(t, s.AddWish(0, last, ""))  // and from its page under Drukket
	ok(t, s.AddWish(0, 0, " Noe\nbobler "))
	ok(t, s.AddWish(0, 0, "noe bobler"))
	lists(2, 0, 1)
	open, _, err := s.Wishes()
	ok(t, err)
	if open[0].Words != "Noe bobler" || open[1].Who != "Kari" || open[1].Bottle.Wine != muga18 {
		t.Fatalf("%+v", open)
	}
	for _, words := range []string{"", " \n", strings.Repeat("ø", maxWish+1)} {
		wantErr(t, s.AddWish(0, 0, words), ErrInvalid)
	}
	wantErr(t, s.AddWish(99, 0, ""), ErrNotFound)
	wantErr(t, s.AddWish(0, 99, ""), ErrNotFound)
	wantErr(t, s.CrossOff(99, true), ErrNotFound)

	_, bottle, in := intake(t, s, 4, muga, 2) // the shop had another year
	lists(1, 1, 1)
	_, err = s.Undo(in)
	ok(t, err)
	lists(2, 0, 1) // it was not that wine after all
	_, bottle, in = intake(t, s, 5, muga18, 2)
	lists(1, 1, 1)
	ok(t, s.AddWish(bottle, 0, "")) // one more while there is one
	lists(2, 1, 1)
	_, err = s.AddAnother(in, "t")
	ok(t, err)
	lists(1, 2, 1)

	ok(t, s.CrossOff(open[0].ID, true))
	lists(0, 3, 1)
	ok(t, s.CrossOff(open[0].ID, false))
	lists(1, 2, 1)
	ok(t, s.AddWish(other, 0, ""))
	lists(2, 2, 0)
	open, _, err = s.Wishes()
	ok(t, err)
	c.add(time.Minute)
	ok(t, s.CrossOff(open[0].ID, true))
	lists(1, 3, 0) // bought, and not in the cabinet yet: do not offer it again
	c.add(doneTime)
	lists(1, 0, 0)

	// Only a year or an area on the label: not one wine, and nothing to buy again.
	before, err := s.Verdicts()
	ok(t, err)
	for i, w := range []label.Reading{{Vintage: 2019}, {Vintage: 2021}, {Region: "Rioja"}} {
		hash, image, thumb := img(20 + i)
		photo, _, err := s.AddTasting(hash, image, thumb, time.Time{})
		ok(t, err)
		claim(t, s, photo)
		_, err = s.Finish(photo, w, "m", "{}")
		ok(t, err)
		p, err := s.Photo(photo)
		ok(t, err)
		ok(t, s.SetScore(p.Tasting, owner.ID, 5))
	}
	if after, err := s.Verdicts(); err != nil || len(after) != len(before)+3 {
		t.Errorf("%d wines after three without a name, want %d (%v)", len(after), len(before)+3, err)
	}
	lists(1, 0, 0)

	// Two wines from somewhere else that nobody has read yet are not the same wine.
	for i := range 2 {
		hash, image, thumb := img(10 + i)
		photo, _, err := s.AddTasting(hash, image, thumb, time.Time{})
		ok(t, err)
		p, err := s.Photo(photo)
		ok(t, err)
		ok(t, s.AddWish(0, p.Tasting, ""))
		if on, err := s.Wished(label.Reading{}, p.Tasting); err != nil || !on {
			t.Fatal("not on the list:", err)
		}
		ok(t, s.EditTasting(p.Tasting, []label.Reading{cynanque, muga}[i], nil, time.Time{}))
	}
	lists(3, 0, 0)
	if on, err := s.Wished(cynanque, 0); err != nil || !on {
		t.Error("the name that came later is not used:", err)
	}
	if list, err := s.Verdicts(); err != nil || len(list) != 6 {
		t.Errorf("%d wines were drunk, want 6 (%v)", len(list), err)
	}
}
