package web

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"vinskap/store"
)

// Home is one household while the app runs: its database, and the worker that reads its photos.
type Home struct {
	ID     int
	St     *store.Store
	Worker Worker
	advice *advices
	// Two uploads at a time, before anything is read, so that one home cannot fill the memory.
	// shortcut: the places are for each home, so many homes at once could still do it. With more than about ten, share them.
	uploads chan struct{}
}

// Homes holds all of them, that of the one who runs the system first. Which home a request is for is decided by its login
// and nothing else, see identify.
type Homes struct {
	db    string
	start func(*store.Store) Worker

	mu   sync.RWMutex
	list []*Home
}

// OpenHomes opens every home that belongs to the database at db. start makes the worker of one, and is called again when a
// home is added. One that does not open stops the app: a new version must not go live without somebody's bottles.
func OpenHomes(db string, start func(*store.Store) Worker) (*Homes, error) {
	files, err := store.HomeFiles(db)
	if err != nil {
		return nil, err
	}
	var open []*store.Store
	for _, f := range files {
		st, err := store.Open(f.Path)
		if err != nil {
			for _, st := range open {
				st.Close()
			}
			return nil, err
		}
		open = append(open, st)
	}
	h := &Homes{db: db, start: start}
	for i, st := range open { // no worker starts before all of them are open
		h.add(files[i].ID, st)
	}
	return h, nil
}

func (h *Homes) add(id int, st *store.Store) {
	h.list = append(h.list, &Home{ID: id, St: st, Worker: h.start(st), advice: &advices{}, uploads: make(chan struct{}, 2)})
}

// Close closes the databases. The workers must have stopped.
func (h *Homes) Close() (err error) {
	for _, home := range h.all() {
		err = errors.Join(err, home.St.Close())
	}
	return err
}

func (h *Homes) all() []*Home {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return slices.Clone(h.list)
}

// Own is the store of the first home.
func (h *Homes) Own() *store.Store { return h.all()[0].St }

// SetOwner makes an address the owner of the first home, and so the one who runs the system.
func (h *Homes) SetOwner(email string) error {
	return h.free(email, 1, func() error {
		_, err := h.list[0].St.SetOwner(email)
		return err
	})
}

// member finds somebody in a home that is open. A closed home holds no address, so that a mistake can be made again.
func (h *Home) member(email string) (store.Person, error) {
	p, err := h.St.PersonByEmail(email)
	if err != nil {
		return p, err
	}
	if about, err := h.St.Home(); err != nil {
		return p, err
	} else if about.Paused {
		return p, store.ErrNotFound
	}
	return p, nil
}

// pause closes a home, or opens it again. It stays closed when somebody in it has come to another home in the meantime.
func (h *Homes) pause(id int, paused bool) error {
	homes := h.all()
	i := slices.IndexFunc(homes, func(o *Home) bool { return o.ID == id })
	if i < 1 { // the first one stays open: it is that of the person who does it
		return store.ErrNotFound
	}
	people, err := homes[i].St.People()
	if err != nil {
		return err
	}
	put := func() error { return homes[i].St.Pause(paused) }
	if paused {
		return put()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range people {
		if err := h.taken(p.Email, id); err != nil {
			return err
		}
	}
	if err := put(); err != nil {
		return err
	}
	homes[i].Worker.Wake() // for the photos that waited while it was closed
	return nil
}

// find returns the home that an address belongs to, and who it is there.
func (h *Homes) find(email string) (*Home, store.Person, error) {
	var failed error
	for _, home := range h.all() {
		p, err := home.member(email)
		if err == nil {
			return home, p, nil
		}
		if !errors.Is(err, store.ErrNotFound) { // trouble in one home is not the trouble of the others
			failed = errors.Join(failed, fmt.Errorf("home %d: %w", home.ID, err))
		}
	}
	return nil, store.Person{}, cmp.Or(failed, store.ErrNotFound)
}

// errTaken means that an address belongs to another home. An address is in one home only, so that a login never has to ask.
var errTaken = errors.New("web: the address belongs to another home")

// free holds the lock while an address that belongs to no other home is put in one.
func (h *Homes) free(email string, home int, put func() error) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := h.taken(email, home); err != nil {
		return err
	}
	return put()
}

func (h *Homes) taken(email string, home int) error {
	for _, other := range h.list {
		if other.ID == home {
			continue
		}
		if _, err := other.member(email); err == nil {
			return errTaken
		} else if !errors.Is(err, store.ErrNotFound) {
			return err
		}
	}
	return nil
}

// found makes a new home with one person in it.
func (h *Homes) found(name, person, email string) (id int, err error) {
	err = h.free(email, 0, func() error {
		file, st, err := store.NewHome(h.db, name, person, email)
		if err != nil {
			return err
		}
		id = file.ID
		h.add(id, st)
		return nil
	})
	return id, err
}

