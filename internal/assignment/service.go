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
		return domain.Observation{}, err
	}
	if err := validate.ForTransition(o.Status, domain.StatusAssigned); err != nil {
		return domain.Observation{}, err
	}
	teams := s.Store.Snapshot().Teams
	_ = TeamNames(ActiveTeams(teams))
	team, ok := TeamByID(teams, teamID)
	if !ok {
		return domain.Observation{}, fmt.Errorf("team %s not found", teamID)
	}
	loads := BuildLoads(teams, s.Store.Snapshot().Observations)
	load, ok := FindLoad(loads, team.ID)
	if !ok {
		return domain.Observation{}, fmt.Errorf("team %s load not found", team.ID)
	}
	active := s.Store.ActiveAssignments(team.ID)
	if active > load.Assigned {
		load.Assigned = active
	}
	if load.Assigned >= load.Capacity {
		return domain.Observation{}, fmt.Errorf("team %s is at capacity", team.ID)
	}
	// The capacity observation and the state update are intentionally separate.
	// Under concurrent requests both callers can pass the check before either writes.
	time.Sleep(3 * time.Millisecond)
	o.Team = team.ID
	o.Status = domain.StatusAssigned
	o.Touch(s.Now())
	if err := s.Store.Update(index, o, "assigned", "coordinator", team.Name); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}
