package store

import (
	"example.com/trailsignal/internal/domain"
	"sort"
	"strings"
)

type Journal struct{ Events []domain.Event }

func NewJournal(events []domain.Event) Journal {
	return Journal{Events: append([]domain.Event(nil), events...)}
}
func (j Journal) For(id string) []domain.Event {
	out := []domain.Event{}
	for _, event := range j.Events {
		if event.ObservationID == id {
			out = append(out, event)
		}
	}
	sort.SliceStable(out, func(i, k int) bool { return out[i].At.Before(out[k].At) })
	return out
}
func (j Journal) Kinds(id string) []string {
	events := j.For(id)
	out := make([]string, 0, len(events))
	for _, event := range events {
		out = append(out, event.Kind)
	}
	return out
}
func (j Journal) HasKind(id, kind string) bool {
	for _, value := range j.Kinds(id) {
		if value == kind {
			return true
		}
	}
	return false
}
func (j Journal) Count(kind string) int {
	count := 0
	for _, event := range j.Events {
		if strings.EqualFold(event.Kind, kind) {
			count++
		}
	}
	return count
}
func (j Journal) Last(id string) domain.Event {
	events := j.For(id)
	if len(events) == 0 {
		return domain.Event{}
	}
	return events[len(events)-1]
}
func (j Journal) TransitionCount(id string) int {
	count := 0
	for _, event := range j.For(id) {
		if event.IsTransition() {
			count++
		}
	}
	return count
}
func (j Journal) ObservationIDs() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, event := range j.Events {
		if !seen[event.ObservationID] {
			seen[event.ObservationID] = true
			out = append(out, event.ObservationID)
		}
	}
	sort.Strings(out)
	return out
}
