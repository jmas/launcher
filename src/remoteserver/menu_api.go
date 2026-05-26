package remoteserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// SetMenuAvailable marks whether the launcher is in the menu loop (vs runner / busy).
func (s *Server) SetMenuAvailable(v bool) {
	s.menu.setAvailable(v)
}

// PublishMenu updates the snapshot served by GET /api/menu.
func (s *Server) PublishMenu(v MenuView) {
	s.menu.publish(v)
}

// NavRequests returns navigation actions from the remote web UI.
func (s *Server) NavRequests() <-chan NavRequest { return s.navCh }

func (s *Server) handleMenuGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticated(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, s.menu.snapshot())
}

func (s *Server) handleMenuNav(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticated(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !s.menu.menuAvailable() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "menu unavailable"})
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
		Action string `json:"action"`
		Index  int    `json:"index"`
		URL    string `json:"url"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	nav, errMsg := navRequestFromJSON(req.Action, req.Index, req.URL)
	if errMsg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": errMsg})
		return
	}
	select {
	case s.navCh <- nav:
		writeJSON(w, http.StatusOK, map[string]string{"status": "queued"})
	default:
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "player busy"})
	}
}

func navRequestFromJSON(action string, index int, url string) (NavRequest, string) {
	switch NavAction(strings.TrimSpace(action)) {
	case NavSelect:
		if index < 0 {
			return NavRequest{}, "invalid index"
		}
		return NavRequest{Action: NavSelect, Index: index}, ""
	case NavBack:
		return NavRequest{Action: NavBack}, ""
	case NavHome:
		return NavRequest{Action: NavHome}, ""
	case NavOpenMenu:
		url = strings.TrimSpace(url)
		if url == "" {
			return NavRequest{}, "missing url"
		}
		if !isAllowedHTTPURL(url) {
			return NavRequest{}, "unsupported url"
		}
		return NavRequest{Action: NavOpenMenu, URL: url}, ""
	default:
		return NavRequest{}, "unknown action"
	}
}

func isAllowedHTTPURL(u string) bool {
	low := strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://")
}
