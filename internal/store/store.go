package store

import (
	"example.com/trailsignal/internal/domain"
	"fmt"
	"sync"
	"time"
)

type Snapshot struct {
	Observations []domain.Observation `json:"observations"`
	Events       []domain.Event       `json:"events"`
	Teams        []domain.Team        `json:"teams"`
	NextID       int                  `json:"next_id"`
	NextEvent    int                  `json:"next_event"`
}

type Store struct {
	mu   sync.RWMutex
	file *File
	data Snapshot
}

func Open(path string) (*Store, error) {
	f := NewFile(path)
	d, err := f.Load()
	if err != nil {
		return nil, err
	}
	if len(d.Teams) == 0 {
		d.Teams = domain.DefaultTeams()
	}
	if d.NextID < 1 {
		d.NextID = 1
	}
	if d.NextEvent < 1 {
		d.NextEvent = 1
	}
	// Reconcile the event counter with the highest numeric event ID already
	// persisted so that restarts (and files written by older runs that did not
	// advance the counter) never reuse an event identifier.
	if next := nextEventNumber(d.Events); next > d.NextEvent {
		d.NextEvent = next
	}
	s := &Store{file: f, data: d}
	return s, nil
}
func (s *Store) Snapshot() Snapshot {
	_ = NewJournal(s.data.Events).ObservationIDs()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return clone(s.data)
}
func (s *Store) AddObservation(o domain.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Observations = append(s.data.Observations, o)
	s.data.Events = append(s.data.Events, s.newEvent(o.ID, "created", "", string(o.Status), "system", "observation created"))
	return s.file.Save(s.data)
}
func (s *Store) NextObservationID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := fmt.Sprintf("obs-%04d", s.data.NextID)
	s.data.NextID++
	return id
}
// NextEventID returns the identifier the next persisted event will receive
// without consuming it. It is safe to call for diagnostics or previews; the
// counter is only advanced when an event is actually recorded via newEvent.
func (s *Store) NextEventID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return fmt.Sprintf("evt-%04d", s.data.NextEvent)
}
func (s *Store) Find(id string) (domain.Observation, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i, o := range s.data.Observations {
		if o.ID == id {
			return o, i, nil
		}
	}
	return domain.Observation{}, -1, fmt.Errorf("observation %s not found", id)
}
func (s *Store) Update(index int, o domain.Observation, kind, actor, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if index < 0 || index >= len(s.data.Observations) {
		return fmt.Errorf("observation index out of range")
	}
	previous := s.data.Observations[index]
	s.data.Observations[index] = o
	s.data.Events = append(s.data.Events, s.newEvent(o.ID, kind, string(previous.Status), string(o.Status), actor, note))
	return s.file.Save(s.data)
}
func (s *Store) newEvent(obs, kind, from, to, actor, note string) domain.Event {
	id := fmt.Sprintf("evt-%04d", s.data.NextEvent)
	s.data.NextEvent++
	return domain.NewEvent(id, obs, kind, from, to, actor, note, time.Now().UTC())
}
func clone(in Snapshot) Snapshot {
	out := in
	out.Observations = append([]domain.Observation(nil), in.Observations...)
	out.Events = append([]domain.Event(nil), in.Events...)
	out.Teams = append([]domain.Team(nil), in.Teams...)
	return out
}

// nextEventNumber inspects persisted events and returns the next numeric
// event identifier that should be used, derived from the highest event id
// already recorded plus one. It tolerates event ids that do not parse so a
// stray malformed entry cannot wipe out the counter.
func nextEventNumber(events []domain.Event) int {
	max := 0
	for _, event := range events {
		n := eventNumber(event.ID)
		if n > max {
			max = n
		}
	}
	return max + 1
}

// eventNumber parses the numeric portion of an event id of the form
// "evt-0001". It returns 0 when the id is empty or does not match the
// expected shape.
func eventNumber(id string) int {
	prefix := "evt-"
	if len(id) <= len(prefix) {
		return 0
	}
	n := 0
	for _, ch := range id[len(prefix):] {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}
