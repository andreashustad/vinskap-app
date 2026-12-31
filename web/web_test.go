package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"html/template"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

// noModel is a worker without a model: the queue is only filled. The flows with a model are in worker_test.go.
type noModel struct{}

func (noModel) Wake()                           {}
func (noModel) ModelOK() bool                   { return false }
func (noModel) Room(int) bool                   { return true }
func (noModel) CheckModel(context.Context) bool { return false }
func (noModel) Drink(context.Context, []byte) (label.Drink, error) {
	return label.Drink{}, label.ErrUnavailable
}
func (noModel) Pair(context.Context, string, []string) ([]label.Pick, error) {
	return nil, label.ErrUnavailable
}

// sommelier answers a question about food, and keeps what it was asked.
type sommelier struct {
	noModel
	dish  string
	wines []string
	picks []label.Pick
	box   string // an open box has a question of its own: how its line starts, and whether it suits
	suits bool
	asked atomic.Int32 // how many times about the box
	busy  bool         // one question at a time
	order []string     // of the questions, when busy
	woken atomic.Int32
}

func (s *sommelier) Wake() { s.woken.Add(1) }

func (s *sommelier) Room(int) bool { return !s.busy }

func (s *sommelier) Pair(_ context.Context, dish string, wines []string) ([]label.Pick, error) {
	if s.busy {
		s.order = append(s.order, wines[0])
	}
	if s.box != "" && len(wines) == 1 && strings.HasPrefix(wines[0], s.box) {
		s.asked.Add(1)
		if s.suits {
			return []label.Pick{{Wine: 0, Why: "Fra boksen"}}, nil
		}
		return nil, nil
	}
	s.dish, s.wines = dish, wines
	return s.picks, nil
}

type app struct {
	t  *testing.T
	st *store.Store
	h  http.Handler
}

// one is a system with a single home, as in most tests.
func one(st *store.Store, w Worker) *Homes {
	return &Homes{list: []*Home{{ID: 1, St: st, Worker: w, advice: &advices{}, uploads: make(chan struct{}, 2)}}}
}

