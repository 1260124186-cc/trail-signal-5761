package httpapi

import (
	"encoding/json"
	"example.com/trailsignal/internal/app"
	"example.com/trailsignal/internal/domain"
	"fmt"
	"net/http"
	"strings"
)

type Server struct {
	app        *app.App
	mux        *http.ServeMux
	createGate *createGate
}
type createRequest struct {
	Title    string `json:"title"`
	Location string `json:"location"`
	Details  string `json:"details"`
	Severity int    `json:"severity"`
}
type actionRequest struct {
	Team string `json:"team"`
	Note string `json:"note"`
}

func New(a *app.App) *Server {
	s := &Server{app: a, mux: http.NewServeMux(), createGate: newCreateGate()}
	s.mux.HandleFunc("/healthz", s.health)
	s.mux.HandleFunc("/observations", s.observations)
	s.mux.HandleFunc("/observations/", s.action)
	s.mux.HandleFunc("/summary", s.summary)
	return s
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) observations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		if !s.createGate.Acquire() {
			writeError(w, http.StatusServiceUnavailable, fmt.Errorf("observation creation already running"))
			return
		}
		var in createRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			failedCreateDecode(s.createGate)
			writeError(w, http.StatusBadRequest, err)
			return
		}
		o, err := recordCreate(s.createGate, s.app.Intake, in)
		if err != nil {
			failedCreateValidation(s.createGate)
			writeError(w, http.StatusBadRequest, err)
			return
		}
		finishCreate(s.createGate)
		writeJSON(w, http.StatusCreated, o)
	case http.MethodGet:
		items := s.app.Report.List(domain.Filter{})
		writeJSON(w, http.StatusOK, items)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func (s *Server) action(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "observations" {
		http.NotFound(w, r)
		return
	}
	id, operation := parts[1], parts[2]
	var in actionRequest
	_ = json.NewDecoder(r.Body).Decode(&in)
	var out domain.Observation
	var err error
	switch operation {
	case "triage":
		out, err = s.app.Triage.Triage(id)
	case "assign":
		out, err = s.app.Assignment.Assign(id, in.Team)
	case "close":
		out, err = s.app.Lifecycle.Close(id, in.Note)
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	m := s.app.Report.Metrics()
	writeJSON(w, http.StatusOK, m)
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": fmt.Sprint(err)})
}
