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
	data, err := BuildMWL(p)
	if err != nil {
		return err
	}
	return os.WriteFile(procedurePath(dir, p.AccessionNumber), data, 0o644)
}

func RemoveProcedure(dir string, accession string) {
	_ = os.Remove(procedurePath(dir, accession))
}
