package assignment

import (
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/triage"
	"testing"
)

func TestAssignKnownTeam(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	o, err := intake.New(s).Record("Marker", "South Valley", "Marker needs repair", 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = triage.New(s).Triage(o.ID); err != nil {
		t.Fatal(err)
	}
	got, err := New(s).Assign(o.ID, "valley")
	if err != nil {
		t.Fatal(err)
	}
	if got.Team != "valley" || got.Status != "assigned" {
		t.Fatalf("unexpected %#v", got)
	}
}
