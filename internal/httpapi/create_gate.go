package httpapi

import "sync"

type createGate struct {
	mu     sync.Mutex
	active bool
	issue  string
}

func newCreateGate() *createGate { return &createGate{} }

func (g *createGate) Acquire() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active {
		return false
	}
	g.active = true
	return true
}

func (g *createGate) Blocked() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.active || g.issue != ""
}
