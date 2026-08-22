package domain

import (
	"sort"
	"strings"
	"time"
)

type TimeWindow struct {
	Start time.Time
	End   time.Time
}

func NewWindow(start, end time.Time) TimeWindow { return TimeWindow{Start: start, End: end} }
func (w TimeWindow) Valid() bool {
	return !w.Start.IsZero() && !w.End.IsZero() && !w.End.Before(w.Start)
}
func (w TimeWindow) Contains(value time.Time) bool {
	if !w.Valid() {
		return false
	}
	return !value.Before(w.Start) && !value.After(w.End)
}
func (w TimeWindow) Duration() time.Duration {
	if !w.Valid() {
		return 0
	}
	return w.End.Sub(w.Start)
}
func (w TimeWindow) Days() int {
	if !w.Valid() {
		return 0
	}
	return int(w.Duration()/(24*time.Hour)) + 1
}
func (w TimeWindow) String() string {
	if !w.Valid() {
		return "invalid window"
	}
	return w.Start.UTC().Format(time.RFC3339) + "/" + w.End.UTC().Format(time.RFC3339)
}
func SortByRecent(items []Observation) []Observation {
	out := append([]Observation(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out
}
func Locations(items []Observation) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		key := strings.TrimSpace(item.Location)
		if key != "" && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}
func InWindow(item Observation, w TimeWindow) bool { return w.Contains(item.CreatedAt) }
