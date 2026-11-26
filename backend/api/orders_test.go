package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"symphony-worklist/backend/db"
)

func TestReceiveOrders(t *testing.T) {
	dir := t.TempDir()
	store, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	api := New(store, filepath.Join(dir, "mwl"), nil).Routes()
	const key = "test-key"
	const valid = `{"patientId":"TEST-1","firstNames":" Ana María ","lastNames":"Pérez Rojas","modality":"dx","scheduledDate":"20261126","scheduledTime":"093000","procedureDescription":"Radiografía de tórax","scheduledStationAETitle":"FCR-CSL"}`
	call := func(method, secret, contentType, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/orders", strings.NewReader(body))
		r.Header.Set("X-API-Key", secret)
		r.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		return w
	}
	checkFailure := func(w *httptest.ResponseRecorder, want int, fields ...string) {
		t.Helper()
		var response map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &response); w.Code != want || err != nil || response["status"] != "failed" || response["error"] == "" {
			t.Fatalf("expected failed %d, got %d %s", want, w.Code, w.Body)
		}
		if len(fields) > 0 && response["field"] != fields[0] {
			t.Fatalf("expected field %q, got %s", fields[0], w.Body)
		}
	}
	t.Setenv("SYMLIST_API_KEY", "")
	t.Setenv("SYMLIST_ACCESSION_MAX_LENGTH", "")
	checkFailure(call(http.MethodPost, key, "application/json", valid), 503)
	t.Setenv("SYMLIST_API_KEY", key)
	checkFailure(call(http.MethodGet, key, "application/json", valid), 405)
	checkFailure(call(http.MethodPost, "wrong", "application/json", valid), 401)
	checkFailure(call(http.MethodPost, key, "text/plain", valid), 415)
	for _, body := range []string{"{", valid + `{}`, strings.Replace(valid, `"patientId"`, `"unknown"`, 1)} {
		checkFailure(call(http.MethodPost, key, "application/json", body), 400)
	}
	withAccession := func(value string) string {
		return `{"accessionNumber":` + value + "," + valid[1:]
	}
	for _, tc := range []struct{ body, field string }{
		{"null", "patientId"}, {`{}`, "patientId"},
		{strings.Replace(valid, `"TEST-1"`, `""`, 1), "patientId"},
		{strings.Replace(valid, `"TEST-1"`, `123`, 1), "patientId"},
		{strings.Replace(valid, "Pérez Rojas", "Pérez^Rojas", 1), "lastNames"},
		{strings.Replace(valid, "20261126", "20260230", 1), "scheduledDate"},
		{strings.Replace(valid, "093000", "250000", 1), "scheduledTime"},
		{strings.Replace(valid, "FCR-CSL", "", 1), "scheduledStationAETitle"},
		{`{"birthDate":"20261127",` + valid[1:], "birthDate"},
	} {
		checkFailure(call(http.MethodPost, key, "application/json", tc.body), 422, tc.field)
	}
	for _, body := range []string{
		withAccession(`"A_B"`), withAccession(`"A@B"`), withAccession(`"A-B"`),
		withAccession(`"A B"`), withAccession(`" A"`), withAccession(`"ÁBC"`), withAccession(`""`),
		withAccession(`"12345678901"`), withAccession(`null`), withAccession(`123`),
	} {
		checkFailure(call(http.MethodPost, key, "application/json", body), 422, "accessionNumber")
	}
	if rows, err := store.ListProcedures(); err != nil || len(rows) != 0 {
		t.Fatalf("invalid requests changed the database: %d rows, %v", len(rows), err)
	}
	if files, err := filepath.Glob(filepath.Join(dir, "mwl", "SYMPHONYMWL", "*.wl")); err != nil || len(files) != 0 {
		t.Fatalf("invalid requests generated worklists: %d files, %v", len(files), err)
	}

	const count = 8
	var pending sync.WaitGroup
	responses := make(chan *httptest.ResponseRecorder, count)
	start := time.Now().Unix()
	for range count {
		pending.Go(func() { responses <- call(http.MethodPost, key, "application/json", valid) })
	}
	pending.Wait()
	close(responses)
	seen := make(map[string]bool)
	for w := range responses {
		if w.Code == http.StatusConflict {
			checkFailure(w, http.StatusConflict, "accessionNumber")
			if w.Header().Get("Retry-After") != "1" {
				t.Fatal("missing retry hint for automatic accession conflict")
			}
			continue
		}
		var result struct {
			Status          string `json:"status"`
			ID              int64  `json:"id"`
			AccessionNumber string `json:"accessionNumber"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); w.Code != 201 || err != nil || result.Status != "success" {
			t.Fatalf("expected success 201, got %d %s", w.Code, w.Body)
		}
		stamp, err := strconv.ParseInt(result.AccessionNumber, 10, 64)
		if err != nil || len(result.AccessionNumber) != 10 || stamp < start || stamp > time.Now().Unix() || seen[result.AccessionNumber] {
			t.Fatalf("invalid or duplicate timestamp %q", result.AccessionNumber)
		}
		seen[result.AccessionNumber] = true
		row, err := store.GetProcedure(result.ID)
		if err != nil || row.PatientName != "Pérez Rojas^Ana María" || row.AccessionNumber != result.AccessionNumber || row.Modality != "DX" || row.ScheduledStationAETitle != "FCR-CSL" {
			t.Fatalf("unexpected persisted procedure: %+v, %v", row, err)
		}
	}
	if len(seen) == 0 {
		t.Fatal("no automatic accession was accepted")
	}

	const supplied = `"RIS1234567"`
	two := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		pending.Go(func() { two <- call(http.MethodPost, key, "application/json", withAccession(supplied)) })
	}
	pending.Wait()
	close(two)
	accepted := 0
	for w := range two {
		if w.Code == http.StatusCreated {
			accepted++
			if !strings.Contains(w.Body.String(), `"accessionNumber":`+supplied) {
				t.Fatalf("supplied accession changed: %s", w.Body)
			}
		} else {
			checkFailure(w, http.StatusConflict, "accessionNumber")
		}
	}
	if accepted != 1 {
		t.Fatalf("expected one accepted supplied accession, got %d", accepted)
	}
	t.Setenv("SYMLIST_ACCESSION_MAX_LENGTH", "12")
	if w := call(http.MethodPost, key, "application/json", `{"birthDate":"20261126",`+withAccession(`"RIS123456789"`)[1:]); w.Code != http.StatusCreated {
		t.Fatalf("configured length was not honored: %d %s", w.Code, w.Body)
	}
	rows, err := store.ListProcedures()
	if err != nil || len(rows) != len(seen)+2 {
		t.Fatalf("a rejected order changed the database: %d rows, %v", len(rows), err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "mwl", "SYMPHONYMWL", "*.wl"))
	if err != nil || len(files) != len(rows) {
		t.Fatalf("expected one worklist per accepted order: %d files, %v", len(files), err)
	}
}
