// Package web holds the pages, the forms, the upload and the request protection.
// The screens are in docs/SPEC.md, section 6, and the protection in section 9.
package web

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"vinskap/access"
	"vinskap/guide"
	"vinskap/label"
	"vinskap/store"
)

// Worker is what the pages need from the background worker.
type Worker interface {
	Wake()                           // there is something new in the queue
	ModelOK() bool                   // the result of the last health check
	CheckModel(context.Context) bool // check now
	// Pair picks the wines that suit a dish, by their place in the list.
	Pair(ctx context.Context, dish string, wines []string) ([]label.Pick, error)
	Room(n int) bool // whether n such questions can be asked at the same time
	// Drink reads the label of a bottle that is not wine. Without a kind, it is for a person to choose.
	Drink(ctx context.Context, jpeg []byte) (label.Drink, error)
}

//go:embed templates static
var files embed.FS

var pages = template.Must(template.New("").Funcs(template.FuncMap{
	"inText":     inText,
	"wineKinds":  guide.Kinds,
	"countries":  guide.Countries,
	"capital":    capital,
	"holds":      holds,
	"shelving":   shelving,
	"boards":     boards,
	"static":     staticURL,
	"shelfTag":   shelfTag,
	"inc":        func(i int) int { return i + 1 },
	"pretty":     pretty,
	"maker":      maker,
	"title":      title,
	"lower":      strings.ToLower,
	"name":       name,
	"year":       year,
	"when":       func(t time.Time) string { return when(t, time.Now()) },
	"recent":     func(t time.Time) bool { return time.Since(t) < 24*time.Hour },
	"backFacts":  backFacts,
	"comma":      comma,
	"quantity":   quantity,
	"drinkMaker": drinkMaker,
	"drinkTitle": drinkTitle,
	"drinkFacts": drinkFacts,
	"drinkKind":  drinkKind,
	"drinkKinds": func() []sorting { return drinkKinds },
	"levels":     func() any { return levels },
	"beginnings": func() any { return beginnings },
	"megabytes":  func(n int64) int64 { return (n + 1<<20 - 1) >> 20 },
	"sizes":      func() any { return sizes },
	"levelName":  levelName,
	"missing":    missing,
	"day":        func(t time.Time) string { return t.Format("02.01.2006") },
	"isoDay":     func(t time.Time) string { return t.Format(time.DateOnly) },
	"now":        time.Now,
	"priceField": func(bottle int64, kr int) any {
		return struct {
			ID    int64
			Price int
		}{bottle, kr}
	},
	"what":       what,
	"date":       func(t time.Time) string { return date(t, time.Now()) },
	"whereDrunk": whereDrunk,
	"short":      short,
	"glasses":    func() []int { return []int{1, 2, 3, 4, 5} },
	"doubt": func(words []string) string {
		var out []string
		for _, w := range words {
			out = append(out, pretty(w))
		}
		return strings.Join(out, ", ")
	},
}).ParseFS(files, "templates/*.html"))

var staticURLs sync.Map // the files never change while the app runs

// staticURL adds a fingerprint of the content, so that the phone can keep a file until it changes.
func staticURL(file string) string {
	if url, known := staticURLs.Load(file); known {
		return url.(string)
	}
	data, err := files.ReadFile("static/" + file)
	if err != nil {
		panic(err) // the file is embedded
	}
	url := fmt.Sprintf("/static/%s?v=%x", file, sha256.Sum256(data))[:len("/static/?v=")+len(file)+12]
	staticURLs.Store(file, url)
	return url
}

func join(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " ")
}

// name is the whole name on one line.
func name(w label.Reading) string {
	if s := join(pretty(w.Producer), pretty(w.Wine), pretty(w.Cuvee)); s != "" {
		return s
	}
	return "Uten navn"
}

// title is the large line of a wine and maker the small one above it.
func title(w label.Reading) string {
	if s := join(pretty(w.Wine), pretty(w.Cuvee)); s != "" {
		return s
	}
	return name(w)
}

func maker(w label.Reading) string {
	if w.Wine == "" && w.Cuvee == "" {
		return ""
	}
	return pretty(w.Producer)
}

