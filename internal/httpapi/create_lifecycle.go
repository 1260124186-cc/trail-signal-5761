package httpapi

func (g *createGate) mark(issue string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.active = false
	g.issue = issue
}

func finishCreate(g *createGate) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.active = false
	g.issue = ""
}
