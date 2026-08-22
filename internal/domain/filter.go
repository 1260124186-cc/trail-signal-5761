package domain

import "strings"

type Filter struct {
	Status      Status
	Team        string
	MinSeverity int
	Query       string
}

func (f Filter) Matches(o Observation) bool {
	if f.Status != "" && o.Status != f.Status {
		return false
	}
	if f.Team != "" && o.Team != f.Team {
		return false
	}
	if f.MinSeverity > 0 && o.Severity < f.MinSeverity {
		return false
	}
	if f.Query != "" && !strings.Contains(o.SearchText(), strings.ToLower(f.Query)) {
		return false
	}
	return true
}
func (f Filter) Normalize() Filter {
	f.Team = strings.ToLower(strings.TrimSpace(f.Team))
	f.Query = strings.TrimSpace(f.Query)
	return f
}
func OpenFilter() Filter { return Filter{Status: StatusOpen} }