func newApp(t *testing.T) *app {
	t.Parallel()
	st, err := store.Open(filepath.Join(t.TempDir(), "v.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return &app{t, st, New(one(st, noModel{}), Config{Hosts: []string{"example.com", ""}})}
}

func (a *app) do(r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	return w
}

func (a *app) get(path string) string {
	a.t.Helper()
	w := a.do(httptest.NewRequest("GET", path, nil))
	if w.Code != 200 {
		a.t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.String()
}

func post(path string, form url.Values) *http.Request {
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func upload(path string, data []byte) *http.Request { return uploadSmaller(path, "", nil, data) }

// uploadSmaller is an upload from a page that made the photo smaller. original is the hash of the file, head its first bytes.
func uploadSmaller(path, original string, head, data []byte) *http.Request {
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	if original != "" {
		m.WriteField("original", original)
	}
	if head != nil {
		f, _ := m.CreateFormFile("head", "blob")
		f.Write(head)
	}
	f, _ := m.CreateFormFile("photo", "label.jpg")
	f.Write(data)
	m.Close()
	r := httptest.NewRequest("POST", path, &b)
	r.Header.Set("Content-Type", m.FormDataContentType())
	return r
}

func picture(w, h int) []byte {
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil)
	return b.Bytes()
}

// read adds a photo and gives it the reading that the model would have given.
func (a *app) read(d store.Direction, seed string, r label.Reading) int64 {
	a.t.Helper()
	id, _, err := a.st.AddPhoto(d, sha256.Sum256([]byte(seed)), picture(4, 4), picture(2, 2))
	if err != nil {
		a.t.Fatal(err)
	}
	if _, _, err := a.st.ClaimNext(); err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.st.Finish(id, r, "test", "{}"); err != nil {
		a.t.Fatal(err)
	}
	return id
}

func TestProtection(t *testing.T) {
	a := newApp(t)
	id := a.read(store.In, "1", label.Reading{Producer: "Muga"})
	confirm := func(headers ...string) *http.Request {
		r := post("/photo/1/confirm", url.Values{"fields": {"1"}, "producer": {"Muga"}, "shelf": {"1"}})
		for i := 0; i < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		return r
	}
	rebound := confirm()
	rebound.Host = "evil.test"
	crossUpload := upload("/upload/in", picture(8, 8))
	crossUpload.Header.Set("Sec-Fetch-Site", "cross-site")
	for name, r := range map[string]*http.Request{
		"cross-site":         confirm("Sec-Fetch-Site", "cross-site"),
		"same-site":          confirm("Sec-Fetch-Site", "same-site"),
		"foreign origin":     confirm("Origin", "https://evil.test"),
		"null origin":        confirm("Origin", "null"),
		"funnel":             confirm("Tailscale-Funnel-Request", "?1"),
		"wrong host":         rebound,
		"cloudflare":         confirm("Cf-Ray", "8f0-OSL"),
		"cloudflare address": confirm("Cf-Connecting-Ip", "192.0.2.1"),
		"a login here":       confirm("Cf-Access-Jwt-Assertion", "x"),
		"cross-site upload":  crossUpload,
	} {
		if w := a.do(r); w.Code != 403 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	p, err := a.st.Photo(id)
	if n, _ := a.st.QueuedCount(); err != nil || p.State != store.StateReady || n != 0 {
		t.Fatalf("a refused request changed something: %+v %d %v", p, n, err)
	}
	// What Chrome sends for our own form from a page without a referrer.
	if w := a.do(confirm("Origin", "null", "Sec-Fetch-Site", "same-origin")); w.Code != 303 {
		t.Fatalf("own form refused: %d %s", w.Code, w.Body)
	}
	// A change is never a GET.
	if w := a.do(httptest.NewRequest("GET", "/event/1/undo", nil)); w.Code == 200 || w.Code == 303 {
		t.Error("GET undo:", w.Code)
	}

	for _, path := range []string{"/", "/event/1", "/photo/1/image", "/static/app.js", "/nothing"} {
		h := a.do(httptest.NewRequest("GET", path, nil)).Header()
		csp := h.Get("Content-Security-Policy")
		if !strings.Contains(csp, "frame-ancestors 'none'") || strings.Contains(csp, "unsafe") || !strings.Contains(csp, "script-src 'self';") ||
			h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "same-origin" {
			t.Error(path, h)
		}
		switch path {
		case "/", "/event/1":
			if h.Get("Cache-Control") != "no-store, no-transform" {
				t.Error(path, h.Get("Cache-Control"))
			}
		case "/photo/1/image":
			if h.Get("Content-Type") != "image/jpeg" || h.Get("Cache-Control") != "private, max-age=86400, stale-while-revalidate=31536000" {
				t.Error(path, h)
			}
		}
	}
}

// Cloudflare leaves the pages as they are, so the app makes them small itself.
func TestCompressed(t *testing.T) {
	a := newApp(t)
	for path, code := range map[string]int{"/": 200, "/ord": 200, "/bottle/99": 404} {
		plain := a.do(httptest.NewRequest("GET", path, nil))
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", "br, gzip")
		w := a.do(r)
		if plain.Header().Get("Content-Encoding") != "" || w.Header().Get("Content-Encoding") != "gzip" || w.Code != code || w.Body.Len() >= plain.Body.Len() {
			t.Fatal(path, w.Code, w.Header(), w.Body.Len(), plain.Body.Len())
		}
		if !slices.Equal(w.Header().Values("Vary"), []string{"Cookie", "Accept-Encoding"}) {
			t.Error(path, w.Header().Values("Vary"))
		}
		z, err := gzip.NewReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		if page, err := io.ReadAll(z); err != nil || !bytes.Equal(page, plain.Body.Bytes()) {
			t.Error(path, "is another page when it is compressed:", err)
		}
	}
}

func TestBadUpload(t *testing.T) {
	a := newApp(t)
	for name, c := range map[string]struct {
		r    *http.Request
		code int
	}{
		"not an image":  {upload("/upload/in", []byte("<script>alert(1)</script>")), 400},
		"empty":         {upload("/upload/in", nil), 400},
		"too large":     {upload("/upload/in", make([]byte, maxUpload+1)), 413},
		"far too large": {upload("/upload/out", make([]byte, maxUpload+1<<20)), 413},
		"short hash":    {uploadSmaller("/upload/in", "abcd", nil, picture(8, 8)), 400},
		"long hash":     {uploadSmaller("/upload/in", strings.Repeat("a", 66), nil, picture(8, 8)), 400},
		"not a hash":    {uploadSmaller("/upload/in", strings.Repeat("x", 64), nil, picture(8, 8)), 400},
		"not multipart": {post("/upload/in", url.Values{"photo": {"x"}}), 400},
	} {
		w := a.do(c.r)
		if w.Code != c.code || !strings.Contains(w.Body.String(), "Bildet ble ikke lagret") {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if w := a.do(upload("/upload/sideways", picture(8, 8))); w.Code != 404 {
		t.Error("direction:", w.Code)
	}
	if n, _ := a.st.QueuedCount(); n != 0 {
		t.Error("stored:", n)
	}
	// An ordinary form has a small limit.
	a.read(store.In, "1", label.Reading{Producer: "Muga"})
	big := post("/photo/1/confirm", url.Values{"fields": {"1"}, "producer": {strings.Repeat("a", 1<<20)}, "shelf": {"1"}})
	if w := a.do(big); w.Code != 400 {
		t.Error("big form:", w.Code)
	}
}

func TestUpload(t *testing.T) {
	a := newApp(t)
	// A photo with an EXIF segment, as the phone sends it with a position.
	plain := picture(30, 20)
	exif := "Exif\x00\x00SECRET-GPS"
	tagged := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(exif) + 2)}, exif...)
	tagged = append(tagged, plain[2:]...)
	if w := a.do(upload("/upload/in", tagged)); w.Code != 303 || w.Header().Get("Location") != "/photo/1?ny=1" {
		t.Fatal(w.Code, w.Header())
	}
	for _, load := range []func(int64) ([]byte, error){a.st.Image, a.st.Thumb} {
		if data, err := load(1); err != nil || len(data) == 0 || bytes.Contains(data, []byte("SECRET")) {
			t.Error("stored with metadata, or not at all:", len(data), err)
		}
	}

	// A phone that has the photo gets it only when it is another one.
	ask := func(path, etag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("If-None-Match", etag)
		return a.do(r)
	}
	full := ask("/photo/1/image", "")
	if full.Code != 200 || full.Body.Len() == 0 {
		t.Fatal("the photo:", full.Code)
	}
	if w := ask("/photo/1/image", full.Header().Get("ETag")); w.Code != 304 || w.Body.Len() != 0 {
		t.Error("the same photo is sent again:", w.Code, w.Body.Len())
	}
	if w := ask("/photo/1/thumb", full.Header().Get("ETag")); w.Code != 200 {
		t.Error("another picture is not sent:", w.Code)
	}

	// The same file once more, after the bottle is saved: the old receipt, marked as old.
	a.st.ClaimNext()
	a.st.Finish(1, label.Reading{Producer: "Muga"}, "test", "{}")
	if _, err := a.st.ConfirmIn(1, label.Reading{Producer: "Muga"}, 1); err != nil {
		t.Fatal(err)
	}
	again := a.do(upload("/upload/in", tagged)).Header().Get("Location")
	if at := a.do(httptest.NewRequest("GET", again, nil)).Header().Get("Location"); at != "/event/1?allerede=1" {
		t.Error("the same file again leads to", at)
	}
}

// The page makes the photo smaller, which takes the date away. So the first bytes of the original come along.
func TestDateOfASmallerPhoto(t *testing.T) {
	a := newApp(t)
	head := withDate(binary.LittleEndian, "II", "2021:03:04 20:00:00\x00", picture(8, 9))
	head = append(head, make([]byte, maxHead)...) // cut off by the server too
	a.do(uploadSmaller("/upload/ute", strings.Repeat("a", 64), head, picture(8, 9)))
	a.do(uploadSmaller("/upload/ute", strings.Repeat("b", 64), nil, picture(8, 9)))
	for path, day := range map[string]string{"/drukket/1": "4. mars 2021", "/drukket/2": "I dag"} {
		if body := a.get(path); !strings.Contains(body, day) {
			t.Errorf("%s lacks %q: %s", path, day, body)
		}
	}
}

// One home gets two places. The next upload waits for one, and gives up with a clear answer.
func TestUploadsAtOnce(t *testing.T) {
	a := newApp(t)
	var finish []func()
	var slow sync.WaitGroup
	for i := range 2 {
		r := upload("/upload/in", picture(20, 20+i))
		body, _ := io.ReadAll(r.Body)
		in, out := io.Pipe()
		r.Body = in
		slow.Go(func() {
			if w := a.do(r); w.Code != 303 {
				t.Error("a slow upload:", w.Code, w.Body)
			}
		})
		out.Write(body[:10]) // returns when the app reads, so this one has its place
		finish = append(finish, func() { out.Write(body[10:]); out.Close() })
	}
	tired, stop := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer stop()
	if w := a.do(upload("/upload/in", picture(9, 9)).WithContext(tired)); w.Code != 503 || !strings.Contains(w.Body.String(), "for mange bilder") {
		t.Error("a third upload:", w.Code, w.Body)
	}
	for _, f := range finish {
		f()
	}
	slow.Wait()
	if w := a.do(upload("/upload/in", picture(9, 9))); w.Code != 303 {
		t.Error("the places are not given back:", w.Code)
	}
}

// A file that was sent before is known by its hash, before the slow decoding. This one cannot be decoded, so an answer that is
// not an error proves it.
func TestSameFileIsNotDecodedAgain(t *testing.T) {
	a := newApp(t)
	muga := label.Reading{Producer: "Muga"}
	if _, err := a.st.ConfirmIn(a.read(store.In, "1", muga), muga, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.AddAnother(1, "token"); err != nil {
		t.Fatal(err)
	}
	gin := a.read(store.In, "2", muga) // photo 2
	if err := errors.Join(a.st.SuggestDrink(gin, label.Drink{Maker: "Gin", Kind: "gin"}), a.st.PlaceDrink(1, "Bar")); err != nil {
		t.Fatal(err)
	}
	both, out := []byte("sent in both directions"), []byte("sent only out")
	add := func(d store.Direction, file []byte) {
		t.Helper()
		if _, _, err := a.st.AddPhoto(d, sha256.Sum256(file), picture(4, 4), picture(2, 2)); err != nil {
			t.Fatal(err)
		}
	}
	add(store.In, both)  // photo 3
	add(store.Out, both) // photo 4
	add(store.Out, out)  // photo 5
	if _, err := a.st.AddBack(1, sha256.Sum256(both), picture(4, 4), picture(2, 2)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.AddDrinkBack(1, sha256.Sum256(out), picture(4, 4), picture(2, 2)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path string
		file []byte
		to   string // empty when the file is new there, so that it is decoded and refused
	}{
		{"/upload/in", both, "/photo/3?ny=1&allerede=1"},
		{"/upload/out", both, "/photo/4?ny=1&allerede=1"},
		{"/upload/ute", both, "/photo/3?ny=1&allerede=1"}, // was used for "Inn" before
		{"/event/1/photo", both, "/photo/3?ny=1&allerede=1"},
		{"/bottle/1/back?kvittering=1", both, "/back/1?kvittering=1"},
		{"/upload/out", out, "/photo/5?ny=1&allerede=1"},
		{"/upload/in", out, ""},
		{"/upload/ute", out, ""},
		{"/event/1/photo", out, ""},
		{"/bottle/2/back", both, ""}, // another bottle
		{"/annet/1/back", out, "/back/2"},
		{"/annet/1/back", both, ""}, // of the wine with the same number
	} {
		code := 303
		if c.to == "" {
			code = 400
		}
		if w := a.do(upload(c.path, c.file)); w.Code != code || w.Header().Get("Location") != c.to {
			t.Errorf("%s of %q: %d to %q, want %q", c.path, c.file, w.Code, w.Header().Get("Location"), c.to)
		}
		// The same file, made smaller by the page. It is known by the hash of the original.
		if w := a.do(uploadSmaller(c.path, fmt.Sprintf("%x", sha256.Sum256(c.file)), nil, []byte("other bytes"))); w.Code != code || w.Header().Get("Location") != c.to {
			t.Errorf("%s of %q, made smaller: %d to %q, want %q", c.path, c.file, w.Code, w.Header().Get("Location"), c.to)
		}
	}
	if n, err := a.st.QueuedCount(); n != 3 || err != nil {
		t.Error("photos in the queue:", n, err)
	}
}

func TestWaitingPhotosInBothDirections(t *testing.T) {
	a := newApp(t)
	muga := label.Reading{Producer: "Muga", Wine: "Reserva"}
	out, first, second := a.read(store.Out, "1", muga), a.read(store.In, "2", muga), a.read(store.In, "3", muga)
	body := a.get("/")
	for _, part := range []string{"1 bilde ut venter på deg", "2 bilder inn venter på deg", `href="/photo/1"`, `href="/photo/2"`} {
		if !strings.Contains(body, part) {
			t.Errorf("home lacks %q", part)
		}
	}
	const why = "tas ingenting ut automatisk"
	if !strings.Contains(a.get(photoURL(out)), why) {
		t.Error("the out page does not say why nothing is removed automatically")
	}
	// Stemmer goes on to the next bottle in, past the out photo.
	form := url.Values{"fields": {"1"}, "producer": {"Muga"}, "wine": {"Reserva"}, "shelf": {"1"}}
	if at := a.do(post(photoURL(first)+"/confirm", form)).Header().Get("Location"); at != photoURL(second)+"?lagret=1" {
		t.Error("the next photo is", at)
	}
	a.do(post(photoURL(second)+"/confirm", form))
	if strings.Contains(a.get(photoURL(out)), why) {
		t.Error("the explanation stays after the last intake is confirmed")
	}
	// Straight from the camera, the receipt comes first: the next bottle is in the hand.
	third, _ := a.read(store.In, "4", muga), a.read(store.In, "5", muga)
	form.Set("ny", "1")
	if at := a.do(post(photoURL(third)+"/confirm", form)).Header().Get("Location"); at != "/event/3" {
		t.Error("the camera leads to", at)
	}
}

func TestShelfTapWithoutFieldsNeverConfirms(t *testing.T) {
	a := newApp(t)
	// The reading arrived between the rendering of the page and the tap.
	id := a.read(store.In, "1", label.Reading{Producer: "Muga", Vintage: 2021})
	w := a.do(post("/photo/1/confirm", url.Values{"shelf": {"3"}, "producer": {"sneaked"}}))
	p, _ := a.st.Photo(id)
	if events, _ := a.st.Events(0); w.Code != 303 || p.State != store.StateReady || p.Shelf != 3 || len(events) != 0 {
		t.Fatal(w.Code, p.State, p.Shelf, events)
	}
	body := a.get("/photo/1")
	// Enter in a text field must not press a shelf: the first submit button of the form is disabled.
	form := body[strings.Index(body, `/photo/1/confirm`):]
	if first := form[strings.Index(form, "<button"):]; !strings.HasPrefix(first, `<button type="submit" disabled hidden>`) {
		t.Error("first button:", first[:80])
	}
	if !strings.Contains(body, "Stemmer, hylle 3") || strings.Contains(body, "http-equiv") {
		t.Error(body)
	}
}

func TestHostileText(t *testing.T) {
	a := newApp(t)
	const evil = `"><script>alert(1)</script>`
	wine := label.Reading{Producer: evil, Wine: "' onerror='x", Cuvee: "</small><img src=x>", Region: evil, Vintage: 2020}
	id := a.read(store.In, "1", wine)
	pages := []string{"/photo/1"}
	check := func() {
		t.Helper()
		for _, path := range pages {
			body := a.get(path)
			for _, raw := range []string{"<script>alert", "<img src=x>", "' onerror='"} {
				if strings.Contains(body, raw) {
					t.Errorf("%s shows %s unescaped", path, raw)
				}
			}
			if !strings.Contains(body, "&lt;script&gt;") {
				t.Error(path, "does not show the text at all")
			}
		}
	}
	check()
	event, err := a.st.ConfirmIn(id, wine, 2)
	if err != nil {
		t.Fatal(err)
	}
	out := a.read(store.Out, "2", label.Reading{Producer: evil, Wine: "' onerror='x", Vintage: 1999})
	pages = []string{"/", "/history", "/shelf/2", "/bottle/1", "/wine/1", "/?sort=hylle", "/event/" + strconv.FormatInt(event, 10),
		"/photo/" + strconv.FormatInt(out, 10), "/shelf/2?photo=" + strconv.FormatInt(out, 10)}
	check()
}

func TestMissingAndInvalid(t *testing.T) {
	a := newApp(t)
	a.read(store.In, "1", label.Reading{Producer: "Muga"})
	for path, code := range map[string]int{"/photo/99": 404, "/photo/x": 404, "/bottle/1": 404, "/event/1": 404,
		"/shelf/13": 404, "/sted/99": 404, "/photo/99/thumb": 404, "/static/": 404, "/static/areas/": 404, "/static/app.css": 200} {
		w := a.do(httptest.NewRequest("GET", path, nil))
		if w.Code != code {
			t.Error(path, w.Code)
		}
	}
	for name, form := range map[string]url.Values{
		"no name":      {"fields": {"1"}, "shelf": {"1"}},
		"bad vintage":  {"fields": {"1"}, "producer": {"a"}, "vintage": {"nitten"}, "shelf": {"1"}},
		"zero vintage": {"fields": {"1"}, "producer": {"a"}, "vintage": {"0"}, "shelf": {"1"}},
		"no shelf":     {"fields": {"1"}, "producer": {"a"}},
		"bad shelf":    {"shelf": {"13"}},
	} {
		w := a.do(post("/photo/1/confirm", form))
		if body, _ := io.ReadAll(w.Body); w.Code != 400 || !strings.Contains(string(body), `id="refused"`) || !strings.Contains(string(body), "En vin trenger et navn") {
			t.Error(name, w.Code)
		}
	}
	if w := a.do(post("/handleliste", url.Values{"tekst": {" "}})); w.Code != 400 || !strings.Contains(w.Body.String(), "Skriv hva som skal kjøpes") || strings.Contains(w.Body.String(), "Årgang") {
		t.Error("the answer is about another form:", w.Code, w.Body)
	}
	source, err := os.ReadFile("web.go")
	if err != nil {
		t.Fatal(err)
	}
	for route := range refusals { // or its text is never shown
		if !strings.Contains(string(source), `mux.HandleFunc("`+route+`"`) {
			t.Errorf("no such route: %s", route)
		}
	}
}

func TestGivenUpPhoto(t *testing.T) {
	a := newApp(t)
	id, _, err := a.st.AddPhoto(store.In, sha256.Sum256([]byte("1")), picture(4, 4), picture(2, 2))
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, _, err := a.st.ClaimNext(); err != nil {
			t.Fatal(err)
		}
		if err := a.st.Fail(id); err != nil {
			t.Fatal(err)
		}
	}
	body := a.get("/photo/1")
	for _, part := range []string{`id="producer" name="producer" value=""`, "Les på nytt", `name="shelf" value="12"`} {
		if !strings.Contains(body, part) {
			t.Error("lacks", part)
		}
	}
	a.do(post("/photo/1/discard", nil))
	if !strings.Contains(a.get("/history"), `action="/photo/1/restore"`) {
		t.Error("a discarded photo cannot be fetched back")
	}
	a.do(post("/photo/1/restore", nil))
	if p, _ := a.st.Photo(id); p.State != store.StateQueued {
		t.Error("restore:", p.State)
	}
}

// Five equal bottles are added one tap at a time, so every page must tell how many there are.
func TestNumberOfEqualBottles(t *testing.T) {
	a := newApp(t)
	muga := label.Reading{Producer: "Muga", Wine: "Reserva", Vintage: 2021}
	event, err := a.st.ConfirmIn(a.read(store.In, "1", muga), muga, 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.ConfirmIn(a.read(store.In, "2", muga), muga, 5); err != nil { // another shelf does not count
		t.Fatal(err)
	}
	has := func(path, want string) {
		t.Helper()
		if !strings.Contains(a.get(path), want) {
			t.Errorf("%s lacks %q", path, want)
		}
	}
	has(eventURL(event), "Hylle 4: nå 1 stk")
	at := a.do(post(eventURL(event)+"/another", url.Values{"token": {"t"}})).Header().Get("Location")
	has(at, "Hylle 4: nå 2 stk")
	has("/bottle/1", "på alle 3 like flasker") // on every shelf
	has("/shelf/4", "2 stk")
	if n := strings.Count(a.get("/shelf/4"), `class="row"`); n != 1 {
		t.Error("equal bottles take", n, "rows")
	}
	at = a.do(post("/bottle/1/remove", nil)).Header().Get("Location")
	has(at, "Hylle 4: nå 1 stk")
	has(at, `action="/bottle/3/remove"><button class="big">Ta ut én til`)
	// The same tap again must not take the other bottle too.
	a.do(post("/bottle/1/remove", nil))
	has("/shelf/4", "1 stk")
	at = a.do(post("/bottle/3/remove", nil)).Header().Get("Location")
	if strings.Contains(a.get(at), "Ta ut én til") { // the last equal bottle stands on another shelf
		t.Error("offers a bottle that is not on this shelf")
	}
}

// The model reads the small print on one photo and not on the next. One tap must make them the same wine.
func TestSameWineUnderAnotherName(t *testing.T) {
	long := label.Reading{Producer: "Lagunilla", Wine: "Gran Reserva", Cuvee: "Marqués de la Concordia", Region: "Rioja", Vintage: 2018}
	short := label.Reading{Producer: "LAGUNILLA", Wine: "GRAN RESERVA", Region: "RIOJA", Vintage: 2018}
	year := func(w label.Reading, v int) label.Reading { w.Vintage = v; return w }
	const button = "Samme som Lagunilla Gran Reserva Marqués de la Concordia 2018"
	for name, c := range map[string]struct {
		cabinet []label.Reading
		read    label.Reading
		buttons int
	}{
		"another name":          {[]label.Reading{long}, short, 1},
		"on two shelves":        {[]label.Reading{long, long}, short, 1},
		"no vintage read":       {[]label.Reading{long}, year(short, 0), 1},
		"another vintage":       {[]label.Reading{long}, year(short, 2019), 0},
		"same name":             {[]label.Reading{long}, long, 0},
		"same name is there":    {[]label.Reading{long, short}, short, 0},
		"only a word in common": {[]label.Reading{long}, label.Reading{Producer: "Muga", Wine: "Prado Enea Gran Reserva", Region: "Rioja", Vintage: 2018}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			for i, w := range c.cabinet {
				if _, err := a.st.ConfirmIn(a.read(store.In, strconv.Itoa(i), w), w, i+3); err != nil {
					t.Fatal(err)
				}
			}
			id := a.read(store.In, "new", c.read)
			body := a.get(photoURL(id) + "?ny=1")
			if n := strings.Count(body, button); n != c.buttons || n != strings.Count(body, "Samme som") {
				t.Fatalf("%d buttons, want %d", n, c.buttons)
			}
			if c.buttons == 0 {
				return
			}
			if !strings.Contains(body, `class="notice row primary" href="`+photoURL(id)+"?som=1&amp;ny=1#flaske") || !strings.Contains(body, "Ny vin: hvor skal den stå?") {
				t.Error("the button leads somewhere else")
			}
			body = a.get(photoURL(id) + "?som=1&ny=1")
			for _, part := range []string{`value="Marqués de la Concordia"`, `value="2018"`, `name="ny" value="1"`} {
				if !strings.Contains(body, part) {
					t.Errorf("the form lacks %s", part)
				}
			}
			if p, _ := a.st.Photo(id); p.State != store.StateReady {
				t.Error("the button saved something:", p.State)
			}
		})
	}
}

// Labels are often printed in capitals. The pages show ordinary text, the forms keep what was read.
func TestPretty(t *testing.T) {
	for in, want := range map[string]string{
		"BARBERA D'ASTI":          "Barbera d'Asti",
		"MARQUÉS DE LA CONCORDIA": "Marqués de la Concordia",
		"NIZZA MONCUCCO-CAVINO":   "Nizza Moncucco-Cavino",
		"CHÂTEAUNEUF-DU-PAPE":     "Châteauneuf-du-Pape",
		"VIN - D' -":              "Vin - d' -",
		"ÉCLAT":                   "Éclat",
		"AOC":                     "AOC",
		"19 Crimes":               "19 Crimes",
		"2018":                    "2018",
		"":                        "",
	} {
		if got := pretty(in); got != want {
			t.Errorf("pretty(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOverviewAndOwnPhotos(t *testing.T) {
	a := newApp(t)
	add := func(seed string, w label.Reading, shelf int) int64 {
		t.Helper()
		event, err := a.st.ConfirmIn(a.read(store.In, seed, w), w, shelf)
		if err != nil {
			t.Fatal(err)
		}
		return event
	}
	first := add("1", label.Reading{Producer: "MUGA", Wine: "RESERVA", Vintage: 2021}, 4)
	add("2", label.Reading{Producer: "MUGA", Wine: "RESERVA", Vintage: 2021}, 7)
	add("3", label.Reading{Producer: "Vinory", Wine: "Barolo", Vintage: 2015}, 1)
	add("4", label.Reading{Producer: "Alois", Wine: "Ringel"}, 1)

	// One more with the camera while the model is off: the photo waits, with the shelf chosen, and no bottle is saved.
	photo := picture(20, 30)
	at := a.do(upload(eventURL(first)+"/photo", photo)).Header().Get("Location")
	if body := a.get(at); at != "/photo/5?ny=1" || !strings.Contains(body, "Hylle 4 er valgt") || !strings.Contains(a.get(eventURL(first)), "nå 1 stk") {
		t.Error(at, body)
	}
	if again := a.do(upload(eventURL(first)+"/photo", photo)).Header().Get("Location"); again != "/photo/5?ny=1&allerede=1" {
		t.Error("the same photo again leads to", again)
	}
	muga := label.Reading{Producer: "MUGA", Wine: "RESERVA", Vintage: 2021}
	if _, _, err := a.st.ClaimNext(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.Finish(5, muga, "test", "{}"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.ConfirmIn(5, muga, 4); err != nil {
		t.Fatal(err)
	}
	if w := a.do(upload(eventURL(first)+"/photo", []byte("no photo"))); w.Code != 400 {
		t.Error("not a photo:", w.Code)
	}

	for sort, want := range map[string][]string{
		"antall":    {"Reserva", "Ringel", "Barolo"},
		"moden":     {"Barolo", "Reserva", "Ringel"},
		"produsent": {"Ringel", "Reserva", "Barolo"},
		"sist":      {"Reserva", "Ringel", "Barolo"},
		"nonsense":  {"Reserva", "Ringel", "Barolo"},
	} {
		body, from := a.get("/?sort="+sort), 0
		for _, wine := range want {
			i := strings.Index(body[from:], "<strong>"+wine)
			if i < 0 {
				t.Errorf("sort=%s: %s is missing or in the wrong place", sort, wine)
				break
			}
			from += i
		}
	}

	// The page of one bottle removes that bottle, and one of the others on another shelf.
	body := a.get("/wine/5")
	for _, part := range []string{"Hylle 4", "Hylle 7", `action="/bottle/5/remove"`, `action="/bottle/2/remove"`, `href="/wine/1"`} {
		if !strings.Contains(body, part) {
			t.Errorf("the wine page lacks %q", part)
		}
	}
	a.do(post("/bottle/5/remove", nil))
	if body := a.get("/wine/5"); !strings.Contains(body, "ikke hjemme") || strings.Contains(body, "/bottle/5") {
		t.Error("the page of a removed bottle still offers it")
	}

	// By shelf: a wine is listed on each of its shelves, and a free shelf shows too.
	body = a.get("/?sort=hylle")
	if n := strings.Count(body, `href="/wine/`); n != 4 || strings.Count(body, "ledig") != 9 {
		t.Error("by shelf:", n, "rows,", strings.Count(body, "ledig"), "free shelves")
	}
	if !strings.Contains(a.get("/"), "Hylle 4 · 7") {
		t.Error("the list lacks the shelves of the wine")
	}

	// The type comes from the model, or from the guide, which wins.
	for w, kind := range map[label.Reading]string{{Producer: "MUGA", Wine: "RESERVA", Vintage: 2021}: "white", {Producer: "Vinory", Wine: "Barolo", Vintage: 2015}: "white"} {
		if err := a.st.SetOrigin(w, label.Origin{Kind: kind}); err != nil {
			t.Fatal(err)
		}
	}
	for query, want := range map[string]int{"type=red": 1, "type=white": 1, "type=unknown": 1, "type=sweet": 3, "type=x": 3, "sort=hylle&type=red": 1} {
		if n := strings.Count(a.get("/?"+query), `class="pic"`); n != want {
			t.Errorf("%s: %d wines, want %d", query, n, want)
		}
	}

	if free := typeOf(label.Reading{Producer: "Waizli", Wine: "Aroma Apples"}, label.Origin{Kind: "white"}); free.Key != "free" {
		t.Error("an alcohol-free drink counts as", free)
	}

	// The shelf buttons for a new bottle say where the same wine is.
	id := a.read(store.In, "9", label.Reading{Producer: "MUGA", Wine: "RESERVA", Vintage: 2021})
	body = a.get(photoURL(id))
	for _, part := range []string{"Hylle 7, 1 flaske, 1 av samme vin", "Hylle 1, 2 flasker\"", "Hylle 2, 0 flasker\""} {
		if !strings.Contains(body, part) {
			t.Errorf("the shelf buttons lack %q", part)
		}
	}
}

// reads is a worker whose model reads the same on every photo, at once.
type reads struct {
	st   *store.Store
	wine label.Reading
}

func (r reads) Wake() {
	if job, _, err := r.st.ClaimNext(); err == nil && job.ID != 0 {
		r.st.Finish(job.ID, r.wine, "m", "{}")
		r.Wake()
	}
}
func (reads) ModelOK() bool                                                { return true }
func (reads) Room(int) bool                                                { return true }
func (reads) CheckModel(context.Context) bool                              { return true }
func (reads) Pair(context.Context, string, []string) ([]label.Pick, error) { return nil, nil }
func (reads) Drink(context.Context, []byte) (label.Drink, error)           { return label.Drink{}, nil }

// A second place shows wherever a shelf is chosen or named. With one place, nothing asks for it.
func TestPlacePages(t *testing.T) {
	a := newApp(t)
	send := func(path string, code int, pairs ...string) {
		t.Helper()
		form := url.Values{}
		for i := 0; i < len(pairs); i += 2 {
			form.Set(pairs[i], pairs[i+1])
		}
		if w := a.do(post(path, form)); w.Code != code {
			t.Errorf("POST %s %v: %d, want %d", path, pairs, w.Code, code)
		}
	}
	has := func(path string, parts ...string) {
		t.Helper()
		body := a.get(path)
		for _, part := range parts {
			if lacks, found := strings.CutPrefix(part, "!"); found && strings.Contains(body, lacks) || !found && !strings.Contains(body, part) {
				t.Errorf("%s: %q", path, part)
			}
		}
	}
	muga := label.Reading{Producer: "Muga", Wine: "Reserva", Vintage: 2021}
	first := photoURL(a.read(store.In, "1", muga))
	has(first, "!sted1", `aria-label="Hylle 4, 0 flasker"`, "<b>Bunn</b>")
	send(first+"/confirm", 303, "fields", "1", "producer", "Muga", "wine", "Reserva", "vintage", "2021", "shelf", "4")

	has("/sted/ny", `value="vin" checked`)
	send("/sted", 303, "navn", `Hytta <b>`, "innhold", "begge", "hyller", "2")
	send("/sted", 400, "navn", "hytta <B>", "innhold", "vin", "hyller", "2")
	send("/sted", 400, "navn", "Bod", "innhold", "vin", "hyller", "mange")
	send("/sted", 400, "navn", "Bod", "hyller", "2")
	has("/steder", "Vin · 11 hyller og bunn · 1 flaske", "Hytta &lt;b&gt;", "Vin og annet · 2 hyller · tom", "!Hytta <b>")
	has("/sted/2", `name="hylle14"`, `value="begge" checked`, "Fjern stedet")
	has("/sted/1", "!Fjern stedet")
	send("/sted/2", 303, "navn", "Hytta", "innhold", "begge", "hyller", "2", "hylle15", "Døra", "hylle4", "feil sted")

	// The page opens on the place used last, and says where the same wine is.
	second := photoURL(a.read(store.In, "2", muga))
	has(second, `id="sted1" checked`, "Vinskapet <small>1 lik</small>", `value="15" aria-label="Hytta, Døra, 0 flasker"`, "Vinskapet 4, 1 flaske, 1 av samme vin", "!feil sted")
	send(second+"/confirm", 303, "shelf", "15")
	has(second, `id="sted2" checked`, "Stemmer, Hytta, Døra")
	// The shelf was removed while the photo waited: it is not chosen any more, and cannot be used.
	send("/sted/2", 303, "navn", "Hytta", "innhold", "vin", "hyller", "1")
	has(second, `id="sted1" checked`, "!Stemmer", "Hvor skal den stå?")
	send(second+"/confirm", 400, "fields", "1", "producer", "Muga", "wine", "Reserva", "shelf", "15")
	send(second+"/confirm", 303, "fields", "1", "producer", "Muga", "wine", "Reserva", "vintage", "2021", "shelf", "14")
	has("/", "Vinskapet 4 · Hytta 1")
	has("/?sort=hylle", `href="/shelf/14"`, "Hytta 1", "/steder")
	has("/shelf/14", "<h1>Hytta 1</h1>", "<h3>Vinskapet</h3>", "Reserva")
	has("/history", "Satt inn · Hytta 1", "Satt inn · Vinskapet 4")
	send("/sted/2", 400, "navn", "Hytta", "innhold", "vin") // without a number, no shelf is removed
	send("/sted/2", 409, "navn", "Hytta", "innhold", "vin", "hyller", "0")
	send("/sted/2/fjern", 409)
	send("/sted/9/fjern", 404)

	// Another photo of a bottle whose shelf is gone waits for a new shelf, and is not lost.
	at := a.do(upload("/event/2/photo", picture(20, 30))).Header().Get("Location")
	has(at, "Hytta 1 er valgt")
	send("/bottle/2/remove", 303)
	send("/sted/2/fjern", 303)
	has("/steder", "!Hytta")
	has("/event/3", "Hytta 1: nå 0 stk")
	has("/", "!Vinskapet 4", "Hylle 4")
	at = a.do(upload("/event/2/photo", picture(30, 20))).Header().Get("Location")
	has(at, "Hvor skal den stå?", "!er valgt")
	a.h = New(one(a.st, reads{a.st, muga}), Config{Hosts: []string{"example.com"}}) // also when the model says at once that it is the same wine
	w := a.do(upload("/event/2/photo", picture(31, 20)))
	if w.Code != 303 {
		t.Error("one more for a shelf that is gone:", w.Code)
	}
	has(w.Header().Get("Location"), "Hvor skal den stå?", "Reserva")
	a.h = New(one(a.st, noModel{}), Config{Hosts: []string{"example.com"}})

	// The places for other bottles are those that have them.
	send("/sted", 303, "navn", "Fryseren", "innhold", "annet", "hyller", "0")
	if err := a.st.SuggestDrink(3, label.Drink{Maker: "Linie", Kind: "aquavit"}); err != nil {
		t.Fatal(err)
	}
	has("/annet/1", `value="Fryseren"`, `!value="Vinskapet"`)
}

func TestLexicon(t *testing.T) {
	a := newApp(t)
	if body := a.get("/bord"); !strings.Contains(body, "Tåkedruen") || !strings.Contains(body, "Flygende tallerkener forbudt") {
		t.Error("a home without wine does not get the stories of the whole lexicon")
	}
	for i, w := range []label.Reading{
		{Producer: "Vinory", Wine: "Barolo", Vintage: 2021},
		{Producer: "Bodega", Wine: "Rioja Reserva", Vintage: 2020},
		{Producer: "Nobody", Wine: "Table Wine"},
		{Producer: "Merlot & Sons", Wine: "Chianti Classico"}, // not in the guide: the area tells the grape, the producer does not
	} {
		if _, err := a.st.ConfirmIn(a.read(store.In, strconv.Itoa(i), w), w, i+1); err != nil {
			t.Fatal(err)
		}
	}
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
	has("/", `href="/druer"`, "Søk i 4 flasker, 4 viner")
	has("/annet", `href="/brennevin"`)
	gallery := has("/druer", "1 flaske", "Kan være i 1", "Flere druer")
	if strings.Index(gallery, "/drue/nebbiolo") > strings.Index(gallery, "/drue/syrah") {
		t.Error("the grapes in the cabinet do not come first")
	}
	has("/druer?vis=glass", `class="glass melon"`, "1 fl.")
	has("/drue/nebbiolo", "Flaskene dine", `href="/wine/1"`)
	has("/wine/4", `href="/drue/sangiovese"`, `href="/bord?vin=4"`)
	if body := has("/drue/merlot", "Moren i krattet"); strings.Contains(body, "Flaskene dine") {
		t.Error("a producer counts as a grape")
	}
	has("/drue/graciano", "Kan også være i", `href="/wine/2"`)
	has("/wine/1", `href="/drue/nebbiolo"`, `href="/bord?vin=1"`)
	if body := a.get("/wine/3"); strings.Contains(body, "/bord") {
		t.Error("a wine without known grapes offers stories")
	}
	// A wine without a type gets what is true for its country. One with a type does not need it.
	for _, w := range []label.Reading{{Producer: "Nobody", Wine: "Table Wine"}, {Producer: "Bodega", Wine: "Rioja Reserva", Vintage: 2020}} {
		if err := a.st.SetOrigin(w, label.Origin{Kind: "red", Country: "Spain"}); err != nil {
			t.Fatal(err)
		}
	}
	has("/wine/3", "Garnacha og Bobal er mye dyrket i Spania", "15 til 20 °C", "ikke akkurat denne flasken")
	if body := has("/wine/2", "Typisk for Rioja Reserva"); strings.Contains(body, "mye dyrket") {
		t.Error("a wine with a type shows what is common in its country")
	}
	if body := has("/bord?vin=1", "Tåkedruen", `href="/wine/1"`); strings.Contains(body, "Gracias") {
		t.Error("the stories are about another wine")
	}
	// Melon and Chardonnay share a story. It is told once.
	if n := strings.Count(a.get("/bord?drue=melon"), "<h1>De er søsken</h1>"); n != 1 {
		t.Error("told", n, "times")
	}
	if body := has("/bord", "Tåkedruen", "Gracias, no", `class="busy"`, `class="wait"`); strings.Contains(body, "Flygende tallerkener forbudt") || strings.Contains(body, "De er søsken") { // app.js needs those elements on every page
		t.Error("the stories are about an area or a grape without a wine in the cabinet")
	}
	for _, path := range []string{"/bord?drue=riesling", "/bord?omrade=rhone"} { // a painting and a photo
		if first, rest, _ := strings.Cut(a.get(path), `id="k2"`); !strings.Contains(first, "<img") || strings.Contains(first, `loading="lazy"`) || !strings.Contains(rest, `loading="lazy"`) {
			t.Error(path, "the picture on the first card waits, or the others do not")
		}
	}
	for from, page := range map[string]string{"omrader": "/omrader", "ord": "/ord", "brennevin": "/brennevin", "glass": "/druer?vis=glass"} {
		has(page, `href="/bord?fra=`+from+`"`)
		has("/bord?fra="+from, `href="`+page+`">Lukk`)
	}
	has("/bord?fra=/example.com", `href="/druer">Lukk`)

	if body := has("/omrader", "1 flaske hjemme"); strings.Index(body, "/omrade/piemonte") > strings.Index(body, "Flere områder") || strings.Index(body, "/omrade/pfalz") < strings.Index(body, "Flere områder") {
		t.Error("the areas in the cabinet do not come first")
	}
	has("/omrade/piemonte", `src="`+staticURL("areas/piemonte.jpg")+`"`, "Flaskene dine", `href="/wine/1"`, `href="/drue/nebbiolo"`, "Foto: ")
	has("/wine/1", `href="/omrade/piemonte"`)
	has("/bord?omrade=rhone", "Flygende tallerkener forbudt", "CC BY 2.0")
	has("/bord?vin=1", "Hval i vinmarka")
	if words := has("/ord", "Extra dry", "DOCG", "Crianza"); strings.Index(words, "Crianza") > strings.Index(words, "Flere områder") || strings.Index(words, "<summary>Pfalz") < strings.Index(words, "Flere områder") {
		t.Error("the words of the areas in the cabinet do not come first")
	}

	// The bottle is on the table after it is taken out, so the stories must be one tap away then too.
	receipt := a.do(post("/bottle/1/remove", nil)).Header().Get("Location")
	has(receipt, `href="/bord?drukket=1"`)
	has("/drukket/1", `href="/bord?drukket=1"`)
	has("/bord?drukket=1", "Tåkedruen", "Hval i vinmarka", `href="/drukket/1"`)
	if body := a.get(a.do(post("/bottle/3/remove", nil)).Header().Get("Location")); strings.Contains(body, "/bord") {
		t.Error("the receipt of a wine without known grapes offers stories")
	}
	for _, area := range guide.Areas() {
		has("/omrade/"+area.Slug, template.HTMLEscapeString(area.Name))
		if _, err := files.Open("static/areas/" + area.Slug + ".jpg"); err != nil {
			t.Error(err)
		}
	}

	css, err := files.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range guide.Grapes() {
		has("/drue/"+g.Slug, template.HTMLEscapeString(g.Name))
		if !strings.Contains(string(css), ".glass."+g.Slug+" {") {
			t.Errorf("%s has no color", g.Slug)
		}
		if _, err := files.Open("static/plates/" + g.Slug + ".jpg"); (err == nil) != (g.Plate != "") {
			t.Errorf("%s: painting and credit do not go together", g.Slug)
		}
	}
	for _, path := range []string{"/drue/ukjent", "/bord?drue=ukjent", "/omrade/ukjent", "/bord?omrade=ukjent", "/bord?vin=3", "/bord?vin=99", "/bord?vin=x", "/bord?drukket=2", "/bord?drukket=99", "/bord?drukket=x"} {
		if w := a.do(httptest.NewRequest("GET", path, nil)); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, w.Code)
		}
	}

	// When only the back label tells the grape, the button on the page of the wine leads somewhere.
	back, err := a.st.AddBack(3, [32]byte{1}, picture(4, 4), picture(2, 2))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.st.FinishBack(back, label.Back{Grapes: []string{"Riesling"}}, "test", "{}"); err != nil {
		t.Fatal(err)
	}
	has("/wine/3", `href="/bord?vin=3"`)
	has("/bord?vin=3", "22 skilling i 1435")
	cape := label.Reading{Producer: "Kapp", Wine: "Cuvée Spesial", Region: "Stellenbosch"} // the model has not said what it is
	event, err := a.st.ConfirmIn(a.read(store.In, "cape", cape), cape, 1)
	if err != nil {
		t.Fatal(err)
	}
	e, _ := a.st.Event(event)
	has(wineURL(e.Bottle.ID), `href="/omrade/`, "Fortell om vinen")

	// Homes with two bottles of one wine. The whole lexicon is only for a home with nothing to tell about.
	const grape, area = "Tåkedruen", "Flygende tallerkener forbudt"
	for _, c := range []struct {
		wine, back string
		drunk      bool
		want, not  []string
	}{
		{wine: "Syrah", not: []string{grape, area}},
		{wine: "Pfalz", want: []string{"Rytteren som kom for sent"}, not: []string{grape, area}},
		{wine: "Table Wine", want: []string{grape, area}},
		{wine: "Table Wine", back: "Riesling", want: []string{"22 skilling i 1435"}, not: []string{grape, area}},
		{wine: "Syrah", drunk: true, want: []string{grape, area}},
	} {
		t.Run(c.wine+c.back, func(t *testing.T) {
			a := newApp(t)
			for i := range 2 {
				w := label.Reading{Producer: "Nobody", Wine: c.wine}
				if _, err := a.st.ConfirmIn(a.read(store.In, strconv.Itoa(i), w), w, 1); err != nil {
					t.Fatal(err)
				}
			}
			if c.back != "" { // on the second bottle
				back, err := a.st.AddBack(2, [32]byte{1}, picture(4, 4), picture(2, 2))
				if err != nil {
					t.Fatal(err)
				}
				if err := a.st.FinishBack(back, label.Back{Grapes: []string{c.back}}, "test", "{}"); err != nil {
					t.Fatal(err)
				}
			}
			if c.drunk {
				a.do(post("/bottle/1/remove", nil))
				a.do(post("/bottle/2/remove", nil))
			}
			body := a.get("/bord")
			for _, s := range c.want {
				if n := strings.Count(body, "<h1>"+s+"</h1>"); n != 1 {
					t.Errorf("%q is told %d times", s, n)
				}
			}
			for _, s := range c.not {
				if strings.Contains(body, s) {
					t.Errorf("has %q", s)
				}
			}
		})
	}
}

// The way in from the internet. The login itself is tested in package access: here a token is the address it stands for.
func TestLogin(t *testing.T) {
	a := newApp(t)
	const host = "vin.example.com"
	until := time.Now().Add(30 * 24 * time.Hour)
	open := New(one(a.st, noModel{}), Config{Hosts: []string{host}, Public: true, PublicHost: host, Backups: t.TempDir(), Login: func(_ context.Context, token string) (string, time.Time, error) {
		if !strings.Contains(token, "@") {
			return "", time.Time{}, errors.New("bad token")
		}
		return token, until, nil
	}})
	if _, err := a.st.SetOwner("owner@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := a.st.SavePerson("Kari", "kari@example.com"); err != nil {
		t.Fatal(err)
	}
	as := func(r *http.Request, tokens ...string) *httptest.ResponseRecorder {
		if r.Host == "example.com" { // the default of httptest
			r.Host = host
		}
		for _, token := range tokens {
			r.Header.Add("Cf-Access-Jwt-Assertion", token)
		}
		w := httptest.NewRecorder()
		open.ServeHTTP(w, r)
		return w
	}
	get := func(path string) *http.Request { return httptest.NewRequest("GET", path, nil) }

	// Without a login of a known person there is nothing: no page, no file, no 404.
	for _, path := range []string{"/", "/admin", "/history", "/static/app.js", "/static/manifest.json", "/photo/1/image", "/nothing"} {
		for name, tokens := range map[string][]string{"none": nil, "empty": {""}, "bad": {"bad"}, "unknown": {"evil@example.com"}, "two": {"kari@example.com", "owner@example.com"}} {
			if w := as(get(path), tokens...); w.Code != 403 || strings.TrimSpace(w.Body.String()) != "Du har ikke tilgang." {
				t.Errorf("%s with login %q: %d %s", path, name, w.Code, w.Body)
			}
		}
	}
	cookie := get("/")
	cookie.AddCookie(&http.Cookie{Name: "CF_Authorization", Value: "owner@example.com"})
	tailnet := get("/")
	tailnet.Header.Set("Tailscale-User-Login", "owner@example.com")
	other := get("/")
	other.Host = "localhost"
	for name, r := range map[string]*http.Request{"a cookie": cookie, "a header of Tailscale": tailnet} {
		if w := as(r); w.Code != 403 {
			t.Errorf("%s was enough: %d", name, w.Code)
		}
	}
	if w := as(other, "owner@example.com"); w.Code != 403 {
		t.Error("another host name:", w.Code)
	}
	if w := as(upload("/upload/in", picture(8, 8)), "evil@example.com"); w.Code != 403 {
		t.Error("upload by a stranger:", w.Code)
	}
	if n, err := a.st.QueuedCount(); n != 0 || err != nil {
		t.Fatal("a stranger left a photo:", n, err)
	}
	forged := post("/admin/person", url.Values{"name": {"Evil"}, "email": {"evil@example.com"}})
	forged.Header.Set("Sec-Fetch-Site", "cross-site")
	if w := as(forged, "owner@example.com"); w.Code != 403 {
		t.Error("cross-site with the login of the owner:", w.Code)
	}

	// Kari can use the app, but not decide who else can.
	if w := as(get("/"), "kari@example.com"); w.Code != 200 || strings.Contains(w.Body.String(), "logge inn på nytt") || strings.Contains(w.Body.String(), "/admin") {
		t.Error("Kari:", w.Code, w.Body)
	}
	if w := as(get("/"), "kari@example.com"); !strings.Contains(w.Body.String(), `href="/history"`) {
		t.Error("Kari has no way to undo")
	}
	if w := as(get("/"), "owner@example.com"); !strings.Contains(w.Body.String(), `href="/admin"`) {
		t.Error("the owner does not see the way to the admin page")
	}
	for _, r := range []*http.Request{get("/admin"), post("/admin/person", url.Values{"name": {"Evil"}, "email": {"evil@example.com"}}), post("/admin/person/1/remove", nil)} {
		if w := as(r, "kari@example.com"); w.Code != 404 {
			t.Errorf("%s %s by Kari: %d", r.Method, r.URL, w.Code)
		}
	}
	if people, _ := a.st.People(); len(people) != 2 {
		t.Fatalf("people = %+v", people)
	}

	// The history knows who did what, from both sides.
	id := a.read(store.In, "1", label.Reading{Producer: "Muga"})
	if w := as(post(photoURL(id)+"/confirm", url.Values{"fields": {"1"}, "producer": {"Muga"}, "shelf": {"1"}}), "kari@example.com"); w.Code != 303 {
		t.Fatal(w.Code, w.Body)
	}
	a.do(post("/bottle/1/remove", nil))
	if body := a.get("/history"); !strings.Contains(body, "Satt inn · Hylle 1 · Kari") || !strings.Contains(body, "Tatt ut · Hylle 1 · owner") {
		t.Error("the history lacks the names:", body)
	}

	// Somebody new gets a text to send, because the app sends nothing. A new name for somebody who is there does not.
	invite := func(name, email string) string {
		t.Helper()
		w := as(post("/admin/person", url.Values{"name": {name}, "email": {email}}), "owner@example.com")
		if w.Code != 303 {
			t.Fatal(w.Code, w.Body)
		}
		return as(get(w.Header().Get("Location")), "owner@example.com").Body.String()
	}
	if body := invite("Siv", "Siv@example.com"); !strings.Contains(body, "Send dette til Siv") || !strings.Contains(body, "https://"+host) || !strings.Contains(body, "siv@example.com. Du får") {
		t.Error("no invitation:", body)
	}
	if body := invite("Siv A", "siv@example.com"); strings.Contains(body, "Send dette til") || !strings.Contains(body, "Siv A") {
		t.Error("an invitation for a new name:", body)
	}

	// The owner takes the access away, and it is gone with the next request.
	if w := as(get("/admin"), "owner@example.com"); w.Code != 200 || !strings.Contains(w.Body.String(), "kari@example.com") {
		t.Fatal(w.Code, w.Body)
	}
	if w := as(post("/admin/person/2/remove", nil), "owner@example.com"); w.Code != 303 {
		t.Fatal(w.Code, w.Body)
	}
	if w := as(get("/"), "kari@example.com"); w.Code != 403 {
		t.Error("Kari after the removal:", w.Code)
	}

	// A login that ends soon can lose a photo on its way, so the front page says so.
	until = time.Now().Add(time.Hour)
	if w := as(get("/"), "owner@example.com"); !strings.Contains(w.Body.String(), `href="/cdn-cgi/access/logout"`) {
		t.Error("no warning about the end of the login")
	}
}

func TestAdminStatus(t *testing.T) {
	a := newApp(t)
	dir := t.TempDir()
	a.h = New(one(a.st, noModel{}), Config{Hosts: []string{"example.com"}, Backups: dir})
	if body := a.get("/admin"); !strings.Contains(body, "Ingen funnet") || !strings.Contains(body, "Stengt") {
		t.Error(body)
	}
	if !strings.Contains(a.get("/"), "Fant ingen sikkerhetskopi") {
		t.Error("the front page does not say that there is no copy")
	}
	for _, c := range []struct {
		days int
		late bool
	}{{5, true}, {0, false}} { // the second one is newer, so it is the one that counts
		day := time.Now().AddDate(0, 0, -c.days)
		if err := os.WriteFile(filepath.Join(dir, "vinskap-"+day.Format("2006-01-02")+".db"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if body := a.get("/admin"); !strings.Contains(body, "<dd>"+day.Format("02.01.2006")) || strings.Contains(body, "for gammel") != c.late {
			t.Errorf("a copy from %d days ago: %s", c.days, body)
		}
		for _, half := range []string{"/", "/annet"} {
			if strings.Contains(a.get(half), "Den siste sikkerhetskopien er fra "+day.Format("02.01.2006")) != c.late {
				t.Errorf("%s with a copy from %d days ago", half, c.days)
			}
		}
	}
}

func TestAdminShowsTheHostedModel(t *testing.T) {
	a := newApp(t)
	const row = "Spørsmål i dag"
	if body := a.get("/admin"); strings.Contains(body, row) {
		t.Error("the model on this machine has no limit")
	}
	a.h = New(one(a.st, noModel{}), Config{Hosts: []string{"example.com"}, ModelLimit: 2})
	for _, want := range []string{"0 av 2</dd>", "1 av 2</dd>", "2 av 2. Nye bilder venter til i morgen"} {
		if body := a.get("/admin"); !strings.Contains(body, row) || !strings.Contains(body, want) {
			t.Errorf("no %q", want)
		}
		if _, err := a.st.TakeCall(2); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWineToADish(t *testing.T) {
	a := newApp(t)
	if w := a.do(post("/mat", url.Values{"rett": {"Torsk"}})); w.Header().Get("Location") != "/" {
		t.Error("an empty cabinet:", w.Code)
	}
	if strings.Contains(a.get("/"), "Hva skal dere spise?") {
		t.Error("asks for the dish without a wine")
	}
	for i, w := range []label.Reading{{Producer: "Kiefer", Wine: "Chardonnay", Region: "Leithaberg"}, {Producer: "Bretonnière", Wine: "Muscadet Sèvre et Maine", Vintage: 2025},
		{Producer: "Bretonnière", Wine: "Muscadet Sèvre et Maine", Vintage: 2024}, {Producer: "Vinory", Wine: "Barolo", Vintage: 2021}, {Producer: "Vinory", Wine: "Barolo", Vintage: 2021}} {
		if _, err := a.st.ConfirmIn(a.read(store.In, strconv.Itoa(i), w), w, i+1); err != nil {
			t.Fatal(err)
		}
	}
	if w := a.do(post("/mat", url.Values{"rett": {"Torsk"}})); w.Code != 503 || !strings.Contains(w.Body.String(), "Fikk ikke noe forslag") {
		t.Error("without a model:", w.Code)
	}
	if !strings.Contains(a.get("/"), "Hva skal dere spise?") {
		t.Error("the front page does not ask for the dish")
	}

	const evil = "<script>alert(1)</script>"
	if err := a.st.SetKeep(4, true); err != nil { // saved for an occasion, so it is not for tonight
		t.Fatal(err)
	}
	thrifty := &sommelier{picks: []label.Pick{{Wine: 0, Why: "Frisk"}}}
	a.h = New(one(a.st, thrifty), Config{Hosts: []string{"example.com"}})
	answer := a.do(post("/mat", url.Values{"rett": {"Torsk"}})).Header().Get("Location")
	if len(thrifty.wines) != 2 || strings.Contains(strings.Join(thrifty.wines, " "), "Barolo") || !strings.Contains(a.get(answer), "1 vin dere sparer på er ikke med") {
		t.Errorf("asked about %q", thrifty.wines)
	}
	if err := a.st.SetKeep(4, false); err != nil {
		t.Fatal(err)
	}
	model := &sommelier{picks: []label.Pick{{Wine: 1, Why: "Frisk og salt" + evil}, {Wine: 2, Why: "Fast"}}}
	a.h = New(one(a.st, model), Config{Hosts: []string{"example.com"}})
	ask := func(dish string) string {
		t.Helper()
		w := a.do(post("/mat", url.Values{"rett": {dish}}))
		if w.Code != 303 {
			t.Fatal(w.Code, w.Body)
		}
		return w.Header().Get("Location")
	}
	if ask(" \n ") != "/" || model.wines != nil {
		t.Error("asked about nothing")
	}
	// A link from another app fills in the field, and the model is not asked for it.
	if body := a.get("/?rett=" + url.QueryEscape(" Torsk\ni  tomatsaus"+evil+strings.Repeat("ø", 200))); !strings.Contains(body, `name="rett" value="Torsk i tomatsaus&lt;script&gt;`) ||
		strings.Contains(body, strings.Repeat("ø", 100)) || strings.Contains(body, evil) || model.wines != nil {
		t.Error("a dish in the address")
	}
	page := ask("  Torsk\n" + evil + strings.Repeat("ø", 200))
	if !strings.HasPrefix(model.dish, "Torsk <script>") || utf8.RuneCountInString(model.dish) != 100 {
		t.Errorf("%q", model.dish)
	}
	// One line per wine with the oldest vintage, and what the guide says about the type.
	if len(model.wines) != 3 || model.wines[0] != "Kiefer Chardonnay, Ukjent. Leithaberg" || !strings.HasPrefix(model.wines[1], "Bretonnière Muscadet Sèvre et Maine 2024, Hvit. Muscadet") ||
		!strings.Contains(model.wines[2], "Passer til: Trøffelrisotto") {
		t.Errorf("%q", model.wines)
	}
	body := a.get(page)
	for _, want := range []string{"&lt;script&gt;", "Frisk og salt", "<em>2024</em>", "Hylle 3", "Siste flasken", "Hylle 4 · 5", "2 flasker"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in %s", want, body)
		}
	}
	if strings.Contains(body, evil) {
		t.Error("text from outside is not escaped")
	}
	// The way back from a wine shows what is left now.
	for _, id := range []int64{3, 4} {
		if _, err := a.st.RemoveBottle(id); err != nil {
			t.Fatal(err)
		}
	}
	if body := a.get(page); !strings.Contains(body, "Ikke hjemme lenger") || !strings.Contains(body, "Siste flasken") || strings.Contains(body, "2 flasker") {
		t.Error("old numbers:", body)
	}
	// What they said themselves: a wine for this very dish comes first, and one that somebody disliked is not asked about.
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	say := func(bottle int64, score int, words string) {
		t.Helper()
		event, _ := a.st.RemoveBottle(bottle) // or the event that took it out before
		tasting, err := a.st.TastingOf(event)
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(a.st.SetScore(tasting.ID, 1, score), a.st.SetWords(tasting.ID, 1, words)); err != nil {
			t.Fatal(err)
		}
	}
	say(3, 4, "Passa godt til Lutefisk")
	model.picks = []label.Pick{{Wine: 0, Why: "Fast"}}
	body = a.get(ask("Lutefisk med bacon"))
	if own, other := strings.Index(body, "Muscadet"), strings.Index(body, "Chardonnay"); own < 0 || own > other || !strings.Contains(body, "andreas ga den 4 · <q>Passa godt til Lutefisk</q>") {
		t.Error("their own words do not count:", body)
	}
	if strings.Contains(strings.Join(model.wines, " "), "Lutefisk") {
		t.Errorf("their words went to the model: %q", model.wines)
	}
	if body := a.get(ask("Torsk med litt smør, passer godt")); strings.Contains(body, "Muscadet") {
		t.Error("ordinary words count as a dish:", body)
	}
	say(3, 4, "Fin hvitvin til stekt and og lam")
	for dish, there := range map[string]bool{"Taco, uten hvitvin": false, "Stekt torsk": false, "Andre rester": false, "Lammelår": true, "and": true, "lam": true} {
		if got := strings.Contains(a.get(ask(dish)), "Muscadet"); got != there {
			t.Errorf("%q brings up the wine for duck and lamb: %v", dish, got)
		}
	}
	say(3, 2, "Ikke til lutefisk")
	if body := a.get(ask("Lutefisk")); strings.Contains(body, "Muscadet") || !strings.Contains(body, "1 vin som fikk 1 eller 2") || len(model.wines) != 2 {
		t.Errorf("suggests what they disliked, from %q: %s", model.wines, body)
	}
	say(3, 4, "")
	evening := func(score int, words string) store.Tasting {
		return store.Tasting{ID: int64(score), Scores: map[int64]store.Score{1: {Score: score, Words: words}}}
	}
	if on := about(store.Verdict{All: []store.Tasting{evening(5, "Nydelig"), evening(2, "Skulle passa til lutefisk")}}, "Lutefisk"); on.ID != 0 {
		t.Error("a bad evening with the dish brings up the wine")
	}
	model.picks = []label.Pick{{Wine: 1, Why: "Frisk"}}

	corrected := label.Reading{Producer: "Bretonnière", Wine: "Muscadet Sèvre et Maine", Vintage: 2023}
	page = ask("Torsk")
	if err := a.st.Edit(2, corrected, 2); err != nil {
		t.Fatal(err)
	}
	if body := a.get(page); !strings.Contains(body, "<em>2023</em>") || strings.Contains(body, "Ikke hjemme lenger") {
		t.Error("a corrected bottle:", body)
	}
	model.picks = nil
	if body := a.get(ask("asdf")); !strings.Contains(body, "Fant ingen vin hjemme") {
		t.Error(body)
	}
	if w := a.do(httptest.NewRequest("GET", "/mat/gone", nil)); w.Header().Get("Location") != "/" {
		t.Error("after a restart:", w.Code)
	}
}

func TestCheapWine(t *testing.T) {
	for text, want := range map[string]bool{
		"Sangria": true, "Hvit sangria til åtte": true, "hyttetur": true, "Pizza på hytta": true, "Pølser på tur": true, "Telttur i helga": true, "BILLIG vin til taco": true,
		"noe rimelig": true, "Pasta, men spar de dyre flaskene": true, "Laks, ikke for dyrt": true, "Gløgg": true,
		"": false, "Taco": false, "Noe dyrt til jubileet": false, "Ikke billig vin": false, "Turkish delight": false, "Dyrestek": false, "Dyrestek uten fløtesaus": false, "Dyrekjøtt, ikke for tung vin": false, "Naturvin": false, "Kalkun": false,
	} {
		if got := thrifty(text); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
	for _, x := range []struct {
		prices []int
		want   int
	}{{nil, 0}, {[]int{0, 0, 90, 80}, 0}, {[]int{300, 0, 100, 200}, 300}, {[]int{100, 143, 170, 170, 170, 170, 200, 200, 200, 200, 215, 240, 260, 300, 300, 340, 352, 400, 400, 425, 470, 850}, 170},
		{[]int{200, 200, 200, 200, 900}, 200}} {
		var cards []card
		for _, p := range x.prices {
			cards = append(cards, card{Price: p})
		}
		if got := cheapest(cards); got != x.want {
			t.Errorf("%v: up to %d, want %d", x.prices, got, x.want)
		}
	}

	a := newApp(t)
	for i, kr := range []int{850, 170, 0, 100, 143, 400} {
		w := label.Reading{Producer: "P", Wine: "Vin" + strconv.Itoa(i)}
		if _, err := a.st.ConfirmIn(a.read(store.In, w.Wine, w), w, 1); err != nil {
			t.Fatal(err)
		}
		if err := a.st.SetPrice(int64(i+1), kr); err != nil {
			t.Fatal(err)
		}
	}
	model := &sommelier{}
	a.h = New(one(a.st, model), Config{Hosts: []string{"example.com"}})
	ask := func(form url.Values) string {
		t.Helper()
		return a.get(a.do(post("/mat", form)).Header().Get("Location"))
	}
	body := ask(url.Values{"rett": {"Hyttetur"}}) // the model has no answer
	if len(model.wines) != 3 || strings.Contains(strings.Join(model.wines, " "), "kr") {
		t.Errorf("asked about %q", model.wines)
	}
	if one, last := strings.Index(body, "100 kr"), strings.Index(body, "· 170 kr"); one < 0 || last < one || !strings.Contains(body, "opptil 170 kr") || strings.Contains(body, "Vin0") || strings.Contains(body, "Vin2") {
		t.Error("not the cheapest three:", body)
	}
	if body := ask(url.Values{"rett": {"Hyttetur"}, "alle": {"1"}}); len(model.wines) != 6 || strings.Contains(body, "opptil") {
		t.Errorf("the dearer ones are not there: %q", model.wines)
	}
	model.picks = []label.Pick{{Wine: 0, Why: "Fyldig"}}
	if body := ask(url.Values{"rett": {"Biff"}}); len(model.wines) != 6 || strings.Contains(body, " kr") {
		t.Error("an ordinary dish shows prices, or lost a wine:", model.wines)
	}
}

// Undoing an old removal hides the scores of the wine, so a list offers it for one day only.
func TestUndoInListsIsForOneDay(t *testing.T) {
	for age, want := range map[time.Duration]bool{time.Minute: true, 23 * time.Hour: true, 25 * time.Hour: false} {
		var b bytes.Buffer
		if err := pages.ExecuteTemplate(&b, "eventrow", store.Event{ID: 1, Kind: store.KindOut, CanUndo: true, At: time.Now().Add(-age)}); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(b.String(), "/undo"); got != want {
			t.Errorf("%v old: undo %v, want %v", age, got, want)
		}
	}
}

func TestDate(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 30, 0, 0, time.Local)
	for at, want := range map[time.Time]string{
		now: "I dag", now.Add(-time.Hour): "I går", now.AddDate(0, 0, -2): "30. des 2026", now.AddDate(0, 4, 0): "1. mai",
	} {
		if got := date(at, now); got != want {
			t.Errorf("%v: %q, want %q", at, got, want)
		}
	}
	for at, want := range map[time.Time]string{now: "01.01. 00:30", now.Add(-time.Hour): "31.12.2026 23:30"} {
		if got := when(at, now); got != want {
			t.Errorf("%v: %q, want %q", at, got, want)
		}
	}
}

// Drukket and Siste show 100, and the rest is one tap away. The best of all must be among them, however old it is.
func TestLongLists(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := a.st.SavePerson("Kari", "kari@example.com"); err != nil {
		t.Fatal(err)
	}
	muga := label.Reading{Producer: "Muga"}
	if _, err := a.st.ConfirmIn(a.read(store.In, "in", muga), muga, 1); err != nil {
		t.Fatal(err)
	}
	add := func(i int) {
		t.Helper()
		if _, _, err := a.st.AddTasting(sha256.Sum256([]byte(strconv.Itoa(i))), picture(4, 4), picture(2, 2), time.Time{}); err != nil {
			t.Fatal(err)
		}
		if i > 1 { // the first event is the intake
			if _, err := a.st.AddAnother(1, strconv.Itoa(i)); err != nil {
				t.Fatal(err)
			}
		}
	}
	shows := func(path, row string, rows int, oldest bool, more string) {
		t.Helper()
		body := a.get(path)
		if n := strings.Count(body, `class="row" href="`+row) + strings.Count(body, `<li><a href="`+row); n != rows {
			t.Errorf("%s: %d rows, want %d", path, n, rows)
		}
		if strings.Contains(body, `href="`+row+`1"`) != oldest {
			t.Errorf("%s: the oldest is shown: %v", path, !oldest)
		}
		if strings.Contains(body, "Vis alle") != (more != "") || !strings.Contains(body, more) {
			t.Errorf("%s: want the link %q", path, more)
		}
	}
	for i := range 100 {
		add(i + 1)
	}
	shows("/history", "/event/", 100, true, "")
	shows("/drukket", "/drukket/", 100, true, "")
	add(101)
	shows("/history", "/event/", 100, false, `href="/history?alle=1"`)
	shows("/history?alle=1", "/event/", 101, true, "")
	shows("/drukket", "/drukket/", 100, false, `href="/drukket?sort=nyeste&amp;alle=1"`)
	for person := range int64(2) {
		if err := a.st.SetScore(1, person+1, 5); err != nil {
			t.Fatal(err)
		}
	}
	shows("/drukket?sort=begge", "/drukket/", 100, true, `href="/drukket?sort=begge&amp;alle=1"`)
	shows("/drukket?sort=begge&alle=1", "/drukket/", 101, true, "")
	if body := a.get("/drukket"); !strings.Contains(body, "101 flasker") {
		t.Error("the total is only what is shown")
	}
	if body := a.get("/drukket?sort=begge&alle=1"); strings.Index(body, `href="/drukket/1"`) > strings.Index(body, `href="/drukket/101"`) {
		t.Error("the whole list lost the sort")
	}
}

// A wine in the cabinet shows how the same wine was before, whatever the year. Not other wines, and not without a score.
func TestEarlierScores(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	for i, w := range []label.Reading{{Producer: "Muga", Wine: "Reserva", Vintage: 2019}, {Producer: "Muga", Wine: "Reserva", Vintage: 2022}, {Producer: "Muga", Wine: "Gran Reserva"}} {
		id := a.read(store.In, strconv.Itoa(i), w)
		if _, err := a.st.ConfirmIn(id, w, 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.st.RemoveBottle(1); err != nil {
		t.Fatal(err)
	}
	const heading = "Drukket før"
	if strings.Contains(a.get("/wine/2"), heading) {
		t.Error("a bottle without a score is shown")
	}
	if err := a.st.SetScore(1, 1, 4); err != nil {
		t.Fatal(err)
	}
	if body := a.get("/wine/2"); !strings.Contains(body, heading) || !strings.Contains(body, `href="/drukket/1"`) || !strings.Contains(body, ": 4 av 5") {
		t.Error("the earlier score is missing:", body)
	}
	if strings.Contains(a.get("/wine/3"), heading) {
		t.Error("shows the scores of another wine")
	}
}

func TestDrunk(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := a.st.SavePerson("Kari Anne", "kari@example.com"); err != nil {
		t.Fatal(err)
	}
	has := func(body string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if !strings.Contains(body, p) {
				t.Errorf("lacks %q in %s", p, body)
			}
		}
	}
	to := func(w *httptest.ResponseRecorder, want string) {
		t.Helper()
		if got := w.Header().Get("Location"); w.Code != 303 || got != want {
			t.Fatalf("%d to %q, want %q: %s", w.Code, got, want, w.Body)
		}
	}
	score := func(tasting, person, score, home string) *httptest.ResponseRecorder {
		return a.do(post("/drukket/"+tasting+"/poeng", url.Values{"person": {person}, "score": {score}, "hjem": {home}}))
	}
	has(a.get("/drukket"), "Ingen ennå")

	// A bottle from the cabinet, from the receipt.
	id := a.read(store.In, "1", label.Reading{Producer: "Muga", Wine: "Reserva"})
	if _, err := a.st.ConfirmIn(id, label.Reading{Producer: "Muga", Wine: "Reserva"}, 1); err != nil {
		t.Fatal(err)
	}
	receipt := a.do(post("/bottle/1/remove", nil)).Header().Get("Location")
	has(a.get(receipt), `href="/drukket/1"`)
	if strings.Contains(a.get("/"), "Hvordan var") {
		t.Error("asks before the bottle is open")
	}
	to(score("1", "1", "3", "1"), "/") // the other one has not answered
	to(score("1", "2", "5", "1"), "/drukket/1")
	to(a.do(post("/drukket/1/poeng", url.Values{"person": {"2"}, "words": {"<b>fin</b>"}})), "/drukket/1")
	to(a.do(post("/drukket/1", url.Values{"place": {"Hytta"}})), "/drukket/1")
	has(a.get("/drukket/1"), "&lt;b&gt;fin&lt;/b&gt;", `aria-label="Kari Anne: 5 av 5" class="on" aria-pressed="true"`, "I dag, Hytta")
	for name, w := range map[string]*httptest.ResponseRecorder{
		"six": score("1", "1", "6", ""), "none": score("1", "1", "", ""), "nobody": score("1", "9", "3", ""),
		"a name without a name": a.do(post("/drukket/1", url.Values{"region": {"Rioja"}, "place": {"Oslo"}})),
	} {
		if w.Code != 400 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}

	has(a.get("/drukket/1"), "I dag, Hytta") // a refused correction saves nothing

	// The glass that is lit takes the score away, unless words hang on it. Then the question is open again.
	has(a.get("/drukket/1"), `value="0" aria-label="andreas: 3 av 5, trykk for å fjerne" class="on"`, `value="5" aria-label="Kari Anne: 5 av 5" class="on"`)
	to(score("1", "1", "0", ""), "/drukket/1")
	has(a.get("/drukket"), `aria-label="andreas: ingen poeng"`, "&lt;b&gt;fin&lt;/b&gt; <small>Kari A.")
	to(score("1", "1", "3", ""), "/drukket/1")

	// "Angre" would hide the scores, so it asks first.
	to(a.do(post(receipt+"/undo", nil)), receipt+"?angre=1")
	has(a.get(receipt+"?angre=1"), "De forsvinner fra Drukket", `name="sikker" value="1"`)
	has(a.get("/drukket"), "<strong>Reserva")

	// A wine from a restaurant. The model is off: the score does not wait for it.
	photo := a.do(upload("/upload/ute", picture(8, 8))).Header().Get("Location")
	to(a.do(httptest.NewRequest("GET", photo, nil)), "/drukket/2")
	has(a.get("/drukket/2"), "Etiketten kan ikke leses akkurat nå")
	to(a.do(post("/drukket/2", url.Values{"producer": {""}, "wine": {""}, "place": {"Vinbaren"}})), "/drukket/2")
	has(a.get("/drukket/2"), "I dag, Vinbaren")
	to(score("2", "1", "4", ""), "/drukket/2")
	to(score("2", "2", "4", ""), "/drukket/2")
	to(a.do(post("/drukket/2", url.Values{"producer": {"Buhl"}, "wine": {"Riesling"}, "vintage": {"2024"}, "place": {""}})), "/drukket/2")
	has(a.get("/drukket/2"), "Buhl", "Riesling", "I dag, ute")
	to(a.do(post("/drukket/2", url.Values{"day": {"2020-02-29"}})), "/drukket/2")
	has(a.get("/drukket/2"), "29. feb 2020, ute", `value="2020-02-29"`)
	for _, day := range []string{"", "2020-02-30", "29.02.2020", "2999-01-01", "1999-12-31"} {
		if w := a.do(post("/drukket/2", url.Values{"day": {day}, "place": {"Hytta"}})); w.Code != 400 {
			t.Errorf("the day %q: %d", day, w.Code)
		}
	}
	has(a.get("/drukket/2"), "29. feb 2020, ute") // a refused day saves nothing else either
	to(a.do(post("/drukket/2", url.Values{"day": {time.Now().Format(time.DateOnly)}})), "/drukket/2")
	has(a.get("/drukket/2"), "I dag, ute")
	old := a.do(upload("/upload/ute", withDate(binary.LittleEndian, "II", "2021:03:04 20:00:00\x00", picture(8, 9)))).Header().Get("Location")
	to(a.do(httptest.NewRequest("GET", old, nil)), "/drukket/3")
	has(a.get("/drukket/3"), "4. mars 2021, ute")
	to(a.do(post("/drukket/3/ferdig", url.Values{"drukket": {"0"}})), "/drukket/3")
	if !strings.Contains(a.get("/"), "Ingen flasker ennå") {
		t.Error("the wine from the restaurant is in the cabinet")
	}

	order := func(sort string, first string) {
		t.Helper()
		body := a.get("/drukket?sort=" + sort)
		if one, two := strings.Index(body, `href="/drukket/1"`), strings.Index(body, `href="/drukket/2"`); one < 0 || two < 0 || (one < two) != (first == "1") {
			t.Errorf("sorted by %q, %s is not first", sort, first)
		}
	}
	has(a.get("/drukket"), "Kari A.", "2 flasker")
	order("nyeste", "2")
	order("begge", "2") // 4 and 4 before 3 and 5
	order("2", "1")
	order("nonsense", "2")

	to(a.do(post("/drukket/2/ferdig", url.Values{"drukket": {"0"}})), "/drukket/2")
	list, not, _ := strings.Cut(a.get("/drukket"), "Ikke drukket · 2")
	if strings.Contains(list, "Riesling") || !strings.Contains(not, "Riesling") {
		t.Error("it is not moved to those that were not drunk")
	}
	to(a.do(post(receipt+"/undo", url.Values{"sikker": {"1"}})), receipt)
	if strings.Contains(a.get("/drukket"), "Reserva") {
		t.Error("the bottle is back in the cabinet and still in the list")
	}
}

// "Best likt" has one line per wine, and somebody who has not said anything does not pull it down.
func TestBestLiked(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := a.st.SavePerson("Kari", "kari@example.com"); err != nil {
		t.Fatal(err)
	}
	for i, x := range []struct {
		wine          string
		vintage       int
		andreas, kari int
	}{{"Barolo", 0, 2, 3}, {"Rioja", 2019, 4, 4}, {"Rioja", 2020, 5, 4}, {"Nizza", 0, 5, 0}, {"Taus", 0, 0, 0}} {
		w := label.Reading{Producer: "P", Wine: x.wine, Vintage: x.vintage}
		if _, err := a.st.ConfirmIn(a.read(store.In, strconv.Itoa(i), w), w, 1); err != nil {
			t.Fatal(err)
		}
		event, err := a.st.RemoveBottle(int64(i + 1))
		if err != nil {
			t.Fatal(err)
		}
		tasting, err := a.st.TastingOf(event)
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(a.st.SetScore(tasting.ID, 1, x.andreas), a.st.SetScore(tasting.ID, 2, x.kari)); err != nil {
			t.Fatal(err)
		}
	}
	order := func(sort string, want ...string) {
		t.Helper()
		body, last := a.get("/drukket?sort="+sort), -1
		if n := strings.Count(body, "<li><a"); n != len(want) {
			t.Errorf("%s: %d lines, want %d", sort, n, len(want))
		}
		for _, w := range want {
			at := strings.Index(body, "<strong>"+w)
			if at <= last {
				t.Errorf("%s: %s is not in its place", sort, w)
			}
			last = at
		}
	}
	order("begge", "Nizza", "Rioja", "Barolo", "Taus")
	order("2", "Rioja", "Barolo", "Taus", "Nizza")
	if body := a.get("/drukket?sort=begge"); !strings.Contains(body, "Drukket 2 ganger, sist i\u00a0dag") || !strings.Contains(body, `aria-label="andreas: 4,5 av 5">4,5<`) || strings.Contains(body, "2019") {
		t.Error("two years of a wine are not one line:", body)
	}
}

// From every page with the button and back to it, and into the cabinet again.
func TestShoppingListPages(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	muga := label.Reading{Producer: "Muga", Wine: "Reserva"}
	if _, err := a.st.ConfirmIn(a.read(store.In, "1", muga), muga, 1); err != nil {
		t.Fatal(err)
	}
	send := func(path, want string, form url.Values) {
		t.Helper()
		if w := a.do(post(path, form)); w.Code != 303 || w.Header().Get("Location") != want {
			t.Fatalf("%s: %d to %q, want %q", path, w.Code, w.Header().Get("Location"), want)
		}
	}
	shows := func(path, want string, there bool) {
		t.Helper()
		if body := a.get(path); strings.Contains(body, want) != there {
			t.Errorf("%s: %q there: %v, want %v: %s", path, want, !there, there, body)
		}
	}
	const on = "Står på handlelista"
	shows("/handleliste", "Lista er tom", true)
	send("/handleliste", "/wine/1#kjop", url.Values{"flaske": {"1"}})
	shows("/wine/1", on, true)
	shows("/drukket", "Handleliste · 1", true)
	send("/handleliste/1/kjopt", "/handleliste", nil)
	shows("/wine/1", on, false)
	shows("/handleliste", "Legg tilbake", true)

	muga.Vintage = 2020 // another year is not the last bottle
	if _, err := a.st.ConfirmIn(a.read(store.In, "other", muga), muga, 1); err != nil {
		t.Fatal(err)
	}
	receipt := a.do(post("/bottle/1/remove", nil)).Header().Get("Location")
	shows(receipt, "Siste flasken", false)
	a.do(post("/bottle/2/remove", nil))
	shows(receipt, "Siste flasken. Kjøp igjen", true)
	send("/handleliste", receipt+"#kjop", url.Values{"flaske": {"1"}, "kvittering": {strings.TrimPrefix(receipt, "/event/")}})
	shows(receipt, on, true)
	shows("/drukket/1", on, true)
	send("/handleliste/2/kjopt", "/handleliste", nil)
	send("/handleliste", "/drukket/1#kjop", url.Values{"drukket": {"1"}})
	send("/handleliste", "/handleliste", url.Values{"tekst": {"<b>Noe bobler</b>"}})
	shows("/handleliste", "&lt;b&gt;Noe bobler&lt;/b&gt;", true)
	shows("/handleliste", "Lagt til av andreas i dag", true)
	for name, form := range map[string]url.Values{"nothing": {}, "long": {"tekst": {strings.Repeat("x", 101)}}, "no number": {"flaske": {"x"}}, "minus": {"drukket": {"-1"}}} {
		if w := a.do(post("/handleliste", form)); w.Code != 400 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	for _, path := range []string{"/handleliste/99/kjopt", "/handleliste/0/tilbake"} {
		if w := a.do(post(path, nil)); w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	if w := a.do(post("/handleliste", url.Values{"flaske": {"99"}})); w.Code != 404 {
		t.Error("a bottle that is not there:", w.Code)
	}
	if _, err := a.st.ConfirmIn(a.read(store.In, "2", muga), muga, 1); err != nil {
		t.Fatal(err)
	}
	shows("/drukket", "Handleliste · 1", true) // the words are left
}

func TestDrinks(t *testing.T) {
	a := newApp(t)
	add := func(seed string, d label.Drink, place string) string {
		t.Helper()
		photo := a.read(store.In, seed, label.Reading{Producer: d.Maker})
		if err := a.st.SuggestDrink(photo, d); err != nil {
			t.Fatal(err)
		}
		page := a.do(httptest.NewRequest("GET", photoURL(photo), nil)).Header().Get("Location")
		if w := a.do(post(page+"/sted", url.Values{"place": {place}})); w.Code != 303 {
			t.Fatal(w.Code, w.Body)
		}
		return page
	}
	gin := add("1", label.Drink{Maker: "Hendrick's", Kind: "gin"}, "Fryseren")
	malt := add("2", label.Drink{Maker: "Kilkerran", Name: "Campbeltown", Kind: "whisky", Age: 12}, "Barskapet")
	add("3", label.Drink{Maker: "Gilde", Name: "Jule <b>", Kind: "aquavit", Alcohol: 41.5}, " barskapet ")
	if body := a.get("/annet/3"); !strings.Contains(body, "41,5 %") {
		t.Error("the percentage that was read is not kept")
	} else if !strings.Contains(body, `vinmonopolet.no/search?q=Jule%20%3cb%3e"`) {
		t.Error("the link to the shop:", body)
	} else if !strings.Contains(a.get(gin), `vinmonopolet.no/search?q=Hendrick%27s"`) {
		t.Error("the link to the shop, without a name:", a.get(gin))
	}

	order := func(sort string, names ...string) {
		t.Helper()
		body, at := a.get("/annet?sort="+sort), 0
		for _, n := range names {
			i := strings.Index(body, "<strong>"+n)
			if i < at {
				t.Errorf("sorted by %q: %s is in the wrong place", sort, n)
			}
			at = i
		}
	}
	order("", "Campbeltown", "Jule &lt;b&gt;", "Hendrick")
	order("sted", "Campbeltown", "Jule", "Hendrick")
	if n := strings.Count(a.get("/annet"), `<span class="tag">Barskapet</span>`); n != 2 {
		t.Error("bottles in Barskapet:", n)
	}
	if w := a.do(post(gin+"/igjen", url.Values{"level": {"1"}})); w.Code != 303 {
		t.Fatal(w.Code)
	}
	order("igjen", "Hendrick", "Campbeltown")
	if body := a.get("/annet"); !strings.Contains(body, "Snart tom (1)<") {
		t.Error(body)
	}
	a.do(post(malt+"/igjen", url.Values{"level": {"0"}}))
	if body := a.get("/annet"); !strings.Contains(body, "2 flasker") || !strings.Contains(body, "Tomme flasker (1)") {
		t.Error("an empty bottle:", body)
	}
	// The lexicon counts what is left: one gin, one aquavit, and not the whisky that is empty.
	if body := a.get("/brennevin"); strings.Count(body, `<span class="tag">1 fl.</span>`) != 2 || !strings.Contains(body, "<strong>Bourbon</strong>") {
		t.Error("the types and their bottles:", body)
	}
	if body := a.get("/brennevin/gin"); !strings.Contains(body, "<h1>Gin</h1>") || !strings.Contains(body, `href="`+gin+`"`) {
		t.Error("the page of a type:", body)
	}
	if body := a.get(malt); !strings.Contains(body, "Typisk for whisky fra Lowlands") || !strings.Contains(body, `href="/brennevin/lowlands"`) {
		t.Error("a bottle does not show its type:", body)
	}
	if w := a.do(httptest.NewRequest("GET", "/brennevin/finnes-ikke", nil)); w.Code != 404 {
		t.Error("an unknown type:", w.Code)
	}
	edit := func(kv ...string) *http.Request {
		form := url.Values{"maker": {"Kilkerran"}, "name": {"Twelve"}, "kind": {"whisky"}, "age": {"12"}, "alcohol": {"46,5 %"}}
		for i := 0; i < len(kv); i += 2 {
			form.Set(kv[i], kv[i+1])
		}
		return post(malt, form)
	}
	if w := a.do(edit()); w.Code != 303 || !strings.Contains(a.get(malt), "12 år · 46,5 %") {
		t.Error("the corrected text:", w.Code, a.get(malt))
	}
	// The size, which nobody has to say. A page from before there was a size does not take it away.
	for _, c := range []struct {
		form *http.Request
		want string // the facts on the page
		list string // what the list says after the kind
	}{
		{edit("size", "35"), "12 år · 46,5 % · 35 cl</p>", "Whisky, 35 cl<"},
		{edit(), "12 år · 46,5 % · 35 cl</p>", "Whisky, 35 cl<"},
		{edit("size", "37.5"), "12 år · 46,5 % · 37,5 cl</p>", "Whisky, 37,5 cl<"},
		{edit("size", " 18,7 cl "), "12 år · 46,5 % · 18,7 cl</p>", "Whisky, 18,7 cl<"},
		{edit("size", "37,125"), "12 år · 46,5 % · 37,13 cl</p>", "Whisky, 37,13 cl<"}, // what the form can show again
		{edit("size", "5e-324"), "12 år · 46,5 %</p>", "Whisky<"},
		{edit("size", " "), "12 år · 46,5 %</p>", "Whisky<"},
		{edit("size", "70", "kind", label.Boxed), "3 liter · ", "Vin på boks"},
		{edit(), "12 år · 46,5 %</p>", "Whisky<"}, // not the size of the box
	} {
		if w := a.do(c.form); w.Code != 303 || !strings.Contains(a.get(malt), c.want) || !strings.Contains(a.get("/annet"), c.list) {
			t.Errorf("want %q and %q: %d %s", c.want, c.list, w.Code, a.get(malt))
		}
	}
	for name, r := range map[string]*http.Request{
		"no name": edit("maker", "", "name", " "), "kind": edit("kind", "wine"), "age": edit("age", "-1"), "alcohol": edit("alcohol", "101"),
		"not a number": edit("alcohol", "NaN"), "size": edit("size", "-1"), "large": edit("size", "2001"), "no size": edit("size", "stor"), "size not a number": edit("size", "NaN"), "two commas": edit("size", "3,7,5"), "level": post(malt+"/igjen", url.Values{"level": {"4"}}), "no level": post(malt+"/igjen", nil),
		"no place": post(malt+"/sted", url.Values{"place": {" "}}), "long place": post(malt+"/sted", url.Values{"place": {strings.Repeat("x", 41)}}),
	} {
		if w := a.do(r); w.Code != 400 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	// What has a place is no longer a suggestion, and never becomes a wine.
	a.do(post(malt+"/vin", nil))
	if w := a.do(post("/photo/2/confirm", url.Values{"fields": {"1"}, "producer": {"X"}, "shelf": {"1"}})); w.Code != 303 || !strings.Contains(a.get("/shelf/1"), "Ingen flasker her") {
		t.Error("a placed bottle was saved as a wine:", w.Code)
	}
	// Two people at once: a page that is still open when the other one has discarded the photo leads to where it is now.
	photo := a.read(store.In, "4", label.Reading{Producer: "Linie"})
	if err := a.st.SuggestDrink(photo, label.Drink{Maker: "Linie"}); err != nil {
		t.Fatal(err)
	}
	if body := a.get("/annet"); !strings.Contains(body, "1 bilde inn venter på deg") {
		t.Error("the photo that waits is not on this half:", body)
	}
	if w := a.do(post("/annet/4/sted", url.Values{"place": {"Barskapet"}})); w.Code != 400 {
		t.Error("placed without a kind:", w.Code)
	}
	a.do(post(photoURL(photo)+"/discard", nil))
	if w := a.do(httptest.NewRequest("GET", "/annet/4", nil)); w.Header().Get("Location") != photoURL(photo) || !strings.Contains(a.get(photoURL(photo)), "Bildet er forkastet") {
		t.Error("the discarded photo:", w.Code, w.Header())
	}
	if body := a.get(malt); !strings.Contains(body, "Twelve") {
		t.Error("gone:", body)
	}
	// A new photo of a bottle that is in the list: the page asks, and a tap drops the photo and opens the bottle.
	draft := func(seed string, d label.Drink) (int64, string, string) {
		t.Helper()
		photo := a.read(store.In, seed, label.Reading{Producer: d.Maker})
		if err := a.st.SuggestDrink(photo, d); err != nil {
			t.Fatal(err)
		}
		page := a.do(httptest.NewRequest("GET", photoURL(photo), nil)).Header().Get("Location")
		return photo, page, a.get(page)
	}
	const question = "Er det denne flasken?"
	for name, c := range map[string]struct {
		d    label.Drink
		asks int
	}{
		"the same, read shorter": {label.Drink{Maker: "HENDRICKS", Kind: "gin"}, 0}, // the apostrophe makes another word
		"the same":               {label.Drink{Maker: "Hendrick's", Name: "Gin", Kind: "gin"}, 1},
		"another age":            {label.Drink{Maker: "Kilkerran", Name: "Twelve", Kind: "whisky", Age: 8}, 0},
		"an empty one":           {label.Drink{Maker: "Kilkerran", Name: "Twelve", Kind: "whisky", Age: 12}, 0},
		"no name":                {label.Drink{Kind: "gin"}, 0},
	} {
		photo, _, body := draft(name, c.d)
		if n := strings.Count(body, question); n != c.asks {
			t.Errorf("%s: asks about %d bottles", name, n)
		}
		a.do(post(photoURL(photo)+"/discard", nil))
	}
	// The bottle with exactly the name comes before longer names. Two of the same in two places are two questions.
	add("5", label.Drink{Maker: "Jameson", Name: "Black Barrel", Kind: "whisky"}, "Barskapet")
	add("6", label.Drink{Maker: "Jameson", Name: "Caskmates", Kind: "whisky"}, "Barskapet")
	exact := add("7", label.Drink{Maker: "Jameson", Kind: "whisky"}, "Barskapet")
	photo, _, body := draft("jameson", label.Drink{Maker: "JAMESON", Kind: "whisky"})
	if first := strings.Index(body, `value="`+strings.TrimPrefix(exact, "/annet/")+`"`); first < 0 || first > strings.Index(body, "Caskmates") {
		t.Error("the same name is not first")
	}
	a.do(post(photoURL(photo)+"/discard", nil))
	twin := add("8", label.Drink{Maker: "Jameson", Kind: "whisky"}, "Barskapet")
	for i, place := range []string{"Barskapet", "Fryseren"} { // in this order: the twin stays in the last one
		asks := i + 1
		a.do(post(twin+"/sted", url.Values{"place": {place}}))
		photo, _, body := draft(place, label.Drink{Maker: "Jameson", Kind: "whisky"})
		if n := strings.Count(body, "</span></button></form>"); strings.Count(body, "Er det denne flasken?<small>Jameson ·") != asks {
			t.Errorf("two of the same, one in %s: %d questions", place, n)
		}
		a.do(post(photoURL(photo)+"/discard", nil))
	}
	again, page, _ := draft("again", label.Drink{Maker: "Hendrick's", Kind: "gin"})
	for _, bad := range []string{"", "999", strings.TrimPrefix(page, "/annet/")} {
		if w := a.do(post(page+"/samme", url.Values{"flaske": {bad}})); w.Code != 400 && w.Code != 404 {
			t.Errorf("the same as %q: %d", bad, w.Code)
		}
	}
	if w := a.do(post(page+"/samme", url.Values{"flaske": {strings.TrimPrefix(gin, "/annet/")}})); w.Header().Get("Location") != gin {
		t.Error("the same bottle:", w.Code, w.Header())
	}
	if p, err := a.st.Photo(again); err != nil || p.State != store.StateDiscarded {
		t.Errorf("the second photo: %+v %v", p, err)
	}
	if all, _ := a.st.Drinks(); len(all) != 7 {
		t.Error("bottles in the list:", len(all))
	}

	// Taken out with the camera: the photo is read as a wine, and leads to the bottle here.
	out := a.read(store.Out, "out", label.Reading{Producer: "HENDRICK'S", Wine: "Gin"})
	if body := a.get(photoURL(out)); !strings.Contains(body, "Er det denne, under Annet?") || !strings.Contains(body, `name="til" value="`+strings.TrimPrefix(gin, "/annet/")+`"`) {
		t.Error("the photo does not lead to the bottle:", body)
	}
	for _, bad := range []string{"//evil.example", "-1"} {
		if w := a.do(post(photoURL(a.read(store.Out, bad, label.Reading{Producer: "X"}))+"/discard", url.Values{"til": {bad}})); w.Code != 400 {
			t.Errorf("discard leads to %q: %d %s", bad, w.Code, w.Header().Get("Location"))
		}
	}
	if w := a.do(post(photoURL(out)+"/discard", url.Values{"til": {strings.TrimPrefix(gin, "/annet/")}})); w.Header().Get("Location") != gin {
		t.Error("the bottle after the photo:", w.Code, w.Header())
	}

	// Put in by mistake: off the list, also after a second tap, and back again from the photo.
	at := a.do(post(gin+"/fjern", nil)).Header().Get("Location")
	if body := a.get(at); !strings.Contains(body, "ikke i lista") || !strings.Contains(body, "Hent tilbake") {
		t.Error("no way back:", body)
	}
	if again := a.do(post(gin+"/fjern", nil)); again.Code != 303 || strings.Contains(a.get("/annet"), "Hendrick") {
		t.Error("still in the list:", again.Code)
	}
	if w := a.do(httptest.NewRequest("GET", gin, nil)); w.Header().Get("Location") != at { // an old link, or an old page
		t.Error("the page of a bottle that is off the list:", w.Code, w.Header())
	}
	a.do(post(gin+"/igjen", url.Values{"level": {"3"}}))
	if places, _ := a.st.Places(); slices.ContainsFunc(places, func(p store.Place) bool { return p.Name == "Fryseren" && p.Drinks != 1 }) { // the Jameson
		t.Errorf("a bottle that is off the list takes up a place: %+v", places)
	}
	// It comes back as it was: the level, the place and the text that a person typed, whatever the model had read.
	a.do(post(at+"/restore", nil))
	if d, err := a.st.Drink(1); err != nil || d.Level != 1 || d.Place != "Fryseren" || d.Maker != "Hendrick's" || d.Off || d.Draft {
		t.Errorf("brought back: %+v %v", d, err)
	}
	if w := a.do(httptest.NewRequest("GET", at, nil)); w.Header().Get("Location") != gin || !strings.Contains(a.get(gin), "Hvor mye er igjen?") || !strings.Contains(a.get("/annet"), "Hendrick") {
		t.Error("brought back:", w.Code, w.Header())
	}
	// Also when the model never read the photo, and the place is gone in the meantime. It must not go to the queue again.
	photo, _, err := a.st.AddPhoto(store.In, sha256.Sum256([]byte("unread")), picture(4, 4), picture(2, 2))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.st.SuggestDrink(photo, label.Drink{Maker: "Lagavulin", Kind: "whisky", Age: 16}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, _, err := a.st.ClaimNext(); err != nil {
			t.Fatal(err)
		}
		if err := a.st.Fail(photo); err != nil {
			t.Fatal(err)
		}
	}
	malts := a.do(httptest.NewRequest("GET", photoURL(photo), nil)).Header().Get("Location")
	a.do(post(malts+"/sted", url.Values{"place": {"Kjelleren"}}))
	a.do(post(malts+"/fjern", nil))
	places, _ := a.st.Places()
	cellar := places[slices.IndexFunc(places, func(p store.Place) bool { return p.Name == "Kjelleren" })]
	if w := a.do(post("/sted/"+strconv.FormatInt(cellar.ID, 10)+"/fjern", nil)); w.Code != 303 {
		t.Error("the place of a bottle that is off the list:", w.Code)
	}
	a.do(post(photoURL(photo)+"/restore", nil))
	if n, _ := a.st.QueuedCount(); n != 0 || !strings.Contains(a.get(malts), "Kjelleren") || !strings.Contains(a.get("/steder"), "Kjelleren") {
		t.Error("an unread one that came back:", n, a.get(malts))
	}
}

// What a person says about the type counts before the model and the guide, for every bottle of the wine.
func TestCorrectedType(t *testing.T) {
	a := newApp(t)
	in := func(seed string, w label.Reading) {
		t.Helper()
		if _, err := a.st.ConfirmIn(a.read(store.In, seed, w), w, 1); err != nil {
			t.Fatal(err)
		}
	}
	house, barolo := label.Reading{Producer: "Nobody", Wine: "Table Wine", Vintage: 2020}, label.Reading{Producer: "Vinory", Wine: "Barolo", Vintage: 2019}
	in("1", house)
	in("2", house)
	in("3", barolo)
	if err := a.st.SetOrigin(house, label.Origin{Kind: "red", Country: "Spain"}); err != nil {
		t.Fatal(err)
	}
	white := func(bottles string) bool { return strings.Contains(a.get("/"), "Hvit <b>"+bottles+"</b>") }
	if body := a.get("/bottle/1"); !strings.Contains(body, "<option selected>Rødvin") || !strings.Contains(body, "<option selected>Spania") || white("2") {
		t.Fatal("the form does not show what the app thinks:", body)
	}
	send := func(bottle string, code int, kv ...string) {
		t.Helper()
		form := url.Values{"shelf": {"1"}}
		for i := 0; i < len(kv); i += 2 {
			form.Set(kv[i], kv[i+1])
		}
		if w := a.do(post("/bottle/"+bottle, form)); w.Code != code {
			t.Fatal(w.Code, w.Body)
		}
	}
	name := []string{"producer", "Nobody", "wine", "Table Wine", "vintage", "2020"}
	send("1", 400, append(name, "type", "Blå", "land", "")...)
	send("1", 400, append(name, "type", "Hvitvin", "land", "Mars")...)
	send("1", 303, append(name, "type", "Hvitvin", "land", "Portugal", "was_type", "Rødvin", "was_land", "Spania")...)
	if body := a.get("/wine/2"); !white("2") || !strings.Contains(body, "Portugal") || strings.Contains(body, "forslag fra en KI") {
		t.Error("the other bottle of the wine:", body)
	}
	if err := a.st.SetOrigin(house, label.Origin{Kind: "red"}); err != nil || !white("2") {
		t.Error("the model took it back:", err)
	}
	// An untouched type follows the wine to its new name.
	send("1", 303, "producer", "Somebody", "wine", "Table Wine", "vintage", "2020", "alle", "1", "type", "Hvitvin", "land", "Portugal", "was_type", "Hvitvin", "was_land", "Portugal")
	if !white("2") || !strings.Contains(a.get("/wine/2"), "Somebody") {
		t.Error("lost with the name")
	}
	// The other ways to a new year take it along too, and an old page that changes the country leaves the type.
	if err := a.st.Edit(1, label.Reading{Producer: "Somebody", Wine: "Table Wine", Vintage: 2019}, 1); err != nil || !white("2") {
		t.Error("lost with the year:", err)
	}
	send("1", 303, "producer", "Somebody", "wine", "Table Wine", "vintage", "2019", "type", "Rødvin", "land", "Spania", "was_type", "Rødvin", "was_land", "Portugal")
	if o, _, err := a.st.Origin(label.Reading{Producer: "Somebody", Wine: "Table Wine", Vintage: 2019}); err != nil || o != (label.Origin{Kind: "white", Country: "Spain", Sure: true}) {
		t.Errorf("an old page took the type back: %+v %v", o, err)
	}
	// The guide knows Barolo as red. A person has the bottle in hand.
	send("3", 303, "producer", "Vinory", "wine", "Barolo", "vintage", "2019", "type", "Hvitvin", "land", "Italia", "was_type", "Rødvin", "was_land", "Italia")
	if body := a.get("/wine/3"); !white("3") || strings.Contains(body, "Typisk for Barolo") {
		t.Error("the guide wins over a person:", body)
	}
}

// Two people at once: an old page changes only what was changed on it.
func TestOldPage(t *testing.T) {
	a := newApp(t)
	muga := label.Reading{Producer: "Muga", Wine: "Reserva", Region: "Rioja", Vintage: 2021}
	if _, err := a.st.ConfirmIn(a.read(store.In, "1", muga), muga, 4); err != nil {
		t.Fatal(err)
	}
	fields := regexp.MustCompile(`<input[^>]* name="([^"]+)" value="([^"]*)"`)
	page := func(path, form string) url.Values { // what a browser would send from that form
		out := url.Values{}
		_, body, _ := strings.Cut(a.get(path), `action="`+form+`"`)
		body, _, _ = strings.Cut(body, "</form>")
		for _, f := range fields.FindAllStringSubmatch(body, -1) {
			if f[1] != "sted" && f[1] != "alle" {
				out.Set(f[1], f[2])
			}
		}
		return out
	}
	old, mine := page("/bottle/1", "/bottle/1"), page("/bottle/1", "/bottle/1")
	if old.Get("was_vintage") != "2021" || old.Get("vintage") != "2021" {
		t.Fatal(old)
	}
	mine.Set("vintage", "2019")
	mine.Set("shelf", "4")
	a.do(post("/bottle/1", mine))
	old.Set("shelf", "7") // the other one only moves it
	a.do(post("/bottle/1", old))
	if b, err := a.st.Bottle(1); err != nil || b.Wine.Vintage != 2019 || b.Shelf != 7 {
		t.Fatalf("%+v %v", b, err)
	}
	old.Set("shelf", "4") // and a page from before the move only changes the name
	old.Set("cuvee", "Especial")
	a.do(post("/bottle/1", old))
	if b, _ := a.st.Bottle(1); b.Wine != (label.Reading{Producer: "Muga", Wine: "Reserva", Cuvee: "Especial", Region: "Rioja", Vintage: 2019}) || b.Shelf != 7 {
		t.Fatalf("%+v", b)
	}

	// The correction shows what was there, and one tap puts it back.
	events, err := a.st.Events(1)
	if err != nil {
		t.Fatal(err)
	}
	receipt := eventURL(events[0].ID)
	if older, err := a.st.Events(2); err != nil || !strings.Contains(a.get(eventURL(older[1].ID)), "Før:") || strings.Contains(a.get(eventURL(older[1].ID)), "Sett tilbake") {
		t.Error("an older correction can take back a newer one:", err)
	}
	if body := a.get(receipt); !strings.Contains(body, "Før: Muga Reserva 2019, Rioja, hylle 7") || !strings.Contains(body, `href="/wine/1"`) {
		t.Error(body)
	}
	back := page(receipt, "/bottle/1")
	if back.Get("was_cuvee") != "Especial" || back.Get("cuvee") != "" {
		t.Error(back)
	}
	back.Set("shelf", "7")
	a.do(post("/bottle/1", back))
	if b, _ := a.st.Bottle(1); b.Wine.Cuvee != "" || b.Wine.Vintage != 2019 {
		t.Fatalf("put back: %+v", b)
	}
	if strings.Contains(a.get(receipt), "Sett tilbake") {
		t.Error("nothing is left to put back")
	}

	a.do(post("/bottle/1/remove", nil))
	old, mine = page("/drukket/1", "/drukket/1"), page("/drukket/1", "/drukket/1")
	mine.Set("vintage", "2018")
	mine.Set("place", "Hytta")
	a.do(post("/drukket/1", mine))
	old.Set("day", "2024-05-01")
	a.do(post("/drukket/1", old))
	if x, err := a.st.Tasting(1); err != nil || x.Bottle.Wine.Vintage != 2018 || x.Place != "Hytta" || x.At.Year() != 2024 {
		t.Errorf("%+v %v", x, err)
	}
}

// app.js sends a form itself, and is told where to go. Anything but a save that went well is answered as always.
func TestSaveFromTheScript(t *testing.T) {
	a := newApp(t)
	if err := a.st.SuggestDrink(a.read(store.In, "1", label.Reading{Producer: "Soerlie"}), label.Drink{Maker: "Soerlie", Kind: "cognac or brandy"}); err != nil {
		t.Fatal(err)
	}
	save := func(size string, script bool) *httptest.ResponseRecorder {
		r := post("/annet/1", url.Values{"maker": {"Soerlie"}, "kind": {"cognac or brandy"}, "size": {size}})
		if script {
			r.Header.Set("X-Save", "1")
		}
		return a.do(r)
	}
	size := func() float64 {
		d, err := a.st.Drink(1)
		if err != nil {
			t.Fatal(err)
		}
		return d.Size
	}
	if w := save("70", true); w.Code != 204 || w.Header().Get("X-Next") != "/annet/1" || w.Header().Get("Location") != "" || size() != 70 {
		t.Error(w.Code, w.Header(), size())
	}
	if w := save("50", false); w.Code != 303 || w.Header().Get("Location") != "/annet/1" || w.Header().Get("X-Next") != "" || size() != 50 {
		t.Error(w.Code, w.Header(), size())
	}
	if w := save("mye", true); w.Code != 400 || w.Header().Get("X-Next") != "" || size() != 50 {
		t.Error("refused:", w.Code, w.Header(), size())
	}
	r := post("/annet/1", url.Values{"maker": {"Soerlie"}, "kind": {"cognac or brandy"}, "size": {"35"}})
	r.Header.Set("X-Save", "1")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if w := a.do(r); w.Code != 403 || size() != 50 {
		t.Error("another site:", w.Code, size())
	}
}

// The bar over the list under Annet, with the most common kind first, and what a tap on a kind leaves in the list.
func TestBarOfDrinks(t *testing.T) {
	a := newApp(t)
	for i, d := range []label.Drink{{Maker: "Hendrick's", Kind: "gin"}, {Maker: "Soerlie", Name: "Soerlie XO", Kind: "cognac or brandy"}, {Maker: "Talisker", Kind: "whisky"},
		{Maker: "Nikka", Name: "Coffey", Kind: "whisky"}, {Maker: "Vikingfjord", Kind: "vodka"}, {Maker: "Bowmore", Kind: "whisky"}} {
		if err := a.st.SuggestDrink(a.read(store.In, strconv.Itoa(i), label.Reading{Producer: d.Maker}), d); err != nil {
			t.Fatal(err)
		}
		if err := a.st.PlaceDrink(int64(i+1), "Barskapet"); err != nil {
			t.Fatal(err)
		}
	}
	for _, empty := range []int64{5, 6} { // the vodka and one whisky
		if err := a.st.SetLevel(empty, 0); err != nil {
			t.Fatal(err)
		}
	}
	shows := func(path string, want []string, not ...string) {
		t.Helper()
		body := a.get(path)
		for _, part := range want {
			if !strings.Contains(body, part) {
				t.Errorf("%s lacks %q: %s", path, part, body)
			}
		}
		for _, part := range not {
			if strings.Contains(body, part) {
				t.Errorf("%s has %q: %s", path, part, body)
			}
		}
	}
	bar := `viewBox="0 0 4 1" preserveAspectRatio="none" aria-hidden="true"><rect class="whisky" x="0" width="2" height="1"/><rect class="cognac" x="2" width="1" height="1"/><rect class="gin" x="3" width="1" height="1"/></svg>`
	shows("/annet?sort=sted", []string{bar, `href="/annet?sort=sted&amp;type=whisky"`, "Hendrick", "Coffey", "<span>Cognac og brandy</span></small>"}, `aria-current="true"><i`)
	shows("/annet?sort=sted&type=whisky", []string{bar, `href="/annet?sort=sted" aria-current="true"><i class="dot whisky">`, `href="/annet?sort=igjen&amp;type=whisky"`,
		"Talisker", "Coffey", "Søk i 2 flasker", "Tomme flasker (1)", "Bowmore"}, "Hendrick", "Soerlie", "Vikingfjord")
	for _, none := range []string{"vodka", "red", "%3Cb%3E"} { // only empty ones, a wine, and nonsense
		shows("/annet?type="+none, []string{bar, "Hendrick", "Coffey", "Tomme flasker (2)"}, "type="+none)
	}
	for _, k := range drinkKinds {
		if drinkTypes[k.Key].Key == "" {
			t.Errorf("%s has no part in the bar", k.Key)
		}
	}
}

// A box of wine stands open like the bottles under Annet, but what is in it is a wine: it suits a dish, gets scores and is
// bought again.
func TestBoxOfWine(t *testing.T) {
	a := newApp(t)
	if _, err := a.st.SetOwner("andreas@example.com"); err != nil {
		t.Fatal(err)
	}
	send := func(path string, kv ...string) string {
		t.Helper()
		form := url.Values{}
		for i := 0; i < len(kv); i += 2 {
			form.Set(kv[i], kv[i+1])
		}
		w := a.do(post(path, form))
		if w.Code != 303 {
			t.Fatal(path, kv, w.Code, w.Body)
		}
		return w.Header().Get("Location")
	}
	has := func(path string, there bool, texts ...string) {
		t.Helper()
		body := a.get(path)
		for _, text := range texts {
			if strings.Contains(body, text) != there {
				t.Errorf("%s: %q there: %v\n%s", path, text, !there, body)
			}
		}
	}
	for i := range 3 {
		w := label.Reading{Producer: "P", Wine: "Vin" + strconv.Itoa(i)}
		if _, err := a.st.ConfirmIn(a.read(store.In, w.Wine, w), w, 1); err != nil {
			t.Fatal(err)
		}
		if err := a.st.SetPrice(int64(i+1), 200+i); err != nil {
			t.Fatal(err)
		}
	}
	wine := label.Reading{Producer: "Bretonnière", Wine: "Muscadet", Cuvee: "Boks", Region: "Muscadet Sèvre et Maine", Vintage: 2025}
	photo := a.read(store.In, "box", wine)
	has(photoURL(photo), true, "Det er en boks")
	send("/handleliste", "tekst", "noe annet")
	box := a.do(httptest.NewRequest("GET", send(photoURL(photo)+"/annet", "boks", "1"), nil)).Header().Get("Location")
	has(box, true, "Vin på boks", "Hvor skal den stå?")
	send(box+"/sted", "place", "Kjøkkenbenken")
	has("/", true, "3 flasker") // not one of the bottles
	has("/annet", false, "åpnet")
	has(box, false, "Typisk for")

	// The price of a box is for all the bottles in it.
	send(box+"/boks", "price", "400", "size", "300", "opened", "")
	has(box, true, "3 liter · 100 kr per flaske", "Åpnet i dag")
	send(box+"/boks", "size", "500")
	has(box, true, "5 liter · 60 kr per flaske") // the price stays
	send(box+"/boks", "size", "300")
	for name, kv := range map[string][2]string{"price": {"price", "-1"}, "too dear": {"price", "100000"}, "size": {"size", "0"}, "huge": {"size", "2001"}, "no size": {"size", ""},
		"day": {"opened", "x"}, "tomorrow": {"opened", time.Now().AddDate(0, 0, 1).Format(time.DateOnly)}, "long ago": {"opened", "1999-12-31"}} {
		if w := a.do(post(box+"/boks", url.Values{kv[0]: {kv[1]}})); w.Code != 400 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}

	// A box that is open comes first when it suits the dish, one that is not waits for its turn.
	model := &sommelier{picks: []label.Pick{{Wine: 1, Why: "Fyldig"}, {Wine: 0, Why: "Frisk"}}}
	a.h = New(one(a.st, model), Config{Hosts: []string{"example.com"}})
	first := func(want string) {
		t.Helper()
		body := a.get(send("/mat", "rett", "Torsk"))
		link := `<li><a class="row" href="`
		if i := strings.Index(body, link); i < 0 || !strings.HasPrefix(body[i+len(link):], want+`"`) || !strings.Contains(body, box) {
			t.Errorf("%s is not first: %s", want, body)
		}
	}
	first("/wine/1")
	if len(model.wines) != 4 || !strings.HasPrefix(model.wines[0], "Bretonnière Muscadet Boks 2025, Hvit. Muscadet") {
		t.Errorf("asked about %q", model.wines)
	}
	has(send("/mat", "rett", "Torsk"), true, "Boks, ikke åpnet")

	// The first change from full is the day it was opened, and a slip of the finger is not. A day that somebody said stays.
	send(box+"/igjen", "level", "2")
	has(box, true, "åpnet i dag")
	model.box, model.suits = "Bretonnière Muscadet Boks", true
	if err := a.st.SetOrigin(label.Reading{Producer: "P", Wine: "Vin0"}, label.Origin{Kind: "white"}); err != nil {
		t.Fatal(err)
	}
	model.picks = []label.Pick{{Wine: 1, Why: "Fyldig"}, {Wine: 0, Why: "Frisk"}}
	first(box)
	if len(model.wines) != 3 || model.asked.Load() != 1 {
		t.Errorf("the open box is in the question about the bottles: %q", model.wines)
	}
	model.busy = true // the question about the bottles must not wait for the one about the box
	first(box)
	if len(model.order) != 2 || strings.HasPrefix(model.order[0], model.box) {
		t.Errorf("asked in the order %q", model.order)
	}
	model.busy = false
	model.picks = []label.Pick{{Wine: 1, Why: "Fyldig"}}
	has(send("/mat", "rett", "Biff"), false, box) // white wine, when the others are not
	model.picks, model.suits = []label.Pick{{Wine: 0, Why: "Frisk"}}, false
	has(send("/mat", "rett", "Torsk"), false, box)
	model.suits = true
	today := time.Now().Format(time.DateOnly)
	send(box+"/boks", "price", "400", "opened", "", "was", "") // a page from before it was opened
	has(box, true, "åpnet i dag")
	send(box+"/boks", "price", "400", "opened", today, "was", today) // only the price is new
	send(box+"/igjen", "level", "1")
	send(box+"/igjen", "level", "3")
	has(box, false, "åpnet i dag")
	send(box+"/boks", "opened", "2020-01-02")
	first(box)
	send(box+"/igjen", "level", "1")
	send(box+"/igjen", "level", "3")
	send(box+"/igjen", "level", "1")
	has(box, true, "åpnet 2. jan 2020")
	has("/annet", true, "åpnet 2. jan 2020", "Snart tom (1)<")

	model.picks = nil
	body := a.get(send("/mat", "rett", "Hyttetur"))
	if !strings.Contains(body, "· 100 kr per flaske") || !strings.Contains(body, "Åpen boks, snart tom") {
		t.Error("the box is not a cheap wine:", body)
	}

	// Empty: how was it? Not empty after all: the question goes away, but never a score.
	drunk := func() int {
		t.Helper()
		list, err := a.st.Tastings()
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	tasting := send(box+"/igjen", "level", "0")
	if !strings.HasPrefix(tasting, "/drukket/") || drunk() != 1 {
		t.Fatal("an empty box leads to", tasting)
	}
	has(tasting, true, "Muscadet Boks", "2025", "hjemme", "Kjøp igjen")
	if boxes, _ := a.st.Boxes(); len(boxes) != 0 {
		t.Error("an empty box is still there")
	}
	send(box+"/igjen", "level", "1")
	if drunk() != 0 {
		t.Error("a box that is not empty was drunk")
	}
	send(box+"/igjen", "level", "0")
	send(box + "/fjern")
	if drunk() != 0 {
		t.Error("a box that was never there was drunk")
	}
	if send(photoURL(photo) + "/restore"); drunk() != 1 {
		t.Error("the empty box came back, but not under Drukket")
	}
	send(box+"/igjen", "level", "1")
	tasting = send(box+"/igjen", "level", "0")
	send(tasting+"/poeng", "person", "1", "score", "5")
	send(box+"/igjen", "level", "1")
	if drunk() != 1 {
		t.Error("a score is lost")
	}
	if to := a.do(httptest.NewRequest("GET", photoURL(photo), nil)).Header().Get("Location"); to != box {
		t.Error("the photo of the box leads to", to)
	}
	has("/handleliste", false, "Tomt for") // there is some left
	if again := send(box+"/igjen", "level", "0"); again != tasting || drunk() != 1 {
		t.Error("the same box was drunk twice:", again)
	}
	has("/handleliste", true, "Tomt for, og godt likt")
	evening, err := number(strings.TrimPrefix(tasting, "/drukket/"))
	if err := errors.Join(err, a.st.EditTasting(evening, label.Reading{}, nil, time.Date(2024, 5, 17, 0, 0, 0, 0, time.Local))); err != nil {
		t.Fatal(err)
	}
	send(box + "/fjern")
	send(photoURL(photo) + "/restore")
	has(tasting, true, "17. mai 2024")
	send("/handleliste", "drukket", strings.TrimPrefix(tasting, "/drukket/"))
	has("/handleliste", true, "2 ting")

	// The next one crosses it off the list.
	wine.Region = "Loire" // the area is read in another way
	next := a.read(store.In, "box 2", wine)
	page := a.do(httptest.NewRequest("GET", send(photoURL(next)+"/annet", "boks", "1"), nil)).Header().Get("Location")
	send(page+"/sted", "place", "Kjøkkenbenken")
	has("/handleliste", true, "1 ting", "Kjøpt · 1")
	has("/handleliste", false, "Tomt for")

	// Only a box has these.
	gin := a.read(store.In, "gin", label.Reading{Producer: "Gin"})
	if err := a.st.SuggestDrink(gin, label.Drink{Maker: "Gin", Kind: "gin"}); err != nil {
		t.Fatal(err)
	}
	other := a.do(httptest.NewRequest("GET", photoURL(gin), nil)).Header().Get("Location")
	send(other+"/sted", "place", "Kjøkkenbenken")
	has(other, false, "Pris, størrelse og dato", "Åpnet i dag")
	a.do(post(other+"/boks", url.Values{"price": {"300"}}))
	if d, err := a.st.Drinks(); err != nil || d[len(d)-1].Price != 0 {
		t.Error("a bottle of gin got the price of a box:", err)
	}
	if send(other+"/igjen", "level", "0") != other || drunk() != 1 {
		t.Error("an empty bottle of gin is a wine that was drunk")
	}
}
