package remoteserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleLangSetupMode(t *testing.T) {
	var saved string
	s := &Server{
		setupMode: true,
		validateLang: func(code string) bool {
			return code == "en" || code == "uk"
		},
		saveLang: func(lang string) error {
			saved = lang
			return nil
		},
	}
	body, _ := json.Marshal(map[string]string{"lang": "uk"})
	req := httptest.NewRequest(http.MethodPost, "/api/lang", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handleLang(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
	if saved != "uk" {
		t.Fatalf("saved %q", saved)
	}
	if s.setupPhase != SetupPhaseWifi {
		t.Fatalf("phase %v", s.setupPhase)
	}
}
