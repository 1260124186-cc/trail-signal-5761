package triage

import (
	"example.com/trailsignal/internal/domain"
	"sort"
)

type Queue struct{ Items []domain.Observation }

func NewQueue(items []domain.Observation) Queue {
	return Queue{Items: append([]domain.Observation(nil), items...)}
}
func (q Queue) Pending() []domain.Observation {
	out := []domain.Observation{}
	for _, item := range q.Items {
		if item.Status != domain.StatusClosed {
			out = append(out, item)
		}
	}
	return out
}
func (q Queue) HighestRisk() domain.Observation {
	pending := q.Pending()
	if len(pending) == 0 {
		return domain.Observation{}
	}
	sort.SliceStable(pending, func(i, j int) bool {
		if pending[i].Severity != pending[j].Severity {
			return pending[i].Severity > pending[j].Severity
		}
		return pending[i].CreatedAt.Before(pending[j].CreatedAt)
	})
	return pending[0]
}
func (q Queue) CountByStatus(status domain.Status) int {
	count := 0
	for _, item := range q.Items {
		if item.Status == status {
			count++
		}
	}
	return count
}
func (q Queue) Locations() []string { return domain.Locations(q.Items) }
func (q Queue) HasPending() bool    { return len(q.Pending()) > 0 }
