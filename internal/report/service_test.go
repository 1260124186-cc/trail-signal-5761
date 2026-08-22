package report

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/store"
	"testing"
)

func TestListFilterAndMetrics(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = intake.New(s).Record("Marker", "North Ridge", "Loose marker", 3); err != nil {
		t.Fatal(err)
	}
	if _, err = intake.New(s).Record("Bridge", "South Valley", "Bridge rail", 5); err != nil {
		t.Fatal(err)
	}
	a := New(s)
	if len(a.List(domain.Filter{MinSeverity: 4})) != 1 {
		t.Fatal("severity filter failed")
	}
	if a.Metrics().Total != 2 {
		t.Fatal("metrics total failed")
	}
}
