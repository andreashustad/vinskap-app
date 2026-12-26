package web

import (
	"cmp"
	"net/http"
	"strconv"
	"strings"
	"time"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

// window is when a wine should be drunk. The zero window is for a wine that nobody knows it for.
type window struct {
	From, To int    // the first year may be missing
	Now      string // what that means this year
	Type     string // the type of wine that the years are typical for. Empty when somebody in the house has set them
}

func windowOf(w label.Reading, o label.Origin, said store.Said, year int) window {
	x := window{From: said.From, To: said.To}
	if x.To == 0 {
		e := guide.For(w, o)
		if e == nil || e.To == 0 || w.Vintage == 0 {
			return window{}
		}
		x = window{To: w.Vintage + e.To, Type: e.Name}
		if e.From > 0 {
			x.From = w.Vintage + e.From
		}
	}
	switch {
	case year < x.From:
		x.Now = "Kan ligge"
	case year < x.To:
		x.Now = "Klar nå"
	case year == x.To:
		x.Now = "Drikk snart"
	default:
		x.Now = "På tide"
	}
	return x
}

// Years is "2026 til 2031", or "innen 2031".
func (x window) Years() string {
	switch {
	case x.To == 0:
		return ""
	case x.From == 0:
		return "innen " + strconv.Itoa(x.To)
	case x.From == x.To:
		return "i " + strconv.Itoa(x.To)
	}
	return strconv.Itoa(x.From) + " til " + strconv.Itoa(x.To)
}

// soonest puts the wine that must be drunk first before the others, and those that nobody knows last, the oldest first.
func soonest(a, b card) int {
	return cmp.Or(cmp.Compare(uint(a.Window.To-1), uint(b.Window.To-1)), cmp.Compare(a.Window.From, b.Window.From),
		cmp.Compare(uint(a.Bottle.Wine.Vintage-1), uint(b.Bottle.Wine.Vintage-1)), byName(a, b))
}

func (s *server) setWindow(w http.ResponseWriter, r *http.Request, id int64) error {
	var years [2]int
	for i, field := range []string{"fra", "til"} {
		if v := strings.TrimSpace(r.PostFormValue(field)); v != "" {
			n, err := number(v)
			if err != nil || n > 9999 {
				return store.ErrInvalid
			}
			years[i] = int(n)
		}
	}
	if err := s.st.SetWindow(id, years[0], years[1]); err != nil {
		return err
	}
	return seeOther(w, r, wineURL(id))
}

func thisYear() int { return time.Now().Year() }
