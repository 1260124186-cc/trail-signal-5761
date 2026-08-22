package intake

import (
	"example.com/trailsignal/internal/store"
	"testing"
)

func TestRecordObservation(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	o, err := New(s).Record("Fallen sign", "North Ridge", "A sign is loose", 4)
	if err != nil {
		t.Fatal(err)
	}
	if o.ID != "obs-0001" || o.Status != "open" {
		t.Fatalf("unexpected %#v", o)
	}
}
