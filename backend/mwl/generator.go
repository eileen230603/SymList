package mwl

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"symphony-worklist/backend/models"
)

var safeName = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

func sanitize(name string) string {
	s := safeName.ReplaceAllString(name, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		s = "item"
	}
	return s
}

func GenerateAll(root, aet string, procedures []models.Procedure) error {
	if aet == "" {
		aet = "SYMPHONYMWL"
	}
	if !filepath.IsLocal(aet) || filepath.Base(aet) != aet || strings.ContainsAny(aet, "/\\:") {
		return fmt.Errorf("invalid worklist AE title %q", aet)
	}
	dir := filepath.Join(root, aet)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "lockfile"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if err := lock.Close(); err != nil {
		return err
	}
	// clear old .wl files
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".wl") {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	for _, p := range procedures {
		if err := WriteProcedure(dir, p); err != nil {
			return err
		}
	}
	return nil
}

func WriteProcedure(dir string, p models.Procedure) error {
	var projs []ProjectionItem
	for _, pr := range p.Projections {
		projs = append(projs, ProjectionItem{
			Code: pr.Code,
			Name: pr.Name,
		})
	}

	pp := PatientProcedure{
		PatientID:               p.PatientID,
		PatientName:             p.PatientName,
		BirthDate:               p.BirthDate,
		Sex:                     p.Sex,
		AccessionNumber:         p.AccessionNumber,
		StudyCode:               p.StudyCode,
		Projections:             projs,
		Modality:                p.Modality,
		ScheduledDate:           p.ScheduledDate,
		ScheduledTime:           p.ScheduledTime,
		ProcedureDescription:    p.ProcedureDescription,
		ScheduledStationAETitle: p.ScheduledStationAETitle,
	}
	data, err := BuildMWL(pp)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%s.wl", sanitize(p.AccessionNumber))
	return os.WriteFile(filepath.Join(dir, name), data, 0o644)
}

func RemoveProcedure(dir string, accession string) {
	name := fmt.Sprintf("%s.wl", sanitize(accession))
	_ = os.Remove(filepath.Join(dir, name))
}
