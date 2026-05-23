package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const runnerDownloadMaxBytes = 64 << 20 // per downloadable resource

var errDownloadCanceled = errors.New("download canceled")

// PrepProgressFunc reports descriptor preparation progress to the launcher UI.
// percent is 0–100 when the total size is known, otherwise -1 (indeterminate).
type PrepProgressFunc func(message string, percent int)

// PrepCallbacks drives resolveRunnerDocPath (progress, cancel).
type PrepCallbacks struct {
	Context      context.Context
	Progress     PrepProgressFunc
	ShouldCancel func() bool
	UI           uiStrings
}

func (p *PrepCallbacks) errIfCanceled() error {
	if p != nil && p.ShouldCancel != nil && p.ShouldCancel() {
		return errDownloadCanceled
	}
	if p != nil && p.Context != nil {
		if err := p.Context.Err(); err != nil {
			return err
		}
	}
	return nil
}

func prepContext(p *PrepCallbacks) context.Context {
	if p != nil && p.Context != nil {
		return p.Context
	}
	return context.Background()
}

func formatDownloadProgressMessage(ui uiStrings, percent int) string {
	if percent < 0 {
		return pickString(ui.DownloadProgress, "Downloading…")
	}
	if percent > 100 {
		percent = 100
	}
	tpl := pickString(ui.DownloadProgressPct, "Downloading… %d%%")
	return fmt.Sprintf(tpl, percent)
}

func downloadPercent(bytesRead, total int64) int {
	if total <= 0 {
		return -1
	}
	if bytesRead <= 0 {
		return 0
	}
	if bytesRead >= total {
		return 100
	}
	return int(bytesRead * 100 / total)
}

// getOrDownloadResource returns a stable cache path for rawURL, downloading only on cache miss.
func getOrDownloadResource(ctx context.Context, rawURL, suffix string, onProgress func(bytesRead, total int64)) (path string, err error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", fmt.Errorf("empty download URL")
	}
	cachePath, err := cachedResourcePath(rawURL)
	if err != nil {
		return "", err
	}
	if resourceCacheHit(cachePath) {
		return cachePath, nil
	}

	partPath := cachePath + ".part"
	_ = os.Remove(partPath)

	downloaded, err := downloadURLToFile(ctx, rawURL, partPath, suffix, onProgress)
	if err != nil {
		_ = os.Remove(partPath)
		return "", err
	}
	if err := installDownloadToCache(downloaded, cachePath); err != nil {
		return "", err
	}
	return cachePath, nil
}

func downloadURLToFile(ctx context.Context, rawURL, destPath, suffix string, onProgress func(bytesRead, total int64)) (finalPath string, err error) {
	_ = suffix
	if err := ctx.Err(); err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 120 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return "", err
	}

	total := resp.ContentLength
	if total < 0 || total > runnerDownloadMaxBytes {
		total = 0
	}
	if onProgress != nil {
		onProgress(0, total)
	}

	reader := io.LimitReader(resp.Body, runnerDownloadMaxBytes)
	buf := make([]byte, 32*1024)
	var read int64
	for {
		if err := ctx.Err(); err != nil {
			_ = f.Close()
			_ = os.Remove(destPath)
			return "", err
		}
		n, readErr := reader.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				_ = f.Close()
				_ = os.Remove(destPath)
				return "", wErr
			}
			read += int64(n)
			if onProgress != nil {
				onProgress(read, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = f.Close()
			_ = os.Remove(destPath)
			return "", readErr
		}
		if read >= runnerDownloadMaxBytes {
			_ = f.Close()
			_ = os.Remove(destPath)
			return "", fmt.Errorf("download exceeds size limit")
		}
	}
	if closeErr := f.Close(); closeErr != nil {
		_ = os.Remove(destPath)
		return "", closeErr
	}
	if read == 0 {
		_ = os.Remove(destPath)
		return "", fmt.Errorf("empty download")
	}
	if onProgress != nil {
		onProgress(read, total)
	}
	return destPath, nil
}

func tempSuffixForURL(rawURL, fallback string) string {
	lower := strings.ToLower(rawURL)
	for _, ext := range []string{".nes", ".zip", ".mp4", ".mkv", ".webm", ".m3u8"} {
		if i := strings.Index(lower, ext); i >= 0 {
			end := i + len(ext)
			if end == len(lower) || lower[end] == '?' {
				return ext
			}
		}
	}
	return fallback
}

func reportDownloadProgress(onProgress PrepProgressFunc, lastPct *int, ui uiStrings) func(bytesRead, total int64) {
	if onProgress == nil {
		return nil
	}
	return func(bytesRead, total int64) {
		pct := downloadPercent(bytesRead, total)
		if pct == *lastPct {
			return
		}
		*lastPct = pct
		onProgress(formatDownloadProgressMessage(ui, pct), pct)
	}
}

func isDownloadCancelErr(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, errDownloadCanceled)
}
