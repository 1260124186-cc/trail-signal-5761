package domain

import (
	"sort"
	"strings"
)

type LabelSet map[string]string

func NewLabels() LabelSet { return LabelSet{} }
func (l LabelSet) Put(key, value string) {
	key = strings.ToLower(strings.TrimSpace(key))
	value = strings.TrimSpace(value)
	if key != "" && value != "" {
		l[key] = value
	}
}
func (l LabelSet) Get(key string) string { return l[strings.ToLower(strings.TrimSpace(key))] }
func (l LabelSet) Has(key string) bool {
	_, ok := l[strings.ToLower(strings.TrimSpace(key))]
	return ok
}
func (l LabelSet) Keys() []string {
	out := make([]string, 0, len(l))
	for key := range l {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
func (l LabelSet) Clone() LabelSet {
	out := NewLabels()
	for key, value := range l {
		out[key] = value
	}
	return out
}
func MergeLabels(base, extra LabelSet) LabelSet {
	out := base.Clone()
	for key, value := range extra {
		out[key] = value
	}
	return out
}
func LabelText(l LabelSet) string {
	parts := make([]string, 0, len(l))
	for _, key := range l.Keys() {
		parts = append(parts, key+"="+l[key])
	}
	return strings.Join(parts, ",")
}
