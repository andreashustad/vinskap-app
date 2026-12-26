package store

import (
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Person is someone who may use the app from the internet. The login itself is not here: Cloudflare Access proves the
// address, see package access. A person is never deleted, because the history points at people.
type Person struct {
	ID    int64
	Name  string
	Email string
	Admin bool // the owner of the home. Cannot be removed on a page. In the first home, it is the one on the command line
}

const maxName = 40

// As returns the same store, where every photo and event is written in the name of a person. 0 is nobody in particular.
func (s *Store) As(person int64) *Store {
	c := *s
	c.actor = person
	return &c
}

// email checks an address and returns it in the form that is stored and compared. Only plain letters: some others look
// like them, and turn into them in lower case, so that a stranger's address would become that of someone with access.
func email(address string) (string, error) {
	address = strings.TrimSpace(address)
	if strings.ContainsFunc(address, func(r rune) bool { return r > unicode.MaxASCII }) {
		return "", fmt.Errorf("%w: email", ErrInvalid)
	}
	address = strings.ToLower(address)
	a, err := mail.ParseAddress(address)
	if err != nil || a.Address != address || len(address) > 254 {
		return "", fmt.Errorf("%w: email", ErrInvalid)
	}
	return address, nil
}

// People lists those who have access, the owner first.
func (s *Store) People() ([]Person, error) {
	rows, err := s.db.Query(`SELECT id, name, email, admin FROM person WHERE active = 1 ORDER BY admin DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name, &p.Email, &p.Admin); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// PersonByEmail finds someone who has access now. Anyone else is ErrNotFound.
func (s *Store) PersonByEmail(address string) (p Person, err error) {
	address, err = email(address)
	if err != nil {
		return p, ErrNotFound
	}
	err = s.db.QueryRow(`SELECT id, name, email, admin FROM person WHERE email = ? AND active = 1`, address).Scan(&p.ID, &p.Name, &p.Email, &p.Admin)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("%w: person", ErrNotFound)
	}
	return p, err
}

// SavePerson gives an address access under a name. An address that is known gets the new name, and its access back.
func (s *Store) SavePerson(name, address string) error {
	name = clean(name)
	if name == "" || utf8.RuneCountInString(name) > maxName {
		return fmt.Errorf("%w: name", ErrInvalid)
	}
	address, err := email(address)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO person (name, email, admin, active, created_at) VALUES (?, ?, 0, 1, ?)
		ON CONFLICT (email) DO UPDATE SET name = excluded.name, active = 1`, name, address, s.now().UnixMilli())
	return err
}

// RemovePerson takes away the access at once. It does not apply to the owner.
func (s *Store) RemovePerson(id int64) error {
	_, err := s.tx(func(tx *sql.Tx) (int64, error) {
		return 0, change(tx, "person", id, `UPDATE person SET active = 0 WHERE id = ? AND active = 1 AND admin = 0`, id)
	})
	return err
}

// SetOwner makes one address the owner, and nobody else. An earlier owner keeps the access until it is taken away. The name can be changed on the admin page.
func (s *Store) SetOwner(address string) (Person, error) {
	address, err := email(address)
	if err != nil {
		return Person{}, err
	}
	name, _, _ := strings.Cut(address, "@")
	if _, err := s.tx(func(tx *sql.Tx) (int64, error) {
		if _, err := tx.Exec(`UPDATE person SET admin = 0 WHERE email <> ?`, address); err != nil {
			return 0, err
		}
		_, err := tx.Exec(`INSERT INTO person (name, email, admin, active, created_at) VALUES (?, ?, 1, 1, ?)
			ON CONFLICT (email) DO UPDATE SET admin = 1, active = 1`, name, address, s.now().UnixMilli())
		return 0, err
	}); err != nil {
		return Person{}, err
	}
	return s.PersonByEmail(address)
}
