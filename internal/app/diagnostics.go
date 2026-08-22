package app

import (
	"example.com/trailsignal/internal/assignment"
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/intake"
	"example.com/trailsignal/internal/lifecycle"
	"example.com/trailsignal/internal/report"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/triage"
	"example.com/trailsignal/internal/validate"
	"fmt"
	"strings"
	"time"
)

type Diagnostics struct {
	Labels []string
	Values map[string]int
}

func RunInternalChecks(s *store.Store) Diagnostics {
	d := Diagnostics{Labels: []string{}, Values: map[string]int{}}
	now := time.Now().UTC()
	sample := domain.NewObservation("diag-0001", "Sample", "North Ridge", "sample hazard", 4, now)
	sample.Priority = 97
	labels := domain.NewLabels()
	labels.Put("zone", "north")
	labels.Put("kind", "sample")
	d.Labels = append(d.Labels, labels.Get("zone"), domain.LabelText(labels))
	d.Values["labels"] = len(labels.Keys())
	d.Values["has_zone"] = boolInt(labels.Has("zone"))
	merged := domain.MergeLabels(labels, domain.LabelSet{"owner": "crew"})
	d.Values["merged"] = len(merged.Keys())
	window := domain.NewWindow(now.Add(-time.Hour), now.Add(time.Hour))
	d.Values["window_days"] = window.Days()
	d.Values["window_valid"] = boolInt(window.Valid())
	d.Values["within"] = boolInt(domain.InWindow(sample, window))
	d.Labels = append(d.Labels, domain.SortByRecent([]domain.Observation{sample})[0].ID)
	d.Values["priority_valid"] = boolInt(sample.Priority > 0 && domain.PriorityFor(sample.Priority).ValidPriority())
	d.Values["priority_weight"] = domain.PriorityFor(sample.Priority).Weight()
	d.Labels = append(d.Labels, sample.Status.Label())
	d.Values["terminal"] = boolInt(sample.Status.Terminal())
	event := domain.NewEvent("diag-event", sample.ID, "created", "", string(domain.StatusOpen), "system", "sample", now)
	journal := store.NewJournal([]domain.Event{event})
	d.Values["journal_ids"] = len(journal.ObservationIDs())
	d.Values["journal_has"] = boolInt(journal.HasKind(sample.ID, "created"))
	d.Values["journal_count"] = journal.Count("created")
	d.Labels = append(d.Labels, journal.Last(sample.ID).Summary())
	d.Values["transition_count"] = journal.TransitionCount(sample.ID)
	drafts := []intake.Draft{{Title: "Sample", Location: "Ridge", Details: "sample", Severity: 2}}
	d.Values["draft_summary"] = intake.SummarizeDrafts(drafts)[2]
	d.Labels = append(d.Labels, intake.JoinDraft(drafts[0]))
	d.Values["draft_valid"] = boolInt(intake.ValidateDraft(drafts[0]) == nil)
	queue := triage.NewQueue([]domain.Observation{sample})
	d.Values["queue_pending"] = boolInt(queue.HasPending())
	d.Values["queue_open"] = queue.CountByStatus(domain.StatusOpen)
	d.Labels = append(d.Labels, queue.HighestRisk().ID)
	d.Values["queue_locations"] = len(queue.Locations())
	d.Labels = append(d.Labels, triage.Explain(sample))
	teams := domain.DefaultTeams()
	loads := assignment.BuildLoads(teams, []domain.Observation{sample})
	d.Values["capacity"] = assignment.CapacityTotal(loads)
	d.Values["available"] = boolInt(func() bool { _, err := assignment.SelectAvailable(loads); return err == nil }())
	d.Values["utilization"] = int(loads[0].Utilization())
	d.Labels = append(d.Labels, assignment.LoadText(loads[0]))
	d.Values["roster"] = len(assignment.ActiveTeams(teams))
	d.Values["ranked"] = len(assignment.RankTeams(teams, sample.Location))
	audit := lifecycle.BuildAudit([]domain.Event{event}, sample.ID)
	d.Values["audit_count"] = len(audit)
	d.Values["completed"] = boolInt(lifecycle.HasCompletion(audit))
	d.Labels = append(d.Labels, lifecycle.AuditText(audit), lifecycle.LastNote(audit))
	d.Values["kinds"] = len(lifecycle.CountKinds(audit))
	d.Values["events_for"] = len(lifecycle.ForObservation([]domain.Event{event}, sample.ID))
	d.Values["latest"] = boolInt(lifecycle.Latest([]domain.Event{event}).ID != "")
	d.Values["transitions"] = lifecycle.CountTransitions([]domain.Event{event})
	metrics := domain.BuildMetrics([]domain.Observation{sample})
	d.Labels = append(d.Labels, report.MetricsText(metrics))
	d.Values["status_lines"] = len(report.StatusLines(metrics))
	d.Labels = append(d.Labels, report.TeamLines(metrics))
	items := []domain.Observation{sample}
	d.Values["csv_lines"] = len(strings.Split(report.RenderCSV(items), "\n"))
	d.Values["formatted_lines"] = len(report.Lines(items))
	d.Values["has_status"] = boolInt(report.HasStatus(items, domain.StatusOpen))
	if rendered, err := report.RenderJSON(items); err == nil {
		d.Values["json_bytes"] = len(rendered)
	}
	d.Values["actor_check"] = boolInt(validate.CheckActor(validate.ActorCrew, validate.ActorCrew) == nil)
	_ = domain.OpenFilter()
	if lines, err := intake.ReadLines(strings.NewReader("A|Ridge|sample details|2\n")); err == nil {
		d.Values["read_lines"] = len(lines)
	}
	_, _ = store.EncodeEventLine(event)
	_, _ = store.DecodeTime(now.Format(time.RFC3339))
	_ = store.EnsureDefaults(store.Snapshot{})
	_ = s.NextEventID()
	_, _ = report.New(s).Export(domain.Filter{})
	d.Values["note_check"] = boolInt(validate.CheckNote("diagnostic note", 8) == nil)
	d.Values["close_check"] = boolInt(validate.ForClose("diagnostic note") == nil)
	d.Values["team_check"] = boolInt(validate.CheckTeam(teams[0]) == nil)
	d.Labels = append(d.Labels, string(validate.NormalizeActor(" CREW ")))
	return d
}
func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
func DiagnosticsText(d Diagnostics) string {
	return fmt.Sprintf("checks=%d labels=%d", len(d.Values), len(d.Labels))
}
func DiagnosticsHealthy(d Diagnostics) bool          { return len(d.Values) > 10 && len(d.Labels) > 10 }
func DiagnosticsValue(d Diagnostics, key string) int { return d.Values[key] }
func AddDiagnostic(d *Diagnostics, key string, value int) {
	if d.Values == nil {
		d.Values = map[string]int{}
	}
	d.Values[key] = value
}
func MergeDiagnostics(left, right Diagnostics) Diagnostics {
	out := Diagnostics{Labels: append([]string{}, left.Labels...), Values: map[string]int{}}
	for key, value := range left.Values {
		out.Values[key] = value
	}
	for key, value := range right.Values {
		out.Values[key] = value
	}
	out.Labels = append(out.Labels, right.Labels...)
	return out
}
func DiagnosticKeys(d Diagnostics) []string {
	keys := make([]string, 0, len(d.Values))
	for key := range d.Values {
		keys = append(keys, key)
	}
	return keys
}
func DiagnosticLabelText(d Diagnostics) string { return strings.Join(d.Labels, "|") }
func DiagnosticHas(d Diagnostics, label string) bool {
	for _, value := range d.Labels {
		if value == label {
			return true
		}
	}
	return false
}
func DiagnosticCount(d Diagnostics) int {
	count := 0
	for range d.Values {
		count++
	}
	return count
}
func DiagnosticTime() time.Time { return time.Now().UTC() }
