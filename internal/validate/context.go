package validate

import (
	"example.com/trailsignal/internal/domain"
	"fmt"
	"strings"
)

type Actor string

const (
	ActorPatroller   Actor = "patroller"
	ActorCoordinator Actor = "coordinator"
	ActorCrew        Actor = "crew"
	ActorSupervisor  Actor = "supervisor"
)

func (a Actor) IsKnown() bool {
	return a == ActorPatroller || a == ActorCoordinator || a == ActorCrew || a == ActorSupervisor
}
func CheckActor(actor Actor, expected Actor) error {
	if !actor.IsKnown() {
		return fmt.Errorf("invalid actor %q", actor)
	}
	if actor != expected {
		return fmt.Errorf("actor %s cannot perform action for %s", actor, expected)
	}
	return nil
}
func CheckNote(note string, min int) error {
	note = strings.TrimSpace(note)
	if len(note) < min {
		return fmt.Errorf("note must contain at least %d characters", min)
	}
	return nil
}
func CheckTeam(team domain.Team) error {
	if strings.TrimSpace(team.ID) == "" || strings.TrimSpace(team.Name) == "" {
		return fmt.Errorf("team identity is incomplete")
	}
	if team.Capacity < 1 {
		return fmt.Errorf("team capacity must be positive")
	}
	return nil
}
func NormalizeActor(raw string) Actor { return Actor(strings.ToLower(strings.TrimSpace(raw))) }
