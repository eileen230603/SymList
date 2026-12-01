package db

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"symphony-worklist/backend/models"
)

var studyModalityRegex = regexp.MustCompile(`^[A-Z0-9]{2,8}$`)

func ValidateStudy(s models.StudyCatalog) error {
	code := strings.TrimSpace(s.Code)
	name := strings.TrimSpace(s.Name)
	if code == "" || name == "" {
		return fmt.Errorf("missing required fields (code, name)")
	}
	if mod := strings.ToUpper(strings.TrimSpace(s.Modality)); mod != "" {
		if !studyModalityRegex.MatchString(mod) {
			return fmt.Errorf("invalid modality %q", s.Modality)
		}
	}
	return nil
}

func (s *Store) ListStudies() ([]models.StudyCatalog, error) {
	rows, err := s.DB.Query(`SELECT id, code, name, modality, active FROM study_catalog ORDER BY code, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.StudyCatalog{}
	for rows.Next() {
		var item models.StudyCatalog
		var activeInt int
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Modality, &activeInt); err != nil {
			return nil, err
		}
		item.Active = activeInt == 1
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetStudy(id int64) (*models.StudyCatalog, error) {
	var item models.StudyCatalog
	var activeInt int
	err := s.DB.QueryRow(`SELECT id, code, name, modality, active FROM study_catalog WHERE id=?`, id).
		Scan(&item.ID, &item.Code, &item.Name, &item.Modality, &activeInt)
	if err != nil {
		return nil, err
	}
	item.Active = activeInt == 1
	return &item, nil
}

func (s *Store) CreateStudy(item *models.StudyCatalog) error {
	item.Code = strings.ToUpper(strings.TrimSpace(item.Code))
	item.Name = strings.TrimSpace(item.Name)
	item.Modality = strings.ToUpper(strings.TrimSpace(item.Modality))

	activeInt := 0
	if item.Active {
		activeInt = 1
	}

	res, err := s.DB.Exec(
		`INSERT INTO study_catalog (code, name, modality, active) VALUES (?,?,?,?)`,
		item.Code, item.Name, item.Modality, activeInt,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		item.ID = id
	}
	return err
}

func (s *Store) UpdateStudy(item *models.StudyCatalog) error {
	item.Code = strings.ToUpper(strings.TrimSpace(item.Code))
	item.Name = strings.TrimSpace(item.Name)
	item.Modality = strings.ToUpper(strings.TrimSpace(item.Modality))

	activeInt := 0
	if item.Active {
		activeInt = 1
	}

	res, err := s.DB.Exec(
		`UPDATE study_catalog SET code=?, name=?, modality=?, active=? WHERE id=?`,
		item.Code, item.Name, item.Modality, activeInt, item.ID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) DeleteStudy(id int64) error {
	res, err := s.DB.Exec(`DELETE FROM study_catalog WHERE id=?`, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return err
}