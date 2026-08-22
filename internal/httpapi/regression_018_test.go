package httpapi

import (
	"bytes"
	"example.com/trailsignal/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newRegression018Server(t *testing.T) *Server {
	t.Helper()
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	return New(a)
}

func TestRegression018MissingObservationReturnsNotFound(t *testing.T) {
	s := newRegression018Server(t)
	for _, path := range []string{"/observations/obs-4040/triage", "/observations/obs-4040/assign", "/observations/obs-4040/close"} {
		r := httptest.NewRecorder()
		s.ServeHTTP(r, httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{"team":"ridge","note":"completed work"}`)))
		if r.Code != http.StatusNotFound {
			t.Fatalf("%s returned %d %s, want 404", path, r.Code, r.Body.String())
		}
	}
}

func TestRegression018ValidCreateStillSucceeds(t *testing.T) {
	s := newRegression018Server(t)
	r := httptest.NewRecorder()
	s.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(`{"title":"Gate","location":"Central","details":"Gate needs inspection","severity":2}`)))
	if r.Code != http.StatusCreated {
		t.Fatalf("valid create returned %d %s", r.Code, r.Body.String())
	}
}
