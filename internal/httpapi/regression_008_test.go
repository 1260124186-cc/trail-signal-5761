package httpapi

import (
	"example.com/trailsignal/internal/app"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestRegression008ConcurrentDashboardRefresh(t *testing.T) {
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				path := "/summary"
				if (i+j)%2 == 0 {
					path = fmt.Sprintf("/observations?refresh=%d", i)
				}
				r := httptest.NewRecorder()
				s.ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
				if r.Code != http.StatusOK {
					t.Errorf("%s returned %d", path, r.Code)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestRegression008HealthAfterRefresh(t *testing.T) {
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	for _, path := range []string{"/observations", "/summary", "/healthz"} {
		r := httptest.NewRecorder()
		s.ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
		if r.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, r.Code)
		}
	}
}
