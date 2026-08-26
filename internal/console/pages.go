package console

import (
	"net/http"
	"os"
	"path/filepath"
)

func (s *Service) servePage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, err := readPage(s.cfg.WebDir, name)
		if err != nil {
			writeErr(w, http.StatusNotFound, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
	}
}

func readPage(webDir, name string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(webDir, name))
	if err == nil {
		return raw, nil
	}
	exe, exeErr := os.Executable()
	if exeErr != nil {
		return nil, err
	}
	fallback := filepath.Join(filepath.Dir(exe), "web", name)
	return os.ReadFile(fallback)
}

func (s *Service) pageIndex(w http.ResponseWriter, r *http.Request) {
	s.servePage("index.html")(w, r)
}

func (s *Service) pageOperations(w http.ResponseWriter, r *http.Request) {
	s.servePage("operations.html")(w, r)
}

func (s *Service) pageLines(w http.ResponseWriter, r *http.Request) {
	s.servePage("lines.html")(w, r)
}

func (s *Service) pageAudit(w http.ResponseWriter, r *http.Request) {
	s.servePage("audit.html")(w, r)
}
