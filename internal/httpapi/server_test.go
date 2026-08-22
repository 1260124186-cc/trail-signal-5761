package httpapi

import (
	"example.com/trailsignal/internal/app"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateAndHealth(t *testing.T) {
	a, err := app.New(t.TempDir() + "/data.json")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	health := httptest.NewRecorder()
	s.ServeHTTP(health, httptest.NewRequest("GET", "/healthz", nil))
	if health.Code != 200 {
		t.Fatal(health.Code)
	}
	body := strings.NewReader(`{"title":"Gate","location":"Central","details":"Gate needs inspection","severity":2}`)
	created := httptest.NewRecorder()
	s.ServeHTTP(created, httptest.NewRequest("POST", "/observations", body))
	if created.Code != 201 {
		t.Fatalf("%d %s", created.Code, created.Body.String())
	}
}
