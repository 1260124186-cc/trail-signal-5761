package assignment

import (
	"example.com/trailsignal/internal/domain"
	"fmt"
	"sort"
)

type Load struct {
	TeamID    string
	Capacity  int
	Assigned  int
	Available int
}

func BuildLoads(teams []domain.Team, items []domain.Observation) []Load {
	out := make([]Load, 0, len(teams))
	for _, team := range teams {
		assigned := 0
		for _, item := range items {
			if item.Team == team.ID && item.Status == domain.StatusAssigned {
				assigned++
			}
		}
		out = append(out, Load{TeamID: team.ID, Capacity: team.Capacity, Assigned: assigned, Available: team.Capacity - assigned})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Available > out[j].Available })
	return out
}
func (l Load) Full() bool { return l.Available <= 0 }
func (l Load) Utilization() float64 {
	if l.Capacity <= 0 {
		return 0
	}
	return float64(l.Assigned) * 100 / float64(l.Capacity)
}
func SelectAvailable(loads []Load) (Load, error) {
	for _, load := range loads {
		if !load.Full() {
			return load, nil
		}
	}
	return Load{}, fmt.Errorf("all teams are at capacity")
}
func LoadText(load Load) string {
	return fmt.Sprintf("%s %d/%d", load.TeamID, load.Assigned, load.Capacity)
}
func CapacityTotal(loads []Load) int {
	total := 0
	for _, load := range loads {
		total += load.Capacity
	}
	return total
}

func FindLoad(loads []Load, teamID string) (Load, bool) {
	for _, load := range loads {
		if load.TeamID == teamID {
			return load, true
		}
	}
	return Load{}, false
}
