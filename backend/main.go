package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"symphony-worklist/backend/api"
	"symphony-worklist/backend/db"
	"symphony-worklist/backend/mwl"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	baseDir := os.Getenv("SYMLIST_STATE_DIR")
	if baseDir == "" {
		var err error
		baseDir, err = os.Getwd()
		if err != nil {
			return err
		}
		if filepath.Base(baseDir) == "backend" {
			baseDir = filepath.Dir(baseDir)
		}
	}

	mux := http.NewServeMux()
	if frontendDir := os.Getenv("SYMLIST_FRONTEND_DIR"); frontendDir != "" {
		index, err := os.Stat(filepath.Join(frontendDir, "index.html"))
		if err != nil {
			return fmt.Errorf("open compiled frontend: %w", err)
		}
		if !index.Mode().IsRegular() {
			return errors.New("frontend index.html must be a regular file")
		}
		mux.Handle("/", http.FileServer(http.Dir(frontendDir)))
	}

	dataDir := filepath.Join(baseDir, "data")
	mwlDir := filepath.Join(baseDir, "mwl")
	for _, dir := range []string{dataDir, mwlDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	store, err := db.Open(filepath.Join(dataDir, "symphony.db"))
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer store.Close()

	cfg, err := store.GetConfig()
	if err != nil {
		return err
	}
	procs, err := store.ListProcedures()
	if err != nil {
		return err
	}
	if err := mwl.GenerateAll(mwlDir, cfg.AETitle, procs); err != nil {
		return fmt.Errorf("generate worklist: %w", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:8081")
	if err != nil {
		return err
	}
	defer listener.Close()

	srv := mwl.NewServer(mwlDir)
	if err := srv.Start(cfg.AETitle, cfg.DICOMPort); err != nil {
		log.Printf("DICOM MWL unavailable: %v", err)
	}
	defer srv.Stop()

	mux.Handle("/api/", api.New(store, mwlDir, srv).Routes())
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		mux.ServeHTTP(w, r)
	})
	server := &http.Server{
		Handler:           http.NewCrossOriginProtection().Handler(handler),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	log.Printf("SymList listening on %s", listener.Addr())
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}
