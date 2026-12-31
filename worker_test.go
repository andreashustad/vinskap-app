package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
	"vinskap/web"
)

// fakeModel answers as the model server does.
type fakeModel struct {
	mu     sync.Mutex
	off    bool
	bad    string // the model with this name fails
	answer string
	second string // when set, the answer to every call after the first
	kind   string // what is in the bottle, when it is not wine. That question is not counted
	calls  int
	last   string        // the last request
	hold   chan struct{} // when set, the next call waits for it
	// When set, it answers instead of all the above. The question is "kind", "drink", or "label" for anything else. Empty means that the call fails.
	ask func(ctx context.Context, question string) string
}

func (m *fakeModel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body) // to the end, which lets the server notice a client that goes away
	asksKind := bytes.Contains(body, []byte("What kind of drink"))
	m.mu.Lock()
	if ask := m.ask; ask != nil && r.URL.Path != "/health" {
		m.mu.Unlock()
		question := "label"
		if asksKind {
			question = "kind"
		} else if bytes.Contains(body, []byte("It is a spirit")) {
			question = "drink"
		}
		if answer := ask(r.Context(), question); answer != "" {
			complete(w, answer)
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		return
	}
	off, answer, hold := m.off || m.bad != "" && bytes.Contains(body, []byte(`"model":"`+m.bad+`"`)), m.answer, m.hold
	m.last = string(body)
	if asksKind {
		answer = `{"kind":"` + cmp.Or(m.kind, "wine") + `"}`
	} else if r.URL.Path != "/health" && !off {
		m.calls++
		m.hold = nil
		if m.second != "" && m.calls > 1 {
			answer = m.second
		}
	}
	m.mu.Unlock()
	switch {
	case off:
		w.WriteHeader(http.StatusServiceUnavailable)
	case r.URL.Path == "/health":
	default:
		if hold != nil {
			select {
			case <-hold:
			case <-r.Context().Done():
			}
		}
		complete(w, answer)
	}
}

func complete(w http.ResponseWriter, answer string) {
	json.NewEncoder(w).Encode(map[string]any{"usage": map[string]any{"prompt_tokens": 1600},
		"choices": []any{map[string]any{"message": map[string]any{"content": answer}}}})
}

func (m *fakeModel) set(change func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	change()
}

type rig struct {
	t     *testing.T
	st    *store.Store
	w     *worker
	model *fakeModel
	url   string
	http  *http.Client
	stop  func() // stops the worker and waits for it
	seed  uint8
}

func newRig(t *testing.T) *rig { return newRigWith(t, hosted{}, "") }

func newRigWith(t *testing.T, h hosted, key string) *rig {
	t.Parallel()
	m := &fakeModel{answer: `{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":null,"vintage":2021}`}
	modelServer := httptest.NewServer(m)
	var (
		st *store.Store
		w  *worker
	)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	homes, err := web.OpenHomes(filepath.Join(t.TempDir(), "v.db"), func(own *store.Store) web.Worker {
		st, w = own, h.worker(modelServer.URL, key, own)
		w.retry = 10 * time.Millisecond
		go func() { defer close(done); w.run(ctx) }()
		return w
	})
	if err != nil {
		t.Fatal(err)
	}

	app := httptest.NewUnstartedServer(nil)
	app.Config.Handler = web.New(homes, web.Config{Hosts: []string{app.Listener.Addr().String()}})
	app.Start()
	stop := func() { cancel(); <-done }
	t.Cleanup(func() {
		app.Close()
		stop()
		modelServer.Close()
		st.Close()
	})
	return &rig{t: t, st: st, w: w, model: m, url: app.URL, stop: stop,
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// get follows redirects and returns where it ended and what it says.
func (r *rig) get(path string) (string, string) {
	r.t.Helper()
	for {
		res, err := r.http.Get(r.url + path)
		if err != nil {
			r.t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode == http.StatusSeeOther {
			path = res.Header.Get("Location")
			continue
		}
		if res.StatusCode != http.StatusOK {
			r.t.Fatalf("GET %s: %d %s", path, res.StatusCode, body)
		}
		return path, string(body)
	}
}

func (r *rig) send(path, contentType string, body io.Reader) string {
	r.t.Helper()
	res, err := r.http.Post(r.url+path, contentType, body)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		b, _ := io.ReadAll(res.Body)
		r.t.Fatalf("POST %s: %d %s", path, res.StatusCode, b)
	}
	return res.Header.Get("Location")
}

func (r *rig) post(path string, kv ...string) string {
	r.t.Helper()
	form := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		form.Set(kv[i], kv[i+1])
	}
	return r.send(path, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
}

// snap uploads a new photo, each one different from the last.
func (r *rig) snap(direction string) string { return r.snapTo("/upload/" + direction) }

func (r *rig) snapTo(path string) string {
	r.t.Helper()
	r.seed += 40
	img := image.NewGray(image.Rect(0, 0, 16, 16))
	img.SetGray(0, 0, color.Gray{r.seed})
	for i := range img.Pix {
		img.Pix[i] = r.seed
	}
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	f, _ := m.CreateFormFile("photo", "label.jpg")
	jpeg.Encode(f, img, nil)
	m.Close()
	return r.send(path, m.FormDataContentType(), &b)
}

// confirm saves the bottle on an intake page with the values that the fake model reads.
func (r *rig) confirm(photo, vintage, shelf string, more ...string) string {
	r.t.Helper()
	return r.post(strings.TrimSuffix(photo, "?ny=1")+"/confirm", append([]string{"fields", "1", "producer", "Muga", "wine", "Rioja",
		"cuvee", "Seleccion Especial", "vintage", vintage, "shelf", shelf}, more...)...)
}

func (r *rig) bottles(shelf int) int {
	r.t.Helper()
	list, err := r.st.BottlesOnShelf(shelf)
	if err != nil {
		r.t.Fatal(err)
	}
	return len(list)
}

func (r *rig) waitFor(what string, ok func() bool) {
	r.t.Helper()
	for end := time.Now().Add(3 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			r.t.Fatal("timed out waiting for " + what)
		}
	}
}

func (r *rig) state(photo int64) store.State {
	p, err := r.st.Photo(photo)
	if err != nil {
		r.t.Fatal(err)
	}
	return p.State
}

func want(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(body, p) {
			t.Fatalf("page lacks %q:\n%s", p, body)
		}
	}
}

