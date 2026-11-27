package db

import (
	"database/sql"
	"encoding/json"
	"math/big"
	"strings"

	"symphony-worklist/backend/models"

	"github.com/google/uuid"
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
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	for _, column := range []string{"referring_physician_name", "study_instance_uid", "dicom_details"} {
		var exists bool
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pragma_table_info('procedures') WHERE name = ?)`, column).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if _, err := tx.Exec(`ALTER TABLE procedures ADD COLUMN ` + column + ` TEXT`); err != nil {
				return err
			}
		}
	}
	rows, err := tx.Query(`SELECT id FROM procedures WHERE study_instance_uid IS NULL OR study_instance_uid = ''`)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE procedures SET study_instance_uid = ? WHERE id = ?`, newStudyUID(), id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func newStudyUID() string {
	id := uuid.New()
	return "2.25." + new(big.Int).SetBytes(id[:]).String()
}

const procedureColumns = `id, patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, referring_physician_name, study_instance_uid, dicom_details`

func scanProcedure(row interface{ Scan(...any) error }) (*models.Procedure, error) {
	var p models.Procedure
	var details sql.NullString
	if err := row.Scan(&p.ID, &p.PatientID, &p.PatientName, &p.BirthDate, &p.Sex, &p.AccessionNumber, &p.Modality, &p.ScheduledDate, &p.ScheduledTime, &p.ProcedureDescription, &p.ScheduledStationAETitle, &p.ReferringPhysicianName, &p.StudyInstanceUID, &details); err != nil {
		return nil, err
	}
	if details.Valid {
		if err := json.Unmarshal([]byte(details.String), &p.DICOMDetails); err != nil {
			return nil, err
		}
	}
	return &p, nil
}

func encodeDetails(details *models.DICOMDetails) (sql.NullString, error) {
	if details == nil {
		return sql.NullString{}, nil
	}
	data, err := json.Marshal(details)
	return sql.NullString{String: string(data), Valid: err == nil}, err
}

func (s *Store) ListProcedures() ([]models.Procedure, error) {
	rows, err := s.DB.Query(`SELECT ` + procedureColumns + ` FROM procedures ORDER BY scheduled_date, scheduled_time, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Procedure{}
	for rows.Next() {
		p, err := scanProcedure(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *Store) GetProcedure(id int64) (*models.Procedure, error) {
	return scanProcedure(s.DB.QueryRow(`SELECT `+procedureColumns+` FROM procedures WHERE id=?`, id))
}

func (s *Store) CreateProcedure(p *models.Procedure) error {
	details, err := encodeDetails(p.DICOMDetails)
	if err != nil {
		return err
	}
	if p.StudyInstanceUID == "" {
		p.StudyInstanceUID = newStudyUID()
	}
	res, err := s.DB.Exec(`INSERT INTO procedures (patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, referring_physician_name, study_instance_uid, dicom_details) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.ReferringPhysicianName, p.StudyInstanceUID, details)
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
	details, err := encodeDetails(p.DICOMDetails)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`UPDATE procedures SET patient_id=?, patient_name=?, birth_date=?, sex=?, accession_number=?, modality=?, scheduled_date=?, scheduled_time=?, procedure_description=?, scheduled_station_aetitle=?, referring_physician_name=COALESCE(?, referring_physician_name), study_instance_uid=COALESCE(NULLIF(?, ''), study_instance_uid), dicom_details=COALESCE(?, dicom_details) WHERE id=?`,
		p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.ReferringPhysicianName, p.StudyInstanceUID, details, p.ID)
	return err
}

func (s *Store) DeleteProcedure(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM procedures WHERE id=?`, id)
	return err
}

func (s *Store) UpsertByAccession(p models.Procedure) (bool, error) {
	details, err := encodeDetails(p.DICOMDetails)
	if err != nil {
		return false, err
	}
	uid := p.StudyInstanceUID
	if uid == "" {
		uid = newStudyUID()
	}
	_, err = s.DB.Exec(`INSERT INTO procedures (patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, referring_physician_name, study_instance_uid, dicom_details)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(accession_number) DO UPDATE SET
	patient_id=excluded.patient_id,
	patient_name=excluded.patient_name,
	birth_date=excluded.birth_date,
	sex=excluded.sex,
	modality=excluded.modality,
	scheduled_date=excluded.scheduled_date,
	scheduled_time=excluded.scheduled_time,
	procedure_description=excluded.procedure_description,
	scheduled_station_aetitle=excluded.scheduled_station_aetitle,
	referring_physician_name=COALESCE(excluded.referring_physician_name, procedures.referring_physician_name),
	study_instance_uid=COALESCE(NULLIF(?, ''), procedures.study_instance_uid),
	dicom_details=COALESCE(excluded.dicom_details, procedures.dicom_details)
`, p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.ReferringPhysicianName, uid, details, p.StudyInstanceUID)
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

func Validate(p models.Procedure, strict bool) error {
	if err := models.ValidateValue("accessionNumber", p.AccessionNumber, true); err != nil {
		return err
	}
	if err := models.ValidateDICOM(p, strict); err != nil {
		return err
	}
	return nil
}
