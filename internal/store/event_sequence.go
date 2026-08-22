package store

// ResetEventSequence restarts the local event counter for a freshly opened app.
// It is called by the command bootstrap so a new operator session starts from
// the beginning of the local event range.
func (s *Store) ResetEventSequence() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.NextEvent = 1
}
