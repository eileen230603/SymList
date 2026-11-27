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

func worklistDir(root, aet string) (string, error) {
	if aet == "" {
		aet = "SYMPHONYMWL"
	}
	if aet == "." || !filepath.IsLocal(aet) || filepath.Base(aet) != aet || strings.ContainsAny(aet, "/\\:") {
		return "", fmt.Errorf("invalid worklist AE title %q", aet)
	}
	return filepath.Join(root, aet), nil
}

func procedurePath(dir, accession string) string {
	return filepath.Join(dir, sanitize(accession)+".wl")
}

func enrichDICOMDetails(p *models.Procedure) {
	if p.DICOMDetails == nil {
		p.DICOMDetails = &models.DICOMDetails{}
	}
	details := p.DICOMDetails

	if strings.TrimSpace(p.StudyInstanceUID) == "" {
		p.StudyInstanceUID = deterministicUID("1.2.826.0.1.3680043.10.5432.1", p.AccessionNumber)
	}

	studyCode := strings.TrimSpace(p.StudyCode)
	studyMeaning := strings.TrimSpace(p.ProcedureDescription)
	if studyMeaning == "" {
		studyMeaning = studyCode
	}

	if details.RequestedProcedureCode == nil && studyCode != "" {
		details.RequestedProcedureCode = &models.DICOMCode{
			Value:   studyCode,
			Scheme:  "SYMLIST",
			Meaning: studyMeaning,
		}
	}

	if len(details.ScheduledProtocolCodes) == 0 {
		var codes []models.DICOMCode
		if studyCode != "" {
			codes = append(codes, models.DICOMCode{
				Value:   studyCode,
				Scheme:  "SYMLIST",
				Meaning: studyMeaning,
			})
		}
		for _, pr := range p.Projections {
			code := strings.TrimSpace(pr.Code)
			if code == "" || strings.EqualFold(code, studyCode) {
				continue
			}
			meaning := strings.TrimSpace(pr.Name)
			if meaning == "" {
				meaning = code
			}
			codes = append(codes, models.DICOMCode{
				Value:   code,
				Scheme:  "SYMLIST_PROJ",
				Meaning: meaning,
			})
		}
		details.ScheduledProtocolCodes = codes
	}

	if strings.TrimSpace(details.ScheduledProcedureStepDescription) == "" {
		baseDesc := strings.TrimSpace(p.ProcedureDescription)
		var projLabels []string
		for _, pr := range p.Projections {
			c := strings.TrimSpace(pr.Code)
			n := strings.TrimSpace(pr.Name)
			switch {
			case c != "" && n != "" && !strings.EqualFold(c, n):
				projLabels = append(projLabels, fmt.Sprintf("%s (%s)", c, n))
			case c != "":
				projLabels = append(projLabels, c)
			case n != "":
				projLabels = append(projLabels, n)
			}
		}
		if len(projLabels) > 0 {
			summary := strings.Join(projLabels, ", ")
			if baseDesc != "" {
				details.ScheduledProcedureStepDescription = fmt.Sprintf("%s — %s", baseDesc, summary)
			} else {
				details.ScheduledProcedureStepDescription = summary
			}
		} else {
			details.ScheduledProcedureStepDescription = baseDesc
		}
	}
}

func GenerateAll(root, aet string, procedures []models.Procedure) error {
	dir, err := worklistDir(root, aet)
	if err != nil {
		return err
	}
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
	enrichDICOMDetails(&p)
	data, err := BuildMWL(p)
	if err != nil {
		return err
	}
	return os.WriteFile(procedurePath(dir, p.AccessionNumber), data, 0o644)
}

func RemoveProcedure(dir string, accession string) {
	_ = os.Remove(procedurePath(dir, accession))
}