// pretty shows a name printed in capitals as ordinary text. Only the pages use it: the stored text stays as confirmed.
func pretty(s string) string {
	if utf8.RuneCountInString(s) < 4 || s != strings.ToUpper(s) {
		return s
	}
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		parts := strings.Split(w, "-") // Moncucco-Cavino, Châteauneuf-du-Pape
		for j, part := range parts {
			if i+j == 0 || !slices.Contains(particles, part) {
				parts[j] = capital(part)
			}
		}
		words[i] = strings.Join(parts, "-")
	}
	return strings.Join(words, " ")
}

// particles stay in lower case inside a name.
var particles = []string{"d", "de", "del", "della", "di", "du", "des", "e", "et", "la", "le", "les", "y", "vom", "von"}

func capital(w string) string {
	prefix := ""
	if at := strings.IndexAny(w, "'’"); at == 1 { // d'Asti, l'Ermitage
		_, size := utf8.DecodeRuneInString(w[at:])
		prefix, w = w[:at+size], w[at+size:]
	}
	if w == "" {
		return prefix
	}
	first, size := utf8.DecodeRuneInString(w)
	return prefix + string(unicode.ToUpper(first)) + w[size:]
}

// quantity is a number with its unit, or empty for one that is not known.
func quantity(v float64, unit string) string {
	if v == 0 {
		return ""
	}
	return comma(v) + " " + unit
}

func comma(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
}

// measured reads a number that a person typed, with a comma or a point, and with or without its unit. Nothing typed is 0.
func measured(typed, unit string) (float64, error) {
	typed = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(typed), unit))
	if typed == "" {
		return 0, nil
	}
	v, err := strconv.ParseFloat(strings.Replace(typed, ",", ".", 1), 64)
	if err != nil {
		return 0, store.ErrInvalid
	}
	return v, nil
}

func year(v int) string {
	if v == 0 {
		return ""
	}
	return strconv.Itoa(v)
}

// what says in a few words what an event did.
func what(e store.Event) string {
	switch e.Kind {
	case store.KindIn:
		return "Satt inn"
	case store.KindOut:
		if e.Auto {
			return "Fjernet automatisk"
		}
		return "Tatt ut"
	case store.KindUndo:
		return "Angret"
	}
	return "Rettet"
}

// Config is what differs between the two ways into the app.
type Config struct {
	Hosts []string // accepted values of the Host header. An empty one is ignored
	// Login checks the login that came with a request, see package access. When it is nil, the network is the boundary:
	// everyone who gets here is the owner. When it is set, nothing at all is answered without a login of a known person.
	Login  func(ctx context.Context, token string) (email string, until time.Time, err error)
	Public bool // the app has a way in from the internet, for the admin page
	// PublicHost is the name of the app on the internet, for the text that invites somebody.
	PublicHost string
	Backups    string // the folder with the daily copies of all homes, to tell the owner when they stop. May be empty
	// ModelLimit is the most questions a day to a hosted model, for each home. For the admin page. 0 when the model is on this machine.
	ModelLimit int
}

// server handles one request when identify has set what belongs to a home, and is the common part before that.
type server struct {
	homes      *Homes
	allBackups string
	Config

	at      int // the number of the home
	about   store.Home
	st      *store.Store
	worker  Worker
	advice  *advices
	uploads chan struct{}
	person  store.Person
	until   time.Time // when the login ends, zero without one
}

type handler func(s *server, w http.ResponseWriter, r *http.Request, id int64) error

