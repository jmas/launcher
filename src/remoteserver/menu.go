package remoteserver

import "sync"

// MenuItemView is one row of the menu currently on the TV.
type MenuItemView struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
}

// MenuView is a snapshot of the launcher menu for the remote web UI.
type MenuView struct {
	Available bool           `json:"available"`
	Playing   bool           `json:"playing"` // runner active (video, game, …)
	Title     string           `json:"title"`
	Subtitle  string           `json:"subtitle,omitempty"`
	Source    string           `json:"source,omitempty"`
	CanBack   bool             `json:"canBack"`
	CanHome   bool             `json:"canHome"`
	Selected  int              `json:"selected"`
	Items     []MenuItemView   `json:"items"`
}

// NavAction is a remote navigation request for the launcher main loop.
type NavAction string

const (
	NavSelect   NavAction = "select"
	NavBack     NavAction = "back"
	NavHome     NavAction = "home"
	NavOpenMenu NavAction = "open_menu"
)

// NavRequest is queued for the launcher when the phone taps the menu UI.
type NavRequest struct {
	Action NavAction
	Index  int
	URL    string
}

type menuState struct {
	mu        sync.RWMutex
	available bool
	playing   bool
	view      MenuView
}

func (s *menuState) setAvailable(v bool) {
	s.mu.Lock()
	s.available = v
	s.view.Available = v
	s.mu.Unlock()
}

func (s *menuState) setPlaying(v bool) {
	s.mu.Lock()
	s.playing = v
	s.view.Playing = v
	s.mu.Unlock()
}

func (s *menuState) playingActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.playing
}

func (s *menuState) publish(v MenuView) {
	s.mu.Lock()
	s.view = v
	s.view.Available = s.available
	s.view.Playing = s.playing
	s.mu.Unlock()
}

func (s *menuState) snapshot() MenuView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view
}

func (s *menuState) menuAvailable() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.available
}
