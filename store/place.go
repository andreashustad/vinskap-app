package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrOccupied means that a place or a shelf cannot go, because of what stands there, or because no other place has wine.
var ErrOccupied = errors.New("store: there are bottles there")

const (
	maxShelves   = 40
	maxShelfName = 14 // it stands on a small button
)

// Shelf is where a bottle of wine stands. A place without shelves has one with N 0, which is the place itself.
type Shelf struct {
	ID    int // stored with the bottles: it never gets another meaning
	N     int // from the top
	Own   string
	Name  string // the whole name: "Hylle 4", or "Kjøleskapet 4" when more than one place has shelves
	Label string // the short one for a button
	Count int
	gone  bool
}

// Place is a cabinet, a fridge or a room where bottles stand.
type Place struct {
	ID          int64
	Name        string
	Wine, Other bool // what stands there
	Shelves     []Shelf
	Drinks      int  // bottles that are not wine, without the empty ones
	Only        bool // the last place for wine, which stays
	gone        bool
}

// Numbered is how many shelves the place has. 0 is a place without shelves.
func (p Place) Numbered() (n int) {
	for _, shelf := range p.Shelves {
		if shelf.N > 0 {
			n++
		}
	}
	return n
}

// Wines is how many bottles of wine stand there.
func (p Place) Wines() (n int) {
	for _, shelf := range p.Shelves {
		n += shelf.Count
	}
	return n
}

// Bottles is everything that stands there.
func (p Place) Bottles() int { return p.Wines() + p.Drinks }