func TestInOutAndUndo(t *testing.T) {
	r := newRig(t)
	// In: the upload waits for the reading, and one shelf tap saves.
	photo := r.snap("in")
	_, body := r.get(photo)
	want(t, body, `value="Muga"`, `value="2021"`, "Hvor skal den stå?")
	receipt := r.confirm(photo, "2021", "3", "ny", "1")
	_, body = r.get(receipt)
	want(t, body, "Satt inn", "Hylle 3", "Én til, hylle 3", "Angre")
	if again := r.confirm(photo, "2021", "4"); again != receipt+"?allerede=1" {
		t.Fatal("double tap:", again)
	}

	// Out, certain: the upload alone removes the bottle.
	out := r.snap("out")
	at, body := r.get(out)
	want(t, body, "Fjernet automatisk", "Angre")
	if r.bottles(3) != 0 {
		t.Fatal("not removed")
	}
	// Undo leads back to the photo, which now lists the bottle and removes nothing by itself.
	back := r.post(at + "/undo")
	_, body = r.get(back)
	want(t, body, "Trykk på flasken du tok ut", `name="bottle" value="1"`)
	if back != strings.TrimSuffix(out, "?ny=1") || r.bottles(3) != 1 {
		t.Fatal("undo:", back, r.bottles(3))
	}
	removed := r.post(back+"/remove", "bottle", "1")
	if again := r.post(back+"/remove", "bottle", "1"); again != removed+"?allerede=1" {
		t.Fatal("double tap:", again)
	}
	r.post(removed + "/undo")

	// One more, twice with the same form.
	_, body = r.get(receipt)
	_, token, _ := strings.Cut(body, `name="token" value="`)
	token, _, _ = strings.Cut(token, `"`)
	more := r.post(receipt+"/another", "token", token)
	if again := r.post(receipt+"/another", "token", token); again != more+"?allerede=1" || r.bottles(3) != 2 {
		t.Fatal("one more:", again, r.bottles(3))
	}

	// Out, uncertain: another year is read than the cabinet holds. A tap removes one.
	r.model.set(func() { r.model.answer = strings.Replace(r.model.answer, "2021", "2019", 1) })
	out = r.snap("out")
	_, body = r.get(out)
	want(t, body, "Trykk på flasken du tok ut", "2 stk")
	r.get(strings.TrimSuffix(out, "?ny=1")) // opening a page changes nothing
	if r.bottles(3) != 2 {
		t.Fatal("removed without a tap")
	}

	// Without a photo: shelf, then bottle. Then undo.
	_, body = r.get("/shelf/3")
	want(t, body, `action="/bottle/1/remove"`, `href="/wine/1"`)
	removed = r.post("/bottle/1/remove")
	if again := r.post("/bottle/1/remove"); again != removed+"?allerede=1" {
		t.Fatal("double tap:", again)
	}
	undone := r.post(removed + "/undo")
	_, body = r.get(undone)
	want(t, body, "men angret")
	if undone != removed || r.bottles(3) != 2 {
		t.Fatal("undo:", undone, r.bottles(3))
	}
	if again := r.post(removed + "/undo"); !strings.HasSuffix(again, "?allerede=1") {
		t.Fatal("double undo:", again)
	}
}

// A home that is closed sends nothing to the model, which costs money. What waited is read when it is open again.
func TestClosedHomeIsNotRead(t *testing.T) {
	r := newRig(t)
	if err := r.st.Pause(true); err != nil {
		t.Fatal(err)
	}
	r.w.Wake()
	photo := r.snap("in") // the port without a login lets it through, like an upload that was on its way
	time.Sleep(50 * time.Millisecond)
	if r.model.set(func() {
		if r.model.calls != 0 {
			t.Error("asked the model", r.model.calls, "times")
		}
	}); r.state(1) != store.StateQueued {
		t.Error("the photo is", r.state(1))
	}
	if err := r.st.Pause(false); err != nil {
		t.Fatal(err)
	}
	r.w.Wake()
	r.waitFor("the reading", func() bool { return r.state(1) == store.StateReady })
	_, body := r.get(photo)
	want(t, body, `value="Muga"`)
}

func TestPhotoQueuedWhileModelIsOff(t *testing.T) {
	r := newRig(t)
	r.model.set(func() { r.model.off = true })
	first, second := r.snap("in"), r.snap("in")
	_, body := r.get(first)
	want(t, body, "Etiketten kan ikke leses akkurat nå. Bildet er lagret.", "Hvor skal den stå?")
	if strings.Contains(body, "http-equiv") || strings.Contains(body, `id="producer"`) {
		t.Fatal(body)
	}
	if at := r.post("/photo/1/confirm", "shelf", "5", "ny", "1"); at != "/photo/1?ny=1" || r.bottles(5) != 0 {
		t.Fatal(at, r.bottles(5))
	}
	_, body = r.get("/")
	want(t, body, "2 bilder venter på å bli lest. Det går ikke akkurat nå")

	r.model.set(func() { r.model.off = false })
	r.waitFor("both readings", func() bool { n, _ := r.st.QueuedCount(); return n == 0 })
	time.Sleep(50 * time.Millisecond) // a few more rounds of the worker
	r.model.set(func() {
		if r.model.calls != 4 { // both are new wines, so each label is read twice
			t.Error("model calls:", r.model.calls)
		}
	})
	_, body = r.get("/")
	want(t, body, "2 bilder inn venter på deg", `href="/photo/1"`)
	_, body = r.get("/photo/1")
	want(t, body, "Stemmer, hylle 5", `value="Muga"`)
	// A photo that was waiting leads to the next one, with the saved bottle and its undo.
	next := r.confirm(first, "2021", "5")
	if next != strings.TrimSuffix(second, "?ny=1")+"?lagret=1" {
		t.Fatal(next)
	}
	_, body = r.get(next)
	want(t, body, "Lagret: Muga", "/event/1/undo")
	// After undoing an intake its photo is open again.
	if at := r.post("/event/1/undo"); at != "/photo/1" || r.bottles(5) != 0 {
		t.Fatal(at, r.bottles(5))
	}
}

