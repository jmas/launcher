//go:build unix || windows

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"launcher-test/src/remoteserver"
)

// runLauncher — головний цикл: меню → runner → назад у меню.
func runLauncher() {
	menuPath := menuSourceFromArgs()
	if menuPath == "" {
		name := filepath.Base(os.Args[0])
		fmt.Fprintf(os.Stderr, "usage: %s <menu.json|https://…/menu.json>\n", name)
		fmt.Fprintf(os.Stderr, "example: %s content/menu.json\n", name)
		os.Exit(2)
	}
	rootMenu, menuErr := loadMenuConfig(menuPath)
	if menuErr != nil {
		fmt.Fprintf(os.Stderr, "menu load %q: %v\n", menuPath, menuErr)
		os.Exit(1)
	}
	nav := newMenuNavigator(rootMenu, menuPath)

	closeBeforeRunner := closeBeforeRunnerFromEnv()
	ui, err := uiForLocale(primaryLangFromEnv())
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: i18n: %v\n", err)
		os.Exit(1)
	}
	windowTitle := menuWindowTitle(nav.Current(), ui)

	applyLauncherLogLevel()
	setLauncherConfigFlags()
	initLauncherWindow(windowTitle)

	icons := newMenuIcons(len(nav.Current().Items))
	backdrop := newMenuBackdrop()
	reloadMenuAssets := func() {
		icons.unload()
		icons = newMenuIcons(len(nav.Current().Items))
		backdrop.unload()
		backdrop = newMenuBackdrop()
	}
	setMenuWindowTitle := func() {
		rl.SetWindowTitle(menuWindowTitle(nav.Current(), ui))
	}

	var uiFonts menuUIFonts
	var interRasterLoaded int32 = -1

	loadMenuFont := func() {
		sw, sh := screenSize()
		px := interRasterBasePx(sw, sh)
		uiFonts.load(px)
		interRasterLoaded = px
	}

	reloadUIFontIfNeeded := func() {
		sw, sh := screenSize()
		want := interRasterBasePx(sw, sh)
		if want != interRasterLoaded {
			loadMenuFont()
		}
	}

	loadMenuFont()

	remoteSrv := startRemoteServerIfEnabled(ui, primaryLangFromEnv())
	var qrBadge qrPanel
	defer func() {
		qrBadge.unload()
		if remoteSrv != nil {
			_ = remoteSrv.Stop()
		}
		icons.unload()
		backdrop.unload()
		uiFonts.unload()
		rl.CloseWindow()
	}()

	for {
		menu := nav.Current()
		st := nav.CurrentState()
		action, navTarget := menuLoop(menu, nav.CurrentSource(), icons, backdrop, st, nav.CanBack(), &uiFonts, ui, reloadUIFontIfNeeded, remoteSrv, &qrBadge)
		switch action {
		case menuActionQuit:
			return
		case menuActionBack:
			if nav.Pop() {
				parent := nav.CurrentState()
				parent.Mode = menuUIModeBrowse
				parent.latchActionKeysUntilRelease()
				reloadMenuAssets()
				setMenuWindowTitle()
			}
			continue
		case menuActionRefresh:
			st := nav.CurrentState()
			if err := nav.ReloadCurrent(); err != nil {
				tpl := ui.MenuRefreshFailedFmt
				st.Banner = fmt.Sprintf(tpl, err)
			} else {
				st.Banner = ""
				st.digitPick.reset()
				reloadMenuAssets()
				setMenuWindowTitle()
			}
			st.latchActionKeysUntilRelease()
			continue
		case menuActionOpenMenu:
			url := strings.TrimSpace(navTarget)
			cfg, err := loadMenuConfig(url)
			if err != nil {
				st := nav.CurrentState()
				st.Banner = fmt.Sprintf(ui.MenuRefreshFailedFmt, err)
				st.latchActionKeysUntilRelease()
				continue
			}
			nav.Reset(cfg, url)
			st := nav.CurrentState()
			st.Mode = menuUIModeBrowse
			st.latchActionKeysUntilRelease()
			reloadMenuAssets()
			setMenuWindowTitle()
			continue
		case menuActionPlayURL:
			if handleRemotePlayURL(openLinkParams{
				nav:               nav,
				menu:              menu,
				st:                st,
				ui:                ui,
				uiFonts:           &uiFonts,
				backdrop:          backdrop,
				closeBeforeRunner: closeBeforeRunner,
				reloadMenuAssets:  reloadMenuAssets,
				loadMenuFont:      loadMenuFont,
				remote:            remoteSrv,
			}, navTarget) {
				return
			}
			continue
		case menuActionOpenLink:
			if handleMenuOpenLink(openLinkParams{
				nav:                nav,
				navTarget:          navTarget,
				menu:               menu,
				st:                 st,
				ui:                 ui,
				uiFonts:            &uiFonts,
				backdrop:           backdrop,
				closeBeforeRunner:  closeBeforeRunner,
				reloadMenuAssets:   reloadMenuAssets,
				loadMenuFont:       loadMenuFont,
				setMenuWindowTitle: setMenuWindowTitle,
				remote:             remoteSrv,
			}) {
				return
			}
		default:
			continue
		}
	}
}

type openLinkParams struct {
	nav                *menuNavigator
	navTarget          string
	menu               *menuConfig
	st                 *launcherState
	ui                 uiStrings
	uiFonts            *menuUIFonts
	backdrop           *menuBackdrop
	closeBeforeRunner  bool
	reloadMenuAssets   func()
	loadMenuFont       func()
	setMenuWindowTitle func()
	remote             *remoteserver.Server
}

