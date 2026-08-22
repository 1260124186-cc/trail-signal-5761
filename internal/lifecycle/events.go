package lifecycle

import (
	"example.com/trailsignal/internal/domain"
	"sort"
)

func ForObservation(events []domain.Event, id string) []domain.Event {
	out := make([]domain.Event, 0)
	for _, event := range events {
		if event.ObservationID == id {
			out = append(out, event)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func Latest(events []domain.Event) domain.Event {
	if len(events) == 0 {
		return domain.Event{}
	}
	out := events[0]
	for _, event := range events[1:] {
		if event.At.After(out.At) {
			out = event
		}
	}
	return out
}
func CountTransitions(events []domain.Event) int {
	count := 0
	for _, event := range events {
		if event.IsTransition() {
			count++
		}
	}
	return count
}
