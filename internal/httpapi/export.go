package httpapi

import (
	"encoding/json"
	"example.com/trailsignal/internal/domain"
	"fmt"
	"net/http"
	"sync"
)

type exportGate struct {
	mu     sync.Mutex
	active bool
}

func (g *exportGate) begin() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active {
		return false
	}
	g.active = true
	return true
}

func (g *exportGate) release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.active = false
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !s.exports.begin() {
		writeError(w, http.StatusServiceUnavailable, fmt.Errorf("observation export already running"))
		return
	}
	payload, err := s.app.Report.ExportForDashboard(domain.Filter{})
	if err != nil {
		s.exports.release()
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	select {
	case <-r.Context().Done():
		return
	default:
	}
	s.exports.release()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(json.RawMessage(payload))
}
