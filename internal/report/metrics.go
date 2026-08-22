package report

import (
	"example.com/trailsignal/internal/domain"
	"sort"
	"strings"
)

func StatusLines(m domain.Metrics) []string {
	keys := make([]string, 0, len(m.ByStatus))
	for status := range m.ByStatus {
		keys = append(keys, string(status))
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		out = append(out, key+"="+number(m.ByStatus[domain.Status(key)]))
	}
	return out
}
func TeamLines(m domain.Metrics) string {
	keys := make([]string, 0, len(m.ByTeam))
	for key := range m.ByTeam {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+number(m.ByTeam[key]))
	}
	return strings.Join(parts, ", ")
}
func number(value int) string {
	if value == 0 {
		return "0"
	}
	digits := ""
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}
	return digits
}
