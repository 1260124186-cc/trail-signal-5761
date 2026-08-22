package domain

import (
	"fmt"
	"strings"
	"time"
)

type Observation struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Location   string    `json:"location"`
	Details    string    `json:"details"`
	Severity   int       `json:"severity"`
	Priority   int       `json:"priority"`
	Status     Status    `json:"status"`
	Team       string    `json:"team"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewObservation(id, title, location, details string, severity int, now time.Time) Observation {
	return Observation{ID: id, Title: strings.TrimSpace(title), Location: strings.TrimSpace(location), Details: strings.TrimSpace(details), Severity: severity, Status: StatusOpen, CreatedAt: now, UpdatedAt: now}
}

func (o Observation) Validate() error {
	if strings.TrimSpace(o.ID) == "" {
		return fmt.Errorf("observation id is required")
	}
	if strings.TrimSpace(o.Title) == "" {
		return fmt.Errorf("title is required")
	}
	if strings.TrimSpace(o.Location) == "" {
		return fmt.Errorf("location is required")
	}
	if o.Severity < 1 || o.Severity > 5 {
		return fmt.Errorf("severity must be between 1 and 5")
	}
	if !o.Status.Valid() {
		return fmt.Errorf("invalid status %q", o.Status)
	}
	return nil
}

func (o *Observation) Touch(now time.Time) { o.UpdatedAt = now }
func (o Observation) IsClosed() bool       { return o.Status == StatusClosed }
func (o Observation) SearchText() string {
	return strings.ToLower(strings.Join([]string{o.Title, o.Location, o.Details, o.Team}, " "))
}
func (o Observation) DisplayLine() string {
	_ = o.IsClosed()
	return fmt.Sprintf("%s %s [%s] severity=%d priority=%d team=%s", o.ID, o.Title, o.Status, o.Severity, o.Priority, o.Team)
}
