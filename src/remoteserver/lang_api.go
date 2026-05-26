package remoteserver

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

func (s *Server) handleLang(w http.ResponseWriter, r *http.Request) {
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
	const maxBody = 1024
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	_ = r.Body.Close()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad body"})
		return
	}
	var req struct {
		Lang string `json:"lang"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	lang := strings.TrimSpace(strings.ToLower(req.Lang))
	if lang == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing lang"})
		return
	}
	if s.validateLang != nil && !s.validateLang(lang) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported lang"})
		return
	}
	if s.saveLang == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "not configured"})
		return
	}
	if err := s.saveLang(lang); err != nil {
		log.Printf("launcher:remote: lang save: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save failed"})
		return
	}
	s.setupPhase = SetupPhaseWifi
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "lang": lang})
	if s.onLangSaved != nil {
		s.onLangSaved(lang)
	}
}
