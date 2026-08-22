package httpapi

import (
	"bytes"
	"example.com/trailsignal/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func regression002Request(s *Server, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRecorder()
	s.ServeHTTP(r, httptest.NewRequest(method, path, bytes.NewBufferString(body)))
	return r
}

func TestRegression002CloseErrorContract(t *testing.T) {
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	r := regression002Request(s, "POST", "/observations", `{"title":"Gate","location":"Central","details":"Gate needs inspection","severity":2}`)
	if r.Code != http.StatusCreated {
		t.Fatalf("create %d %s", r.Code, r.Body.String())
	}
	r = regression002Request(s, "POST", "/observations/obs-0001/close", `{"note":"fixed"}`)
	if r.Code == http.StatusOK {
		t.Fatalf("invalid close accepted: %s", r.Body.String())
	}
}

func TestRegression002ValidCloseSummary(t *testing.T) {
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)

	// This first branch keeps the note-validation layer relevant after the HTTP forwarding defect is repaired.
	r := regression002Request(s, "POST", "/observations", `{"title":"Gate","location":"Central","details":"Gate needs inspection","severity":2}`)
	if r.Code != http.StatusCreated {
		t.Fatalf("short-note create %d %s", r.Code, r.Body.String())
	}
	r = regression002Request(s, "POST", "/observations/obs-0001/close", `{"note":"fixed"}`)
	if r.Code == http.StatusOK {
		t.Fatalf("short note accepted: %s", r.Body.String())
	}

	a, err = app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	s = New(a)
	for _, req := range []struct{ path, body string }{
		{"/observations", `{"title":"Gate","location":"Central","details":"Gate needs inspection","severity":2}`},
		{"/observations/obs-0001/triage", `{}`},
		{"/observations/obs-0001/assign", `{"team":"visitor-center"}`},
		{"/observations/obs-0001/close", `{"note":"Completed inspection"}`},
	} {
		r = regression002Request(s, "POST", req.path, req.body)
		if r.Code < 200 || r.Code >= 300 {
			t.Fatalf("%s -> %d %s", req.path, r.Code, r.Body.String())
		}
	}
	if !bytes.Contains(r.Body.Bytes(), []byte(`"resolution":"Completed inspection"`)) {
		t.Fatalf("close response lost resolution: %s", r.Body.String())
	}
	r = regression002Request(s, "GET", "/summary", "")
	if r.Code != http.StatusOK || !bytes.Contains(r.Body.Bytes(), []byte(`"closed":1`)) {
		t.Fatalf("summary %d %s", r.Code, r.Body.String())
	}
}
