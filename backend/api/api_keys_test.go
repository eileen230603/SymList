package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"symphony-worklist/backend/db"
)

func TestAPIKeyStatusOmitsSecrets(t *testing.T) {
	const secret = "worklist-test-secret"
	t.Setenv(worklistKeyEnv, secret)
	t.Setenv(ordersKeyEnv, "")

	w := httptest.NewRecorder()
	New(nil, "", nil).Routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/api-keys", nil))
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected status response: %d %v", w.Code, w.Header())
	}
	if strings.Contains(w.Body.String(), secret) {
		t.Fatal("status response included the configured secret")
	}
	var keys []apiKeyStatus
	if err := json.Unmarshal(w.Body.Bytes(), &keys); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || keys[0].Environment != worklistKeyEnv || !keys[0].Configured ||
		keys[1].Environment != ordersKeyEnv || keys[1].Configured {
		t.Fatalf("unexpected key status: %+v", keys)
	}
}

func TestManagedIntegrationKeys(t *testing.T) {
	t.Setenv(worklistKeyEnv, "")
	t.Setenv(ordersKeyEnv, "")
	dir := t.TempDir()
	store, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := New(store, dir, nil).Routes()
	call := func(method, path, body, secret string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-API-Key", secret)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s returned %d, want %d", method, path, res.Code, status)
		}
		return res.Body.String()
	}
	const path = "/api/api-keys/managed"
	create := func(body string) string {
		t.Helper()
		var key struct{ Secret string }
		if err := json.Unmarshal([]byte(call("POST", path, body, "", 201)), &key); err != nil || key.Secret == "" {
			t.Fatal("missing generated key")
		}
		return key.Secret
	}
	first := create(`{"name":"Modalidad A","scope":"worklist"}`)
	second := create(`{"name":"Modalidad B","scope":"worklist"}`)
	orders := create(`{"name":"RIS","scope":"orders"}`)
	if first == second {
		t.Fatal("keys must be distinct")
	}
	list := call("GET", path, "", "", 200)
	if strings.Contains(list, first) || strings.Contains(list, second) || strings.Contains(list, orders) {
		t.Fatal("list exposed an API secret")
	}
	call("GET", "/api/worklist", "", first, 200)
	call("GET", "/api/worklist", "", second, 200)
	call("GET", "/api/worklist", "", orders, 401)
	call("POST", "/api/orders", "", first, 401)
	call("POST", "/api/orders", "", orders, 415)
	call("DELETE", path+"/1", "", "", 204)
	call("DELETE", path+"/1", "", "", 404)
	call("GET", "/api/worklist", "", first, 401)
	call("GET", "/api/worklist", "", second, 200)
}