// lodging is a home on the page of the one who runs the system. It has no way in.
type lodging struct {
	ID int
	store.Summary
	Backup time.Time
}

// runs lets only the one who runs the system through: the owner of the first home. For anyone else the page does not exist.
func runs(h handler) handler {
	return func(s *server, w http.ResponseWriter, r *http.Request, id int64) error {
		if !s.runs() {
			return store.ErrNotFound
		}
		return h(s, w, r, id)
	}
}

func (s *server) runs() bool { return s.at == 1 && s.person.Admin }

func (s *server) lodgings(w http.ResponseWriter, r *http.Request, _ int64) error {
	v := view{Title: "Alle hjem", Class: "docked", Dock: "-", CallLimit: s.ModelLimit, Host: s.PublicHost}
	invited, _ := strconv.Atoi(r.URL.Query().Get("ny"))
	for _, h := range s.homes.all() {
		sum, err := h.St.Summary()
		if err != nil {
			return err
		}
		one := lodging{ID: h.ID, Summary: sum}
		if s.allBackups != "" {
			one.Backup = newestBackup(store.BackupDir(s.allBackups, h.ID))
		}
		if v.Homes = append(v.Homes, one); h.ID == invited && len(sum.People) > 0 {
			v.Invited = &sum.People[0]
		}
	}
	render(w, r, http.StatusOK, "homes", v)
	return nil
}

// refuse answers a form about a person or a home that cannot be saved.
func refuse(w http.ResponseWriter, r *http.Request, err error) error {
	message := "Det ble ikke lagret. Et navn på et hjem kan ha 24 tegn, et navn på en person 40, og e-postadressen må være skrevet riktig."
	if errors.Is(err, errTaken) {
		message = "Adressen kan ikke brukes her. En adresse hører til ett hjem."
	} else if !errors.Is(err, store.ErrInvalid) {
		return err
	}
	render(w, r, http.StatusBadRequest, "error", view{Title: "Feil", Status: http.StatusBadRequest, Message: message})
	return nil
}

func (s *server) addHome(w http.ResponseWriter, r *http.Request, _ int64) error {
	person := r.PostFormValue("name")
	id, err := s.homes.found(cmp.Or(strings.TrimSpace(r.PostFormValue("home")), "Hjemme"), person, r.PostFormValue("email"))
	if err != nil {
		return refuse(w, r, err)
	}
	return seeOther(w, r, "/hjem?ny="+strconv.Itoa(id))
}

func (s *server) pauseHome(w http.ResponseWriter, r *http.Request, id int64) error {
	if err := s.homes.pause(int(id), r.PostFormValue("steng") == "1"); err != nil {
		return refuse(w, r, err)
	}
	return seeOther(w, r, "/hjem")
}

func (s *server) nameHome(w http.ResponseWriter, r *http.Request, _ int64) error {
	if err := s.st.NameHome(r.PostFormValue("home")); err != nil {
		return refuse(w, r, err)
	}
	return seeOther(w, r, "/")
}

// The kinds of places that a new home can start with. More are made under Steder.
var beginnings = []struct{ Key, Place, Label, Text string }{
	{"skap", "Vinskapet", "Vinskap eller vinkjøler", "Med nummererte hyller"},
	{"kjol", "Kjøleskapet", "Kjøleskap", "Noen få hyller"},
	{"sted", "Boden", "Stativ, kasse eller bod", "Uten hyller, bare et sted"},
}

func (s *server) welcome(w http.ResponseWriter, r *http.Request, _ int64) error {
	if s.about.Ready {
		return seeOther(w, r, "/")
	}
	render(w, r, http.StatusOK, "welcome", view{Title: "Velkommen", Name: s.about.Name, CallLimit: s.ModelLimit})
	return nil
}

func (s *server) setUp(w http.ResponseWriter, r *http.Request, _ int64) error {
	i := slices.IndexFunc(beginnings, func(b struct{ Key, Place, Label, Text string }) bool { return b.Key == r.PostFormValue("slag") })
	shelves, err := strconv.Atoi(cmp.Or(strings.TrimSpace(r.PostFormValue("hyller")), "0"))
	if i < 0 || err != nil {
		return store.ErrInvalid
	}
	if beginnings[i].Key == "sted" {
		shelves = 0
	}
	if err := s.st.SetUp(beginnings[i].Place, shelves); err != nil {
		return err
	}
	return seeOther(w, r, "/")
}

// access finds the home and the person of a login.
func (s *server) access(ctx context.Context, token string) (*Home, store.Person, time.Time, error) {
	email, until, err := s.Login(ctx, token)
	if err != nil {
		return nil, store.Person{}, until, errNoAccess
	}
	home, person, err := s.homes.find(email)
	if errors.Is(err, store.ErrNotFound) {
		err = errNoAccess
	}
	return home, person, until, err
}
