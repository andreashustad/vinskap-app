package web

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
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
	"testing"
	"time"

	"vinskap/label"
	"vinskap/store"
)

// town is a system with logins, where a token is the address that it stands for.
type town struct {
	*testing.T
	db    string
	homes *Homes
	h     http.Handler
}

func newTown(t *testing.T) *town {
	t.Parallel()
	town := &town{T: t, db: filepath.Join(t.TempDir(), "v.db")}
	town.open()
	t.Cleanup(func() { town.homes.Close() })
	if _, err := town.homes.Own().SetOwner("eier@example.com"); err != nil {
		t.Fatal(err)
	}
	return town
}

func (t *town) open() {
	var err error
	if t.homes, err = OpenHomes(t.db, func(*store.Store) Worker { return &sommelier{picks: []label.Pick{{Wine: 0, Why: "god"}}} }); err != nil {
		t.Fatal(err)
	}
	t.h = t.handler("")
}

func (t *town) handler(copies string) http.Handler {
	return New(t.homes, Config{Hosts: []string{"example.com"}, PublicHost: "vin.example.com", Backups: copies, Login: func(_ context.Context, token string) (string, time.Time, error) {
		return token, time.Now().Add(100 * time.Hour), nil
	}})
}

func (t *town) as(who string, r *http.Request) *httptest.ResponseRecorder {
	r.Header.Set("Cf-Access-Jwt-Assertion", who)
	w := httptest.NewRecorder()
	t.h.ServeHTTP(w, r)
	return w
}

func (t *town) get(who, path string) *httptest.ResponseRecorder {
	return t.as(who, httptest.NewRequest("GET", path, nil))
}

func (t *town) post(who, path string, code int, pairs ...string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		form.Set(pairs[i], pairs[i+1])
	}
	w := t.as(who, post(path, form))
	if w.Code != code {
		t.Errorf("POST %s by %s %v: %d, want %d", path, who, pairs, w.Code, code)
	}
	return w
}

// rows is everything in one database, to see that nothing in it was changed.
func (t *town) rows(home int) string {
	t.Helper()
	files, err := store.HomeFiles(t.db)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", files[home-1].Path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var out strings.Builder
	tables, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for tables.Next() {
		var n string
		tables.Scan(&n)
		names = append(names, n)
	}
	for _, n := range names {
		rows, err := db.Query(`SELECT * FROM "` + n + `"`)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(&out, n, vals)
		}
	}
	return out.String()
}

// fill gives a home one of everything, with a secret in every text and in every photo.
func (t *town) fill(st *store.Store, secret string) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	wine := label.Reading{Producer: secret, Wine: "Barolo", Vintage: 2020}
	photo := func(d store.Direction, seed string, read bool) int64 {
		id, _, err := st.AddPhoto(d, sha256.Sum256([]byte(seed)), []byte(secret+" image"), []byte(secret+" thumb"))
		check(err)
		if read {
			_, _, err = st.ClaimNext()
			check(err)
			_, err = st.Finish(id, wine, "m", "{}")
			check(err)
		}
		return id
	}
	in, err := st.ConfirmIn(photo(store.In, "1", true), wine, 1)
	check(err)
	_, err = st.AddAnother(in, "token"+secret)
	check(err)
	_, err = st.RemoveBottle(1)
	check(err)
	check(st.SetScore(1, 1, 5))
	check(st.SetWords(1, 1, secret))
	back, err := st.AddBack(2, [32]byte{1}, []byte(secret+" back"), []byte(secret+" back"))
	check(err)
	check(st.FinishBack(back, label.Back{Vintage: 2019}, "m", "{}"))
	gin := photo(store.In, "2", true)
	check(st.SuggestDrink(gin, label.Drink{Maker: secret, Kind: "gin"}))
	check(st.PlaceDrink(1, "Bar "+secret))
	back, err = st.AddDrinkBack(1, [32]byte{1}, []byte(secret+" back"), []byte(secret+" back"))
	check(err)
	check(st.FinishBack(back, label.Back{Size: 70}, "m", "{}"))
	photo(store.In, "3", true)
	photo(store.Out, "4", false)
}

