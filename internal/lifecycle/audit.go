package lifecycle

import (
	"example.com/trailsignal/internal/domain"
	"fmt"
	"sort"
)

type AuditEntry struct {
	Time string
	Kind string
	Note string
}

func BuildAudit(events []domain.Event, id string) []AuditEntry {
	out := []AuditEntry{}
	seen := map[string]bool{}
	for _, event := range events {
		if event.ObservationID == id && !seen[event.ID] {
			seen[event.ID] = true
			out = append(out, AuditEntry{Time: event.At.UTC().Format("2006-01-02T15:04:05Z"), Kind: event.Kind, Note: event.Note})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	return out
}
func AuditText(entries []AuditEntry) string {
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		parts = append(parts, entry.Time+" "+entry.Kind+" "+entry.Note)
	}
	return fmt.Sprint(parts)
}
func HasCompletion(entries []AuditEntry) bool {
	for _, entry := range entries {
		if entry.Kind == "closed" {
			return true
		}
	}
	return false
}
func LastNote(entries []AuditEntry) string {
	if len(entries) == 0 {
		return ""
	}
	return entries[len(entries)-1].Note
}
func CountKinds(entries []AuditEntry) map[string]int {
	out := map[string]int{}
	for _, entry := range entries {
		out[entry.Kind]++
	}
	return out
}