func TestDiscardAndShutdownDuringARead(t *testing.T) {
	r := newRig(t)
	hold := make(chan struct{})
	r.model.set(func() { r.model.off, r.model.hold = true, hold })
	r.snap("in")
	r.snap("in")
	r.model.set(func() { r.model.off = false })
	r.waitFor("the claim", func() bool { return r.state(1) == store.StateReading })
	r.post("/photo/1/discard")
	close(hold) // the answer to a discarded photo is dropped, and the worker carries on
	r.waitFor("the second photo", func() bool { return r.state(2) == store.StateReady })
	if r.state(1) != store.StateDiscarded {
		t.Fatal(r.state(1))
	}

	hold = make(chan struct{})
	defer close(hold)
	r.model.set(func() { r.model.hold, r.model.answer = hold, "nonsense" })
	r.post("/photo/1/restore")
	r.waitFor("the claim", func() bool { return r.state(1) == store.StateReading })
	r.stop()
	p, err := r.st.Photo(1)
	if err != nil || p.State != store.StateQueued || p.Attempts != 0 {
		t.Fatal("shutdown must release the photo:", p.State, p.Attempts, err)
	}
}

func TestOnlyLoopback(t *testing.T) {
	t.Parallel()
	for _, addr := range []string{"0.0.0.0:0", ":0", "[::]:0", "192.0.2.1:0", "example.com:80", "8095"} {
		if ln, err := listen(addr); err == nil {
			ln.Close()
			t.Error("accepted", addr)
		}
	}
	ln, err := listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	// A second copy must stop at the port, before it touches the database.
	db := filepath.Join(t.TempDir(), "v.db")
	if run(context.Background(), config{addr: ln.Addr().String(), db: db}) == nil {
		t.Error("started on a port that is taken")
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Error("a copy that could not start touched the database:", err)
	}
}

// The model is asked once per wine, after the bottle is confirmed, also when it was off at that moment.
func TestWineTypeIsAskedOnce(t *testing.T) {
	r := newRig(t)
	photo := r.snap("in")
	r.model.set(func() { r.model.off = true })
	r.confirm(photo, "2021", "3", "ny", "1")
	time.Sleep(30 * time.Millisecond)
	muga := label.Reading{Producer: "Muga", Wine: "Rioja", Cuvee: "Seleccion Especial", Vintage: 2021}
	if _, known, err := r.st.Origin(muga); known || err != nil {
		t.Fatal("typed while the model was off:", known, err)
	}
	r.model.set(func() { r.model.off, r.model.calls, r.model.answer = false, 0, `{"type":"red","country":"Spain"}` })
	r.post("/event/1/another", "token", "t") // no new wine
	r.post("/bottle/1", "producer", "Muga", "wine", "Rioja", "cuvee", "Seleccion Especial", "vintage", "2021", "shelf", "5")
	r.waitFor("the type", func() bool { _, known, _ := r.st.Origin(muga); return known })
	time.Sleep(50 * time.Millisecond)
	if o, _, _ := r.st.Origin(muga); o != (label.Origin{Kind: "red", Country: "Spain"}) {
		t.Error(o)
	}
	r.model.set(func() {
		if r.model.calls != 1 {
			t.Error("model calls:", r.model.calls)
		}
	})
}

// An answer about the type that cannot be used is not kept as "unknown" for good: the wine is left alone until the app starts
// again, and blocks no other wine.
func TestWineTypeWithoutAUsableAnswer(t *testing.T) {
	r := newRig(t)
	odd, next := r.snap("in"), r.snap("in")
	r.model.set(func() { r.model.off = true })
	r.confirm(odd, "2021", "3", "ny", "1")
	r.confirm(next, "2019", "3", "ny", "1")
	muga := label.Reading{Producer: "Muga", Wine: "Rioja", Cuvee: "Seleccion Especial", Vintage: 2019}
	r.model.set(func() {
		r.model.off, r.model.calls, r.model.answer, r.model.second = false, 0, "not JSON", `{"type":"red","country":"Spain"}`
	})
	r.w.Wake()
	r.waitFor("the type of the other wine", func() bool { o, _, _ := r.st.Origin(muga); return o.Kind == "red" })
	r.stop()

	muga.Vintage = 2021
	if _, known, err := r.st.Origin(muga); known || err != nil {
		t.Error("a broken answer is kept:", known, err)
	}
	asks := func(w *worker, want bool) {
		t.Helper()
		before := r.model.calls
		if w.classify(context.Background()); (r.model.calls > before) != want {
			t.Errorf("asked: %v, want %v", !want, want)
		}
	}
	asks(r.w, false)
	r.model.second = `{"type":null,"country":null}`
	asks(newWorker(r.st, r.w.model), true)
	if o, known, err := r.st.Origin(muga); !known || o != (label.Origin{}) || err != nil {
		t.Error("the model does not know, and that is an answer:", o, known, err)
	}
	asks(newWorker(r.st, r.w.model), false)
}

// "Én til på hylle N" is also pressed for the next bottle on the shelf, whatever wine it is. On 2026-12-23 it saved an
// Occhipinti as a Completo, and nobody noticed a Nizza from another vineyard.
func TestOneMoreReadsTheLabel(t *testing.T) {
	r := newRig(t)
	first := r.confirm(r.snap("in"), "2021", "3", "ny", "1")
	more := first + "/photo"
	reads := func(answer string) { r.model.set(func() { r.model.answer = answer }) }

	// The same wine: saved without a question, with its own photo.
	at := r.snapTo(more)
	_, body := r.get(at)
	want(t, body, "Satt inn", "Hylle 3: nå 2 stk", "/photo/2/image")
	if strings.Contains(body, "er kopiert") {
		t.Error("the year was read")
	}
	if !strings.HasPrefix(at, "/event/") {
		t.Fatal(at)
	}

	for name, c := range map[string]struct {
		answer  string
		similar bool
	}{
		"another wine":          {`{"producer":"Occhipinti","wine":"Il Frappato","cuvee":null,"region":null,"vintage":2021}`, false},
		"another vintage":       {`{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":null,"vintage":2019}`, false},
		"no vintage read":       {`{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":null,"vintage":null}`, true},
		"the same, but shorter": {`{"producer":"Muga","wine":"Rioja Especial","cuvee":null,"region":null,"vintage":2021}`, true},
	} {
		before := r.bottles(3)
		reads(c.answer)
		at := r.snapTo(more)
		_, body := r.get(at)
		if c.similar {
			want(t, body, "Ny vin, hylle 3", `class="notice row primary"`)
		} else {
			want(t, body, "Stemmer, hylle 3")
		}
		if r.bottles(3) != before || !strings.HasPrefix(at, "/photo/") {
			t.Errorf("%s: saved without a question, %s", name, at)
		}
		if strings.Contains(body, "Samme som Muga Rioja Seleccion Especial 2021<small>Lagre, hylle 3") != c.similar {
			t.Errorf("%s: the button for the known wine is wrong", name)
		}
		r.post(strings.TrimSuffix(at, "?ny=1") + "/discard")
	}

	// The model is off: the photo waits and nothing is saved.
	r.model.set(func() { r.model.off = true })
	_, body = r.get(r.snapTo(more))
	want(t, body, "Hylle 3 er valgt", "Etiketten kan ikke leses akkurat nå. Bildet er lagret.")
	if r.bottles(3) != 2 {
		t.Error("bottles:", r.bottles(3))
	}
}