// New returns the whole application for one way in.
func New(homes *Homes, config Config) http.Handler {
	config.Hosts = slices.DeleteFunc(config.Hosts, func(h string) bool { return h == "" })
	s := &server{homes: homes, allBackups: config.Backups, Config: config}
	mux := http.NewServeMux()
	static, err := fs.Sub(files, "static")
	if err != nil {
		panic(err) // the directory is embedded
	}
	assets := http.StripPrefix("/static/", http.FileServerFS(static))
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") { // or it lists the files
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "private, max-age=604800")
		assets.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /{$}", page((*server).home))
	mux.HandleFunc("GET /photo/{id}", page((*server).photo))
	mux.HandleFunc("GET /photo/{id}/image", page(stored((*store.Store).Image)))
	mux.HandleFunc("GET /photo/{id}/thumb", page(stored((*store.Store).Thumb)))
	mux.HandleFunc("GET /wine/{id}", page((*server).wine))
	mux.HandleFunc("GET /shelf/{id}", page((*server).shelf))
	mux.HandleFunc("GET /bottle/{id}", page((*server).bottle))
	mux.HandleFunc("GET /event/{id}", page((*server).receipt))
	mux.HandleFunc("GET /history", page((*server).history))
	mux.HandleFunc("GET /drukket", page((*server).tastings))
	mux.HandleFunc("GET /drukket/{id}", page((*server).tasting))
	mux.HandleFunc("GET /handleliste", page((*server).wishes))
	mux.HandleFunc("GET /annet", page((*server).drinks))
	mux.HandleFunc("GET /annet/{id}", page((*server).drink))
	mux.HandleFunc("GET /druer", page((*server).grapes))
	mux.HandleFunc("GET /omrader", page((*server).areas))
	mux.HandleFunc("GET /omrade/{slug}", page((*server).area))
	mux.HandleFunc("GET /priser", page((*server).prices))
	mux.HandleFunc("GET /ord", page((*server).terms))
	mux.HandleFunc("GET /brennevin", page((*server).spirits))
	mux.HandleFunc("GET /brennevin/{slug}", page((*server).spirit))
	mux.HandleFunc("GET /drue/{slug}", page((*server).grape))
	mux.HandleFunc("GET /mat/{token}", page((*server).suggestions))
	mux.HandleFunc("GET /bord", page((*server).stories))
	mux.HandleFunc("GET /back/{id}", page((*server).back))
	mux.HandleFunc("GET /back/{id}/image", page(stored((*store.Store).BackImage)))
	mux.HandleFunc("GET /back/{id}/thumb", page(stored((*store.Store).BackThumb)))
	mux.HandleFunc("GET /steder", page((*server).places))
	mux.HandleFunc("GET /sted/ny", page((*server).newPlace))
	mux.HandleFunc("GET /sted/{id}", page((*server).place))
	mux.HandleFunc("GET /admin", page(admin((*server).admin)))
	mux.HandleFunc("GET /hjem", page(runs((*server).lodgings)))
	mux.HandleFunc("GET /velkommen", page((*server).welcome))

	mux.HandleFunc("POST /priser", form((*server).setPrices))
	mux.HandleFunc("POST /mat", form((*server).suggest))
	mux.HandleFunc("POST /upload/{direction}", page((*server).upload))
	mux.HandleFunc("POST /photo/{id}/confirm", form((*server).confirm))
	mux.HandleFunc("POST /photo/{id}/remove", form((*server).removeByPhoto))
	mux.HandleFunc("POST /photo/{id}/discard", form((*server).discard))
	mux.HandleFunc("POST /photo/{id}/restore", form(requeue((*store.Store).Restore)))
	mux.HandleFunc("POST /photo/{id}/reread", form(requeue((*store.Store).ReadAgain)))
	mux.HandleFunc("POST /bottle/{id}", form((*server).edit))
	mux.HandleFunc("POST /bottle/{id}/back", page((*server).addBack))
	mux.HandleFunc("POST /back/{id}/vintage", form((*server).useBack))
	mux.HandleFunc("POST /back/{id}/annet", form((*server).useDrinkBack))
	mux.HandleFunc("POST /bottle/{id}/vindu", form((*server).setWindow))
	mux.HandleFunc("POST /bottle/{id}/spar", form((*server).keep))
	mux.HandleFunc("POST /bottle/{id}/remove", form((*server).removeBottle))
	mux.HandleFunc("POST /event/{id}/undo", form((*server).undo))
	mux.HandleFunc("POST /event/{id}/another", form((*server).another))
	mux.HandleFunc("POST /event/{id}/vintage", form((*server).setVintage))
	mux.HandleFunc("POST /event/{id}/photo", page((*server).anotherPhoto))
	mux.HandleFunc("POST /annet/{id}", form((*server).editDrink))
	mux.HandleFunc("POST /annet/{id}/back", page((*server).addDrinkBack))
	mux.HandleFunc("POST /annet/{id}/sted", form((*server).placeDrink))
	mux.HandleFunc("POST /annet/{id}/igjen", form((*server).levelDrink))
	mux.HandleFunc("POST /annet/{id}/boks", form((*server).setBox))
	mux.HandleFunc("POST /annet/{id}/fjern", form((*server).removeDrink))
	mux.HandleFunc("POST /annet/{id}/samme", form((*server).sameDrink))
	mux.HandleFunc("POST /annet/{id}/vin", form((*server).isWine))
	mux.HandleFunc("POST /photo/{id}/annet", form((*server).notWine))
	mux.HandleFunc("POST /drukket/{id}", form((*server).editTasting))
	mux.HandleFunc("POST /drukket/{id}/poeng", form((*server).score))
	mux.HandleFunc("POST /drukket/{id}/ferdig", form((*server).closeTasting))
	mux.HandleFunc("POST /handleliste", form((*server).addWish))
	mux.HandleFunc("POST /handleliste/{id}/kjopt", form(crossOff(true)))
	mux.HandleFunc("POST /handleliste/{id}/tilbake", form(crossOff(false)))
	mux.HandleFunc("POST /velkommen", form((*server).setUp))
	mux.HandleFunc("POST /admin/navn", form(admin((*server).nameHome)))
	mux.HandleFunc("POST /hjem", form(runs((*server).addHome)))
	mux.HandleFunc("POST /hjem/{id}", form(runs((*server).pauseHome)))
	mux.HandleFunc("POST /sted", form((*server).savePlace))
	mux.HandleFunc("POST /sted/{id}", form((*server).savePlace))
	mux.HandleFunc("POST /sted/{id}/fjern", form((*server).removePlace))
	mux.HandleFunc("POST /admin/person", form(admin((*server).savePerson)))
	mux.HandleFunc("POST /admin/person/{id}/remove", form(admin((*server).removePerson)))
	return s.protect(http.NewCrossOriginProtection().Handler(mux))
}

