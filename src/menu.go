package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const documentTypeMenu = "menu"

// menuConfig — кореневе меню з menu.json (type: "menu").
type menuConfig struct {
	Title      string     `json:"title"`
	Subtitle   string     `json:"subtitle"` // optional header line before item counter
	Icon       string     `json:"icon"`
	Type       string     `json:"type"`
	Background      string     `json:"background"`      // #RGB або #RRGGBB
	BackgroundImage   string  `json:"backgroundImage"`   // URL або шлях до файлу (cover)
	BackgroundOpacity float64 `json:"backgroundOpacity"` // 0…1, непрозорість backgroundImage (за замовч. 0.68; див. LAUNCHER_BG_OPACITY)
	Color             string  `json:"color"`             // основний колір тексту
	Active     string     `json:"active"`     // акцент: індекс, рамка миниатюри
	IconAspect string     `json:"iconAspect"` // default item thumb ratio: square, 16:9, 4:3, original, W:H
	Items      []menuItem `json:"items"`
}

// menuTheme — кольори UI з menu.json (і значення за замовчуванням).
type menuTheme struct {
	BG          rl.Color
	Text        rl.Color
	TextMuted   rl.Color
	TextDim     rl.Color
	Footer      rl.Color
	Active      rl.Color
	IconBorder  rl.Color // рамка миниатюр/іконок (за замовчуванням)
	RowActive   rl.Color
	Separator   rl.Color
	ScrollTrack rl.Color
	ScrollThumb rl.Color
}

// Прозорість похідних від menu.json "color" (лише альфа; RGB спільні).
const (
	themeOpMuted       = 0.55
	themeOpDim         = 0.78
	themeOpFooter      = 0.42
	themeOpRowActive   = 0.16
	themeOpSeparator   = 0.28
	themeOpIconBorder  = 0.38
	themeOpScrollTrack = 0.18
	themeOpScrollThumb = 0.48
	themeSelTextAlphaMin = float32(180) // пульс виділеного тексту/індексу (0…255)
)

func colorAlpha(base rl.Color, opacity float32) rl.Color {
	if opacity < 0 {
		opacity = 0
	}
	if opacity > 1 {
		opacity = 1
	}
	base.A = uint8(opacity*255 + 0.5)
	return base
}

func themeSelectedPulseAlphaMin() float32 {
	if op, ok := uiSoftOpacityFromEnv(); ok {
		return op * 255
	}
	return themeSelTextAlphaMin
}

func applyColorTheme(t *menuTheme, base rl.Color) {
	t.Text = base
	t.Text.A = 255
	if op, ok := uiSoftOpacityFromEnv(); ok {
		t.TextMuted = colorAlpha(base, op)
		t.TextDim = colorAlpha(base, op)
		t.Footer = colorAlpha(base, op)
		t.ScrollThumb = colorAlpha(base, op)
	} else {
		t.TextMuted = colorAlpha(base, themeOpMuted)
		t.TextDim = colorAlpha(base, themeOpDim)
		t.Footer = colorAlpha(base, themeOpFooter)
		t.ScrollThumb = colorAlpha(base, themeOpScrollThumb)
	}
	if op, ok := uiSurfaceOpacityFromEnv(); ok {
		t.RowActive = colorAlpha(base, op)
		t.Separator = colorAlpha(base, op)
		t.IconBorder = colorAlpha(base, op)
		t.ScrollTrack = colorAlpha(base, op)
	} else {
		t.RowActive = colorAlpha(base, themeOpRowActive)
		t.Separator = colorAlpha(base, themeOpSeparator)
		t.IconBorder = colorAlpha(base, themeOpIconBorder)
		t.ScrollTrack = colorAlpha(base, themeOpScrollTrack)
	}
}

