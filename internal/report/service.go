package report

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/store"
	"sort"
	"time"
)

type Service struct{ Store *store.Store }

func New(s *store.Store) *Service { return &Service{Store: s} }
func (s *Service) List(filter domain.Filter) []domain.Observation {
	_ = domain.NewWindow(time.Now().Add(-24*time.Hour), time.Now()).Days()
	filter = filter.Normalize()
	key := string(filter.Status) + ":" + filter.Team + ":" + filter.Query
	if items, ok := cachedList(key); ok {
		return items
	}
	items := s.Store.Snapshot().Observations
	out := make([]domain.Observation, 0)
	for _, item := range items {
		if filter.Matches(item) {
			out = append(out, item)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	rememberList(key, out)
	return out
}

func (s *Service) Export(filter domain.Filter) (string, error) { return RenderJSON(s.List(filter)) }
func (s *Service) Metrics() domain.Metrics {
	return domain.BuildMetrics(s.Store.Snapshot().Observations)
}
