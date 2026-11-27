package db

import (
	"database/sql"
	"path/filepath"
	"testing"

	"symphony-worklist/backend/models"
)

func TestCatalogAndDICOMDetailsPersistTogether(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "orders.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	study := models.StudyCatalog{Code: "TEST", Name: "Fixture", Modality: "DX", Active: true}
	if err := store.CreateStudy(&study); err != nil {
		t.Fatal(err)
	}
	projection := models.Projection{StudyID: &study.ID, Code: "FIXTURE", Name: "Fixture", Active: true}
	if err := store.CreateProjection(&projection); err != nil {
		t.Fatal(err)
	}
	order := models.Procedure{
		PatientID: "P1", PatientName: "Test^Patient", AccessionNumber: "ORD1",
		StudyID: &study.ID, StudyCode: study.Code, ProjectionIDs: []int64{projection.ID},
		DICOMDetails: &models.DICOMDetails{RequestedProcedurePriority: "HIGH"},
	}
	if err := store.CreateProcedure(&order); err != nil {
		t.Fatal(err)
	}
	rows, err := store.ListProcedures()
	if err != nil || len(rows) != 1 {
		t.Fatalf("list procedures: %v", err)
	}
	row := rows[0]
	if row.StudyID == nil || *row.StudyID != study.ID || row.StudyCode != study.Code || len(row.Projections) != 1 || row.Projections[0].ID != projection.ID || row.DICOMDetails == nil || row.RequestedProcedurePriority != "HIGH" || row.StudyInstanceUID != order.StudyInstanceUID {
		t.Fatalf("catalog or DICOM fields lost: %+v", row)
	}
	row.ProjectionIDs = []int64{}
	if err := store.UpdateProcedure(&row); err != nil {
		t.Fatal(err)
	}
	updated, err := store.GetProcedure(row.ID)
	if err != nil || len(updated.ProjectionIDs) != 0 || updated.RequestedProcedurePriority != "HIGH" {
		t.Fatalf("update lost DICOM details or retained removed projections: %+v, %v", updated, err)
	}
}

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