// A special cuvée whose name was not read looks like the ordinary wine. The bottle is saved, and the receipt asks.
func TestOneMoreAsksAboutAnotherCuvee(t *testing.T) {
	r := newRig(t)
	const question = "Kan det være en annen vin?"
	add := func(cuvee, vintage string) string {
		return r.post(strings.TrimSuffix(r.snap("in"), "?ny=1")+"/confirm", "fields", "1", "ny", "1", "producer", "Muga", "wine", "Rioja", "cuvee", cuvee, "vintage", vintage, "shelf", "3")
	}
	r.model.set(func() {
		r.model.answer = `{"producer":"Muga","wine":"Rioja","cuvee":null,"region":null,"vintage":2021}`
	})
	ordinary := add("", "2021")
	add("", "2020")                   // another year of the same wine is not another wine
	add("Seleccion Especial", "2019") // the year on the label says that it is not this one
	at := r.snapTo(ordinary + "/photo")
	_, body := r.get(at)
	want(t, body, "Satt inn", "Hylle 3: nå 2 stk")
	if strings.Contains(body, question) {
		t.Error("asks without a reason")
	}

	add("Seleccion Especial", "2021")
	at = r.snapTo(ordinary + "/photo")
	_, body = r.get(at)
	want(t, body, "Hylle 3: nå 3 stk", question, "til denne, som dere har", `name="cuvee" value="Seleccion Especial"`)
	receipt, _, _ := strings.Cut(at, "?")
	if _, later := r.get(receipt); strings.Contains(later, question) {
		t.Error("asks again from the history")
	}
	e, err := r.st.Events(1)
	if err != nil || len(e) != 1 {
		t.Fatal(e, err)
	}
	bottle := "/bottle/" + strconv.FormatInt(e[0].Bottle.ID, 10)
	if to := r.post(bottle, "producer", "Muga", "wine", "Rioja", "cuvee", "Seleccion Especial", "vintage", "2021", "shelf", "3", "kvittering", strings.TrimPrefix(receipt, "/event/")); to != receipt {
		t.Fatal(to)
	}
	_, body = r.get(receipt)
	want(t, body, "Seleccion Especial", "Hylle 3: nå 2 stk")
}

// Only a wine that is new to the cabinet is read twice. The second reading gives a hint and never stands in the way.
func TestNewWineIsReadTwice(t *testing.T) {
	const hint = "Sjekk mot etiketten: <strong>Kalkstein</strong>"
	const riesling = `{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":"Kalkstein","vintage":2021}`
	for name, c := range map[string]struct {
		second string
		known  bool
		calls  int
		hint   bool
	}{
		"the readings differ":    {`{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":"Dry","vintage":2021}`, false, 2, true},
		"the readings agree":     {riesling, false, 2, false},
		"a broken second one":    {"not JSON", false, 2, false},
		"already in the cabinet": {"not JSON", true, 1, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			if c.known {
				r.confirm(r.snap("in"), "2021", "3", "ny", "1")
				muga := label.Reading{Producer: "Muga", Wine: "Rioja", Cuvee: "Seleccion Especial", Vintage: 2021}
				r.waitFor("the type", func() bool { _, known, _ := r.st.Origin(muga); return known })
			}
			r.model.set(func() { r.model.calls, r.model.answer, r.model.second = 0, riesling, c.second })
			photo := r.snap("in")
			_, body := r.get(photo)
			want(t, body, `value="Muga"`)
			if strings.Contains(body, hint) != c.hint {
				t.Errorf("hint: want %v\n%s", c.hint, body)
			}
			r.model.set(func() {
				if r.model.calls != c.calls {
					t.Error("model calls:", r.model.calls)
				}
			})
			r.confirm(photo, "2021", "4", "ny", "1")
			if r.bottles(4) != 1 {
				t.Error("one tap did not save the bottle")
			}
		})
	}
}

const (
	kalkstein = `{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":"Kalkstein","vintage":2021}`
	isWine    = `{"kind":"wine"}`
	isWhisky  = `{"kind":"whisky"}`
)

