package lifecycle

import (
	"example.com/trailsignal/internal/assignment"
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/triage"
	"testing"
)

func TestCloseRequiresAssignment(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	o, err := intake.New(s).Record("Gate", "Central", "Gate needs inspection", 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = New(s).Close(o.ID, "Completed inspection"); err == nil {
		t.Fatal("expected transition error")
	}
	if _, err = triage.New(s).Triage(o.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = assignment.New(s).Assign(o.ID, "visitor-center"); err != nil {
		t.Fatal(err)
	}
	got, err := New(s).Close(o.ID, "Completed inspection")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "closed" {
		t.Fatalf("unexpected %s", got.Status)
	}
}