// protect is in front of everything, also the static files and the 404 page.
func (s *server) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; manifest-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")          // other sites get nothing. With "no-referrer", app.js cannot see which page is behind this one
		h.Set("Vary", "Cookie")                          // photo 1 of one home is not photo 1 of another, when two people log in on the same phone
		h.Set("Cache-Control", "no-store, no-transform") // no-transform: Cloudflare must not rewrite the addresses on the admin page
		// The Host check stops DNS rebinding. The Funnel header means that the request came from the internet.
		if !slices.ContainsFunc(s.Hosts, func(host string) bool { return strings.EqualFold(host, r.Host) }) {
			http.Error(w, "Ukjent adresse.", http.StatusForbidden)
			return
		}
		if len(r.Header.Values("Tailscale-Funnel-Request")) > 0 {
			http.Error(w, "Ikke tilgjengelig fra internett.", http.StatusForbidden)
			return
		}
		// Without a login check, this port is for the tailnet only. A tunnel that is set up to point here would open it to all.
		if s.Login == nil && slices.ContainsFunc([]string{"Cf-Ray", "Cf-Connecting-Ip", "Cdn-Loop", access.Header}, func(h string) bool { return len(r.Header.Values(h)) > 0 }) {
			http.Error(w, "Ikke tilgjengelig fra internett.", http.StatusForbidden)
			return
		}
		known, err := s.identify(r)
		if err != nil {
			if !errors.Is(err, errNoAccess) {
				log.Printf("web: login: %v", err)
				http.Error(w, "Noe gikk galt. Prøv igjen.", http.StatusInternalServerError)
				return
			}
			http.Error(w, "Du har ikke tilgang.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), serverKey{}, known)))
	})
}

type serverKey struct{}

var errNoAccess = errors.New("web: no access")

