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

func menuDrawUnderlay(
	menu *menuConfig,
	menuSource string,
	icons *menuIcons,
	backdrop *menuBackdrop,
	st *launcherState,
	fonts *menuUIFonts,
	ui uiStrings,
	remote *remoteserver.Server,
	qr *qrPanel,
) func() {
	return func() {
		(&menuScreenPaint{
			Menu: menu, MenuSource: menuSource, Icons: icons, Backdrop: backdrop,
			St: st, Fonts: fonts, UI: ui, Remote: remote, QR: qr, SkipModals: true,
		}).Draw()
	}
}

// runLauncher — головний цикл: меню → runner → назад у меню.
func runLauncher() {
	ui, err := uiForLocale(primaryLangFromEnv())
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: i18n: %v\n", err)
		os.Exit(1)
	}
	if setupModeFromEnv() {
		runSetupMode()
		return
	}

	menuPath := menuSourceFromArgs()
	if menuPath == "" {
		name := filepath.Base(os.Args[0])
		fmt.Fprintf(os.Stderr, "usage: %s <menu.json|https://…/menu.json>\n", name)
		fmt.Fprintf(os.Stderr, "example: %s content/menu.json\n", name)
		os.Exit(2)
	}
	closeBeforeRunner := closeBeforeRunnerFromEnv()

	applyLauncherLogLevel()
	setLauncherConfigFlags()
	initLauncherWindow(ui.WindowTitle)
	initLauncherAudio()

	var uiFonts menuUIFonts
	var interRasterLoaded int32 = -1
	loadMenuFont := func() {
		sw, sh := screenSize()
		px := interRasterBasePx(sw, sh)
		uiFonts.load(px)
		interRasterLoaded = px
	}
	loadMenuFont()

	stubMenu := menuConfig{}
	var rootMenu menuConfig
	menuLoadErr := runWithLoadingUI(loadingUIParams{
		menu: &stubMenu, fonts: &uiFonts, ui: ui,
	}, ui.MenuLoading, func(ctx context.Context, _ loadProgressReport) error {
		var loadErr error
		rootMenu, loadErr = loadMenuConfigCtx(ctx, menuPath)
		return loadErr
	})
	if menuLoadErr != nil {
		fmt.Fprintf(os.Stderr, "menu load %q: %v\n", menuPath, menuLoadErr)
		os.Exit(1)
	}
	nav := newMenuNavigator(rootMenu, menuPath)
	rl.SetWindowTitle(menuWindowTitle(nav.Current(), ui))

	icons := newMenuIcons(len(nav.Current().Items))
	backdrop := newMenuBackdrop()
	reloadMenuAssets := func() {
		icons.unload()
		icons = newMenuIcons(len(nav.Current().Items))
		cur := nav.Current()
		backdrop.Poll(nav.CurrentSource(), cur.bgImageRef())
	}
	setMenuWindowTitle := func() {
		rl.SetWindowTitle(menuWindowTitle(nav.Current(), ui))
	}

	reloadUIFontIfNeeded := func() {
		sw, sh := screenSize()
		want := interRasterBasePx(sw, sh)
		if want != interRasterLoaded {
			loadMenuFont()
		}
	}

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
		closeLauncherAudio()
		rl.CloseWindow()
	}()

	for {
		menu := nav.Current()
		st := nav.CurrentState()
		action, navTarget := menuLoop(menu, nav.CurrentSource(), icons, backdrop, st, nav.CanBack(), nav.CanHome(), &uiFonts, ui, reloadUIFontIfNeeded, remoteSrv, &qrBadge)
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
		case menuActionHome:
			homeErr := runWithLoadingUI(loadingUIParams{
				menu: menu, backdrop: backdrop, fonts: &uiFonts, ui: ui,
				DrawUnderlay: menuDrawUnderlay(menu, nav.CurrentSource(), icons, backdrop, st, &uiFonts, ui, remoteSrv, &qrBadge),
			}, ui.MenuLoading, func(ctx context.Context, _ loadProgressReport) error {
				return nav.GoHomeCtx(ctx)
			})
			if homeErr != nil {
				if !isMenuLoadCancelErr(homeErr) {
					st := nav.CurrentState()
					st.Banner = fmt.Sprintf(ui.MenuRefreshFailedFmt, homeErr)
					st.latchActionKeysUntilRelease()
				}
			} else {
				st := nav.CurrentState()
				st.Mode = menuUIModeBrowse
				st.Banner = ""
				st.latchActionKeysUntilRelease()
				reloadMenuAssets()
				setMenuWindowTitle()
			}
			continue
		case menuActionRefresh:
			st := nav.CurrentState()
			reloadErr := runWithLoadingUI(loadingUIParams{
				menu: menu, backdrop: backdrop, fonts: &uiFonts, ui: ui,
				DrawUnderlay: menuDrawUnderlay(menu, nav.CurrentSource(), icons, backdrop, st, &uiFonts, ui, remoteSrv, &qrBadge),
			}, ui.MenuLoading, func(ctx context.Context, _ loadProgressReport) error {
				return nav.ReloadCurrentCtx(ctx)
			})
			if reloadErr != nil {
				if !isMenuLoadCancelErr(reloadErr) {
					st.Banner = fmt.Sprintf(ui.MenuRefreshFailedFmt, reloadErr)
				}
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
			var cfg menuConfig
			openErr := runWithLoadingUI(loadingUIParams{
				menu: menu, backdrop: backdrop, fonts: &uiFonts, ui: ui,
				DrawUnderlay: menuDrawUnderlay(menu, nav.CurrentSource(), icons, backdrop, st, &uiFonts, ui, remoteSrv, &qrBadge),
			}, ui.MenuLoading, func(ctx context.Context, _ loadProgressReport) error {
				var loadErr error
				cfg, loadErr = loadMenuConfigCtx(ctx, url)
				return loadErr
			})
			if openErr != nil {
				if !isMenuLoadCancelErr(openErr) {
					st := nav.CurrentState()
					st.Banner = fmt.Sprintf(ui.MenuRefreshFailedFmt, openErr)
					st.latchActionKeysUntilRelease()
				}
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
				menuSource:        nav.CurrentSource(),
				icons:             icons,
				st:                st,
				ui:                ui,
				uiFonts:           &uiFonts,
				backdrop:          backdrop,
				closeBeforeRunner: closeBeforeRunner,
				reloadMenuAssets:  reloadMenuAssets,
				loadMenuFont:      loadMenuFont,
				remote:            remoteSrv,
				qr:                &qrBadge,
			}, navTarget) {
				return
			}
			continue
		case menuActionOpenLink:
			if handleMenuOpenLink(openLinkParams{
				nav:                nav,
				navTarget:          navTarget,
				menu:               menu,
				menuSource:         nav.CurrentSource(),
				icons:              icons,
				st:                 st,
				ui:                 ui,
				uiFonts:            &uiFonts,
				backdrop:           backdrop,
				closeBeforeRunner:  closeBeforeRunner,
				reloadMenuAssets:   reloadMenuAssets,
				loadMenuFont:       loadMenuFont,
				setMenuWindowTitle: setMenuWindowTitle,
				remote:             remoteSrv,
				qr:                 &qrBadge,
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
	menuSource         string
	icons              *menuIcons
	st                 *launcherState
	ui                 uiStrings
	uiFonts            *menuUIFonts
	backdrop           *menuBackdrop
	closeBeforeRunner  bool
	reloadMenuAssets   func()
	loadMenuFont       func()
	setMenuWindowTitle func()
	remote             *remoteserver.Server
	qr                 *qrPanel
}

// handleMenuOpenLink resolves the item URL and runs a runner when needed.
// Returns true when the application should exit.
func handleMenuOpenLink(p openLinkParams) (quit bool) {
	var (
		kind         string
		child        menuConfig
		docPath, src string
		err          error
	)
	loadErr := runWithLoadingUI(loadingUIParams{
		menu: p.menu, backdrop: p.backdrop, fonts: p.uiFonts, ui: p.ui,
		DrawUnderlay: menuDrawUnderlay(p.menu, p.menuSource, p.icons, p.backdrop, p.st, p.uiFonts, p.ui, p.remote, p.qr),
	}, p.ui.MenuLoading, func(ctx context.Context, _ loadProgressReport) error {
		kind, child, docPath, src, err = resolveMenuLinkCtx(ctx, p.nav.CurrentSource(), p.navTarget)
		return err
	})
	if loadErr != nil {
		err = loadErr
	}
	if err != nil {
		if isMenuLoadCancelErr(err) {
			return false
		}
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
		menuSource:        p.menuSource,
		icons:             p.icons,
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
		qr:                p.qr,
	})
}

type runnerItemParams struct {
	kind, docPath, itemLabel string
	menu                     *menuConfig
	menuSource               string
	icons                    *menuIcons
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
	qr                       *qrPanel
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

	var localDesc string
	var prepCleanup func()
	prepErr := runWithLoadingUI(loadingUIParams{
		menu: p.menu, backdrop: p.backdrop, fonts: p.uiFonts, ui: p.ui,
		DrawUnderlay: menuDrawUnderlay(p.menu, p.menuSource, p.icons, p.backdrop, p.st, p.uiFonts, p.ui, p.remote, p.qr),
	}, p.ui.MenuLoading, func(ctx context.Context, report loadProgressReport) error {
		if runCtx.Err() != nil {
			return runCtx.Err()
		}
		prep := &PrepCallbacks{
			Context: ctx,
			UI:      p.ui,
			Progress: func(msg string, percent int) {
				if strings.TrimSpace(msg) != "" {
					report(msg, percent)
				}
			},
			ShouldCancel: func() bool {
				if runCtx.Err() != nil || ctx.Err() != nil {
					return true
				}
				return (rl.WindowShouldClose() && quitAllowedFromEnv()) || rl.IsKeyPressed(rl.KeyEscape)
			},
		}
		var err error
		localDesc, prepCleanup, err = resolveRunnerDocPath(p.docPath, prep)
		return err
	})
	if prepErr != nil {
		if prepCleanup != nil {
			prepCleanup()
		}
		if isMenuLoadCancelErr(prepErr) {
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
		bestEffortBringLauncherToFront()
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
