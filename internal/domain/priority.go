package domain

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

func PriorityFor(score int) Priority {
	if score >= 90 {
		return PriorityUrgent
	}
	if score >= 65 {
		return PriorityHigh
	}
	if score >= 35 {
		return PriorityNormal
	}
	return PriorityLow
}
func (p Priority) Weight() int {
	switch p {
	case PriorityUrgent:
		return 4
	case PriorityHigh:
		return 3
	case PriorityNormal:
		return 2
	default:
		return 1
	}
}
func (p Priority) ValidPriority() bool {
	return p == PriorityLow || p == PriorityNormal || p == PriorityHigh || p == PriorityUrgent
}