// identify finds out who sent a request and which home that person belongs to, and returns the server that acts for both. This
// is the only place that chooses a home. Without a login it is the first one, and never another.
func (s *server) identify(r *http.Request) (*server, error) {
	known := *s
	home := s.homes.all()[0]
	if s.Login == nil {
		people, err := home.St.People()
		if err != nil {
			return nil, err
		}
		known.person = store.Person{Admin: true}
		if len(people) > 0 && people[0].Admin {
			known.person = people[0]
		}
	} else {
		tokens := r.Header.Values(access.Header)
		if len(tokens) != 1 {
			return nil, errNoAccess
		}
		var err error
		if home, known.person, known.until, err = s.access(r.Context(), tokens[0]); err != nil {
			return nil, err
		}
	}
	var err error
	if known.about, err = home.St.Home(); err != nil {
		return nil, err
	}
	known.at, known.worker, known.advice, known.uploads = home.ID, home.Worker, home.advice, home.uploads
	known.st, known.Backups = home.St.As(known.person.ID), store.BackupDir(s.allBackups, home.ID)
	return &known, nil
}

// view is what the templates see. Each page fills in its own part.
type view struct {
	Title   string
	Class   string // of the body: docked, wide, bleed
	Dock    string // the current tab, "-" for none of them, empty for a page without the dock
	Refresh bool   // only on pages without text fields
	Status  int
	Message string

	Saved   *store.Event // the bottle that was just confirmed, shown above the next waiting photo
	Already bool

	Photo      store.Photo
	Wine       label.Reading // the values of the form
	Shelf      int           // the chosen or current shelf
	Where      string        // its name
	Ny         bool          // the photo page came directly from the upload
	ModelOK    bool
	Candidates []store.Candidate
	Similar    []store.Bottle // wines that an intake photo may show under another name
	Same       bool           // the name was taken from one of them
	Typing     bool           // the owner types the name instead of waiting for the model
	Keep       bool           // the wine that is shown is saved for an occasion
	Left       int            // wines that were not suggested, because they are saved
	Bad        int            // wines that were not suggested, because one of them did not like it
	Limit      int            // only wines up to this price were asked about
	Blocking   waiting        // intake photos that keep the app from removing anything by itself
	Spaces     []space        // where wine can stand
	All        []store.Place
	Here       store.Place // the place that is shown

	Bottle  store.Bottle
	Places  []place      // where the same wine is
	Guide   *guide.Entry // what is typical for the wine, or nil
	Kind    string       // the suggestion of the model, used without a guide
	Country string
	Told    bool   // a person has said both
	Planted string // common grapes in the country, for a wine without a type
	Serve   string
	Groups  []group
	Types   []typeCount
	Type    string // the chosen one, or empty
	Sort    string
	Sorts   []sorting
	Wines   []store.Candidate // the wines on one shelf
	Count   int               // equal bottles on the shelf of the bottle that is shown, or in the cabinet when it is corrected
	Price   int               // of the wine that is shown, in kroner. 0 when nobody has said
	Window  window            // when the wine that is shown should be drunk
	NoPrice int               // wines in the cabinet without a price
	ForID   int64             // the out photo that a tap on a shelf page finishes

	Grapes  []grapeCount // the lexicon, or the grapes of one wine
	More    []grapeCount // the grapes that are not in the cabinet
	Glass   bool         // show the lexicon as wine in the glass
	Grape   *guide.Grape
	Area    *guide.Area // the article, or the area of the wine that is shown
	Areas   []areaCount
	Others  []areaCount // the areas that no wine in the cabinet comes from
	Terms   []guide.TermGroup
	Cards   []card // the wines in the cabinet that are made of the grape, or that suit Dish
	Maybe   []card // the wines that may have some of it
	Stories []tale
	Back    string

	Label   *store.Back // the photo of the back label of Bottle or Drink, or nil
	AddBack string      // where a new one is sent
	Query   string      // carries the receipt along
	Changes []backChange

	Dish string // what they will eat

	Drink   *store.Drink  // a bottle that is not wine
	Spirit  *guide.Spirit // its type, or the one that is shown
	Spirits []spiritGroup
	Drinks  []store.Drink
	Empty   []store.Drink
	Spots   []spot
	Known   []store.Drink // bottles in the list that Drink may be a new photo of

	Tasting *store.Tasting // the question on the front page, or the wine that is shown
	Raters  []rater
	Rows    []row // what was drunk
	Rest    []row // the rest of it, or what was not drunk after all
	Listed  bool  // the wine that is shown is on the shopping list
	Last    bool  // the bottle that was taken out was the last one
	Next    int64 // an equal bottle on the same shelf, to take out as well
	Revert  bool  // the values from before a correction can be put back
	Sure    bool  // ask before "Angre", because it hides scores
	Wanted  int   // things on the shopping list
	Buy     []wish
	Bought  []wish
	Gone    []wish // wines they liked and have no more of

	Event     store.Event
	Original  *store.Event // the event that an undo reversed
	Token     string
	Years     []int // the vintage was copied and not read: the likely others
	Events    []store.Event
	Discarded []store.Photo
	Cut       bool // there is more of the list than the page shows

	Name      string // of the home
	Runs      bool   // this person runs the system
	Homes     []lodging
	Invited   *store.Person // the one who gets the invitation
	Host      string
	Admin     bool // this person may open the admin page
	LoginEnds bool // within a day: log in again before a photo is lost on the way
	People    []store.Person
	Public    bool      // the app has a way in from the internet
	Backup    time.Time // the newest daily copy, zero when there is none or the folder is not known
	Late      bool      // it is too old
	Calls     int       // questions to a hosted model today
	CallLimit int       // 0 when the model is on this machine

	Waiting []waiting // photos that wait for the owner, one entry per direction
	Queued  int
	First   int64 // the photo that has waited the longest for the model
	Total   int   // bottles
	Kinds   int   // wines
}

