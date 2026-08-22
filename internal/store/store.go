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
	return &Store{file: f, data: d}, nil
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

func (s *Store) ActiveAssignments(teamID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, item := range s.data.Observations {
		if item.Team == teamID && item.Status == domain.StatusAssigned {
			count++
		}
	}
	return count
}
