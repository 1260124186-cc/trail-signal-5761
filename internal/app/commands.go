package app

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/report"
	"flag"
	"fmt"
	"io"
)

func Execute(args []string, out, errOut io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("command is required")
	}
	command := args[0]
	switch command {
	case "report":
		return runReport(args[1:], out)
	case "list":
		return runList(args[1:], out)
	case "triage":
		return runTriage(args[1:], out)
	case "assign":
		return runAssign(args[1:], out)
	case "close":
		return runClose(args[1:], out)
	case "summary":
		return runSummary(args[1:], out)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}
func runReport(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("store", "trailsignal.json", "JSON store path")
	title := fs.String("title", "", "observation title")
	location := fs.String("location", "", "location")
	details := fs.String("details", "", "details")
	severity := fs.Int("severity", 0, "severity")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := New(*path)
	if err != nil {
		return err
	}
	o, err := a.Intake.Record(*title, *location, *details, *severity)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "created %s %s\n", o.ID, o.Title)
	return nil
}
func runList(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("store", "trailsignal.json", "JSON store path")
	status := fs.String("status", "", "status")
	team := fs.String("team", "", "team")
	query := fs.String("query", "", "query")
	min := fs.Int("min-severity", 0, "minimum severity")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := New(*path)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, report.Header("observations"))
	fmt.Fprintln(out, report.ObservationLines(a.Report.List(domain.Filter{Status: domain.Status(*status), Team: *team, Query: *query, MinSeverity: *min})))
	return nil
}
func runTriage(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("triage", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("store", "trailsignal.json", "JSON store path")
	id := fs.String("id", "", "observation id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := New(*path)
	if err != nil {
		return err
	}
	if err := a.RequireID(*id); err != nil {
		return err
	}
	o, err := a.Triage.Triage(*id)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "triaged %s priority=%d\n", o.ID, o.Priority)
	return nil
}
func runAssign(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("assign", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("store", "trailsignal.json", "JSON store path")
	id := fs.String("id", "", "observation id")
	team := fs.String("team", "", "team id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := New(*path)
	if err != nil {
		return err
	}
	if err := a.RequireID(*id); err != nil {
		return err
	}
	o, err := a.Assignment.Assign(*id, *team)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "assigned %s team=%s\n", o.ID, o.Team)
	return nil
}
func runClose(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("close", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("store", "trailsignal.json", "JSON store path")
	id := fs.String("id", "", "observation id")
	note := fs.String("note", "", "resolution note")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := New(*path)
	if err != nil {
		return err
	}
	if err := a.RequireID(*id); err != nil {
		return err
	}
	o, err := a.Lifecycle.Close(*id, *note)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "closed %s\n", o.ID)
	return nil
}
func runSummary(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("summary", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("store", "trailsignal.json", "JSON store path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := New(*path)
	if err != nil {
		return err
	}
	m := a.Report.Metrics()
	fmt.Fprintln(out, report.Header("summary"))
	fmt.Fprintln(out, report.MetricsText(m))
	fmt.Fprintf(out, "statuses %v\n", report.StatusLines(m))
	fmt.Fprintf(out, "teams %s\n", report.TeamLines(m))
	return nil
}