func defaultMenuTheme() menuTheme {
	bg := rl.NewColor(12, 12, 12, 255)
	text := rl.NewColor(232, 232, 236, 255)
	active := rl.NewColor(72, 199, 116, 255)
	t := menuTheme{BG: bg, Active: active}
	applyColorTheme(&t, text)
	return t
}

func (c menuConfig) backgroundImageOpacity() float32 {
	if strings.TrimSpace(c.BackgroundImage) == "" {
		return 1
	}
	if op, ok := backgroundImageOpacityFromEnv(); ok {
		return op
	}
	op := float32(c.BackgroundOpacity)
	if op <= 0 {
		return defaultBackgroundImageOpacity
	}
	if op > 1 {
		return 1
	}
	return op
}

func (c menuConfig) Theme() menuTheme {
	t := defaultMenuTheme()
	if col, ok := parseMenuColor(c.Background); ok {
		t.BG = col
	}
	if col, ok := parseMenuColor(c.Color); ok {
		applyColorTheme(&t, col)
	}
	if col, ok := parseMenuColor(c.Active); ok {
		t.Active = col
	}
	return t
}

func parseMenuColor(s string) (rl.Color, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return rl.Color{}, false
	}
	if s[0] == '#' {
		s = s[1:]
	}
	var r, g, b, a uint8 = 0, 0, 0, 255
	switch len(s) {
	case 3:
		r = hexNibble(s[0]) * 17
		g = hexNibble(s[1]) * 17
		b = hexNibble(s[2]) * 17
	case 6:
		r = hexNibble(s[0])<<4 | hexNibble(s[1])
		g = hexNibble(s[2])<<4 | hexNibble(s[3])
		b = hexNibble(s[4])<<4 | hexNibble(s[5])
	case 8:
		r = hexNibble(s[0])<<4 | hexNibble(s[1])
		g = hexNibble(s[2])<<4 | hexNibble(s[3])
		b = hexNibble(s[4])<<4 | hexNibble(s[5])
		a = hexNibble(s[6])<<4 | hexNibble(s[7])
	default:
		return rl.Color{}, false
	}
	return rl.NewColor(r, g, b, a), true
}

func hexNibble(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	default:
		return 0
	}
}

func colorBrighten(c rl.Color, delta uint8) rl.Color {
	return rl.NewColor(
		uint8(min(255, int(c.R)+int(delta))),
		uint8(min(255, int(c.G)+int(delta))),
		uint8(min(255, int(c.B)+int(delta))),
		c.A,
	)
}

type menuItem struct {
	Title      string `json:"title"`
	Subtitle   string `json:"subtitle"`
	Icon       string `json:"icon"`
	IconAspect string `json:"iconAspect"` // overrides menu iconAspect for this row
	URL        string `json:"url"`        // JSON descriptor; type у файлі → menu або runners/<type>.sh
}

func menuDocumentKind(raw []byte) (string, error) {
	var peek struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &peek); err != nil {
		return "", err
	}
	t := strings.ToLower(strings.TrimSpace(peek.Type))
	if t == "" {
		return "", fmt.Errorf("missing type")
	}
	if !validDocumentType(t) {
		return "", fmt.Errorf("invalid type %q", peek.Type)
	}
	return t, nil
}