// allPlaces loads the places and shelves in use, and those that are hidden: the history names them too.
func allPlaces(q queryer) ([]Place, error) {
	rows, err := q.Query(`SELECT p.id, p.name, p.wine, p.other, p.gone, s.id, s.n, s.name, s.gone
		FROM place p JOIN shelf s ON s.place_id = p.id ORDER BY p.id, s.n`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Place
	for rows.Next() {
		var (
			p Place
			s Shelf
		)
		if err := rows.Scan(&p.ID, &p.Name, &p.Wine, &p.Other, &p.gone, &s.ID, &s.N, &s.Own, &s.gone); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].ID != p.ID {
			out = append(out, p)
		}
		last := &out[len(out)-1]
		last.Shelves = append(last.Shelves, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	shelved := 0
	for _, p := range out {
		if !p.gone && p.Wine && slices.ContainsFunc(p.Shelves, func(s Shelf) bool { return s.N > 0 && !s.gone }) {
			shelved++
		}
	}
	for _, p := range out {
		for i := range p.Shelves {
			p.Shelves[i].name(p, shelved > 1 || p.gone)
		}
	}
	return out, nil
}

func (s *Shelf) name(p Place, long bool) {
	n := strconv.Itoa(s.N)
	switch {
	case s.N == 0:
		s.Name, s.Label = p.Name, p.Name
	case s.Own != "" && long:
		s.Name, s.Label = p.Name+", "+s.Own, s.Own
	case s.Own != "":
		s.Name, s.Label = s.Own, s.Own
	case long:
		s.Name, s.Label = p.Name+" "+n, n
	default:
		s.Name, s.Label = "Hylle "+n, n
	}
}

// shelfNames is the name of every shelf, the hidden ones included.
func shelfNames(q queryer) (map[int]string, error) {
	places, err := allPlaces(q)
	names := map[int]string{}
	for _, p := range places {
		for _, s := range p.Shelves {
			names[s.ID] = s.Name
		}
	}
	return names, err
}

// Places lists the places in use with their shelves and what stands there, the oldest first.
func (s *Store) Places() ([]Place, error) {
	return places(s.db)
}

func places(q queryer) ([]Place, error) {
	all, err := allPlaces(q)
	if err != nil {
		return nil, err
	}
	wines, err := counts(q, `SELECT shelf, count(*) FROM bottle WHERE in_cabinet = 1 GROUP BY shelf`)
	if err != nil {
		return nil, err
	}
	drinks, err := counts(q, `SELECT place_id, count(*) FROM drink WHERE level > 0 AND NOT `+off+` GROUP BY place_id`)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(p Place) bool { return p.gone })
	forWine := 0
	for _, p := range all {
		if p.Wine {
			forWine++
		}
	}
	for i := range all {
		p := &all[i]
		p.Drinks, p.Only = drinks[p.ID], p.Wine && forWine == 1
		p.Shelves = slices.DeleteFunc(p.Shelves, func(s Shelf) bool { return s.gone })
		for j := range p.Shelves {
			p.Shelves[j].Count = wines[int64(p.Shelves[j].ID)]
		}
		// A place that got shelves later keeps what stood there without one, until it has been moved.
		shelved := p.Numbered() > 0
		p.Shelves = slices.DeleteFunc(p.Shelves, func(s Shelf) bool { return s.N == 0 && s.Count == 0 && shelved })
	}
	return all, nil
}

func counts(q queryer, query string) (map[int64]int, error) {
	rows, err := q.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var (
			id int64
			n  int
		)
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// LastPlace is where the newest bottle of wine was put, or 0.
func (s *Store) LastPlace() (id int64, err error) {
	err = s.db.QueryRow(`SELECT s.place_id FROM event e JOIN bottle b ON b.id = e.bottle_id JOIN shelf s ON s.id = b.shelf
		WHERE e.kind = 'in' ORDER BY e.id DESC LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// usable checks that a bottle of wine can be put on a shelf.
func usable(q queryer, shelf int) error {
	var found bool
	err := q.QueryRow(`SELECT EXISTS (SELECT 1 FROM shelf s JOIN place p ON p.id = s.place_id
		WHERE s.id = ? AND s.gone = 0 AND p.gone = 0 AND p.wine = 1)`, shelf).Scan(&found)
	if err == nil && !found {
		err = fmt.Errorf("%w: shelf %d", ErrInvalid, shelf)
	}
	return err
}

// bringBack shows the shelf of a bottle again, if it was removed while the bottle was out.
func bringBack(tx *sql.Tx, bottle int64) error {
	_, err := tx.Exec(`UPDATE shelf SET gone = 0 WHERE id = (SELECT shelf FROM bottle WHERE id = ?)`, bottle)
	if err != nil {
		return err
	}
	var place int64
	if err := tx.QueryRow(`SELECT s.place_id FROM bottle b JOIN shelf s ON s.id = b.shelf WHERE b.id = ?`, bottle).Scan(&place); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE place SET wine = 1 WHERE id = ?`, place); err != nil {
		return err
	}
	return showPlace(tx, place)
}

// showPlace takes a removed place back. When another one has got its name in the meantime, it is called "Kjøleskapet 2".
func showPlace(tx *sql.Tx, id int64) error {
	all, err := allPlaces(tx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(p Place) bool { return p.ID == id })
	if i < 0 || !all[i].gone {
		return nil
	}
	name := all[i].Name
	for n := 2; slices.ContainsFunc(all, func(p Place) bool { return !p.gone && strings.EqualFold(p.Name, name) }); n++ {
		name = all[i].Name + " " + strconv.Itoa(n)
	}
	_, err = tx.Exec(`UPDATE place SET gone = 0, name = ? WHERE id = ?`, name, id)
	return err
}

// SavePlace changes a place, or makes a new one when p.ID is 0. shelves is how many it is to have, 0 for none. The new names
// of shelves are in p.Shelves, by ID. Shelves are added and removed at the bottom, and only empty ones can go.
func (s *Store) SavePlace(p Place, shelves int) (id int64, err error) {
	p.Name = clean(p.Name)
	if !validPlace(p.Name) || !p.Wine && !p.Other || shelves < 0 || shelves > maxShelves {
		return 0, fmt.Errorf("%w: place", ErrInvalid)
	}
	return s.tx(func(tx *sql.Tx) (int64, error) {
		all, err := places(tx)
		if err != nil {
			return 0, err
		}
		if slices.ContainsFunc(all, func(o Place) bool { return o.ID != p.ID && strings.EqualFold(o.Name, p.Name) }) {
			return 0, fmt.Errorf("%w: the name of the place is taken", ErrInvalid)
		}
		if p.ID == 0 {
			if p.ID, err = newPlace(tx, p.Name, p.Wine, p.Other); err != nil {
				return 0, err
			}
			return p.ID, setShelves(tx, Place{ID: p.ID}, shelves)
		}
		i := slices.IndexFunc(all, func(o Place) bool { return o.ID == p.ID })
		if i < 0 {
			return 0, fmt.Errorf("%w: place %d", ErrNotFound, p.ID)
		}
		old := all[i]
		if !p.Wine && (old.Wines() > 0 || old.Only) || !p.Other && old.Drinks > 0 {
			return 0, ErrOccupied
		}
		if _, err := tx.Exec(`UPDATE place SET name = ?, wine = ?, other = ? WHERE id = ?`, p.Name, p.Wine, p.Other, p.ID); err != nil {
			return 0, err
		}
		for _, shelf := range p.Shelves {
			own := clean(shelf.Own)
			if utf8.RuneCountInString(own) > maxShelfName {
				return 0, fmt.Errorf("%w: the name of a shelf", ErrInvalid)
			}
			if _, err := tx.Exec(`UPDATE shelf SET name = ? WHERE id = ? AND place_id = ? AND n > 0`, own, shelf.ID, p.ID); err != nil {
				return 0, err
			}
		}
		return p.ID, setShelves(tx, old, shelves)
	})
}

func validPlace(name string) bool {
	return name != "" && utf8.RuneCountInString(name) <= maxName
}

func newPlace(tx *sql.Tx, name string, wine, other bool) (int64, error) {
	res, err := tx.Exec(`INSERT INTO place (name, wine, other) VALUES (?, ?, ?)`, name, wine, other)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, showShelf(tx, id, 0)
}

// showShelf adds a shelf, or takes back the one that had the number before.
func showShelf(tx *sql.Tx, place int64, n int) error {
	_, err := tx.Exec(`INSERT INTO shelf (place_id, n) VALUES (?, ?) ON CONFLICT (place_id, n) DO UPDATE SET gone = 0`, place, n)
	return err
}

// setShelves gives a place the wanted number of shelves.
func setShelves(tx *sql.Tx, old Place, want int) error {
	have := old.Numbered()
	for n := 1; have < want; n++ { // the lowest free numbers
		if !slices.ContainsFunc(old.Shelves, func(s Shelf) bool { return s.N == n }) {
			if err := showShelf(tx, old.ID, n); err != nil {
				return err
			}
			have++
		}
	}
	for i := len(old.Shelves) - 1; have > want; i-- { // from the bottom
		if old.Shelves[i].Count > 0 {
			return ErrOccupied
		}
		if _, err := tx.Exec(`UPDATE shelf SET gone = 1 WHERE id = ?`, old.Shelves[i].ID); err != nil {
			return err
		}
		have--
	}
	if want == 0 {
		return showShelf(tx, old.ID, 0)
	}
	return nil
}

// RemovePlace hides an empty place. It is not deleted: the history still names it, and undo can bring it back.
func (s *Store) RemovePlace(id int64) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		all, err := places(tx)
		if err != nil {
			return 0, err
		}
		i := slices.IndexFunc(all, func(p Place) bool { return p.ID == id })
		if i < 0 {
			return 0, fmt.Errorf("%w: place %d", ErrNotFound, id)
		}
		if all[i].Wines() > 0 || all[i].Drinks > 0 || all[i].Only {
			return 0, ErrOccupied
		}
		_, err = tx.Exec(`UPDATE place SET gone = 1 WHERE id = ?`, id)
		return 0, err
	})
	return err
}

// placeForDrink finds the place with a name, and makes it when there is none.
func placeForDrink(tx *sql.Tx, name string) (int64, error) {
	name = clean(name)
	if !validPlace(name) {
		return 0, fmt.Errorf("%w: place", ErrInvalid)
	}
	all, err := places(tx)
	if err != nil {
		return 0, err
	}
	// "barskapet" is the Barskapet that is there already.
	i := slices.IndexFunc(all, func(p Place) bool { return strings.EqualFold(p.Name, name) })
	if i < 0 {
		return newPlace(tx, name, false, true)
	}
	_, err = tx.Exec(`UPDATE place SET other = 1 WHERE id = ?`, all[i].ID)
	return all[i].ID, err
}