// Every address in the app is tried by somebody from another home, with the numbers that things have there. The addresses are
// read from the source, so that a new page is tried too.
func TestHomesAreApart(t *testing.T) {
	town := newTown(t)
	town.post("eier@example.com", "/hjem", 303, "name", "Ola", "email", "ola@example.com", "home", "Hos Ola")
	homes := town.homes.all()
	if len(homes) != 2 {
		t.Fatal(len(homes), "homes")
	}
	people := []string{"eier@example.com", "ola@example.com"}
	secrets := []string{"HEMMELIGEIER", "HEMMELIGOLA"}
	if err := homes[1].St.SetUp("Vinskapet", 6); err != nil {
		t.Fatal(err)
	}
	var tokens []string
	for i, h := range homes {
		town.fill(h.St, secrets[i])
		at := town.post(people[i], "/mat", 303, "rett", "torsk").Header().Get("Location")
		tokens = append(tokens, strings.TrimPrefix(at, "/mat/"))
	}
	source, err := os.ReadFile("web.go")
	if err != nil {
		t.Fatal(err)
	}
	routes := regexp.MustCompile(`mux\.HandleFunc\("(GET|POST) ([^"]+)"`).FindAllStringSubmatch(string(source), -1)
	if len(routes) < 60 {
		t.Fatal("found only", len(routes), "routes")
	}
	form := url.Values{"fields": {"1"}, "producer": {"X"}, "wine": {"X"}, "shelf": {"1"}, "bottle": {"1"}, "flaske": {"1"}, "token": {"t"}, "vintage": {"2020"},
		"score": {"3"}, "person": {"1"}, "place": {"X"}, "level": {"1"}, "maker": {"X"}, "name": {"X"}, "kind": {"gin"}, "spar": {"1"}, "sikker": {"1"},
		"price": {"5"}, "size": {"300"}, "navn": {"X"}, "innhold": {"begge"}, "hyller": {"9"}, "home": {"X"}, "email": {"x@example.com"}, "rett": {"torsk"},
		"vin": {"1"}, "p1": {"7"}, "w1": {""}, "fra": {"2030"}, "til": {"2031"}, "drukket": {"1"}, "steng": {"1"}, "ord": {"X"}, "slag": {"skap"}}
	for me, who := range people {
		other := 1 - me
		before := town.rows(other + 1)
		seen := 0
		for _, route := range routes {
			for id := 1; id <= 4; id++ {
				path := strings.NewReplacer("{$}", "", "{id}", strconv.Itoa(id), "{slug}", "barolo", "{token}", tokens[other], "{direction}", "in").Replace(route[2])
				var w *httptest.ResponseRecorder
				switch {
				case route[1] == "GET":
					w = town.get(who, path)
				case strings.HasPrefix(path, "/hjem"): // the one who runs the system may close a home, see TestHomes
					continue
				case strings.HasPrefix(path, "/upload") || strings.HasSuffix(path, "/photo") || strings.HasSuffix(path, "/back"):
					w = town.as(who, upload(path, picture(10+id, 10+me)))
				default:
					w = town.as(who, post(path, form))
				}
				if w.Code >= 500 {
					t.Errorf("%s %s by %s: %d", route[1], path, who, w.Code)
				}
				if strings.Contains(w.Body.String()+fmt.Sprint(w.Header()), secrets[other]) {
					t.Errorf("%s %s shows %s what is in the other home", route[1], path, who)
				}
				if strings.Contains(w.Body.String(), secrets[me]) {
					seen++
				}
			}
		}
		if seen < 20 { // or the test proves nothing
			t.Errorf("%s saw the own home on %d pages only", who, seen)
		}
		if town.rows(other+1) != before {
			t.Errorf("%s changed something in the other home", who)
		}
		if w := town.get(who, "/mat/"+tokens[other]); w.Code != 303 || w.Header().Get("Location") != "/" {
			t.Errorf("a suggestion of the other home: %d", w.Code)
		}
	}
}

