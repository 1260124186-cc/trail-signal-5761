package httpapi

import (
	"bytes"
	"example.com/trailsignal/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newRegression016Server(t *testing.T) *Server {
	t.Helper()
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	return New(a)
}

func TestRegression016MalformedCreateDoesNotBlockNextCreate(t *testing.T) {
	s := newRegression016Server(t)
	bad := httptest.NewRecorder()
	s.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(`{"title":`)))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("bad create=%d %s", bad.Code, bad.Body.String())
	}
	good := httptest.NewRecorder()
	s.ServeHTTP(good, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(`{"title":"Gate","location":"Central","details":"Gate needs inspection","severity":2}`)))
	if good.Code != http.StatusCreated {
		t.Fatalf("malformed request blocked valid create: %d %s", good.Code, good.Body.String())
	}
}

func TestRegression016InvalidCreateDoesNotBlockNextCreate(t *testing.T) {
	s := newRegression016Server(t)
	invalid := httptest.NewRecorder()
	s.ServeHTTP(invalid, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(`{"title":"Gate","location":"","details":"tiny","severity":0}`)))
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid create=%d %s", invalid.Code, invalid.Body.String())
	}
	good := httptest.NewRecorder()
	s.ServeHTTP(good, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(`{"title":"Bridge","location":"North Ridge","details":"Bridge needs inspection","severity":4}`)))
	if good.Code != http.StatusCreated {
		t.Fatalf("invalid request blocked valid create: %d %s", good.Code, good.Body.String())
	}
}
