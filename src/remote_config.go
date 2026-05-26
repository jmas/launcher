package main

import (
	"log"
	"os"
	"strconv"
	"strings"

	"launcher-test/src/remoteserver"
)

func remoteEnabledFromEnv() bool {
	switch envTruthy("LAUNCHER_REMOTE") {
	case envTrue:
		return true
	case envFalse:
		return false
	default:
		return true
	}
}

func remotePortFromEnv() int {
	v := strings.TrimSpace(os.Getenv("LAUNCHER_REMOTE_PORT"))
	if v == "" {
		return 80
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 65535 {
		return 80
	}
	return n
}

func remoteIfaceFromEnv() string {
	return strings.TrimSpace(os.Getenv("LAUNCHER_REMOTE_IFACE"))
}

func remotePINFromEnv() string {
	return strings.TrimSpace(os.Getenv("LAUNCHER_REMOTE_PIN"))
}

func remoteWebUI(ui uiStrings, lang string) remoteserver.WebUI {
	return remoteserver.WebUI{
		Lang: lang,

		TitlePlay: ui.RemoteWebTitlePlay,
		TitlePIN:  ui.RemoteWebTitlePIN,

		PlayHeading: ui.RemoteWebPlayHeading,
		PlayHint:    ui.RemoteWebPlayHint,
		URLLabel:    ui.RemoteWebURLLabel,

		MenuHeading:     ui.RemoteWebMenuHeading,
		MenuHint:        ui.RemoteWebMenuHint,
		MenuBack:        ui.RemoteWebMenuBack,
		MenuHome:        ui.RemoteWebMenuHome,
		MenuBusy:        ui.RemoteWebMenuBusy,
		MenuLoading:     ui.RemoteWebMenuLoading,
		OpenMenuHeading: ui.RemoteWebOpenMenuHeading,
		OpenMenuHint:    ui.RemoteWebOpenMenuHint,
		OpenMenuLabel:   ui.RemoteWebOpenMenuLabel,

		PlaybackHeading: ui.RemoteWebPlaybackHeading,
		PlaybackHint:    ui.RemoteWebPlaybackHint,
		PlaybackClose:   ui.RemoteWebPlaybackClose,

		LegendSummary: ui.RemoteWebLegendSummary,
		LegendLoading: ui.RemoteWebLegendLoading,

		PinHint:   ui.RemoteWebPinHint,
		PinSubmit: ui.RemoteWebPinSubmit,

		ExtractorNoYtdlp:    ui.RemoteWebExtractorNoYtdlp,
		ExtractorListFailed: ui.RemoteWebExtractorListFail,

		LegendCountFmt: ui.RemoteWebLegendCountFmt,
		LegendFailed:   ui.RemoteWebLegendFailed,
		StatusSending:  ui.RemoteWebStatusSending,
		StatusQueued:   ui.RemoteWebStatusQueued,
		StatusStopping: ui.RemoteWebStatusStopping,
		StatusError:    ui.RemoteWebStatusError,
		PinEmpty:       ui.RemoteWebPinEmpty,
		PinChecking:    ui.RemoteWebPinChecking,
		PinWrong:       ui.RemoteWebPinWrong,
		PinOk:          ui.RemoteWebPinOk,
		PinOfflineFmt:  ui.RemoteWebPinOfflineFmt,
	}
}

func startRemoteServerIfEnabled(ui uiStrings, lang string) *remoteserver.Server {
	if !remoteEnabledFromEnv() {
		return nil
	}
	srv, err := remoteserver.Start(remoteserver.Config{
		Port:  remotePortFromEnv(),
		Iface: remoteIfaceFromEnv(),
		PIN:   remotePINFromEnv(),
		WebUI: remoteWebUI(ui, lang),
	})
	if err != nil {
		log.Printf("launcher:remote: disabled: %v", err)
		return nil
	}
	return srv
}
