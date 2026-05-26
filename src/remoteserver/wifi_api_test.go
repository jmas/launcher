package remoteserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleWifiSetupMode(t *testing.T) {
	var savedSSID, savedPass string
	s := &Server{
		setupMode: true,
		saveWifi: func(ssid, password string) error {
			savedSSID = ssid
			savedPass = password
			return nil
		},
		setupDone: make(chan struct{}),
	}
	body, _ := json.Marshal(map[string]string{"ssid": "Home", "password": "secret"})
	req := httptest.NewRequest(http.MethodPost, "/api/wifi", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handleWifi(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
	if savedSSID != "Home" || savedPass != "secret" {
		t.Fatalf("saved %q / %q", savedSSID, savedPass)
	}
	select {
	case <-s.SetupDone():
	default:
		t.Fatal("setup done not signaled")
	}
}

func TestHandleWifiNotSetupMode(t *testing.T) {
	s := &Server{setupMode: false}
	req := httptest.NewRequest(http.MethodPost, "/api/wifi", nil)
	rr := httptest.NewRecorder()
	s.handleWifi(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status %d", rr.Code)
	}
}
