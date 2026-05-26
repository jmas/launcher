package remoteserver

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed static
var staticFS embed.FS

// Config for LAN play-from-phone HTTP server.
type Config struct {
	Port  int    // 0 = pick free port
	Iface string // optional bind IP
	PIN   string // empty = open access
	WebUI WebUI  // localized page copy (launcher langs)

	// SetupMode — provisioning UI; SaveWifi / SaveLang write shell config for OS.
	SetupMode   bool
	SetupPhase  SetupPhase
	SetupAPSSID string
	LangReady   func() bool
	SaveWifi    func(ssid, password string) error
	SaveLang     func(lang string) error
	ValidateLang func(code string) bool
	OnLangSaved  func(lang string)
}

// SetupPhase — language pick before WiFi form in setup mode.
type SetupPhase int

const (
	SetupPhaseLang SetupPhase = iota
	SetupPhaseWifi
)

var pageTemplates = template.Must(
	template.New("").Funcs(template.FuncMap{
		"scriptI18n": func(w WebUI) template.JS { return w.ScriptI18n() },
		"add":        func(a, b int) int { return a + b },
	}).
		ParseFS(staticFS, "static/index.html", "static/pin.html", "static/setup.html", "static/setup-lang.html"),
)

// Server serves HTTP on the LAN and queues play URLs for the launcher.
type Server struct {
	webUI      WebUI
	playCh     chan string
	navCh      chan NavRequest
	stopMu     sync.Mutex
	stopCancel context.CancelFunc
	menu       menuState
	baseURL    string
	pin        string
	sessions   *sessionStore
	httpSrv    *http.Server
	extractors ExtractorInfo

	setupMode     bool
	setupPhase    SetupPhase
	setupAPSSID   string
	langReady     func() bool
	saveWifi      func(ssid, password string) error
	saveLang      func(lang string) error
	validateLang  func(code string) bool
	onLangSaved   func(lang string)
	setupDone     chan struct{}
	setupDoneOnce sync.Once
	webUIMu       sync.RWMutex
}

// Start binds HTTP and returns the server and a channel of play URLs.
func Start(cfg Config) (*Server, error) {
	ln, port, err := listen(cfg.Port, cfg.Iface)
	if err != nil {
		return nil, err
	}
	hostIP, err := primaryLANIP(cfg.Iface)
	if err != nil {
		_ = ln.Close()
		return nil, err
	}

	baseURL := fmt.Sprintf("http://%s:%d/", hostIP, port)
	if port == 80 {
		baseURL = fmt.Sprintf("http://%s/", hostIP)
	}
	pin := strings.TrimSpace(cfg.PIN)
	webUI := cfg.WebUI
	s := &Server{
		webUI:      webUI,
		playCh:     make(chan string, 8),
		navCh:      make(chan NavRequest, 8),
		baseURL:    baseURL,
		pin:        pin,
		sessions:   newSessionStore(),
		extractors: loadExtractorInfo(webUI),
		setupMode:   cfg.SetupMode,
		setupPhase:  cfg.SetupPhase,
		setupAPSSID: strings.TrimSpace(cfg.SetupAPSSID),
		langReady:   cfg.LangReady,
		saveWifi:    cfg.SaveWifi,
		saveLang:     cfg.SaveLang,
		validateLang: cfg.ValidateLang,
		onLangSaved:  cfg.OnLangSaved,
		setupDone:   make(chan struct{}),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/unlock", s.handleUnlock)
	if cfg.SetupMode {
		mux.HandleFunc("/api/wifi", s.handleWifi)
		mux.HandleFunc("/api/lang", s.handleLang)
	} else {
		mux.HandleFunc("/api/play", s.handlePlay)
		mux.HandleFunc("/api/menu", s.handleMenuGet)
		mux.HandleFunc("/api/menu/nav", s.handleMenuNav)
		mux.HandleFunc("/api/stop", s.handleStop)
		mux.HandleFunc("/api/extractors", s.handleExtractors)
	}

	s.httpSrv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := s.httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("launcher:remote: http: %v", err)
		}
	}()

	if cfg.SetupMode {
		log.Printf("launcher:remote: setup %s", s.baseURL)
	} else if pin != "" {
		log.Printf("launcher:remote: %s (PIN required)", s.baseURL)
	} else {
		log.Printf("launcher:remote: %s", s.baseURL)
	}
	return s, nil
}

