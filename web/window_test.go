package web

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

func TestWindowOf(t *testing.T) {
	barolo := label.Reading{Producer: "Vinory", Wine: "Barolo", Vintage: 2020}
	e := guide.For(barolo, label.Origin{})
	if e == nil || e.To == 0 {
		t.Fatal("the guide has no years for Barolo")
	}
	from, to := 2020+e.From, 2020+e.To
	for _, c := range []struct {
		year int
		now  string
	}{{from - 1, "Kan ligge"}, {from, "Klar nå"}, {to - 1, "Klar nå"}, {to, "Drikk snart"}, {to + 1, "På tide"}} {
		if w := windowOf(barolo, label.Origin{}, store.Said{}, c.year); w.Now != c.now || w.From != from || w.To != to || w.Type != "Barolo" {
			t.Errorf("%d: %+v, want %s", c.year, w, c.now)
		}
	}
	crianza := label.Reading{Producer: "Muga", Wine: "Rioja Crianza", Vintage: 2022} // no source says when it is ready
	if x := windowOf(crianza, label.Origin{}, store.Said{}, 2023); x.From != 0 || x.To != 2029 || x.Now != "Klar nå" || x.Years() != "innen 2029" {
		t.Errorf("%+v", x)
	}
	// What somebody in the house has said counts, also without a vintage.
	for _, w := range []label.Reading{barolo, {Producer: "Vinory", Wine: "Barolo"}, {Wine: "Table Wine"}} {
		if x := windowOf(w, label.Origin{}, store.Said{To: 2031}, 2030); x.From != 0 || x.To != 2031 || x.Type != "" || x.Now != "Klar nå" || x.Years() != "innen 2031" {
			t.Errorf("%v: %+v", w, x)
		}
	}
	for _, w := range []label.Reading{{Producer: "Vinory", Wine: "Barolo"}, {Wine: "Table Wine", Vintage: 2020}} {
		if x := windowOf(w, label.Origin{}, store.Said{}, 2030); x != (window{}) || x.Years() != "" {
			t.Errorf("%v: nobody knows, and the page says %+v", w, x)
		}
	}
}

func TestWindowPages(t *testing.T) {
	a := newApp(t)
	year := thisYear()
	for i, w := range []label.Reading{
		{Producer: "Nobody", Wine: "Table Wine", Vintage: 2015}, // not in the guide
		{Producer: "Vinory", Wine: "Barolo", Vintage: year - 1},
		{Producer: "Kiefer", Wine: "Sylvaner"}, // no vintage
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
	set := func(want int, bottle, from, to string) {
		t.Helper()
		if w := a.do(post("/bottle/"+bottle+"/vindu", url.Values{"fra": {from}, "til": {to}})); w.Code != want {
			t.Errorf("%s to %s: %d, want %d", from, to, w.Code, want)
		}
	}
	order := func(want ...string) {
		t.Helper()
		body, last := a.get("/?sort=moden"), -1
		for _, id := range want {
			at := strings.Index(body, `href="/wine/`+id+`"`)
			if at <= last {
				t.Errorf("wine %s is in the wrong place", id)
			}
			last = at
		}
	}
	has("/wine/2", "kan ligge", "typisk for Barolo")
	has("/wine/1", "Legg inn når den bør drikkes")
	order("2", "1", "3")
	now, late := strconv.Itoa(year), strconv.Itoa(year-1)
	set(303, "3", "", now)
	set(303, "1", "2018", late)
	has("/wine/3", "Drikkes best innen "+now, "drikk snart")
	has("/wine/1", "2018 til "+late, "på tide")
	order("1", "3", "2")
	has("/?sort=moden", "<span>til </span>"+now, "drikk snart", "på tide", "kan ligge")
	set(303, "1", "", "")
	has("/wine/1", "Legg inn når den bør drikkes")
	for _, bad := range [][2]string{{"2030", "2029"}, {"2030", ""}, {"abc", "2030"}, {"", "99999"}, {"", "-5"}} {
		set(400, "1", bad[0], bad[1])
	}
	set(404, "99", "", "2030")
}
