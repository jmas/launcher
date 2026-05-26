package main

import (
	"fmt"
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

func remoteWebUI(ui uiStrings, lang, apSSID string) remoteserver.WebUI {
	w := remoteserver.WebUI{
		Lang: lang,

		TitlePlay:  ui.RemoteWebTitlePlay,
		TitlePIN:   ui.RemoteWebTitlePIN,
		TitleSetup: ui.RemoteWebTitleSetup,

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

		SetupAPSSID: apSSID,
		LangPickTitle: ui.RemoteWebLangPickTitle,
		LangPickHint:  ui.RemoteWebLangPickHint,
		LangChoices:   remoteLangChoices(),

		SetupHeading:  ui.RemoteWebSetupHeading,
		SetupHint:     ui.RemoteWebSetupHint,
		SetupStep2:    ui.SetupStep2,
		SetupStep3:    ui.SetupStep3,
		WifiSSIDLabel: ui.RemoteWebWifiSSIDLabel,
		WifiPasswordLabel: ui.RemoteWebWifiPasswordLabel,
		WifiSubmit:        ui.RemoteWebWifiSubmit,
		WifiEmptySSID:     ui.RemoteWebWifiEmptySSID,
		WifiSaving:        ui.RemoteWebWifiSaving,
		WifiSaved:         ui.RemoteWebWifiSaved,
		WifiError:         ui.RemoteWebWifiError,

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
	if apSSID != "" {
		w.SetupStep1 = fmt.Sprintf(ui.SetupStep1Fmt, apSSID)
	}
	return w
}

func remoteLangChoices() []remoteserver.LangChoice {
	langs, err := listAvailableLangs()
	if err != nil {
		return nil
	}
	out := make([]remoteserver.LangChoice, len(langs))
	for i, c := range langs {
		out[i] = remoteserver.LangChoice{Code: c.Code, Label: c.Label}
	}
	return out
}

func startRemoteServerIfEnabled(ui uiStrings, lang string) *remoteserver.Server {
	if !remoteEnabledFromEnv() {
		return nil
	}
	srv, err := remoteserver.Start(remoteserver.Config{
		Port:  remotePortFromEnv(),
		Iface: remoteIfaceFromEnv(),
		PIN:   remotePINFromEnv(),
		WebUI: remoteWebUI(ui, lang, ""),
	})
	if err != nil {
		log.Printf("launcher:remote: disabled: %v", err)
		return nil
	}
	return srv
}
