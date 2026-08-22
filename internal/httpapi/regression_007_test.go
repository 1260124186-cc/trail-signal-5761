package httpapi

import (
	"bytes"
	"example.com/trailsignal/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func regression007Server(t *testing.T) *Server {
	t.Helper()
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	return New(a)
}
func regression007Request(t *testing.T, s *Server, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRecorder()
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("panic for %s %s: %v", method, path, rec)
			}
		}()
		s.ServeHTTP(r, httptest.NewRequest(method, path, bytes.NewReader(body)))
	}()
	return r
}
func TestRegression007MalformedBoundaries(t *testing.T) {
	s := regression007Server(t)
	if r := regression007Request(t, s, "POST", "/observations/obs-0001", nil); r.Code != http.StatusNotFound {
		t.Fatalf("incomplete path %d %s", r.Code, r.Body.String())
	}
	s = regression007Server(t)
	if r := regression007Request(t, s, "GET", "/observations", nil); r.Code != http.StatusOK {
		t.Fatalf("list %d %s", r.Code, r.Body.String())
	}
	s = regression007Server(t)
	if r := regression007Request(t, s, "PUT", "/observations", nil); r.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method %d %s", r.Code, r.Body.String())
	}
}
func TestRegression007UnknownAction(t *testing.T) {
	s := regression007Server(t)
	r := regression007Request(t, s, "POST", "/observations", []byte(`{"title":"Marker","location":"North","details":"A valid observation detail","severity":3}`))
	if r.Code != http.StatusCreated {
		t.Fatalf("create %d %s", r.Code, r.Body.String())
	}
	r = regression007Request(t, s, "POST", "/observations/obs-0001/reopen", nil)
	if r.Code != http.StatusNotFound {
		t.Fatalf("unknown action %d %s", r.Code, r.Body.String())
	}
}
