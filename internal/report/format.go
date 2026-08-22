package report

import (
	"example.com/trailsignal/internal/domain"
	"fmt"
	"strings"
)

func ObservationLines(items []domain.Observation) string {
	if len(items) == 0 {
		return "no observations"
	}
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, item.DisplayLine())
	}
	return strings.Join(lines, "\n")
}
func MetricsText(m domain.Metrics) string {
	return fmt.Sprintf("total=%d open=%d closed=%d completion=%.0f%%", m.Total, m.OpenCount(), m.ByStatus[domain.StatusClosed], m.CompletionRate())
}
func Header(title string) string { return "== " + strings.TrimSpace(title) + " ==" }
