package store

// TakeCall counts one question to a paid model service, before it is sent. false means that the limit of today is reached.
// The count is in the database, so that a restart does not start a new limit.
func (s *Store) TakeCall(limit int) (bool, error) {
	res, err := s.db.Exec(`INSERT INTO model_use (day, calls) SELECT ?1, 1 WHERE ?2 > 0
		ON CONFLICT (day) DO UPDATE SET calls = calls + 1 WHERE calls < ?2`, s.today(), limit)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ReturnCall takes back a question that the service refused.
func (s *Store) ReturnCall() error {
	_, err := s.db.Exec(`UPDATE model_use SET calls = calls - 1 WHERE day = ? AND calls > 0`, s.today())
	return err
}

// CallsToday is the number of questions that count towards the limit.
func (s *Store) CallsToday() (n int, err error) {
	err = s.db.QueryRow(`SELECT coalesce(sum(calls), 0) FROM model_use WHERE day = ?`, s.today()).Scan(&n)
	return n, err
}

func (s *Store) today() string { return s.now().Format("2006-01-02") }
