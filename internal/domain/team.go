package domain

import "strings"

type Team struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Zone     string `json:"zone"`
	Capacity int    `json:"capacity"`
	Active   bool   `json:"active"`
}

func DefaultTeams() []Team {
	return []Team{{ID: "ridge", Name: "Ridge Crew", Zone: "north", Capacity: 8, Active: true}, {ID: "valley", Name: "Valley Crew", Zone: "south", Capacity: 8, Active: true}, {ID: "visitor-center", Name: "Visitor Center Crew", Zone: "central", Capacity: 5, Active: true}}
}
func FindTeam(teams []Team, id string) (Team, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, t := range teams {
		if t.ID == id && t.Active {
			return t, true
		}
	}
	return Team{}, false
}
func (t Team) MatchesLocation(location string) bool {
	l := strings.ToLower(location)
	return strings.Contains(l, t.Zone) || t.ID == "visitor-center"
}
