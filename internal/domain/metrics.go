package domain

import "sort"

type Metrics struct {
	Total      int
	ByStatus   map[Status]int
	ByPriority map[Priority]int
	ByTeam     map[string]int
	HighRisk   []string
}

func BuildMetrics(items []Observation) Metrics {
	m := Metrics{ByStatus: map[Status]int{}, ByPriority: map[Priority]int{}, ByTeam: map[string]int{}}
	for _, o := range items {
		m.Total++
		m.ByStatus[o.Status]++
		m.ByPriority[PriorityFor(o.Priority)]++
		if o.Team != "" {
			m.ByTeam[o.Team]++
		}
		if o.Severity >= 4 {
			m.HighRisk = append(m.HighRisk, o.ID)
		}
	}
	sort.Strings(m.HighRisk)
	return m
}
func (m Metrics) CompletionRate() float64 {
	if m.Total == 0 {
		return 0
	}
	return float64(m.ByStatus[StatusClosed]) * 100 / float64(m.Total)
}
func (m Metrics) OpenCount() int {
	return m.ByStatus[StatusOpen] + m.ByStatus[StatusTriaged] + m.ByStatus[StatusAssigned]
}
