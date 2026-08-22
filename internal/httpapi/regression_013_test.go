package httpapi

import (
    "context"
    "example.com/trailsignal/internal/app"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestRegression013CancelledExportReleasesNextExport(t *testing.T) {
    a, err := app.New(t.TempDir()+"/data.json")
    if err != nil { t.Fatal(err) }
    s := New(a)
    ctx, cancel := context.WithCancel(context.Background())
    cancel()
    cancelled := httptest.NewRequest(http.MethodGet, "/observations/export", nil).WithContext(ctx)
    s.ServeHTTP(httptest.NewRecorder(), cancelled)
    next := httptest.NewRecorder()
    s.ServeHTTP(next, httptest.NewRequest(http.MethodGet, "/observations/export", nil))
    if next.Code != http.StatusOK { t.Fatalf("a cancelled export blocked later exports: %d %s", next.Code, next.Body.String()) }
}
