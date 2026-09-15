package api

import (
	"net/http"
)

func (s *Server) handleLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if s.Opts.Ready != nil {
		if err := s.Opts.Ready(); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "not ready")
			s.Opts.Logger.Warn("ready check failed", "err", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
