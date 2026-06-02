package main

// menuAnim — плавне ковзання підсвітки та імпульс при зміні виділення.
type menuAnim struct {
	HighlightY float32
	SelPulse   float32
	LastSel    int
	Init       bool
}

// menuUIMode — що зараз приймає ввід (список vs модалка).
type menuUIMode int

const (
	menuUIModeBrowse menuUIMode = iota
	menuUIModeQuitConfirm
	menuUIModeErrorAlert
)

// launcherState зберігається між сесіями runner: виділений рядок, прокрутка, дрібні підказки.
type launcherState struct {
	Sel          int
	ListScroll   int32
	Banner       string
	AlertTitle   string
	AlertContext string
	AlertBody    string
	AlertDetails string
	Anim         menuAnim
	Mode         menuUIMode
	actionKeysLatch   bool
	refreshChordHeld  bool
	actionKeyHold     menuActionKeyHold
	digitPick         menuDigitPick
}

func (st *launcherState) syncActionKeyLatch() {
	if st.actionKeysLatch && !menuGestureKeysDown() {
		st.actionKeysLatch = false
	}
}

func (st *launcherState) latchActionKeysUntilRelease() {
	st.actionKeysLatch = true
	st.actionKeyHold.reset()
}

func (st *launcherState) openQuitConfirm() {
	st.Mode = menuUIModeQuitConfirm
	st.latchActionKeysUntilRelease()
}

func (st *launcherState) closeQuitConfirm() {
	st.Mode = menuUIModeBrowse
	st.latchActionKeysUntilRelease()
}

func (st *launcherState) closeErrorAlert() {
	st.Mode = menuUIModeBrowse
	st.AlertTitle = ""
	st.AlertContext = ""
	st.AlertBody = ""
	st.AlertDetails = ""
	st.latchActionKeysUntilRelease()
}

func (st *launcherState) listInputEnabled() bool {
	return st.Mode == menuUIModeBrowse && !st.actionKeysLatch
}
