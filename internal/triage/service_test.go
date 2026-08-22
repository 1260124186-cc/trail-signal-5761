package triage

import (
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/store"
	"testing"
)

func TestTriageAddsPriority(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	o, err := intake.New(s).Record("Washout", "North Ridge", "Unsafe edge", 5)
	if err != nil {
		t.Fatal(err)
	}
	got, err := New(s).Triage(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Priority < 90 || got.Status != "triaged" {
		t.Fatalf("unexpected %#v", got)
	}
}
