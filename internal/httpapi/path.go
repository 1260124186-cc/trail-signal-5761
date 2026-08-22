package httpapi

import "strings"

func actionParts(value string) []string { return strings.Split(strings.Trim(value, "/"), "/") }
