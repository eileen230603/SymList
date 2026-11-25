package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"symphony-worklist/backend/api"
	"symphony-worklist/backend/db"
	"symphony-worklist/backend/mwl"
)

func main() {
	baseDir, _ := os.Getwd()
	// when run from backend/, keep data/mwl at project root
	if filepath.Base(baseDir) == "backend" {
		baseDir = filepath.Dir(baseDir)
	}
	dataDir := filepath.Join(baseDir, "data")
	mwlDir := filepath.Join(baseDir, "mwl")
	_ = os.MkdirAll(dataDir, 0o755)
	_ = os.MkdirAll(mwlDir, 0o755)

	store, err := db.Open(filepath.Join(dataDir, "symphony.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer store.Close()

	srv := mwl.NewServer(mwlDir)
	cfg, err := store.GetConfig()
	if err == nil {
		// generate files for existing data
		if procs, err := store.ListProcedures(); err == nil {
			if err := mwl.GenerateAll(mwlDir, cfg.AETitle, procs); err != nil {
				log.Printf("generate worklist: %v", err)
			}
		}
		if err := srv.Start(cfg.AETitle, cfg.DICOMPort); err != nil {
			log.Printf("warning: could not start wlmscpfs: %v (DICOM C-FIND requires DCMTK wlmscpfs installed)", err)
		}
	}
	defer srv.Stop()

	handler := api.New(store, mwlDir, srv).Routes()
	addr := ":8081"
	log.Printf("symphony-worklist backend listening on %s", addr)
	log.Printf("DB: %s | MWL dir: %s", filepath.Join(dataDir, "symphony.db"), mwlDir)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
