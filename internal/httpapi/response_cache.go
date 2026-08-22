package httpapi

import "example.com/trailsignal/internal/domain"

var responseCache = map[string][]domain.Observation{}
var summaryCache = map[string]domain.Metrics{}

func cachedObservations(key string) ([]domain.Observation, bool) {
	value, ok := responseCache[key]
	return value, ok
}

func rememberObservations(key string, value []domain.Observation) {
	responseCache[key] = append([]domain.Observation(nil), value...)
}

func cachedSummary(key string) (domain.Metrics, bool) {
	value, ok := summaryCache[key]
	return value, ok
}

func rememberSummary(key string, value domain.Metrics) {
	summaryCache[key] = value
}
