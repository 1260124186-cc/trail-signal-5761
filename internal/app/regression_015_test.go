package app

import "testing"

func TestRegression015EventIdentitySurvivesReopen(t *testing.T) {
	path := t.TempDir() + "/data.json"
	first, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Intake.Record("Gate", "Central", "Gate needs inspection", 2); err != nil {
		t.Fatal(err)
	}
	second, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.Intake.Record("Bridge", "North Ridge", "Bridge needs inspection", 4); err != nil {
		t.Fatal(err)
	}
	events := second.Store.Snapshot().Events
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
