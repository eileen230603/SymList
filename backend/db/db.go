package db

import (
	"database/sql"
	"fmt"
	"strings"

	"symphony-worklist/backend/models"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		return nil, err
	}
	s := &Store{DB: db}
	if err := s.init(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) init() error {
	schema := `
CREATE TABLE IF NOT EXISTS procedures (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	patient_id TEXT NOT NULL,
	patient_name TEXT NOT NULL,
	birth_date TEXT NOT NULL,
	sex TEXT NOT NULL,
	accession_number TEXT NOT NULL UNIQUE,
	modality TEXT NOT NULL,
	scheduled_date TEXT NOT NULL,
	scheduled_time TEXT NOT NULL,
	procedure_description TEXT NOT NULL,
	scheduled_station_aetitle TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS config (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	emr_url TEXT NOT NULL DEFAULT '',
	ae_title TEXT NOT NULL DEFAULT 'SYMPHONYMWL',
	dicom_port INTEGER NOT NULL DEFAULT 104,
	use_simulated INTEGER NOT NULL DEFAULT 1
);
INSERT OR IGNORE INTO config(id, emr_url, ae_title, dicom_port, use_simulated)
VALUES (1, '', 'SYMPHONYMWL', 104, 1);
`
	_, err := s.DB.Exec(schema)
	return err
}

func (s *Store) ListProcedures() ([]models.Procedure, error) {
	rows, err := s.DB.Query(`SELECT id, patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle FROM procedures ORDER BY scheduled_date, scheduled_time, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Procedure{}
	for rows.Next() {
		var p models.Procedure
		if err := rows.Scan(&p.ID, &p.PatientID, &p.PatientName, &p.BirthDate, &p.Sex, &p.AccessionNumber, &p.Modality, &p.ScheduledDate, &p.ScheduledTime, &p.ProcedureDescription, &p.ScheduledStationAETitle); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProcedure(id int64) (*models.Procedure, error) {
	var p models.Procedure
	err := s.DB.QueryRow(`SELECT id, patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle FROM procedures WHERE id=?`, id).
		Scan(&p.ID, &p.PatientID, &p.PatientName, &p.BirthDate, &p.Sex, &p.AccessionNumber, &p.Modality, &p.ScheduledDate, &p.ScheduledTime, &p.ProcedureDescription, &p.ScheduledStationAETitle)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) CreateProcedure(p *models.Procedure) error {
	res, err := s.DB.Exec(`INSERT INTO procedures (patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		p.ID = id
	}
	return err
}

func (s *Store) UpdateProcedure(p *models.Procedure) error {
	_, err := s.DB.Exec(`UPDATE procedures SET patient_id=?, patient_name=?, birth_date=?, sex=?, accession_number=?, modality=?, scheduled_date=?, scheduled_time=?, procedure_description=?, scheduled_station_aetitle=? WHERE id=?`,
		p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.ID)
	return err
}

func (s *Store) DeleteProcedure(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM procedures WHERE id=?`, id)
	return err
}

func (s *Store) UpsertByAccession(p models.Procedure) (bool, error) {
	_, err := s.DB.Exec(`INSERT INTO procedures (patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle)
VALUES (?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(accession_number) DO UPDATE SET
	patient_id=excluded.patient_id,
	patient_name=excluded.patient_name,
	birth_date=excluded.birth_date,
	sex=excluded.sex,
	modality=excluded.modality,
	scheduled_date=excluded.scheduled_date,
	scheduled_time=excluded.scheduled_time,
	procedure_description=excluded.procedure_description,
	scheduled_station_aetitle=excluded.scheduled_station_aetitle
`, p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) GetConfig() (models.Config, error) {
	var c models.Config
	var sim int
	err := s.DB.QueryRow(`SELECT emr_url, ae_title, dicom_port, use_simulated FROM config WHERE id=1`).Scan(&c.EMRURL, &c.AETitle, &c.DICOMPort, &sim)
	c.UseSimulated = sim == 1
	return c, err
}

func (s *Store) SaveConfig(c models.Config) error {
	sim := 0
	if c.UseSimulated {
		sim = 1
	}
	if c.DICOMPort == 0 {
		c.DICOMPort = 104
	}
	if strings.TrimSpace(c.AETitle) == "" {
		c.AETitle = "SYMPHONYMWL"
	}
	_, err := s.DB.Exec(`UPDATE config SET emr_url=?, ae_title=?, dicom_port=?, use_simulated=? WHERE id=1`, c.EMRURL, c.AETitle, c.DICOMPort, sim)
	return err
}

func IsUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(strings.ToLower(msg), "unique") || strings.Contains(msg, "UNIQUE constraint failed")
}

func (s *Store) Close() error { return s.DB.Close() }

func Validate(p models.Procedure) error {
	if strings.TrimSpace(p.PatientID) == "" || strings.TrimSpace(p.PatientName) == "" || strings.TrimSpace(p.AccessionNumber) == "" {
		return fmt.Errorf("missing required fields (patientId, patientName, accessionNumber)")
	}
	return nil
}