// Whatever the two extra questions about a new bottle are answered, the result is the same when they are asked at the same time as
// in turn. In turn is for the model on this machine, and for a hosted one when the limit of the day is near.
func TestExtraQuestions(t *testing.T) {
	const (
		fails = ""
		hangs = "hangs"
		dry   = `{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":"Dry","vintage":2021}`
		malt  = `{"maker":"The GlenAllachie","name":"Sherry","age":18,"alcohol":46}`
	)
	for name, c := range map[string]struct {
		kind, again, drink string
		doubt, maker       string // the maker is that of a drink, and empty for a wine
	}{
		"a wine, the readings differ":       {isWine, dry, "", "Kalkstein", ""},
		"a wine, the readings agree":        {isWine, kalkstein, "", "", ""},
		"a wine, the second is broken":      {isWine, "not JSON", "", "", ""},
		"a wine, the second fails":          {isWine, fails, "", "", ""},
		"the kind fails":                    {fails, dry, "", "Kalkstein", ""},
		"the kind is broken":                {"not JSON", dry, "", "Kalkstein", ""},
		"both fail":                         {fails, fails, "", "", ""},
		"a spirit":                          {isWhisky, dry, malt, "", "The GlenAllachie"},
		"a spirit that cannot be read":      {isWhisky, dry, fails, "", "Muga"},
		"a spirit, the second fails":        {isWhisky, fails, malt, "", "The GlenAllachie"},
		"a spirit does not wait for a hint": {isWhisky, hangs, malt, "", "The GlenAllachie"},
	} {
		for mode, m := range map[string]struct {
			hosted
			key    string
			atOnce bool
		}{
			"on this machine": {hosted{}, "", false},
			"near the limit":  {hosted{names: "reader", limit: 3}, "k3y", false}, // enough for them in turn
			"at once":         {hosted{names: "reader", limit: 4}, "k3y", true},
		} {
			t.Run(name+", "+mode, func(t *testing.T) {
				r := newRigWith(t, m.hosted, m.key)
				var (
					labels, open, met atomic.Int32
					both              = make(chan struct{})
				)
				r.model.set(func() {
					r.model.ask = func(ctx context.Context, question string) string {
						if question == "label" && labels.Add(1) == 1 {
							return kalkstein
						}
						if m.atOnce && question != "drink" { // neither is answered before both are asked
							if met.Add(1) == 2 {
								close(both)
							}
							select {
							case <-both:
							case <-ctx.Done():
							}
						}
						if open.Add(1) > 1 && !m.atOnce {
							t.Error("two questions at the same time")
						}
						defer open.Add(-1)
						answer := map[string]string{"kind": c.kind, "drink": c.drink, "label": c.again}[question]
						if answer == hangs {
							<-ctx.Done()
						}
						return answer
					}
				})
				r.snap("in") // waits for the result, but not as long as a question may take
				p, err := r.st.Photo(1)
				if err != nil || p.State != store.StateReady || p.Attempts != 0 || p.Reading == nil || p.Reading.Wine.Region != "Kalkstein" {
					t.Fatalf("%+v, %v", p, err)
				}
				if got := strings.Join(p.Doubt, " "); got != c.doubt {
					t.Errorf("doubt %q, want %q", got, c.doubt)
				}
				var d store.Drink
				if p.Drink != 0 {
					if d, err = r.st.Drink(p.Drink); err != nil || d.Kind != "whisky" {
						t.Errorf("%+v, %v", d, err)
					}
				}
				if d.Maker != c.maker {
					t.Errorf("the drink is by %q, want %q", d.Maker, c.maker)
				}
			})
		}
	}
}

// A maker that the guide does not know keeps the area from the label, so that the bottle has a type. The same at the intake and
// with the button "Det er ikke vin".
func TestIslayFromTheLabel(t *testing.T) {
	for maker, want := range map[string]string{"Finlaggan": "Islay", "Lagavulin": ""} {
		t.Run(maker, func(t *testing.T) {
			r := newRig(t)
			r.model.set(func() {
				r.model.ask = func(_ context.Context, question string) string {
					return map[string]string{"kind": isWhisky, "label": kalkstein,
						"drink": `{"maker":"` + maker + `","name":"Islay Single Malt Scotch Whisky","age":null,"alcohol":40}`}[question]
				}
			})
			r.snap("in")
			p, err := r.st.Photo(1)
			if err != nil || p.Drink == 0 {
				t.Fatalf("%+v, %v", p, err)
			}
			saved, err := r.st.Drink(p.Drink)
			if err != nil || saved.Maker != maker || saved.Name != want {
				t.Errorf("at the intake: %+v, %v", saved, err)
			}
			asked, err := r.w.Drink(context.Background(), []byte{0xff})
			if err != nil || asked.Maker != maker || asked.Name != want {
				t.Errorf("with the button: %+v, %v", asked, err)
			}
			if s := guide.SpiritOf(label.Drink{Maker: saved.Maker, Name: saved.Name, Kind: saved.Kind}); s == nil || s.Slug != "islay" {
				t.Errorf("the type is %+v", s)
			}
		})
	}
}

// The app stops, or the photo is discarded, while both extra questions are open. The first reading is there, so it is kept in the
// one case and dropped in the other.
func TestStopAndDiscardDuringTheExtraQuestions(t *testing.T) {
	for name, discard := range map[string]bool{"stop": false, "discard": true} {
		t.Run(name, func(t *testing.T) {
			r := newRigWith(t, hosted{names: "reader", limit: 99}, "k3y")
			var labels atomic.Int32
			asked, release := make(chan struct{}, 9), make(chan struct{})
			r.model.set(func() {
				r.model.ask = func(ctx context.Context, question string) string {
					if question == "label" && labels.Add(1) == 1 {
						return kalkstein
					}
					asked <- struct{}{}
					select {
					case <-release:
					case <-ctx.Done():
					}
					return map[string]string{"kind": isWine, "label": kalkstein}[question]
				}
			})
			var photo bytes.Buffer
			jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 16, 16)), nil)
			add := func(seed byte) {
				t.Helper()
				if _, _, err := r.st.AddPhoto(store.In, [32]byte{seed}, photo.Bytes(), photo.Bytes()); err != nil {
					t.Fatal(err)
				}
				r.w.Wake()
			}
			add(1)
			<-asked
			<-asked
			want := store.StateReady
			if discard {
				want = store.StateDiscarded
				r.post("/photo/1/discard")
				close(release)
				add(2)
				r.waitFor("the next photo", func() bool { return r.state(2) == store.StateReady })
			}
			r.stop()
			if p, err := r.st.Photo(1); err != nil || p.State != want || p.Attempts != 0 || (p.Reading == nil) != discard || p.Drink != 0 {
				t.Errorf("%+v, %v", p, err)
			}
		})
	}
}

// A way in from the internet with a part missing must stop the app, not open a hole.
func TestPublicIsAllOrNothing(t *testing.T) {
	full := public{addr: "127.0.0.1:0", host: "vin.example.com", team: "https://t.cloudflareaccess.com", audience: "aud", owner: "a@example.com"}
	if err := full.check(); err != nil {
		t.Error(err)
	}
	if err := (public{}).check(); err != nil {
		t.Error("closed:", err)
	}
	for name, change := range map[string]func(*public){
		"no address": func(p *public) { p.addr = "" }, "no host": func(p *public) { p.host = "" }, "no team": func(p *public) { p.team = "" },
		"no audience": func(p *public) { p.audience = "" }, "no owner": func(p *public) { p.owner = "" },
		"http": func(p *public) { p.team = "http://t.cloudflareaccess.com" }, "another site": func(p *public) { p.team = "https://evil.test" },
		"look-alike": func(p *public) { p.team = "https://evilcloudflareaccess.com" }, "not loopback": func(p *public) { p.addr = "0.0.0.0:0" },
	} {
		p := full
		change(&p)
		db := filepath.Join(t.TempDir(), "v.db")
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		err := run(ctx, config{addr: "127.0.0.1:0", db: db, model: "http://127.0.0.1:1", public: p})
		cancel()
		if err == nil {
			t.Errorf("%s: the app started", name)
		}
	}
}