func (s *Server) BaseURL() string { return s.baseURL }

func (s *Server) PlayRequests() <-chan string { return s.playCh }

// SetupDone is closed after WiFi credentials are saved in setup mode.
func (s *Server) SetupDone() <-chan struct{} { return s.setupDone }

func (s *Server) webUISnapshot() WebUI {
	s.webUIMu.RLock()
	defer s.webUIMu.RUnlock()
	return s.webUI
}

// SetWebUI updates localized copy (e.g. after language is chosen).
func (s *Server) SetWebUI(w WebUI) {
	s.webUIMu.Lock()
	s.webUI = w
	s.webUIMu.Unlock()
}

// SetSetupPhase switches remote pages from language pick to WiFi form.
func (s *Server) SetSetupPhase(p SetupPhase) {
	s.setupPhase = p
}

func (s *Server) setupLangReady() bool {
	if s.langReady != nil {
		return s.langReady()
	}
	return s.setupPhase == SetupPhaseWifi
}

func (s *Server) Stop() error {
	if s.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := s.httpSrv.Shutdown(ctx)
		s.httpSrv = nil
		return err
	}
	return nil
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.pinRequired() && !s.authenticated(r) {
		if tok := strings.TrimSpace(r.URL.Query().Get("session")); tok != "" && s.sessions.valid(tok) {
			setSessionCookie(w, tok)
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
	}
	tplName := "index.html"
	if s.setupMode {
		if s.setupLangReady() {
			tplName = "setup.html"
		} else {
			tplName = "setup-lang.html"
		}
	}
	if s.pinRequired() && !s.authenticated(r) {
		tplName = "pin.html"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTemplates.ExecuteTemplate(w, tplName, s.webUISnapshot()); err != nil {
		log.Printf("launcher:remote: template %s: %v", tplName, err)
		http.Error(w, "page error", http.StatusInternalServerError)
	}
}

func (s *Server) handleUnlock(w http.ResponseWriter, r *http.Request) {
	if !s.pinRequired() {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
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
		PIN string `json:"pin"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if !pinMatches(strings.TrimSpace(req.PIN), s.pin) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "wrong pin"})
		return
	}
	tok, err := s.sessions.issue()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session"})
		return
	}
	setSessionCookie(w, tok)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "token": tok})
}

func (s *Server) handleExtractors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticated(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, s.extractors)
}

func (s *Server) handlePlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticated(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	const maxBody = 64 << 10
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	_ = r.Body.Close()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad body"})
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(body, &req); err != nil || strings.TrimSpace(req.URL) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing url"})
		return
	}
	url := strings.TrimSpace(req.URL)
	if !isAllowedHTTPURL(url) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported url"})
		return
	}
	select {
	case s.playCh <- url:
		writeJSON(w, http.StatusOK, map[string]string{"status": "queued"})
	default:
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "player busy"})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func listen(port int, iface string) (net.Listener, int, error) {
	addr := fmt.Sprintf(":%d", port)
	if iface != "" {
		addr = fmt.Sprintf("%s:%d", iface, port)
	}
	if port == 0 {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, 0, err
		}
		return ln, ln.Addr().(*net.TCPAddr).Port, nil
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, 0, err
	}
	return ln, port, nil
}

func primaryLANIP(bindIface string) (string, error) {
	if bindIface != "" {
		if ip := net.ParseIP(bindIface); ip != nil && !ip.IsLoopback() {
			return bindIface, nil
		}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	var fallback string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.To4() == nil {
				continue
			}
			ip := ipNet.IP.String()
			if bindIface != "" && iface.Name != bindIface {
				continue
			}
			if ipNet.IP.IsPrivate() {
				if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") {
					return ip, nil
				}
				if fallback == "" {
					fallback = ip
				}
			}
		}
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", fmt.Errorf("no LAN IPv4 address found")
}
