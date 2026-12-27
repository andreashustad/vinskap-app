package web

import (
	"errors"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"vinskap/store"
)

// lateBackup is counted from the start of the day of the newest copy. A copy is made once a day.
const lateBackup = 48 * time.Hour

// newestBackup returns the day of the newest daily copy. The name is used, not the time of the file.
func newestBackup(dir string) (newest time.Time) {
	files, _ := filepath.Glob(filepath.Join(dir, "vinskap-*.db")) // the only error is a bad pattern
	for _, f := range files {
		if day, err := time.ParseInLocation("vinskap-2006-01-02.db", filepath.Base(f), time.Local); err == nil && day.After(newest) {
			newest = day
		}
	}
	return newest
}

// fillBackup finds the newest daily copy, and tells if it is too old. The one who runs the system hears about the home whose
// copy is the oldest. A home that was made today has no copy yet.
func (s *server) fillBackup(v *view) error {
	if s.Backups == "" {
		return nil
	}
	v.Backup = newestBackup(s.Backups)
	if s.runs() {
		for _, h := range s.homes.all()[1:] {
			newest := newestBackup(store.BackupDir(s.allBackups, h.ID))
			if newest.IsZero() {
				sum, err := h.St.Summary()
				if err != nil {
					return err
				}
				newest = sum.Made
			}
			if newest.Before(v.Backup) {
				v.Backup = newest
			}
		}
	}
	v.Late = time.Since(v.Backup) > lateBackup
	return nil
}

func (s *server) admin(w http.ResponseWriter, r *http.Request, _ int64) error {
	v := view{Title: "Administrasjon", Class: "docked", Dock: "-", ModelOK: s.worker.CheckModel(r.Context()), Public: s.Public, CallLimit: s.ModelLimit, Name: s.about.Name, Runs: s.runs()}
	var err error
	if v.Calls, err = s.st.CallsToday(); err != nil {
		return err
	}
	if v.People, err = s.st.People(); err != nil {
		return err
	}
	if invited, err := number(r.URL.Query().Get("ny")); err == nil && s.Public {
		if i := slices.IndexFunc(v.People, func(p store.Person) bool { return p.ID == invited }); i >= 0 {
			v.Invited, v.Host = &v.People[i], s.PublicHost
		}
	}
	if v.Events, err = s.st.Events(5); err != nil {
		return err
	}
	if err := s.fillBackup(&v); err != nil {
		return err
	}
	render(w, r, http.StatusOK, "admin", v)
	return nil
}

func (s *server) savePerson(w http.ResponseWriter, r *http.Request, _ int64) error {
	name, email := r.PostFormValue("name"), r.PostFormValue("email")
	_, unknown := s.st.PersonByEmail(email)
	if err := s.homes.free(email, s.at, func() error { return s.st.SavePerson(name, email) }); err != nil {
		return refuse(w, r, err)
	}
	if unknown != nil { // and not somebody who only got another name
		if p, err := s.st.PersonByEmail(email); err == nil {
			return seeOther(w, r, "/admin?ny="+strconv.FormatInt(p.ID, 10))
		}
	}
	return seeOther(w, r, "/admin")
}

func (s *server) removePerson(w http.ResponseWriter, r *http.Request, id int64) error {
	if err := s.st.RemovePerson(id); err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	return seeOther(w, r, "/admin")
}
