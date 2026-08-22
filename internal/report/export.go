package report

import (
	"encoding/json"
	"example.com/trailsignal/internal/domain"
	"fmt"
	"strings"
)

func RenderJSON(items []domain.Observation) (string, error) {
	b, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("render observations: %w", err)
	}
	return string(b), nil
}
func RenderCSV(items []domain.Observation) string {
	lines := []string{"id,title,location,status,severity,priority,team"}
	for _, item := range items {
		lines = append(lines, strings.Join([]string{item.ID, quote(item.Title), quote(item.Location), string(item.Status), csvNumber(item.Severity), csvNumber(item.Priority), quote(item.Team)}, ","))
	}
	return strings.Join(lines, "\n")
}
func quote(text string) string { return `"` + strings.ReplaceAll(text, `"`, `""`) + `"` }
func csvNumber(value int) string {
	if value == 0 {
		return "0"
	}
	out := ""
	for value > 0 {
		out = string(rune('0'+value%10)) + out
		value /= 10
	}
	return out
}
func Lines(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.DisplayLine())
	}
	return out
}
func HasStatus(items []domain.Observation, status domain.Status) bool {
	for _, item := range items {
		if item.Status == status {
			return true
		}
	}
	return false
}
