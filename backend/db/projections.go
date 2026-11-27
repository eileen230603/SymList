package db

import (
	"database/sql"
	"fmt"
	"strings"
	"symphony-worklist/backend/models"
)

func setProcedureProjections(tx *sql.Tx, procedureID int64, projectionIDs []int64) error {
	if _, err := tx.Exec(`DELETE FROM procedure_projections WHERE procedure_id=?`, procedureID); err != nil {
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
		if _, err := tx.Exec(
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