// The program itself decides which port asks for a login. If the two were swapped, the internet would get the open one.
func TestOnlyTheTailnetPortIsOpen(t *testing.T) {
	first, err1 := listen("127.0.0.1:0")
	second, err2 := listen("127.0.0.1:0")
	if err := errors.Join(err1, err2); err != nil {
		t.Fatal(err)
	}
	tailnet, internet := first.Addr().String(), second.Addr().String()
	first.Close()
	second.Close()
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, config{addr: tailnet, db: filepath.Join(t.TempDir(), "v.db"), model: "http://127.0.0.1:1", host: "pc.example.ts.net",
			public: public{addr: internet, host: "vin.example.com", team: "https://t.cloudflareaccess.com", audience: "aud", owner: "a@example.com"}})
	}()
	defer func() {
		cancel()
		if err := <-stopped; err != nil {
			t.Error(err)
		}
	}()
	status := func(addr, host string) int {
		r, err := http.NewRequest("GET", "http://"+addr+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Host = host
		for range 100 { // until the program listens
			var w *http.Response
			if w, err = http.DefaultClient.Do(r); err == nil {
				w.Body.Close()
				return w.StatusCode
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal(err)
		return 0
	}
	for _, c := range []struct {
		addr, host string
		want       int
	}{{tailnet, tailnet, 200}, {tailnet, "pc.example.ts.net", 200}, {tailnet, "vin.example.com", 403},
		{internet, "vin.example.com", 403}, {internet, internet, 403}, {internet, "pc.example.ts.net", 403}} {
		if got := status(c.addr, c.host); got != c.want {
			t.Errorf("internet port %v, host %s: %d, want %d", c.addr == internet, c.host, got, c.want)
		}
	}
}

// A hosted model with a part missing must stop the app: the key goes to the right place or nowhere, and no error shows it.
func TestHostedSettings(t *testing.T) {
	const secret = "k3y-Zanzibar"
	dir := t.TempDir()
	file := func(name, content string, mode os.FileMode) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good := file("good", secret+"\n", 0o600)
	const address = "https://models.example.com"
	for name, tc := range map[string]struct {
		address string
		hosted
		ok bool
	}{
		"local":           {"http://127.0.0.1:8090", hosted{limit: 300}, true},
		"hosted":          {address, hosted{good, "a, b", "", 300}, true},
		"food model":      {address, hosted{good, "a", "b", 300}, true},
		"empty food":      {address, hosted{good, "a", ",", 300}, false},
		"only food":       {address, hosted{"", "", "b", 300}, false},
		"no names":        {address, hosted{good, " , ", "", 300}, false},
		"no key":          {address, hosted{"", "a", "", 300}, false},
		"no limit":        {address, hosted{good, "a", "", 0}, false},
		"in the clear":    {"http://models.example.com", hosted{good, "a", "", 300}, false},
		"with a path":     {address + "/v1", hosted{good, "a", "", 300}, false},
		"with a question": {address + "?", hosted{good, "a", "", 300}, false},
		"with a name":     {"https://me@models.example.com", hosted{good, "a", "", 300}, false},
		"missing file":    {address, hosted{filepath.Join(dir, "none"), "a", "", 300}, false},
		"others can read": {address, hosted{file("open", secret, 0o644), "a", "", 300}, false},
		"empty file":      {address, hosted{file("empty", "\n", 0o600), "a", "", 300}, false},
		"two lines":       {address, hosted{file("two", secret+"\n"+secret, 0o600), "a", "", 300}, false},
	} {
		key, err := tc.check(tc.address)
		if (err == nil) != tc.ok || (key == secret) != (tc.ok && name != "local") {
			t.Errorf("%s: %v", name, err)
		}
		if err != nil && strings.Contains(err.Error(), secret) {
			t.Errorf("%s: the error shows the key", name)
		}
	}
}

// The daily limit through the whole queue: the photo that does not fit waits, and no attempt is counted.
func TestHostedLimit(t *testing.T) {
	r := newRigWith(t, hosted{names: "first,second", limit: 1}, "k3y")
	r.snap("out")
	if b, err := r.st.Photo(1); err != nil || b.State != store.StateReady {
		t.Fatalf("%+v, %v", b, err)
	}
	r.snap("out")
	r.stop()
	if p, err := r.st.Photo(2); err != nil || p.State != store.StateQueued || p.Attempts != 0 {
		t.Errorf("over the limit: %+v, %v", p, err)
	}
	if n, err := r.st.CallsToday(); n != 1 || r.model.calls != 1 || err != nil {
		t.Errorf("%d counted, %d sent, %v", n, r.model.calls, err)
	}
}

// The model for food fails on its own: the labels are still read, and the dish is kept.
func TestFoodModel(t *testing.T) {
	r := newRigWith(t, hosted{names: "reader", food: "cook", limit: 9}, "k3y")
	r.confirm(r.snap("in"), "2021", "3", "ny", "1")
	r.waitFor("the question about the type", func() (asked bool) { // after the two readings
		r.model.set(func() { asked = r.model.calls == 3 })
		return asked
	})
	var label string
	r.model.set(func() {
		label, r.model.answer = r.model.answer, `{"wine1":1,"why1":"Rund","wine2":null,"why2":null,"wine3":null,"why3":null}`
	})
	_, page := r.get(r.post("/mat", "rett", "Lam"))
	want(t, page, "Rund", "Rioja")
	r.model.set(func() {
		want(t, r.model.last, `"model":"cook"`, `"reasoning_effort":"low"`)
		r.model.bad, r.model.answer = "cook", label
	})
	res, err := r.http.PostForm(r.url+"/mat", url.Values{"rett": {"Lam"}})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 503 {
		t.Error(res.StatusCode)
	}
	want(t, string(body), "Fikk ikke noe forslag", `value="Lam"`)
	r.snap("out")
	if p, err := r.st.Photo(2); err != nil || p.State == store.StateQueued {
		t.Errorf("the labels wait for the model for food: %+v, %v", p, err)
	}
}

// "Én til" gives the next bottle the year of the last one when the label has none. The receipt says so, and one tap changes it.
func TestCopiedVintage(t *testing.T) {
	r := newRig(t)
	r.model.set(func() {
		r.model.answer = `{"producer":"Muga","wine":"Rioja","cuvee":"Seleccion Especial","region":null,"vintage":null}`
	})
	first := r.confirm(r.snap("in"), "2024", "3", "ny", "1")
	at, body := r.get(r.snapTo(first + "/photo"))
	want(t, body, "Årgang 2024 er kopiert", `name="vintage" value="2023"`, `name="vintage" value="2025"`, "nå 2 stk")
	receipt, _, _ := strings.Cut(at, "?")
	for _, bad := range []string{"", "1800", "2300", "x"} {
		res, err := r.http.PostForm(r.url+receipt+"/vintage", url.Values{"vintage": {bad}})
		if err != nil || res.StatusCode != 400 {
			t.Errorf("year %q: %v %v", bad, res.StatusCode, err)
		}
		res.Body.Close()
	}
	_, body = r.get(r.post(receipt+"/vintage", "vintage", "2025"))
	want(t, body, `<p class="year">2025</p>`, "nå 1 stk")
	if strings.Contains(body, "er kopiert") {
		t.Error("still asks")
	}
	if _, back := r.get(at); strings.Contains(back, "er kopiert") {
		t.Error("the way back still says that the year is copied")
	}
	if res, err := r.http.PostForm(r.url+r.post("/bottle/1/remove")+"/vintage", url.Values{"vintage": {"2020"}}); err != nil || res.StatusCode != 400 {
		t.Error("a year on the receipt of a bottle that was taken out")
	}
	if list, _ := r.st.BottlesOnShelf(3); len(list) != 1 || list[0].Wine.Vintage != 2025 {
		t.Errorf("%+v", list)
	}
	if _, body = r.get(first); strings.Contains(body, "er kopiert") {
		t.Error("the first bottle was typed, not copied")
	}
}

// The front label of a Muscadet has no vintage, the back label has. On 2026-12-23 four of eight were saved with the wrong one.
func TestBackLabel(t *testing.T) {
	r := newRig(t)
	receipt := r.confirm(r.snap("in"), "2024", "3", "ny", "1")
	_, body := r.get(receipt)
	add := "/bottle/1/back?kvittering=1"
	want(t, body, "Bilde av baksiden", `action="`+add+`"`)
	vintage := func() int {
		b, err := r.st.Bottle(1)
		if err != nil {
			t.Fatal(err)
		}
		return b.Wine.Vintage
	}

	// Another vintage: shown, and saved only by a tap. The receipt is next, for the camera and the next bottle.
	r.model.set(func() { r.model.answer = `{"vintage":2025,"grapes":["Melon"],"alcohol":12.5}` })
	at := r.snapTo(add)
	_, body = r.get(at)
	want(t, body, "Årgang 2025 · Melon · 12,5 %", "Endre fra 2024 til 2025", "Behold 2024")
	if vintage() != 2024 {
		t.Fatal("the photo changed the bottle by itself")
	}
	if to := r.post("/back/1/vintage?kvittering=1"); to != receipt || vintage() != 2025 {
		t.Fatal(to, vintage())
	}
	_, body = r.get(receipt)
	want(t, body, `href="/back/1"`, "Årgang 2025")
	_, body = r.get(at)
	want(t, body, "Årgangen stemmer")
	_, body = r.get("/history")
	want(t, body, "Rettet")

	// No vintage there: nothing to save, also for a request that was not made by the page.
	r.model.set(func() { r.model.answer = `{"vintage":null,"grapes":[],"alcohol":null}` })
	_, body = r.get(r.snapTo("/bottle/1/back"))
	want(t, body, "Ingen årgang", `href="/wine/1"`)
	if strings.Contains(body, "/vintage") {
		t.Error("offers a vintage that is not there")
	}
	res, err := r.http.Post(r.url+"/back/2/vintage", "application/x-www-form-urlencoded", nil)
	if err != nil || res.StatusCode != http.StatusBadRequest || vintage() != 2025 {
		t.Error(res.StatusCode, err, vintage())
	}

	// The model is off: the photo waits, and is read when the model is back, without a new one.
	r.model.set(func() { r.model.off = true })
	at = r.snapTo("/bottle/1/back")
	_, body = r.get(at)
	want(t, body, "Baksiden kan ikke leses akkurat nå. Bildet er lagret")
	r.model.set(func() { r.model.off, r.model.answer = false, `{"vintage":2023,"grapes":[],"alcohol":12}` })
	r.waitFor("the back label", func() bool { b, err := r.st.Back(3); return err == nil && b.Read })
	_, body = r.get(at)
	want(t, body, "Endre fra 2025 til 2023")

	// Out of the cabinet: still to be seen, but nothing to change.
	r.post("/bottle/1/remove")
	_, body = r.get(at)
	if strings.Contains(body, "/vintage") || strings.Contains(body, "/bottle/1/back") {
		t.Error("a bottle that is gone can be changed")
	}
}

// The back of a bottle under Annet says how large it is. What nobody has said is saved by one tap, and the rest is asked about.
func TestBackOfADrink(t *testing.T) {
	r := newRigWith(t, hosted{names: "one", limit: 100}, "k3y")
	r.model.set(func() {
		r.model.kind, r.model.second = "whisky", `{"maker":"Talisker","name":"Skye","age":null,"alcohol":45.8}`
	})
	page, body := r.get(r.snap("in"))
	if strings.Contains(body, "Bilde av baksiden") {
		t.Error("the intake asks for the back")
	}
	_, body = r.get(r.post(page+"/sted", "place", "Barskapet"))
	want(t, body, "Bilde av baksiden", `action="/annet/1/back"`)
	now := func() store.Drink {
		t.Helper()
		d, err := r.st.Drink(1)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	says := func(answer string) string {
		t.Helper()
		r.model.set(func() { r.model.answer, r.model.second = answer, "" })
		at, body := r.get(r.snapTo("/annet/1/back"))
		want(t, body, "Skye", "Baksiden")
		return at
	}

	// The size and the age are missing, and the percentage is another one.
	at := says(`{"size":"700 ml","alcohol":40,"age":10}`)
	_, body = r.get(at)
	want(t, body, "10 år · 40 % · 70 cl", "Lagre 70 cl og 10 år", `name="felt" value="alcohol">Endre fra 45,8 % til 40 %`, "Ikke lagre")
	if d := now(); d.Size != 0 || d.Age != 0 {
		t.Fatalf("the photo changed the bottle by itself: %+v", d)
	}
	if to := r.post(at + "/annet"); to != at { // one is left to answer
		t.Error("leads to", to)
	}
	if d := now(); d.Size != 70 || d.Age != 10 || d.Alcohol != 45.8 || d.Name != "Skye" || d.Place != "Barskapet" {
		t.Fatalf("%+v", d)
	}
	_, body = r.get(at)
	want(t, body, "Behold det som står")
	if strings.Contains(body, "Lagre 70 cl") {
		t.Error("offers what is saved")
	}
	if to := r.post(at+"/annet", "felt", "alcohol"); to != "/annet/1" || now().Alcohol != 40 {
		t.Error(to, now().Alcohol)
	}
	_, body = r.get("/annet/1")
	want(t, body, `href="/back/1"`, "10 år · 40 % · 70 cl")
	_, body = r.get(at)
	want(t, body, "Stemmer med det som er lagret")

	// A page that is old: somebody has said another size in the meantime, and it is not lost.
	at = says(`{"size":"35 cl","alcohol":null,"age":null}`)
	if r.post(at + "/annet"); now().Size != 70 {
		t.Error("a size that somebody gave was replaced:", now().Size)
	}

	// Nothing there, and a box has a form of its own.
	_, body = r.get(says(`{"size":null,"alcohol":null,"age":null}`))
	want(t, body, "Ingen størrelse, alder eller prosent", "Nytt bilde av baksiden")
	if strings.Contains(body, `/annet"`) || strings.Contains(body, "Stemmer") {
		t.Error("offers to save nothing")
	}
	r.post("/annet/1", "maker", "Talisker", "kind", label.Boxed)
	for _, path := range []string{"/annet/1", at} {
		if _, body := r.get(path); strings.Contains(body, `action="/annet/1/back"`) || strings.Contains(body, at+`/annet"`) || strings.Contains(body, "Stemmer") {
			t.Error("a box is asked about its back on", path)
		}
	}

	// An old page of a bottle that somebody has taken off the list.
	r.post("/annet/1", "maker", "Talisker", "kind", "whisky", "size", "70")
	r.post("/annet/1/fjern")
	if r.post(at+"/annet", "felt", "size"); now().Size != 70 {
		t.Error("a bottle that is off the list was changed")
	}
	res, err := r.http.Post(r.url+"/annet/1/back", "multipart/form-data; boundary=x", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body.Close(); res.StatusCode != http.StatusNotFound {
		t.Error("a photo of a bottle that is off the list:", res.StatusCode)
	}
}

// A bottle that is not wine goes the same way in, and ends in the other half of Skapet.
func TestNotWine(t *testing.T) {
	r := newRig(t)
	r.model.set(func() {
		r.model.kind = "whisky"
		r.model.second = `{"maker":"The GlenAllachie","name":"18 Years Old Sherry","age":18,"alcohol":46}`
	})
	page, body := r.get(r.snap("in"))
	if page != "/annet/1" {
		t.Fatal("the photo leads to", page)
	}
	want(t, body, "The GlenAllachie · Whisky", "<h2>Sherry</h2>", "18 år", "Barskapet", "Det er en vin")
	r.post("/annet/1/sted", "place", "Barskapet")
	_, body = r.get("/annet")
	want(t, body, "1 flaske", "Sherry <em>18 år</em>", "Full", "Barskapet")
	if _, home := r.get("/"); !strings.Contains(home, "Ingen flasker ennå") || strings.Contains(home, "venter på deg") {
		t.Error("the whisky is among the wines")
	}

	// A suggestion from an attempt that was cut off does not stick when the photo turns out to be of a wine.
	r.model.set(func() { r.model.calls, r.model.kind, r.model.off = 0, "", true })
	queued := r.snap("in")
	if err := r.st.SuggestDrink(2, label.Drink{Maker: "Old", Kind: "gin"}); err != nil {
		t.Fatal(err)
	}
	r.model.set(func() { r.model.off, r.model.second = false, "" })
	r.waitFor("the reading", func() bool { return r.state(2) == store.StateReady })
	page, body = r.get(queued)
	want(t, body, `value="Muga"`)
	r.post(strings.TrimSuffix(page, "?ny=1") + "/discard")

	// The model is wrong: the photo becomes an ordinary intake, and can go back.
	r.model.set(func() {
		r.model.calls, r.model.kind, r.model.second = 0, "whisky", `{"maker":"The GlenAllachie","name":null,"age":null,"alcohol":null}`
	})
	page, _ = r.get(r.snap("in"))
	wine, body := r.get(r.post(page + "/vin"))
	want(t, body, `value="Muga"`, "Det er ikke vin")
	r.model.set(func() { r.model.off = true })
	page, body = r.get(r.post(strings.TrimSuffix(wine, "?ny=1") + "/annet"))
	want(t, body, "Rioja Seleccion Especial", "Velg</option>")
	if strings.Contains(body, "Hvor skal den stå?") {
		t.Error("can be placed before anyone has said what it is")
	}
	// When the model answers, a person who says so gets the label read as that of a spirit.
	r.model.set(func() {
		r.model.off, r.model.kind, r.model.second = false, "aquavit", `{"maker":"Oplandske","name":"Gammel Opland","age":2,"alcohol":null}`
	})
	page, body = r.get(r.post(strings.TrimSuffix(r.post(page+"/vin"), "?ny=1") + "/annet"))
	want(t, body, "Oplandske · Akevitt", "<h2>Gammel Opland</h2>", "2 år", "Hvor skal den stå?")
	r.confirm(r.post(page+"/vin"), "2021", "3", "ny", "1")
	if r.bottles(3) != 1 {
		t.Error("the wine is not on its shelf")
	}
}