// handleMenuOpenLink resolves the item URL and runs a runner when needed.
// Returns true when the application should exit.
func handleMenuOpenLink(p openLinkParams) (quit bool) {
	kind, child, docPath, src, err := resolveMenuLink(p.nav.CurrentSource(), p.navTarget)
	if err != nil {
		p.st.openRunnerFailureAlert(linkResolveAlert(src, err, p.ui))
		return false
	}
	if kind == documentTypeMenu {
		p.nav.OpenNavigation(child, src)
		st := p.nav.CurrentState()
		st.Mode = menuUIModeBrowse
		st.latchActionKeysUntilRelease()
		p.reloadMenuAssets()
		p.setMenuWindowTitle()
		return false
	}
	if _, err := runnerScriptPath(kind); err != nil {
		p.st.openRunnerFailureAlert(runnerFailureAlert{
			Title:   p.ui.AlertTitle,
			Message: fmt.Sprintf(p.ui.RunnerMissing, kind, kind),
		})
		return false
	}
	itemLabel := ""
	if idx := p.st.Sel; idx >= 0 && idx < len(p.menu.Items) {
		itemLabel = p.menu.Items[idx].Title
	}
	var didHideLauncher bool
	hooks := runnerExecHooks{
		onHide: func() bool {
			didHideLauncher = hideLauncherForRunner(kind)
			return didHideLauncher
		},
	}
	if !p.closeBeforeRunner {
		hooks.statusUI = &runnerStatusUI{menu: p.menu, backdrop: p.backdrop, fonts: p.uiFonts, ui: p.ui}
	}
	return runRunnerForMenuItem(runnerItemParams{
		kind:              kind,
		docPath:           docPath,
		itemLabel:         itemLabel,
		menu:              p.menu,
		nav:               p.nav,
		st:                p.st,
		ui:                p.ui,
		uiFonts:           p.uiFonts,
		backdrop:          p.backdrop,
		closeBeforeRunner: p.closeBeforeRunner,
		reloadMenuAssets:  p.reloadMenuAssets,
		loadMenuFont:      p.loadMenuFont,
		hooks:             hooks,
		didHide:           &didHideLauncher,
		remote:            p.remote,
	})
}

type runnerItemParams struct {
	kind, docPath, itemLabel string
	menu                     *menuConfig
	nav                      *menuNavigator
	st                       *launcherState
	ui                       uiStrings
	uiFonts                  *menuUIFonts
	backdrop                 *menuBackdrop
	closeBeforeRunner        bool
	reloadMenuAssets         func()
	loadMenuFont             func()
	hooks                    runnerExecHooks
	didHide                  *bool
	remote                   *remoteserver.Server
}

// runRunnerForMenuItem prepares the descriptor, runs the runner script, shows errors.
// Returns true when the window was closed and the app should quit.
func runRunnerForMenuItem(p runnerItemParams) (quit bool) {
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()

	var stopNotify chan struct{}
	if p.remote != nil {
		stopNotify = make(chan struct{}, 1)
	}
	defer attachRemoteRunner(p.remote, cancelRun, stopNotify)()
	p.hooks.stopCh = stopNotify

	prepCtx, cancelPrep := context.WithCancel(runCtx)
	defer cancelPrep()
	shouldCancelPrep := func() bool {
		if runCtx.Err() != nil {
			return true
		}
		return (rl.WindowShouldClose() && quitAllowedFromEnv()) || rl.IsKeyPressed(rl.KeyEscape)
	}
	prep := &PrepCallbacks{
		Context: prepCtx,
		UI:      p.ui,
		Progress: func(msg string, percent int) {
			if shouldCancelPrep() {
				cancelPrep()
				return
			}
			if p.hooks.statusUI == nil || strings.TrimSpace(msg) == "" {
				return
			}
			p.hooks.statusUI.drawProgress(msg, percent, true)
			rl.PollInputEvents()
		},
		ShouldCancel: shouldCancelPrep,
	}
	localDesc, prepCleanup, prepErr := resolveRunnerDocPath(p.docPath, prep)
	if prepErr != nil {
		if isDownloadCancelErr(prepErr) {
			return false
		}
		p.st.openRunnerFailureAlert(linkResolveAlert(p.docPath, prepErr, p.ui))
		return false
	}
	defer prepCleanup()

	var stderrTail string
	var runErr error
	if p.closeBeforeRunner {
		p.uiFonts.unload()
		rl.CloseWindow()
		stderrTail, runErr = runRunner(p.kind, localDesc, p.hooks)
		applyLauncherLogLevel()
		setLauncherConfigFlags()
		initLauncherWindow(menuWindowTitle(p.nav.Current(), p.ui))
		p.reloadMenuAssets()
		p.loadMenuFont()
	} else {
		wasFull := rl.IsWindowFullscreen()
		stderrTail, runErr = runRunner(p.kind, localDesc, p.hooks)
		resumeLauncherUIAfterRunner(p.menu, p.backdrop, p.st, *p.didHide)
		if wasFull && !rl.IsWindowFullscreen() {
			rl.ToggleFullscreen()
		}
	}
	if !p.closeBeforeRunner && rl.WindowShouldClose() && quitAllowedFromEnv() {
		return true
	}
	if runnerExitIsFailure(runErr, stderrTail) {
		p.st.openRunnerFailureAlert(runnerFailureAlertFor(p.kind, p.itemLabel, p.docPath, runErr, stderrTail, p.ui))
	}
	return false
}
