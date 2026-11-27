package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestReferringPhysicianMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`CREATE TABLE procedures (
		id INTEGER PRIMARY KEY, patient_id TEXT, patient_name TEXT, birth_date TEXT,
		sex TEXT, accession_number TEXT UNIQUE, modality TEXT, scheduled_date TEXT,
		scheduled_time TEXT, procedure_description TEXT, scheduled_station_aetitle TEXT);
		INSERT INTO procedures VALUES (1, 'P1', 'Test^Patient', '', '', 'LEGACY1', 'DX',
		'20261126', '093000', 'Test', 'FCR-CSL');`)
	_ = legacy.Close()
	if err != nil {
		t.Fatal(err)
	}

	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	row, err := store.GetProcedure(1)
	if err != nil || row.ReferringPhysicianName != nil || row.ScheduledStationAETitle != "FCR-CSL" || row.StudyInstanceUID == "" {
		t.Fatalf("legacy order changed: %+v, %v", row, err)
	}
	name := "Pérez^Ana"
	uid := row.StudyInstanceUID
	row.ReferringPhysicianName = &name
	if err := store.UpdateProcedure(row); err != nil {
		t.Fatal(err)
	}
	row.ReferringPhysicianName = nil
	row.StudyInstanceUID = ""
	if _, err := store.UpsertByAccession(*row); err != nil {
		t.Fatal(err)
	}
	row, err = store.GetProcedure(1)
	if err != nil || row.ReferringPhysicianName == nil || *row.ReferringPhysicianName != name || row.StudyInstanceUID != uid {
		t.Fatalf("sync changed persisted DICOM values: %+v, %v", row, err)
	}
}
