package remoteserver

import (
	"context"
	"net/http"
)

// SetRunnerPlaying marks whether a runner is active (prep or playback).
func (s *Server) SetRunnerPlaying(active bool) {
	s.menu.setPlaying(active)
}

// RegisterStopCancel wires instant Stop from POST /api/stop (idempotent).
func (s *Server) RegisterStopCancel(cancel context.CancelFunc) {
	s.stopMu.Lock()
	s.stopCancel = cancel
	s.stopMu.Unlock()
}

// UnregisterStopCancel clears the cancel callback when the runner session ends.
func (s *Server) UnregisterStopCancel() {
	s.stopMu.Lock()
	s.stopCancel = nil
	s.stopMu.Unlock()
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticated(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.stopMu.Lock()
	cancel := s.stopCancel
	s.stopMu.Unlock()
	if cancel != nil {
		cancel()
		writeJSON(w, http.StatusOK, map[string]string{"status": "queued"})
		return
	}
	if !s.menu.playingActive() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "nothing playing"})
		return
	}
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "stop unavailable"})
}
