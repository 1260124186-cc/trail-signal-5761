package intake

import "strings"

func NormalizeTitle(title string) string {
	words := strings.Fields(strings.TrimSpace(title))
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
func NormalizeDetails(details string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(details), " "))
}
func AllowedSeverity(value int) bool { return value >= 1 && value <= 5 }
