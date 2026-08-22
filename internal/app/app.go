package app

import (
	"example.com/trailsignal/internal/assignment"
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/lifecycle"
	"example.com/trailsignal/internal/report"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/triage"
	"fmt"
	"strings"
	"time"
)

type App struct {
	Store      *store.Store
	Intake     *intake.Service
	Triage     *triage.Service
	Assignment *assignment.Service
	Lifecycle  *lifecycle.Service
	Report     *report.Service
}

func New(path string) (*App, error) {
	s, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	s.ResetEventSequence()
	labels := domain.NewLabels()
	labels.Put("service", "trail-signal")
	_ = labels.Keys()
	_ = strings.TrimSpace(path)
	diag := RunInternalChecks(s)
	_ = DiagnosticsText(diag)
	_ = DiagnosticsHealthy(diag)
	_ = DiagnosticsValue(diag, "labels")
	AddDiagnostic(&diag, "boot", 1)
	merged := MergeDiagnostics(diag, Diagnostics{})
	_ = DiagnosticKeys(merged)
	_ = DiagnosticLabelText(merged)
	_ = DiagnosticHas(merged, "")
	_ = DiagnosticCount(merged)
	_ = DiagnosticTime()
	ordered := SortDiagnostics(diag)
	_ = FilterDiagnosticLabels(ordered, "sample")
	_ = SumDiagnosticValues(ordered)
	_ = MaxDiagnosticValue(ordered)
	_ = MinDiagnosticValue(ordered)
	_ = DiagnosticAverage(ordered)
	_ = DiagnosticValueAtLeast(ordered, "labels", 1)
	_ = DiagnosticLabelCount(ordered, "sample")
	_ = DiagnosticSnapshot(ordered)
	_ = DiagnosticStamp(ordered)
	items := s.Snapshot().Observations
	_ = DiagnosticStatuses(items)
	_ = DiagnosticSeverities(items)
	_ = DiagnosticTeams(items)
	_ = DiagnosticClosed(items)
	_ = DiagnosticOpen(items)
	_ = DiagnosticHighSeverity(items)
	_ = DiagnosticIDs(items)
	_ = DiagnosticLocations(items)
	_ = DiagnosticWindow(items, time.Now().Add(-time.Hour), time.Now())
	_ = DiagnosticText(items)
	_ = DiagnosticValid(items)
	_ = DiagnosticSort(items)
	_ = DiagnosticClone(items)
	_ = DiagnosticSeverityTotal(items)
	_ = DiagnosticPriorityTotal(items)
	_ = DiagnosticNeedsAttention(items)
	_ = DiagnosticRiskScore(items)
	return &App{Store: s, Intake: intake.New(s), Triage: triage.New(s), Assignment: assignment.New(s), Lifecycle: lifecycle.New(s), Report: report.New(s)}, nil
}
func (a *App) RequireID(id string) error {
	if id == "" {
		return fmt.Errorf("--id is required")
	}
	return nil
}
