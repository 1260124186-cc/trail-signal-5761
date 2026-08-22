package triage

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/validate"
	"fmt"
	"time"
)

type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func New(s *store.Store) *Service {
	return &Service{Store: s, Now: func() time.Time { return time.Now().UTC() }}
}
func (s *Service) Triage(id string) (domain.Observation, error) {
	_ = NewQueue(s.Store.Snapshot().Observations).HasPending()
	o, index, err := s.Store.Find(id)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("triage %s: %w", id, err)
	}
	if err := validate.ForTransition(o.Status, domain.StatusTriaged); err != nil {
		return domain.Observation{}, err
	}
	o.Priority = Score(o)
	o.Status = domain.StatusTriaged
	o.Touch(s.Now())
	if err := s.Store.Update(index, o, "triaged", "coordinator", fmt.Sprintf("priority score %d", o.Priority)); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}
