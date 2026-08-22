package validate

import (
	"example.com/trailsignal/internal/domain"
	"fmt"
	"strings"
)

func NewObservation(title, location, details string, severity int) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("title is required")
	}
	if strings.TrimSpace(location) == "" {
		return fmt.Errorf("location is required")
	}
	if len(strings.TrimSpace(details)) < 5 {
		return fmt.Errorf("details must contain at least five characters")
	}
	if severity < 1 || severity > 5 {
		return fmt.Errorf("severity must be between 1 and 5")
	}
	return nil
}
func ForTransition(current, next domain.Status) error {
	if !current.CanMoveTo(next) {
		return fmt.Errorf("cannot move observation from %s to %s", current, next)
	}
	return nil
}
func ForClose(note string) error {
	if strings.TrimSpace(note) == "" {
		return fmt.Errorf("close note is required")
	}
	if len(strings.TrimSpace(note)) < 8 {
		return fmt.Errorf("close note must contain at least eight characters")
	}
	return nil
}