func TestHomes(t *testing.T) {
	town := newTown(t)
	const owner, ola, kari = "eier@example.com", "ola@example.com", "kari@example.com"
	town.post(owner, "/admin/person", 303, "name", "Kari", "email", kari)
	for _, bad := range [][]string{{"name", "", "email", ola}, {"name", "Ola", "email", "ola"}, {"name", "Ola", "email", kari}, {"name", "Ola", "email", owner},
		{"name", "Ola", "email", ola, "home", strings.Repeat("x", 25)}} {
		town.post(owner, "/hjem", 400, bad...)
	}
	if files, _ := filepath.Glob(filepath.Join(filepath.Dir(town.db), "homes", "*")); len(files) != 0 || len(town.homes.all()) != 1 {
		t.Fatal("a home that was refused left", files)
	}
	if town.get(ola, "/").Code != 403 {
		t.Fatal("Ola is in before the invitation")
	}
	at := town.post(owner, "/hjem", 303, "name", "Ola", "email", " OLA@example.com ", "home", "Hos <b>Ola").Header().Get("Location")
	if body := town.get(owner, at).Body.String(); !strings.Contains(body, "logg inn med ola@example.com") || !strings.Contains(body, "https://vin.example.com") ||
		!strings.Contains(body, "Hos &lt;b&gt;Ola") || !strings.Contains(body, "Ikke tatt i bruk") {
		t.Error("the page with the invitation:", body)
	}

	// The first visit asks where the bottles are, once.
	if w := town.get(ola, "/"); w.Header().Get("Location") != "/velkommen" || town.get(ola, "/velkommen").Code != 200 {
		t.Error("a new home does not start with the welcome page:", w.Code)
	}
	for _, path := range []string{"/annet", "/steder", "/admin"} {
		if w := town.get(ola, path); w.Header().Get("Location") != "/velkommen" {
			t.Errorf("%s before there is a place: %d", path, w.Code)
		}
	}
	if w := town.as(ola, upload("/upload/in", picture(9, 9))); w.Header().Get("Location") != "/velkommen" {
		t.Error("a photo before there is a place:", w.Code)
	}
	town.post(ola, "/velkommen", 400, "slag", "x", "hyller", "6")
	town.post(ola, "/velkommen", 400, "slag", "skap", "hyller", "41")
	town.post(ola, "/velkommen", 303, "slag", "kjol", "hyller", "12")
	town.post(ola, "/velkommen", 303, "slag", "sted", "hyller", "12") // an old page
	if body := town.get(ola, "/steder").Body.String(); !strings.Contains(body, "Kjøleskapet") || !strings.Contains(body, "Vin · 12 hyller · tom") {
		t.Error("the first place:", body)
	}
	if body := town.get(ola, "/").Body.String(); !strings.Contains(body, "Hos &lt;b&gt;Ola") || strings.Contains(body, "sikkerhetskopi") {
		t.Error("the front page of Ola:", body)
	}
	if w := town.get(owner, "/velkommen"); w.Header().Get("Location") != "/" {
		t.Error("the welcome page of a home that is in use:", w.Code)
	}

	// Ola decides who is in the home of Ola, and nothing else.
	town.post(ola, "/admin/navn", 303, "home", "Kjelleren til Ola")
	town.post(ola, "/admin/navn", 400, "home", " ")
	town.post(ola, "/admin/person", 303, "name", "Per", "email", "per@example.com")
	town.post(ola, "/admin/person", 400, "name", "Kari", "email", "KARI@example.com")
	town.post(owner, "/admin/person", 400, "name", "Ola", "email", ola)
	town.post("per@example.com", "/admin/navn", 404, "home", "X")
	if w := town.get("per@example.com", "/"); w.Code != 200 || !strings.Contains(w.Body.String(), "Kjelleren til Ola") {
		t.Error("Per:", w.Code)
	}
	if body := town.get(ola, "/admin").Body.String(); strings.Contains(body, "/hjem") || strings.Contains(body, kari) || strings.Contains(body, "Fra internett") {
		t.Error("the page of Ola shows the system:", body)
	}
	for _, who := range []string{ola, "per@example.com", kari} {
		if w := town.get(who, "/hjem"); w.Code != 404 {
			t.Errorf("%s reaches the page of all homes: %d", who, w.Code)
		}
		town.post(who, "/hjem", 404, "name", "X", "email", "x@example.com")
		town.post(who, "/hjem/2", 404, "steng", "1")
	}

	// Closed means closed, also for photos, and only for that home.
	town.post(owner, "/hjem/2", 303, "steng", "1")
	for _, path := range []string{"/", "/photo/1/image", "/static/app.js"} {
		if town.get(ola, path).Code != 403 || town.get("per@example.com", path).Code != 403 || town.get(owner, path).Code == 403 {
			t.Error("a closed home:", path)
		}
	}
	// A closed home holds no address: somebody can come to another one. Then the closed one stays closed.
	town.post(owner, "/admin/person", 303, "name", "Per", "email", "per@example.com")
	town.post(owner, "/hjem/2", 400, "steng", "0")
	if w := town.get("per@example.com", "/"); w.Code != 200 || !strings.Contains(w.Body.String(), ">Hjemme<") || town.get(ola, "/").Code != 403 {
		t.Error("Per in the first home:", w.Code)
	}
	town.post(owner, "/admin/person/3/remove", 303)
	own, other := town.homes.all()[0].Worker.(*sommelier), town.homes.all()[1].Worker.(*sommelier)
	before, sleeping := own.woken.Load(), other.woken.Load()
	town.post(owner, "/hjem/2", 303, "steng", "0")
	if own.woken.Load() != before || other.woken.Load() != sleeping+1 {
		t.Error("the photos that waited in the closed home are not read")
	}
	if town.get(ola, "/").Code != 200 {
		t.Error("Ola is not back in")
	}
	// The one who runs the system cannot be somebody from another home.
	if err := town.homes.SetOwner(ola); !errors.Is(err, errTaken) || town.get(ola, "/hjem").Code != 404 {
		t.Error("the owner of another home runs the system:", err)
	}
	town.post(owner, "/hjem/1", 404, "steng", "1")
	town.post(owner, "/hjem/9", 404, "steng", "1")

	// A copy that fails for one home is told about, but a home that was made today has none yet.
	copies := t.TempDir()
	town.h = town.handler(copies)
	day := func(back int) string {
		return "vinskap-" + time.Now().AddDate(0, 0, -back).Format(time.DateOnly) + ".db"
	}
	write := func(name string) {
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(copies, name)), 0o700), os.WriteFile(filepath.Join(copies, name), nil, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	write(day(0))
	if strings.Contains(town.get(owner, "/").Body.String(), "sikkerhetskopi") {
		t.Error("a new home without a copy is reported")
	}
	write("homes/2/" + day(5))
	if !strings.Contains(town.get(owner, "/").Body.String(), "Den siste sikkerhetskopien er fra") || strings.Contains(town.get(ola, "/").Body.String(), "sikkerhetskopi") {
		t.Error("the late copy of another home")
	}

	// Without a login there is the first home and no other.
	open := New(town.homes, Config{Hosts: []string{"example.com"}})
	w := httptest.NewRecorder()
	open.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), ">Hjemme<") {
		t.Error("the port without a login:", w.Code)
	}

	// One address, asked for in many homes at the same time, ends in one.
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Go(func() {
			codes[i] = town.as(owner, post("/hjem", url.Values{"name": {"Siv"}, "email": {"siv@example.com"}})).Code
		})
	}
	wg.Wait()
	if n := len(slices.DeleteFunc(codes, func(c int) bool { return c != 303 })); n != 1 || len(town.homes.all()) != 3 {
		t.Errorf("%d homes with one address", n)
	}

	// All of it is there after a restart.
	if err := town.homes.Close(); err != nil {
		t.Fatal(err)
	}
	town.open()
	if w := town.get(ola, "/"); w.Code != 200 || !strings.Contains(w.Body.String(), "Kjelleren til Ola") || town.get("siv@example.com", "/velkommen").Code != 200 {
		t.Error("after a restart:", w.Code)
	}
}
