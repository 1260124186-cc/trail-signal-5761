package domain

type Status string

const (
	StatusOpen     Status = "open"
	StatusTriaged  Status = "triaged"
	StatusAssigned Status = "assigned"
	StatusClosed   Status = "closed"
)

func (s Status) Valid() bool {
	switch s {
	case StatusOpen, StatusTriaged, StatusAssigned, StatusClosed:
		return true
	default:
		return false
	}
}
func (s Status) Terminal() bool { return s == StatusClosed }
func (s Status) CanMoveTo(next Status) bool {
	switch s {
	case StatusOpen:
		return next == StatusTriaged || next == StatusAssigned
	case StatusTriaged:
		return next == StatusAssigned
	case StatusAssigned:
		return next == StatusClosed
	default:
		return false
	}
}
func (s Status) Label() string {
	switch s {
	case StatusOpen:
		return "open"
	case StatusTriaged:
		return "triaged"
	case StatusAssigned:
		return "assigned"
	case StatusClosed:
		return "closed"
	default:
		return "unknown"
	}
}
