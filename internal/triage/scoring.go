package triage

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/validate"
	"strings"
)

func Score(o domain.Observation) int {
	score := validate.Score(o)
	if strings.Contains(strings.ToLower(o.Location), "ridge") {
		score += 5
	}
	if score > 100 {
		return 100
	}
	return score
}
func Bucket(score int) domain.Priority { return domain.PriorityFor(score) }
func Explain(o domain.Observation) string {
	score := Score(o)
	return string(Bucket(score)) + " priority from score " + itoa(score)
}
func itoa(v int) string {
	const digits = "0123456789"
	if v == 0 {
		return "0"
	}
	out := ""
	for v > 0 {
		out = string(digits[v%10]) + out
		v /= 10
	}
	return out
}
