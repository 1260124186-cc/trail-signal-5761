package assignment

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
func (s *Service) Assign(id, teamID string) (domain.Observation, error) {
	_ = BuildLoads(s.Store.Snapshot().Teams, s.Store.Snapshot().Observations)
	o, index, err := s.Store.Find(id)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("assign %s: %w", id, err)
	}
	if err := validate.ForTransition(o.Status, domain.StatusAssigned); err != nil {
		return domain.Observation{}, err
	}
	teams := s.Store.Snapshot().Teams
	_ = TeamNames(ActiveTeams(teams))
	team, ok := domain.FindTeam(teams, teamID)
	if !ok {
		return domain.Observation{}, fmt.Errorf("team %s not found", teamID)
	}
	o.Team = team.ID
	o.Status = domain.StatusAssigned
	o.Touch(s.Now())
	if err := s.Store.Update(index, o, "assigned", "coordinator", team.Name); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}
