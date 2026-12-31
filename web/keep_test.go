package web

import (
	"crypto/sha256"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"vinskap/label"
	"vinskap/store"
)

func TestTypeInByHand(t *testing.T) {
	a := newApp(t) // the model is off
	has := func(path string, parts ...string) string {
		t.Helper()
		body := a.get(path)
		for _, p := range parts {
			if !strings.Contains(body, p) {
				t.Errorf("%s lacks %q", path, p)
			}
		}
		return body
	}
	id, _, err := a.st.AddPhoto(store.In, sha256.Sum256([]byte("1")), picture(4, 4), picture(2, 2))
	if err != nil {
		t.Fatal(err)
	}
	here := photoURL(id)
	has("/", `<a class="notice" href="`+here+`">1 bilde venter`, "Skriv inn selv")
	if body := has(here, here+"?selv=1"); strings.Contains(body, `name="producer"`) {
		t.Error("the page that waits has text fields")
	}
	if err := a.st.SetShelf(id, 4); err != nil {
		t.Fatal(err)
	}
	if body := has(here+"?selv=1&ny=1", `name="producer"`, "Lagre, hylle 4", `name="ny" value="1"`); strings.Contains(body, `http-equiv="refresh"`) {
		t.Error("the page with the text fields reloads itself")
	}
	if w := a.do(post(here+"/confirm", url.Values{"fields": {"1"}, "shelf": {"4"}, "ny": {"1"}})); w.Code != 400 {
		t.Error("a bottle without a name:", w.Code)
	}
	w := a.do(post(here+"/confirm", url.Values{"fields": {"1"}, "shelf": {"4"}, "ny": {"1"}, "wine": {"<b>Barolo"}, "vintage": {"2020"}}))
	receipt := w.Header().Get("Location")
	if w.Code != 303 || !strings.HasPrefix(receipt, "/event/") {
		t.Fatal(w.Code, receipt)
	}
	has(receipt, "Satt inn", "&lt;b&gt;Barolo", "2020")
	if strings.Contains(a.get("/"), "venter") {
		t.Error("the photo still waits")
	}
}

// A page that loads itself again would throw away what somebody types, and could do it while the camera is open.
func TestPagesThatRefreshThemselves(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("a@example.com"); err != nil {
		t.Fatal(err)
	}
	wine := label.Reading{Producer: "Muga"}
	if _, err := a.st.ConfirmIn(a.read(store.In, "1", wine), wine, 1); err != nil {
		t.Fatal(err)
	}
	_, err := a.st.AddBack(1, [32]byte{1}, picture(4, 4), picture(2, 2))
	in, _, err2 := a.st.AddPhoto(store.In, [32]byte{2}, picture(4, 4), picture(2, 2))
	if err := errors.Join(err, err2, a.st.SetShelf(in, 4)); err != nil {
		t.Fatal(err)
	}
	a.do(upload("/upload/ute", picture(8, 9)))
	if err := a.st.SetScore(1, 1, 4); err != nil {
		t.Fatal(err)
	}
	here := photoURL(in)
	for _, on := range []bool{false, true} {
		if on {
			a.h = New(one(a.st, awake{}), Config{Hosts: []string{"example.com"}})
		}
		for path, refreshes := range map[string]bool{here: true, here + "?selv=1": false, "/drukket/1": true, "/back/1": true, "/wine/1": false} {
			body := a.get(path)
			if got := strings.Contains(body, `http-equiv="refresh"`); got != (refreshes && on) {
				t.Errorf("%s with the model on %v: refreshes %v", path, on, got)
			}
			if path == "/drukket/1" && !strings.Contains(body, `href="/drukket"`) {
				t.Error(path, "has no way out")
			}
			if refreshes && on && regexp.MustCompile(`capture=|<textarea|<select|<input (id|name)=`).MatchString(body) {
				t.Errorf("%s has a camera or a field, and refreshes: %s", path, body)
			}
		}
	}
}

// awake is a worker whose model is on, but has not answered yet.
type awake struct{ noModel }

func (awake) ModelOK() bool { return true }

func TestSavedForAnOccasion(t *testing.T) {
	a := newApp(t)
	w := label.Reading{Producer: "Vinory", Wine: "Barolo", Vintage: 2020}
	for _, seed := range []string{"1", "2"} {
		if _, err := a.st.ConfirmIn(a.read(store.In, seed, w), w, 3); err != nil {
			t.Fatal(err)
		}
	}
	spar := func(on string) {
		t.Helper()
		if w := a.do(post("/bottle/1/spar", url.Values{"spar": {on}})); w.Code != 303 || w.Header().Get("Location") != "/wine/1" {
			t.Fatal(w.Code, w.Header())
		}
	}
	marked := func(want bool, paths ...string) {
		t.Helper()
		for _, path := range paths {
			body := strings.ToLower(a.get(path))
			if got := strings.Contains(body, ">spares<") || strings.Contains(body, "dere sparer på denne"); got != want {
				t.Errorf("%s says that the wine is saved: %v", path, got)
			}
		}
	}
	marked(false, "/", "/wine/1", "/shelf/3")
	spar("1")
	marked(true, "/", "/?sort=pris", "/wine/1", "/wine/2", "/shelf/3")
	receipt := a.do(post("/bottle/2/remove", nil)).Header().Get("Location") // one tap, as before
	if body := a.get(receipt); !strings.Contains(body, "Denne skulle dere spare på") || !strings.Contains(body, "/undo") {
		t.Error("the receipt does not say that the wine was saved")
	}
	spar("0")
	marked(false, "/", "/wine/1", "/shelf/3")
	if w := a.do(post("/bottle/99/spar", url.Values{"spar": {"1"}})); w.Code != 404 {
		t.Error(w.Code)
	}
	if body := a.get("/"); !strings.Contains(body, "Nebbiolo") || !strings.Contains(body, "Italia") || !strings.Contains(body, "oksefilet") {
		t.Error("the list cannot be searched by grape, country and food")
	}
}
