package remoteserver

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

func (s *Server) signalSetupDone() {
	s.setupDoneOnce.Do(func() {
		close(s.setupDone)
	})
}

func (s *Server) handleWifi(w http.ResponseWriter, r *http.Request) {
	if !s.setupMode {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticated(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	const maxBody = 4096
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	_ = r.Body.Close()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad body"})
		return
	}
	var req struct {
		SSID     string `json:"ssid"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	ssid := strings.TrimSpace(req.SSID)
	if ssid == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing ssid"})
		return
	}
	if s.saveWifi == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "not configured"})
		return
	}
	if err := s.saveWifi(ssid, req.Password); err != nil {
		log.Printf("launcher:remote: wifi save: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
	s.signalSetupDone()
}
