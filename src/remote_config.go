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

func startRemoteServerIfEnabled() *remoteserver.Server {
	if !remoteEnabledFromEnv() {
		return nil
	}
	srv, err := remoteserver.Start(remoteserver.Config{
		Port:  remotePortFromEnv(),
		Iface: remoteIfaceFromEnv(),
		PIN:   remotePINFromEnv(),
	})
	if err != nil {
		log.Printf("launcher:remote: disabled: %v", err)
		return nil
	}
	return srv
}
