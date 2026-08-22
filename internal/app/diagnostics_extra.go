package app

import (
	"example.com/trailsignal/internal/domain"
	"sort"
	"strings"
	"time"
)

func SortDiagnostics(d Diagnostics) Diagnostics {
	out := MergeDiagnostics(Diagnostics{}, d)
	sort.Strings(out.Labels)
	return out
}
func FilterDiagnosticLabels(d Diagnostics, prefix string) []string {
	out := []string{}
	for _, label := range d.Labels {
		if strings.HasPrefix(label, prefix) {
			out = append(out, label)
		}
	}
	return out
}
func SumDiagnosticValues(d Diagnostics) int {
	total := 0
	for _, value := range d.Values {
		total += value
	}
	return total
}
func MaxDiagnosticValue(d Diagnostics) int {
	max := 0
	for _, value := range d.Values {
		if value > max {
			max = value
		}
	}
	return max
}
func MinDiagnosticValue(d Diagnostics) int {
	if len(d.Values) == 0 {
		return 0
	}
	min := int(^uint(0) >> 1)
	for _, value := range d.Values {
		if value < min {
			min = value
		}
	}
	return min
}
func DiagnosticAverage(d Diagnostics) float64 {
	if len(d.Values) == 0 {
		return 0
	}
	return float64(SumDiagnosticValues(d)) / float64(len(d.Values))
}
func DiagnosticValueAtLeast(d Diagnostics, key string, min int) bool {
	return DiagnosticsValue(d, key) >= min
}
func DiagnosticLabelCount(d Diagnostics, prefix string) int {
	return len(FilterDiagnosticLabels(d, prefix))
}
func DiagnosticSnapshot(d Diagnostics) map[string]int {
	out := map[string]int{}
	for key, value := range d.Values {
		out[key] = value
	}
	return out
}
func DiagnosticStamp(d Diagnostics) string {
	if len(d.Labels) == 0 {
		return ""
	}
	return time.Now().UTC().Format(time.RFC3339) + " " + d.Labels[0]
}
func DiagnosticStatuses(items []domain.Observation) map[domain.Status]int {
	out := map[domain.Status]int{}
	for _, item := range items {
		out[item.Status]++
	}
	return out
}
func DiagnosticSeverities(items []domain.Observation) map[int]int {
	out := map[int]int{}
	for _, item := range items {
		out[item.Severity]++
	}
	return out
}
func DiagnosticTeams(items []domain.Observation) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		if item.Team != "" && !seen[item.Team] {
			seen[item.Team] = true
			out = append(out, item.Team)
		}
	}
	sort.Strings(out)
	return out
}
func DiagnosticClosed(items []domain.Observation) int {
	count := 0
	for _, item := range items {
		if item.Status == domain.StatusClosed {
			count++
		}
	}
	return count
}
func DiagnosticOpen(items []domain.Observation) int { return len(items) - DiagnosticClosed(items) }
func DiagnosticHighSeverity(items []domain.Observation) []domain.Observation {
	out := []domain.Observation{}
	for _, item := range items {
		if item.Severity >= 4 {
			out = append(out, item)
		}
	}
	return out
}
func DiagnosticIDs(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	sort.Strings(out)
	return out
}
func DiagnosticLocations(items []domain.Observation) []string { return domain.Locations(items) }
func DiagnosticWindow(items []domain.Observation, start, end time.Time) []domain.Observation {
	window := domain.NewWindow(start, end)
	out := []domain.Observation{}
	for _, item := range items {
		if domain.InWindow(item, window) {
			out = append(out, item)
		}
	}
	return out
}
func DiagnosticText(items []domain.Observation) string {
	parts := []string{}
	for _, item := range items {
		parts = append(parts, item.DisplayLine())
	}
	return strings.Join(parts, "\n")
}
func DiagnosticValid(items []domain.Observation) bool {
	for _, item := range items {
		if item.Validate() != nil {
			return false
		}
	}
	return true
}
func DiagnosticSort(items []domain.Observation) []domain.Observation {
	return domain.SortByRecent(items)
}
func DiagnosticClone(items []domain.Observation) []domain.Observation {
	return append([]domain.Observation(nil), items...)
}

func DiagnosticSeverityTotal(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		total += item.Severity
	}
	return total
}
func DiagnosticPriorityTotal(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		total += item.Priority
	}
	return total
}
func DiagnosticNeedsAttention(items []domain.Observation) bool {
	for _, item := range items {
		if item.Status != domain.StatusClosed && item.Severity >= 4 {
			return true
		}
	}
	return false
}

func DiagnosticRiskScore(items []domain.Observation) int {
	score := 0
	for _, item := range items {
		score += item.Severity * item.Severity
		if item.Status != domain.StatusClosed {
			score++
		}
	}
	return score
}
