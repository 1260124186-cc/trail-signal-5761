package store

// ResetEventSequence ensures the local event counter continues from the
// correct position after a fresh app open. Rather than always starting over
// at 1 (which caused duplicate event ids across command invocations), it
// reconciles the counter with the events already persisted to disk so each
// new state transition receives a unique, monotonically increasing id.
func (s *Store) ResetEventSequence() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconcileEventSequenceLocked()
}

func (s *Store) reconcileEventSequenceLocked() {
	if next := nextEventNumber(s.data.Events); next > s.data.NextEvent {
		s.data.NextEvent = next
	}
	if s.data.NextEvent < 1 {
		s.data.NextEvent = 1
	}
}
