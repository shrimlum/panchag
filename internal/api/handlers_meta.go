package api

import (
	"net/http"
)

func (s *Server) handleLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, _ *http.Request) {
	if s.Opts.Ready != nil {
		if err := s.Opts.Ready(); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "not ready")
			s.Opts.Logger.Warn("ready check failed", "err", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleLicense(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"license": "AGPL-3.0",
		"notice":  "This network service uses Swiss Ephemeris under AGPL-3.0. Corresponding source is available in the public repository.",
		"source":  "https://github.com/shrimlum/panchang",
	})
}