// card is one wine on the home page.
type card struct {
	Bottle  store.Bottle // the one whose photo is shown
	Count   int
	Shelves []string // their names
	Type    wineType
	Price   int // in kroner, 0 when nobody has said
	Window  window
	Find    string // what it can be searched by besides its name
	Keep    bool   // saved for an occasion
	Why     string // it suits the dish
	Given   string // what they thought of it before
	Quotes  []quote
	Box     *store.Drink // a box of wine, which has no bottle
	origin  label.Origin
	last    int64
	places  []place
}

// group is a shelf when the list is sorted by shelf, otherwise the whole list with Shelf 0.
type group struct {
	Shelf, Count int
	Where        string
	Cards        []card
}

type wineType struct{ Key, Label string }

// typeCount is one part of the bar over the list, and where it starts.
type typeCount struct {
	wineType
	Count, Start int
}

var types = []wineType{{"red", "Rød"}, {"white", "Hvit"}, {"spark", "Musserende"}, {"rose", "Rosé"}, {"strong", "Sterkvin"}, {"sweet", "Søt"}, {"free", "Alkoholfri"}, {"unknown", "Ukjent"}}

// typeOf asks the guide first and the model second.
func typeOf(w label.Reading, o label.Origin) wineType {
	kind := guide.Kind(o)
	if e := guide.For(w, o); e != nil {
		kind = e.Kind
	}
	i := slices.Index([]string{"Rødvin", "Hvitvin", "Musserende vin", "Rosévin", "Sterkvin", "Søtvin", "Alkoholfri"}, kind)
	if i < 0 {
		i = len(types) - 1
	}
	return types[i]
}

type sorting struct{ Key, Label string }

// place is the bottles of one wine on one shelf. Take is the bottle that the button removes.
type place struct {
	Shelf   int
	Where   string
	Bottles []store.Bottle
	Take    int64
}

// waiting is the number of photos in one direction that wait for the owner, and the oldest of them.
type waiting struct {
	Direction store.Direction
	Count     int
	First     int64
}

func waitingFor(photos []store.Photo, d store.Direction) waiting {
	w := waiting{Direction: d}
	for _, p := range photos {
		if p.Direction == d {
			if w.Count++; w.Count == 1 {
				w.First = p.ID
			}
		}
	}
	return w
}

