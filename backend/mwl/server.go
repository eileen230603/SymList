package mwl

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

type Server struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	done    chan struct{}
	aet     string
	port    int
	dir     string
	binPath string
}

func NewServer(dir string) *Server {
	return &Server{dir: dir, binPath: findWlmscpfs()}
}

func findWlmscpfs() string {
	if p, err := exec.LookPath("wlmscpfs"); err == nil {
		return p
	}
	// common windows install locations
	candidates := []string{
		`C:\dcmtk\bin\wlmscpfs.exe`,
		`C:\Program Files\DCMTK\bin\wlmscpfs.exe`,
		`C:\Program Files (x86)\DCMTK\bin\wlmscpfs.exe`,
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "wlmscpfs"
}

func (s *Server) Start(aet string, port int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
	if aet == "" {
		aet = "SYMPHONYMWL"
	}
	if port <= 0 {
		port = 104
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	absDir, _ := filepath.Abs(s.dir)
	cmd := exec.Command(s.binPath, "-dfp", absDir, fmt.Sprintf("%d", port))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start wlmscpfs (%s): %w", s.binPath, err)
	}
	s.cmd = cmd
	done := make(chan struct{})
	s.done = done
	go func() {
		err := cmd.Wait()
		close(done)
		if err != nil {
			log.Printf("wlmscpfs exited: %v", err)
		}
	}()
	s.aet = aet
	s.port = port
	log.Printf("wlmscpfs started pid=%d port=%d dir=%s", cmd.Process.Pid, port, absDir)
	return nil
}

func (s *Server) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
}

func (s *Server) stopLocked() {
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		<-s.done
		log.Printf("wlmscpfs stopped")
	}
	s.cmd = nil
}

func (s *Server) Restart(aet string, port int) error {
	return s.Start(aet, port)
}

func (s *Server) Status() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	running := false
	if s.cmd != nil {
		select {
		case <-s.done:
		default:
			running = true
		}
	}
	pid := 0
	if running {
		pid = s.cmd.Process.Pid
	}
	return map[string]interface{}{
		"running": running,
		"pid":     pid,
		"port":    s.port,
		"aet":     s.aet,
		"binary":  s.binPath,
	}
}
