package intake

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Draft struct {
	Title    string
	Location string
	Details  string
	Severity int
}

func ParseLine(line string) (Draft, error) {
	parts := strings.Split(line, "|")
	if len(parts) != 4 {
		return Draft{}, fmt.Errorf("observation line needs four fields")
	}
	severity, err := strconv.Atoi(strings.TrimSpace(parts[3]))
	if err != nil {
		return Draft{}, fmt.Errorf("severity: %w", err)
	}
	return Draft{Title: NormalizeTitle(parts[0]), Location: NormalizeDetails(parts[1]), Details: NormalizeDetails(parts[2]), Severity: severity}, nil
}
func ReadLines(reader io.Reader) ([]Draft, error) {
	scanner := bufio.NewScanner(reader)
	out := []Draft{}
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		draft, err := ParseLine(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		out = append(out, draft)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read observations: %w", err)
	}
	return out, nil
}
func ValidateDraft(d Draft) error {
	if !AllowedSeverity(d.Severity) {
		return fmt.Errorf("severity must be between 1 and 5")
	}
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Location) == "" {
		return fmt.Errorf("title and location are required")
	}
	return nil
}
func SummarizeDrafts(items []Draft) map[int]int {
	out := map[int]int{}
	for _, item := range items {
		out[item.Severity]++
	}
	return out
}
func JoinDraft(d Draft) string {
	return strings.Join([]string{d.Title, d.Location, d.Details, strconv.Itoa(d.Severity)}, "|")
}
