package remoteserver

import (
	"context"
	"log"
	"os/exec"
	"strings"
	"time"
)

// ExtractorInfo — sites yt-dlp supports (mpv --ytdl uses the same list).
type ExtractorInfo struct {
	Source      string   `json:"source"`
	Version     string   `json:"version,omitempty"`
	Extractors  []string `json:"extractors"`
	Unavailable string   `json:"unavailable,omitempty"`
}

func loadExtractorInfo(ui WebUI) ExtractorInfo {
	cmd, name := findYtdlp()
	if cmd == "" {
		return ExtractorInfo{
			Source:      "yt-dlp",
			Unavailable: ui.ExtractorNoYtdlp,
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, cmd, "--list-extractors").Output()
	if err != nil {
		log.Printf("launcher:remote: %s --list-extractors: %v", name, err)
		return ExtractorInfo{
			Source:      name,
			Unavailable: ui.ExtractorListFailed,
		}
	}
	var list []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			list = append(list, line)
		}
	}
	info := ExtractorInfo{Source: name, Extractors: list}
	if vout, verr := exec.CommandContext(ctx, cmd, "--version").Output(); verr == nil {
		info.Version = strings.TrimSpace(string(vout))
	}
	log.Printf("launcher:remote: %d extractors from %s", len(list), name)
	return info
}

func findYtdlp() (path, name string) {
	if p, err := exec.LookPath("yt-dlp"); err == nil {
		return p, "yt-dlp"
	}
	return "", ""
}
