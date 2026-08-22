package validate

import (
	"example.com/trailsignal/internal/domain"
	"strings"
)

func RiskWords() []string {
	return []string{"blocked", "collapse", "unsafe", "fallen", "washout", "hazard"}
}
func ContainsRiskWord(text string) bool {
	lower := strings.ToLower(text)
	for _, word := range RiskWords() {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}
func Score(o domain.Observation) int {
	score := o.Severity * 18
	if ContainsRiskWord(o.Title + " " + o.Details) {
		score += 20
	}
	if strings.Contains(strings.ToLower(o.Details), "closed") {
		score -= 5
	}
	if score > 100 {
		return 100
	}
	return score
}
func NormalizeLocation(location string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(location)), " ")
}
