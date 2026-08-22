package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/trailsignal/internal/app"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
)

func newRegression017Server(t *testing.T) *Server {
	t.Helper()
	path := t.TempDir() + "/data.json"
	seed := `{"observations":[],"events":[],"teams":[{"id":"ridge","name":"Ridge Crew","zone":"north","capacity":1,"active":true},{"id":"valley","name":"Valley Crew","zone":"south","capacity":8,"active":true},{"id":"visitor-center","name":"Visitor Center Crew","zone":"central","capacity":5,"active":true}],"next_id":1,"next_event":1}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := app.New(path)
	if err != nil {
		t.Fatal(err)
	}
	return New(a)
}

func regression017Create(t *testing.T, s *Server, title, location string) string {
	t.Helper()
	r := httptest.NewRecorder()
	s.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(`{"title":"`+title+`","location":"`+location+`","details":"Unsafe marker needs repair","severity":5}`)))
	if r.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", r.Code, r.Body.String())
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.ID
}

func regression017Post(t *testing.T, s *Server, path, body string) int {
	t.Helper()
	r := httptest.NewRecorder()
	s.ServeHTTP(r, httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body)))
	return r.Code
}

func TestRegression017ConcurrentAssignmentsHonorCapacity(t *testing.T) {
	s := newRegression017Server(t)
	first := regression017Create(t, s, "First marker", "North Ridge")
	second := regression017Create(t, s, "Second marker", "North Ridge")
	for _, id := range []string{first, second} {
		if code := regression017Post(t, s, "/observations/"+id+"/triage", `{}`); code != http.StatusOK {
			t.Fatalf("triage %s=%d", id, code)
		}
	}
	start := make(chan struct{})
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for _, id := range []string{first, second} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			codes <- regression017Post(t, s, "/observations/"+id+"/assign", `{"team":"ridge"}`)
		}(id)
	}
	close(start)
	wg.Wait()
	close(codes)
	success, rejected := 0, 0
	for code := range codes {
		if code == http.StatusOK {
			success++
		}
		if code == http.StatusBadRequest {
			rejected++
		}
	}
	if success != 1 || rejected != 1 {
		t.Fatalf("capacity was oversubscribed: success=%d rejected=%d", success, rejected)
	}
}

func TestRegression017ClosedAssignmentReleasesCapacity(t *testing.T) {
	s := newRegression017Server(t)
	first := regression017Create(t, s, "Closed marker", "North Ridge")
	if code := regression017Post(t, s, "/observations/"+first+"/triage", `{}`); code != http.StatusOK {
		t.Fatal(code)
	}
	if code := regression017Post(t, s, "/observations/"+first+"/assign", `{"team":"ridge"}`); code != http.StatusOK {
		t.Fatal(code)
	}
	if code := regression017Post(t, s, "/observations/"+first+"/close", `{"note":"Crew completed repair"}`); code != http.StatusOK {
		t.Fatal(code)
	}
	second := regression017Create(t, s, "Replacement marker", "North Ridge")
	if code := regression017Post(t, s, "/observations/"+second+"/triage", `{}`); code != http.StatusOK {
		t.Fatal(code)
	}
	if code := regression017Post(t, s, "/observations/"+second+"/assign", `{"team":"ridge"}`); code != http.StatusOK {
		t.Fatalf("closed assignment incorrectly consumed capacity: %d", code)
	}
}