func render(w http.ResponseWriter, r *http.Request, status int, tmpl string, v view) {
	var b bytes.Buffer
	if err := pages.ExecuteTemplate(&b, tmpl, v); err != nil {
		log.Printf("web: template %s: %v", tmpl, err)
		http.Error(w, "Noe gikk galt.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Add("Vary", "Accept-Encoding")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.WriteHeader(status)
		w.Write(b.Bytes())
		return
	}
	w.Header().Set("Content-Encoding", "gzip") // Cloudflare does not do it, because of no-transform
	w.WriteHeader(status)
	z := gzip.NewWriter(w)
	z.Write(b.Bytes())
	z.Close()
}

// refusals say what a form needs, by its route. The page has a button back to the form, and app.js puts the text in it again.
var refusals = func() map[string]string {
	const (
		wine  = "En vin trenger et navn: produsent, vin eller cuvée. Årgangen må være tom, eller et år fra 1900 til i år."
		price = "Prisen må være et tall i kroner, for eksempel 249 eller 129,90."
		place = "Stedet trenger et navn på høyst 40 tegn."
	)
	return map[string]string{
		"POST /photo/{id}/confirm": wine + " Velg også hvor flasken skal stå.",
		"POST /bottle/{id}":        wine + " Hyllen må også finnes.",
		"POST /event/{id}/vintage": wine,
		"POST /drukket/{id}":       wine + " Datoen kan ikke være etter i dag, og stedet kan ha 40 tegn.",
		"POST /bottle/{id}/vindu":  "Skriv årene med fire siffer. Det siste året må være med, og kan ikke være før det første.",
		"POST /priser":             price,
		"POST /annet/{id}":         "Flasken trenger et navn og et slag. Alderen må være hele år, prosenten et tall fra 0 til 100, og størrelsen høyst 2000 centiliter.",
		"POST /annet/{id}/boks":    price + " Datoen kan ikke være etter i dag.",
		"POST /annet/{id}/sted":    place,
		"POST /handleliste":        "Skriv hva som skal kjøpes, med høyst 100 tegn.",
		"POST /velkommen":          "Et sted kan ha fra 0 til 40 hyller.",
	}
}()

func fail(w http.ResponseWriter, r *http.Request, err error) {
	status, message := http.StatusInternalServerError, "Noe gikk galt. Gå tilbake og prøv igjen."
	switch {
	case errors.Is(err, store.ErrNotFound):
		status, message = http.StatusNotFound, "Siden finnes ikke."
	case errors.Is(err, store.ErrInvalid):
		status, message = http.StatusBadRequest, "Det ble ikke lagret. "+cmp.Or(refusals[r.Pattern], "Gå tilbake og prøv igjen.")
	case errors.Is(err, store.ErrOccupied):
		status, message = http.StatusConflict, "Det gikk ikke. Det står flasker der, eller det er det eneste stedet for vin. Flytt flaskene eller lag et nytt sted først."
	default:
		log.Printf("web: %v", err) // store errors never carry label text
	}
	render(w, r, status, "error", view{Title: "Feil", Status: status, Message: message})
}

// page turns a handler that returns an error into an http.HandlerFunc. A path ID that is not a number is a 404.
func page(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := r.Context().Value(serverKey{}).(*server) // set by protect, which is in front of every route
		var id int64
		if v := r.PathValue("id"); v != "" {
			var err error
			if id, err = strconv.ParseInt(v, 10, 64); err != nil || id <= 0 {
				fail(w, r, store.ErrNotFound)
				return
			}
		}
		if !s.about.Ready && r.URL.Path != "/velkommen" { // nothing before there is a place to put it
			seeOther(w, r, "/velkommen")
			return
		}
		if err := h(s, w, r, id); err != nil {
			fail(w, r, err)
		}
	}
}

// form is page for an ordinary POST: a small body, read before the handler runs.
func form(h handler) http.HandlerFunc {
	next := page(h)
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if err := r.ParseForm(); err != nil {
			fail(w, r, store.ErrInvalid)
			return
		}
		next(w, r)
	}
}

// admin lets only the owner through. For anyone else the page does not exist.
func admin(h handler) handler {
	return func(s *server, w http.ResponseWriter, r *http.Request, id int64) error {
		if !s.person.Admin {
			return store.ErrNotFound
		}
		return h(s, w, r, id)
	}
}

// seeOther leads on to another page. app.js sends a form itself and goes there on its own, see save in that file.
func seeOther(w http.ResponseWriter, r *http.Request, url string) error {
	if r.Header.Get("X-Save") != "" {
		w.Header().Set("X-Next", url)
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
	return nil
}
