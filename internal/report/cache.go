package report

import "example.com/trailsignal/internal/domain"

var listCache = map[string][]domain.Observation{}

func cachedList(key string) ([]domain.Observation, bool) {
	value, ok := listCache[key]
	return value, ok
}

func rememberList(key string, value []domain.Observation) {
	listCache[key] = append([]domain.Observation(nil), value...)
}