// validDocumentType — "menu" або ідентифікатор runner (runners/<type>.sh).
func validDocumentType(t string) bool {
	if t == documentTypeMenu {
		return true
	}
	for _, r := range t {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// resolveMenuLink завантажує JSON за url пункту.
// Лаунчер обробляє лише type "menu"; інші типи делегуються runners/<type>.sh.
func resolveMenuLink(currentSource, ref string) (kind string, nav menuConfig, docPath string, resolved string, err error) {
	resolved = resolveMenuSource(currentSource, ref)
	if resolved == "" {
		return "", menuConfig{}, "", "", fmt.Errorf("empty url")
	}
	raw, err := readMenuBytes(resolved)
	if err != nil {
		return "", menuConfig{}, "", resolved, err
	}
	docKind, docErr := menuDocumentKind(raw)
	if docErr != nil {
		return "", menuConfig{}, "", resolved, fmt.Errorf("%s: %w", resolved, docErr)
	}
	switch docKind {
	case documentTypeMenu:
		nav, err = parseMenuConfig(raw, resolved)
		if err != nil {
			return "", menuConfig{}, "", resolved, err
		}
		return documentTypeMenu, nav, "", resolved, nil
	default:
		return docKind, menuConfig{}, resolved, resolved, nil
	}
}

// menuAction — результат menuLoop для головного циклу.
type menuAction int

const (
	menuActionQuit menuAction = iota
	menuActionOpenLink
	menuActionBack
	menuActionRefresh
	menuActionPlayURL
	menuActionOpenMenu
)

// menuNavEntry — один рівень стеку навігації (меню + стан UI + джерело JSON).
type menuNavEntry struct {
	cfg    menuConfig
	source string
	st     launcherState
}

// menuNavigator — історія меню для type: "menu" (Esc/← на вкладених рівнях).
type menuNavigator struct {
	entries []menuNavEntry
}

func newMenuNavigator(root menuConfig, source string) *menuNavigator {
	return &menuNavigator{
		entries: []menuNavEntry{{cfg: root, source: strings.TrimSpace(source)}},
	}
}

func (n *menuNavigator) Current() *menuConfig {
	return &n.entries[len(n.entries)-1].cfg
}

func (n *menuNavigator) CurrentSource() string {
	return n.entries[len(n.entries)-1].source
}

func (n *menuNavigator) CurrentState() *launcherState {
	return &n.entries[len(n.entries)-1].st
}

func (n *menuNavigator) CanBack() bool {
	return len(n.entries) > 1
}

// menuSourcesEqual — чи вказують два resolved url на те саме меню.
func menuSourcesEqual(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == b {
		return true
	}
	if isRemoteSource(a) || isRemoteSource(b) {
		return false
	}
	ca, errA := filepath.Abs(filepath.Clean(a))
	cb, errB := filepath.Abs(filepath.Clean(b))
	if errA == nil && errB == nil {
		return ca == cb
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// historyIndexForSource — індекс останнього рівня з таким source, або -1.
func (n *menuNavigator) historyIndexForSource(source string) int {
	for i := len(n.entries) - 1; i >= 0; i-- {
		if menuSourcesEqual(n.entries[i].source, source) {
			return i
		}
	}
	return -1
}

// OpenNavigation додає новий рівень або скорочує історію до вже відвіданого меню.
// reusedHistory — true, якщо пункт уже був у стеку (без нового Push).
func (n *menuNavigator) OpenNavigation(child menuConfig, source string) (reusedHistory bool) {
	source = strings.TrimSpace(source)
	if idx := n.historyIndexForSource(source); idx >= 0 {
		if idx < len(n.entries)-1 {
			n.entries = n.entries[:idx+1]
		}
		return true
	}
	n.Push(child, source)
	return false
}

func (n *menuNavigator) Push(cfg menuConfig, source string) {
	n.entries = append(n.entries, menuNavEntry{
		cfg:    cfg,
		source: strings.TrimSpace(source),
	})
}

func (n *menuNavigator) Pop() bool {
	if len(n.entries) <= 1 {
		return false
	}
	n.entries = n.entries[:len(n.entries)-1]
	return true
}

// Reset replaces the navigation stack with a single menu level.
func (n *menuNavigator) Reset(cfg menuConfig, source string) {
	n.entries = []menuNavEntry{{cfg: cfg, source: strings.TrimSpace(source)}}
}

// ReloadCurrent re-reads the JSON for the current menu level (local path or remote URL).
func (n *menuNavigator) ReloadCurrent() error {
	if len(n.entries) == 0 {
		return fmt.Errorf("no menu loaded")
	}
	idx := len(n.entries) - 1
	source := n.entries[idx].source
	cfg, err := loadMenuConfig(source)
	if err != nil {
		return err
	}
	st := &n.entries[idx].st
	prevSel := st.Sel
	n.entries[idx].cfg = cfg
	if len(cfg.Items) == 0 {
		st.Sel = 0
		return nil
	}
	if prevSel >= len(cfg.Items) {
		st.Sel = len(cfg.Items) - 1
	} else if prevSel < 0 {
		st.Sel = 0
	} else {
		st.Sel = prevSel
	}
	return nil
}

const iconSlotTitle = -1

func resolveImageSource(menuSource, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || isRemoteSource(ref) {
		return ref
	}
	return resolveMenuSource(menuSource, ref)
}

// menuIcons — ліниве завантаження: HTTP/файл у фоні, текстури на головному потоці після InitWindow.
type menuIcons struct {
	Title   rl.Texture2D
	TitleOK bool
	Items   []rl.Texture2D
	ItemsOK []bool

	readyCh      chan iconReadyMsg
	slotsBySrc   map[string][]int
	slotsByDesc  map[string][]int
	loading      map[string]struct{}
	loadedData   map[string][]byte
	itemAspects  []IconAspect
	gen          uint64
	cornerBakePx int32 // bake long edge ≈ 2× thumb (see iconBakeBasePx)
}

func newMenuIcons(itemCount int) *menuIcons {
	m := &menuIcons{
		Items:        make([]rl.Texture2D, itemCount),
		ItemsOK:      make([]bool, itemCount),
		readyCh:      make(chan iconReadyMsg, itemCount+4),
		gen:          1,
		cornerBakePx: 144, // 2× базовий thumb до першого menuLayout
	}
	m.resetIconLoads()
	return m
}

// SetCornerBakePx — підігнати радіус заокруглення текстури під поточний розмір іконки на екрані.
func (m *menuIcons) SetCornerBakePx(thumbPx, headerPx int32) {
	px := max(thumbPx, headerPx)
	if px < 32 {
		px = 32
	}
	// 2× для чіткішого даунскейлу; обмеження в prepareIconImageForAspect.
	m.cornerBakePx = min(px*2, textureMaxDimForRounding)
}

func (m *menuIcons) unload() {
	m.gen++
	if m.TitleOK {
		rl.UnloadTexture(m.Title)
		m.TitleOK = false
	}
	for i, ok := range m.ItemsOK {
		if ok && i < len(m.Items) {
			rl.UnloadTexture(m.Items[i])
			m.ItemsOK[i] = false
		}
	}
	m.resetIconLoads()
	for {
		select {
		case <-m.readyCh:
		default:
			return
		}
	}
}

// Poll завершує завантаження на головному потоці; спочатку видимі рядки, потім решта.
func (m *menuIcons) Poll(cfg menuConfig, menuSource string, lay menuLayout, firstVisible, lastVisible int) {
	menu := &cfg
	m.ensureItemAspects(len(cfg.Items))
	hdrAspect := IconAspectSquare()
	hdrBake := iconBakeBasePx(lay, hdrAspect)
	if icon := strings.TrimSpace(cfg.Icon); icon != "" {
		m.queueIconRef(menuSource, icon, iconSlotTitle, hdrAspect, hdrBake)
	}
	if firstVisible < 0 {
		firstVisible = 0
	}
	if lastVisible >= len(cfg.Items) {
		lastVisible = len(cfg.Items) - 1
	}
	queueItem := func(i int, it menuItem) {
		asp := menuItemIconAspect(menu, it)
		m.itemAspects[i] = asp
		m.queueMenuItemIcon(menu, menuSource, it, i, asp, iconBakeBasePx(lay, asp))
	}
	for i := firstVisible; i <= lastVisible; i++ {
		queueItem(i, cfg.Items[i])
	}
	for i, it := range cfg.Items {
		queueItem(i, it)
	}
	for {
		select {
		case msg := <-m.readyCh:
			if msg.gen != m.gen {
				continue
			}
			m.handleIconReady(msg)
		default:
			return
		}
	}
}

func parseMenuConfig(raw []byte, source string) (menuConfig, error) {
	var cfg menuConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return menuConfig{}, fmt.Errorf("menu %q: %w", source, err)
	}
	if t := strings.ToLower(strings.TrimSpace(cfg.Type)); t != "" && t != documentTypeMenu {
		return menuConfig{}, fmt.Errorf("menu %q: type must be %q", source, documentTypeMenu)
	}
	if len(cfg.Items) == 0 {
		return menuConfig{}, fmt.Errorf("menu %q: no items", source)
	}
	for i := range cfg.Items {
		if strings.TrimSpace(cfg.Items[i].Title) == "" {
			cfg.Items[i].Title = cfg.Items[i].URL
		}
	}
	return cfg, nil
}

func loadMenuConfig(source string) (menuConfig, error) {
	raw, err := readMenuBytes(source)
	if err != nil {
		return menuConfig{}, err
	}
	return parseMenuConfig(raw, source)
}

func downloadImageBytes(url string) ([]byte, bool) {
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}
func loadImageBytes(source string) ([]byte, bool) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, false
	}
	if isRemoteSource(source) {
		return downloadImageBytes(source)
	}
	data, err := os.ReadFile(source)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

type backdropReadyMsg struct {
	source string
	data   []byte
	gen    uint64
}

const (
	backdropZoomStart = 1.08 // початковий масштаб при вході в меню (як zoom-out на macOS)
	backdropZoomSpeed = 7.5  // швидкість ease-out до 1.0
)

// menuBackdrop — фонове зображення екрана (ліниве завантаження).
type menuBackdrop struct {
	Tex     rl.Texture2D
	OK      bool
	readyCh chan backdropReadyMsg
	source  string
	started bool
	gen     uint64
	zoomT   float32 // 0…1, анімація масштабу після завантаження / зміни меню
}

// zoomScale returns cover zoom for the current frame (1 = settled).
func (b *menuBackdrop) zoomScale(dt float32) float32 {
	if !b.OK {
		return 1
	}
	b.zoomT = lerpF32(b.zoomT, 1, min(1, backdropZoomSpeed*dt))
	return lerpF32(backdropZoomStart, 1, smoothStepF32(b.zoomT))
}

func (b *menuBackdrop) resetZoomAnim() {
	b.zoomT = 0
}

func newMenuBackdrop() *menuBackdrop {
	return &menuBackdrop{
		readyCh: make(chan backdropReadyMsg, 1),
		gen:     1,
	}
}

func (b *menuBackdrop) unload() {
	b.gen++
	if b.OK {
		rl.UnloadTexture(b.Tex)
		b.OK = false
	}
	b.source = ""
	b.started = false
	for {
		select {
		case <-b.readyCh:
		default:
			return
		}
	}
}

func (b *menuBackdrop) Poll(menuSource, ref string) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return
	}
	source := resolveImageSource(menuSource, ref)
	if !b.started {
		b.started = true
		b.source = ref
		gen := b.gen
		ch := b.readyCh
		sw, sh := screenSize()
		go func() {
			data, ok := loadPreparedBackdropBytes(source, sw, sh)
			if !ok {
				data = nil
			}
			select {
			case ch <- backdropReadyMsg{source: ref, data: data, gen: gen}:
			default:
			}
		}()
	}
	select {
	case msg := <-b.readyCh:
		if msg.gen != b.gen || msg.source != ref {
			return
		}
		if len(msg.data) == 0 {
			return
		}
		tex, ok := textureFromImageBytes(source, msg.data, false, 0)
		if !ok {
			return
		}
		if b.OK {
			rl.UnloadTexture(b.Tex)
		}
		b.Tex = tex
		b.OK = true
		b.resetZoomAnim()
	default:
	}
}
