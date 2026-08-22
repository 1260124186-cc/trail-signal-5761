package store

import (
	"encoding/json"
	"example.com/trailsignal/internal/domain"
	"fmt"
	"time"
)

func EncodeEventLine(event domain.Event) (string, error) {
	b, err := json.Marshal(event)
	if err != nil {
		return "", fmt.Errorf("encode event line: %w", err)
	}
	return string(b), nil
}
func DecodeTime(raw string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse timestamp: %w", err)
	}
	return t, nil
}
func EnsureDefaults(d Snapshot) Snapshot {
	if d.Observations == nil {
		d.Observations = []domain.Observation{}
	}
	if d.Events == nil {
		d.Events = []domain.Event{}
	}
	if d.Teams == nil {
		d.Teams = domain.DefaultTeams()
	}
	return d
}
