package store

import (
	"example.com/trailsignal/internal/domain"
	"testing"
	"time"
)

func TestRegression015EventIdentitySurvivesReopen(t *testing.T) {
	path := t.TempDir() + "/data.json"
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.AddObservation(domain.NewObservation("obs-0001", "Gate", "Central", "Gate needs inspection", 2, time.Now().UTC())); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.AddObservation(domain.NewObservation("obs-0002", "Bridge", "North Ridge", "Bridge needs inspection", 4, time.Now().UTC())); err != nil {
		t.Fatal(err)
	}
	events := second.Snapshot().Events
	if len(events) != 2 {
		t.Fatalf("events=%d, want 2", len(events))
	}
	if events[0].ID == events[1].ID {
		t.Fatalf("event identifiers were reused after reopen: %#v", events)
	}
	if events[0].ID != "evt-0001" || events[1].ID != "evt-0002" {
		t.Fatalf("unexpected event sequence: %#v", events)
	}
}
