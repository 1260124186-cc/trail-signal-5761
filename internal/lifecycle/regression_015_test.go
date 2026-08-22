package lifecycle

import (
	"example.com/trailsignal/internal/assignment"
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/triage"
	"testing"
)

func TestRegression015CloseHistoryPreservesEachTransition(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	o, err := intake.New(s).Record("Fallen sign", "North Ridge", "Unsafe sign blocks trail", 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = triage.New(s).Triage(o.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = assignment.New(s).Assign(o.ID, "ridge"); err != nil {
		t.Fatal(err)
	}
	if _, err = New(s).Close(o.ID, "Crew secured the marker"); err != nil {
		t.Fatal(err)
	}
	entries := BuildAudit(s.Snapshot().Events, o.ID)
	if len(entries) != 4 {
		t.Fatalf("close history lost transitions: %#v", entries)
	}
	want := []string{"created", "triaged", "assigned", "closed"}
	for i, kind := range want {
		if entries[i].Kind != kind {
			t.Fatalf("entry %d kind=%q, want %q; all=%#v", i, entries[i].Kind, kind, entries)
		}
	}
}
