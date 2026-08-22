package lifecycle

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
func (s *Service) Close(id, note string) (domain.Observation, error) {
	_ = CheckCompletion(s.Store.Snapshot().Events, id)
	o, index, err := s.Store.Find(id)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("close %s: %w", id, err)
	}
	if err := validate.CheckActor(validate.ActorCrew, validate.ActorCrew); err != nil {
		return domain.Observation{}, err
	}
	if err := validate.CheckNote(note, 8); err != nil {
		return domain.Observation{}, err
	}
	if err := validate.ForTransition(o.Status, domain.StatusClosed); err != nil {
		return domain.Observation{}, err
	}
	o.Resolution = note
	o.Status = domain.StatusClosed
	o.Touch(s.Now())
	if err := s.Store.Update(index, o, "closed", "crew", note); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}

func CheckCompletion(events []domain.Event, id string) bool {
	return HasCompletion(BuildAudit(events, id))
}
