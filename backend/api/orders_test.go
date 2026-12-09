package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"symphony-worklist/backend/db"
	"symphony-worklist/backend/mwl"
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
		if secret != "" {
			r.Header.Set("X-API-Key", secret)
		}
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
		if len(fields) == 3 && (response["tag"] != fields[1] || response["vr"] != fields[2]) {
			t.Fatalf("expected tag %s and VR %s, got %s", fields[1], fields[2], w.Body)
		}
	}
	t.Setenv("SYMLIST_API_KEY", "")
	t.Setenv("SYMLIST_ACCESSION_MAX_LENGTH", "")
	checkFailure(call(http.MethodPost, key, "application/json", valid), 503)
	t.Setenv("SYMLIST_API_KEY", key)
	checkFailure(call(http.MethodGet, key, "application/json", valid), 405)
	checkFailure(call(http.MethodPost, "", "application/json", valid), 401)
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
		{`{"referringPhysicianName":"Pérez\\Ana",` + valid[1:], "referringPhysicianName"},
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
	for _, tc := range []struct{ json, field, tag, vr string }{
		{`"studyInstanceUID":"1.02.3"`, "studyInstanceUID", "(0020,000D)", "UI"},
		{`"requestedProcedurePriority":"URGENT"`, "requestedProcedurePriority", "(0040,1003)", "SH"},
		{`"requestedProcedureId":"12345678901234567"`, "requestedProcedureId", "(0040,1001)", "SH"},
		{`"scheduledProcedureStepId":"bad\\id"`, "scheduledProcedureStepId", "(0040,0009)", "SH"},
		{`"requestedProcedureCode":{"codeValue":"TEST","codeMeaning":"Test"}`, "requestedProcedureCode.codingSchemeDesignator", "(0008,0102)", "SH"},
		{`"scheduledProtocolCodes":[{"codeValue":"TEST","codingSchemeDesignator":"99TEST"}]`, "scheduledProtocolCodes[0].codeMeaning", "(0008,0104)", "LO"},
		{`"referencedStudies":[{"referencedSOPClassUID":"1.2.3"}]`, "referencedStudies[0].referencedSOPInstanceUID", "(0008,1155)", "UI"},
	} {
		checkFailure(call(http.MethodPost, key, "application/json", "{"+tc.json+","+valid[1:]), 422, tc.field, tc.tag, tc.vr)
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
		if err != nil || row.PatientName != "Pérez Rojas^Ana María" || row.AccessionNumber != result.AccessionNumber || row.Modality != "DX" || row.ScheduledStationAETitle != "FCR-CSL" || row.ReferringPhysicianName != nil {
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
	const details = `"birthDate":"20261126","sex":"F","referringPhysicianName":"Pérez Rojas^Ana","studyInstanceUID":"2.25.1234","requestedProcedureId":"REQ-81","requestedProcedurePriority":"HIGH","scheduledProcedureStepId":"STEP-52","scheduledProcedureStepDescription":"Tórax frontal y lateral","requestedProcedureCode":{"codeValue":"REQTEST","codingSchemeDesignator":"99TEST","codeMeaning":"Fixture de prueba"},"scheduledProtocolCodes":[{"codeValue":"APTEST","codingSchemeDesignator":"99TEST","codingSchemeVersion":"V1","codeMeaning":"Proyección de prueba A"},{"codeValue":"LATTEST","codingSchemeDesignator":"99TEST","codeMeaning":"Proyección de prueba B"}],"referencedStudies":[{"referencedSOPClassUID":"1.2.840.10008.5.1.4.1.1.1","referencedSOPInstanceUID":"2.25.4321"}],`
	if w := call(http.MethodPost, key, "application/json", `{`+details+withAccession(`"RIS123456789"`)[1:]); w.Code != http.StatusCreated {
		t.Fatalf("configured length was not honored: %d %s", w.Code, w.Body)
	}
	rows, err := store.ListProcedures()
	if err != nil || len(rows) != len(seen)+2 {
		t.Fatalf("a rejected order changed the database: %d rows, %v", len(rows), err)
	}
	for _, row := range rows {
		if row.AccessionNumber == "RIS123456789" && (row.ReferringPhysicianName == nil || *row.ReferringPhysicianName != "Pérez Rojas^Ana" || row.StudyInstanceUID != "2.25.1234" || row.DICOMDetails == nil || row.RequestedProcedureID != "REQ-81" || row.ScheduledProcedureStepID != "STEP-52" || row.RequestedProcedurePriority != "HIGH" || row.RequestedProcedureCode == nil || len(row.ScheduledProtocolCodes) != 2 || len(row.ReferencedStudies) != 1) {
			t.Fatalf("DICOM values not persisted: %+v", row)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "mwl", "SYMPHONYMWL", "RIS123456789.wl"))
	if err != nil || !bytes.Contains(data, []byte("\x08\x00\x90\x00PN")) || !bytes.Contains(data, []byte("Pérez Rojas^Ana")) {
		t.Fatalf("referring physician missing from worklist: %v", err)
	}
	step := bytes.Index(data, []byte("\x40\x00\x00\x01SQ"))
	order := bytes.Index(data, []byte("\x40\x00\x01\x10SH"))
	if step < 0 || order <= step || !bytes.Contains(data[:step], []byte("\x32\x00\x64\x10SQ")) || !bytes.Contains(data[:step], []byte("\x08\x00\x10\x11SQ")) {
		t.Fatal("requested procedure, references or scheduled step sequence missing or misplaced")
	}
	for _, value := range []string{"\x40\x00\x08\x00SQ", "APTEST", "LATTEST", "STEP-52", "Tórax frontal y lateral", "FCR-CSL"} {
		if !bytes.Contains(data[step:order], []byte(value)) {
			t.Fatalf("missing scheduled step value %q", value)
		}
	}
	for _, value := range []string{"REQ-81", "REQTEST", "\x40\x00\x03\x10SH", "HIGH", "2.25.1234", "2.25.4321", "20261126", "093000", "TEST-1", "Pérez Rojas^Ana María"} {
		if !bytes.Contains(data, []byte(value)) {
			t.Fatalf("missing worklist value %q", value)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "mwl", "SYMPHONYMWL", "*.wl"))
	if err != nil || len(files) != len(rows) {
		t.Fatalf("expected one worklist per accepted order: %d files, %v", len(files), err)
	}
	var id int64
	for _, row := range rows {
		if row.AccessionNumber == "RIS123456789" {
			id = row.ID
		}
	}
	if id == 0 {
		t.Fatal("missing order for inspection")
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	path := "/api/procedures/" + strconv.FormatInt(id, 10) + "/dicom"
	read := func() mwl.Inspection {
		t.Helper()
		w := get(path)
		var inspection mwl.Inspection
		if err := json.Unmarshal(w.Body.Bytes(), &inspection); w.Code != 200 || err != nil || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("could not read generated Worklist: %d %s", w.Code, w.Body)
		}
		return inspection
	}
	snapshot := read()
	if len(snapshot.Errors) != 0 {
		t.Fatalf("unexpected validation errors: %+v", snapshot.Errors)
	}
	foundProtocols := false
	for _, element := range snapshot.Elements {
		if element.Tag != "(0040,0100)" || len(element.Items) != 1 {
			continue
		}
		for _, child := range element.Items[0] {
			if child.Tag == "(0040,0008)" && child.VR == "SQ" && child.VM == "1" && len(child.Items) == 2 {
				foundProtocols = true
			}
		}
	}
	if !foundProtocols {
		t.Fatal("nested protocol sequence not exposed")
	}
	file := filepath.Join(dir, "mwl", "SYMPHONYMWL", "RIS123456789.wl")
	if err := os.WriteFile(file, bytes.Replace(data, []byte("HIGH"), []byte("FAIL"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot = read()
	if len(snapshot.Errors) != 1 || snapshot.Errors[0].Tag != "(0040,1003)" {
		t.Fatalf("unexpected on-disk validation: %+v", snapshot.Errors)
	}
	foundValue := false
	for _, element := range snapshot.Elements {
		if element.Tag == "(0040,1003)" && element.Value != nil && *element.Value == "FAIL" {
			foundValue = true
		}
	}
	if !foundValue {
		t.Fatal("inspection did not read the value on disk")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if w := get(path); w.Code != 404 {
		t.Fatalf("missing file returned %d", w.Code)
	}
	catalog := get("/api/dicom/tags")
	var tags map[string]struct {
		Tag, Name, VR, VM string
		Sequences         []string
		Rules             struct{ MaxLength int }
	}
	if err := json.Unmarshal(catalog.Body.Bytes(), &tags); catalog.Code != 200 || err != nil {
		t.Fatalf("invalid catalog: %s", catalog.Body)
	}
	station := tags["scheduledStationAETitle"]
	if station.Tag != "(0040,0001)" || station.VM != "1-n" || station.Rules.MaxLength != 16 || len(station.Sequences) != 1 || station.Sequences[0] != "scheduledProcedureStepSequence" {
		t.Fatalf("incorrect station metadata: %+v", station)
	}
}
