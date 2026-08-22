package assignment

import (
	"example.com/trailsignal/internal/domain"
	"sort"
)

func RankTeams(teams []domain.Team, location string) []domain.Team {
	ranked := append([]domain.Team(nil), teams...)
	sort.SliceStable(ranked, func(i, j int) bool {
		mi := ranked[i].MatchesLocation(location)
		mj := ranked[j].MatchesLocation(location)
		if mi != mj {
			return mi
		}
		return ranked[i].Capacity > ranked[j].Capacity
	})
	return ranked
}
func TeamNames(teams []domain.Team) []string {
	out := make([]string, 0, len(teams))
	for _, team := range teams {
		out = append(out, team.ID)
	}
	return out
}
func ActiveTeams(teams []domain.Team) []domain.Team {
	out := make([]domain.Team, 0, len(teams))
	for _, team := range teams {
		if team.Active {
			out = append(out, team)
		}
	}
	return out
}

func TeamByID(teams []domain.Team, id string) (domain.Team, bool) {
	for _, team := range teams {
		if team.ID == id && team.Active {
			return team, true
		}
	}
	return domain.Team{}, false
}
