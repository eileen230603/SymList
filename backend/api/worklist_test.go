package api

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"symphony-worklist/backend/db"
)

func TestWorklistAPIKey(t *testing.T) {
	dir := t.TempDir()
	store, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	handler := New(store, dir, nil).Routes()
	t.Setenv("SYMLIST_API_KEY", "orders-key")

	for _, tc := range []struct {
		name, method, path, configured, supplied string
		status                                   int
	}{
		{"disabled", "GET", "/api/worklist", "", "reader-key", 503},
		{"missing", "GET", "/api/worklist", "reader-key", "", 401},
		{"incorrect", "GET", "/api/worklist", "reader-key", "wrong", 401},
		{"order key", "GET", "/api/worklist", "reader-key", "orders-key", 401},
		{"authorized", "GET", "/api/worklist", "reader-key", "reader-key", 200},
		{"read only", "POST", "/api/worklist", "reader-key", "reader-key", 405},
		{"cannot submit orders", "POST", "/api/orders", "reader-key", "reader-key", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SYMLIST_WORKLIST_API_KEY", tc.configured)
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.supplied != "" {
				req.Header.Set("X-API-Key", tc.supplied)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("expected %d, got %d: %s", tc.status, res.Code, res.Body)
			}
			if tc.status == 200 && (strings.TrimSpace(res.Body.String()) != "[]" || res.Header().Get("Cache-Control") != "no-store") {
				t.Fatalf("expected an empty list and no-store, got %s, %s", res.Body, res.Header().Get("Cache-Control"))
			}
		})
	}
}
