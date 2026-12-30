package web

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"vinskap/label"
	"vinskap/store"
)

func TestKroner(t *testing.T) {
	for in, want := range map[string]int{"": 0, " ": 0, "0": 0, "130": 130, " 130 ": 130, "129,90": 130, "129.4": 129, "1 299": 1299, "1\u00a0299": 1299, "99999": 99999} {
		if got, err := kroner(in); err != nil || got != want {
			t.Errorf("%q: %d, %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"1.299", "-5", "100000", "1e3", "NaN", "130 kr", ",5", "0x10", "\u0661\u0662"} {
		if got, err := kroner(in); err == nil {
			t.Errorf("%q was read as %d", in, got)
		}
	}
}

func TestPricePages(t *testing.T) {
	a := newApp(t)
	var receipt string
	for i, w := range []label.Reading{
		{Producer: "Muga", Wine: "Reserva", Vintage: 2021},
		{Producer: "Vinory", Wine: "Barolo", Vintage: 2020},
		{Producer: "Kiefer", Wine: "Riesling"},
	} {
		event, err := a.st.ConfirmIn(a.read(store.In, strconv.Itoa(i), w), w, i+1)
		if err != nil {
			t.Fatal(err)
		}
		receipt = eventURL(event)
	}
	save := func(want string, pairs ...string) {
		t.Helper()
		form := url.Values{}
		for i := 0; i < len(pairs); i += 2 {
			form.Set(pairs[i], pairs[i+1])
		}
		w := a.do(post("/priser", form))
		if got := strconv.Itoa(w.Code) + " " + w.Header().Get("Location"); strings.TrimSpace(got) != want {
			t.Fatalf("%v: %q, want %q", pairs, got, want)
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
	order := func(body string, parts ...string) {
		t.Helper()
		last := -1
		for _, p := range parts {
			at := strings.Index(body, p)
			if at <= last {
				t.Errorf("%q is not after the one before it", p)
			}
			last = at
		}
	}

	has("/?sort=pris", "Legg inn pris på 3 viner", "ingen pris")
	has("/wine/3", "Legg inn pris")
	has(receipt, "Hva kostet den?")
	save("303 "+receipt, "p3", "180", "w3", "", "kvittering", strings.TrimPrefix(receipt, "/event/"))
	if strings.Contains(a.get(receipt), "Hva kostet den?") {
		t.Error("asks again")
	}
	has("/wine/3", "Pris: 180 kr")
	save("303 /wine/1", "p1", "129,90", "w1", "", "vin", "1")
	order(has("/?sort=pris", "130<span> kr", "180<span> kr", "Legg inn pris på 1 vin<"), `href="/wine/1"`, `href="/wine/3"`, `href="/wine/2"`)
	order(has("/priser", `name="p1" value="130"`, `name="w1" value="130"`, "vinmonopolet.no/search?q=Barolo+Vinory"), `id="p2"`, `id="p3"`, `id="p1"`)
	if body := a.get("/"); strings.Contains(body, "130") || strings.Contains(body, "ingen pris") {
		t.Error("the ordinary list shows prices")
	}

	// One of the two people has an old page: only what was changed there is saved.
	save("303 /?sort=pris", "p1", "", "w1", "", "p2", "400", "w2", "", "p3", "", "w3", "180")
	has("/wine/1", "Pris: 130 kr", "vinmonopolet.no/search?q=Reserva+Muga")
	has("/wine/2", "Pris: 400 kr")
	has("/wine/3", "Legg inn pris")
	save("204", "p3", "190", "w3", "", "stille", "1")
	has("/wine/3", "Pris: 190 kr")
	has("/?sort=pris", "Endre prisene")

	save("400", "p1", "999", "w1", "130", "p2", "1.299", "w2", "400") // one that is wrong, so none is saved
	has("/wine/1", "Pris: 130 kr")
	save("400", "px", "1")
	save("400", "p1", "5", "vin", "../admin")
	save("404", "p99", "5")
	if csp := a.do(httptest.NewRequest("GET", "/priser", nil)).Header().Get("Content-Security-Policy"); !strings.Contains(csp, "connect-src 'self'") {
		t.Error("app.js may not save a price:", csp)
	}
}
