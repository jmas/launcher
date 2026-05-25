package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func isRemoteSource(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

// resolveMenuSource — відносний url пункту відносно поточного menu.json (шлях або https://…).
func resolveMenuSource(currentSource, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ref
	}
	if isRemoteSource(ref) {
		return ref
	}
	if filepath.IsAbs(ref) {
		return ref
	}
	base := strings.TrimSpace(currentSource)
	if base == "" {
		return ref
	}
	if isRemoteSource(base) {
		bu, err := url.Parse(base)
		if err != nil {
			return ref
		}
		ru, err := url.Parse(ref)
		if err != nil {
			return ref
		}
		return bu.ResolveReference(ru).String()
	}
	dir := filepath.Dir(base)
	if dir == "." || dir == "" {
		return ref
	}
	return filepath.Join(dir, ref)
}

const menuJSONMaxBytes = 4 << 20

func readMenuBytes(source string) ([]byte, error) {
	return readMenuBytesCtx(context.Background(), source)
}

func readMenuBytesCtx(ctx context.Context, source string) ([]byte, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, fmt.Errorf("empty menu source")
	}
	if isRemoteSource(source) {
		return fetchMenuBytesCtx(ctx, source)
	}
	return os.ReadFile(source)
}

func fetchMenuBytesCtx(ctx context.Context, menuURL string) ([]byte, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, menuURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Language", acceptLanguageHeader(primaryLangFromEnv()))
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, menuJSONMaxBytes))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("empty response")
	}
	return data, nil
}
