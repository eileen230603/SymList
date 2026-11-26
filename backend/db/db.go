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
	scheduled_station_aetitle TEXT NOT NULL,
	study_id INTEGER,
	study_code TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS config (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	emr_url TEXT NOT NULL DEFAULT '',
	ae_title TEXT NOT NULL DEFAULT 'SYMPHONYMWL',
	dicom_port INTEGER NOT NULL DEFAULT 104,
	use_simulated INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS study_catalog (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	modality TEXT NOT NULL DEFAULT '',
	active INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS projections (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	study_id INTEGER,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	modality TEXT NOT NULL DEFAULT '',
	active INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS procedure_projections (
	procedure_id INTEGER NOT NULL,
	projection_id INTEGER NOT NULL,
	PRIMARY KEY (procedure_id, projection_id),
	FOREIGN KEY (procedure_id) REFERENCES procedures(id) ON DELETE CASCADE,
	FOREIGN KEY (projection_id) REFERENCES projections(id) ON DELETE CASCADE
);
INSERT OR IGNORE INTO config(id, emr_url, ae_title, dicom_port, use_simulated)
VALUES (1, '', 'SYMPHONYMWL', 104, 1);
`
	if _, err := s.DB.Exec(schema); err != nil {
		return err
	}
	return s.ensureProcedureStudyColumns()
}
func (s *Store) ensureProcedureStudyColumns() error {
	for _, stmt := range []string{
		`ALTER TABLE procedures ADD COLUMN study_id INTEGER`,
		`ALTER TABLE procedures ADD COLUMN study_code TEXT NOT NULL DEFAULT ''`,
	} {
		if _, err := s.DB.Exec(stmt); err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
			return err
		}
	}
	return nil
}

func scanProcedureRow(scanner interface {
	Scan(dest ...any) error
}) (models.Procedure, error) {
	var p models.Procedure
	var studyID sql.NullInt64
	err := scanner.Scan(
		&p.ID,
		&p.PatientID,
		&p.PatientName,
		&p.BirthDate,
		&p.Sex,
		&p.AccessionNumber,
		&p.Modality,
		&p.ScheduledDate,
		&p.ScheduledTime,
		&p.ProcedureDescription,
		&p.ScheduledStationAETitle,
		&studyID,
		&p.StudyCode,
	)
	if err != nil {
		return p, err
	}
	if studyID.Valid {
		v := studyID.Int64
		p.StudyID = &v
	}
	return p, nil
}
func (s *Store) setProcedureProjections(procedureID int64, projectionIDs []int64) error {
	if _, err := s.DB.Exec(`DELETE FROM procedure_projections WHERE procedure_id=?`, procedureID); err != nil {
		return err
	}
	if len(projectionIDs) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(projectionIDs))
	for _, projID := range projectionIDs {
		if projID <= 0 {
			continue
		}
		if _, exists := seen[projID]; exists {
			continue
		}
		seen[projID] = struct{}{}
		if _, err := s.DB.Exec(
			`INSERT INTO procedure_projections (procedure_id, projection_id) VALUES (?, ?)`,
			procedureID,
			projID,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) attachProjectionsToProcedures(procs []models.Procedure) error {
	if len(procs) == 0 {
		return nil
	}
	rows, err := s.DB.Query(`
		SELECT pp.procedure_id, p.id, p.study_id, p.code, p.name, p.modality, p.active
		FROM procedure_projections pp
		INNER JOIN projections p ON p.id = pp.projection_id
		ORDER BY pp.procedure_id, p.code, p.id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	byProc := make(map[int64][]models.Projection)
	idsByProc := make(map[int64][]int64)

	for rows.Next() {
		var procID int64
		var proj models.Projection
		var studyID sql.NullInt64
		var activeInt int
		if err := rows.Scan(
			&procID,
			&proj.ID,
			&studyID,
			&proj.Code,
			&proj.Name,
			&proj.Modality,
			&activeInt,
		); err != nil {
			return err
		}
		if studyID.Valid {
			v := studyID.Int64
			proj.StudyID = &v
		}
		proj.Active = activeInt == 1
		byProc[procID] = append(byProc[procID], proj)
		idsByProc[procID] = append(idsByProc[procID], proj.ID)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for i := range procs {
		id := procs[i].ID
		procs[i].Projections = byProc[id]
		procs[i].ProjectionIDs = idsByProc[id]
	}
	return nil
}
func (s *Store) ListProcedures() ([]models.Procedure, error) {
	rows, err := s.DB.Query(`SELECT id, patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, study_id, study_code FROM procedures ORDER BY scheduled_date, scheduled_time, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Procedure{}
	for rows.Next() {
		p, err := scanProcedureRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachProjectionsToProcedures(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GetProcedure(id int64) (*models.Procedure, error) {
	row := s.DB.QueryRow(`SELECT id, patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, study_id, study_code FROM procedures WHERE id=?`, id)
	p, err := scanProcedureRow(row)
	if err != nil {
		return nil, err
	}
	list := []models.Procedure{p}
	if err := s.attachProjectionsToProcedures(list); err != nil {
		return nil, err
	}
	return &list[0], nil
}

func (s *Store) CreateProcedure(p *models.Procedure) error {
	res, err := s.DB.Exec(`INSERT INTO procedures (patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, study_id, study_code) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.StudyID, p.StudyCode)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = id
	return s.setProcedureProjections(p.ID, p.ProjectionIDs)
}
func ValidateProjection(proj models.Projection) error {
	if strings.TrimSpace(proj.Code) == "" || strings.TrimSpace(proj.Name) == "" {
		return fmt.Errorf("missing required fields (code, name)")
	}
	return nil
}

func (s *Store) ListProjections() ([]models.Projection, error) {
	rows, err := s.DB.Query(`SELECT id, study_id, code, name, modality, active FROM projections ORDER BY code, name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Projection{}
	for rows.Next() {
		var proj models.Projection
		var studyID sql.NullInt64
		var activeInt int
		if err := rows.Scan(&proj.ID, &studyID, &proj.Code, &proj.Name, &proj.Modality, &activeInt); err != nil {
			return nil, err
		}
		if studyID.Valid {
			v := studyID.Int64
			proj.StudyID = &v
		}
		proj.Active = activeInt == 1
		out = append(out, proj)
	}
	return out, rows.Err()
}

func (s *Store) CreateProjection(proj *models.Projection) error {
	activeInt := 1
	if !proj.Active {
		activeInt = 0
	}
	res, err := s.DB.Exec(
		`INSERT INTO projections (study_id, code, name, modality, active) VALUES (?, ?, ?, ?, ?)`,
		proj.StudyID,
		strings.TrimSpace(strings.ToUpper(proj.Code)),
		strings.TrimSpace(proj.Name),
		strings.TrimSpace(strings.ToUpper(proj.Modality)),
		activeInt,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		proj.ID = id
	}
	return err
}

func (s *Store) UpdateProjection(proj models.Projection) error {
	activeInt := 0
	if proj.Active {
		activeInt = 1
	}
	_, err := s.DB.Exec(
		`UPDATE projections SET study_id=?, code=?, name=?, modality=?, active=? WHERE id=?`,
		proj.StudyID,
		strings.TrimSpace(strings.ToUpper(proj.Code)),
		strings.TrimSpace(proj.Name),
		strings.TrimSpace(strings.ToUpper(proj.Modality)),
		activeInt,
		proj.ID,
	)
	return err
}

func (s *Store) DeleteProjection(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM projections WHERE id=?`, id)
	return err
}
func (s *Store) UpdateProcedure(p *models.Procedure) error {
	_, err := s.DB.Exec(`UPDATE procedures SET patient_id=?, patient_name=?, birth_date=?, sex=?, accession_number=?, modality=?, scheduled_date=?, scheduled_time=?, procedure_description=?, scheduled_station_aetitle=?, study_id=?, study_code=? WHERE id=?`,
		p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.StudyID, p.StudyCode, p.ID)
	if err != nil {
		return err
	}
	return s.setProcedureProjections(p.ID, p.ProjectionIDs)
}

func (s *Store) DeleteProcedure(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM procedures WHERE id=?`, id)
	return err
}

func (s *Store) UpsertByAccession(p models.Procedure) (bool, error) {
	_, err := s.DB.Exec(`INSERT INTO procedures (patient_id, patient_name, birth_date, sex, accession_number, modality, scheduled_date, scheduled_time, procedure_description, scheduled_station_aetitle, study_id, study_code)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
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
	study_id=COALESCE(excluded.study_id, procedures.study_id),
	study_code=CASE WHEN excluded.study_code != '' THEN excluded.study_code ELSE procedures.study_code END
`, p.PatientID, p.PatientName, p.BirthDate, p.Sex, p.AccessionNumber, p.Modality, p.ScheduledDate, p.ScheduledTime, p.ProcedureDescription, p.ScheduledStationAETitle, p.StudyID, p.StudyCode)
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
