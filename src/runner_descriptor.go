package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// resolveRunnerDocPath returns a local descriptor path for runners/<type>.sh.
// Remote descriptor URLs are fetched; relative url fields are resolved; downloadable resources use the cache.
func resolveRunnerDocPath(docPath string, prep *PrepCallbacks) (local string, cleanup func(), err error) {
	docPath = strings.TrimSpace(docPath)
	if docPath == "" {
		return "", nil, fmt.Errorf("empty descriptor path")
	}
	if err := prep.errIfCanceled(); err != nil {
		return "", nil, err
	}
	ctx := prepContext(prep)

	var cleanups []func()
	cleanup = func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}
	addCleanup := func(fn func()) {
		if fn != nil {
			cleanups = append(cleanups, fn)
		}
	}

	local, c, err := prepareRunnerDescriptorPath(ctx, docPath)
	addCleanup(c)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	if err := prep.errIfCanceled(); err != nil {
		cleanup()
		return "", nil, err
	}

	local, c, err = applyDescriptorDownloadable(ctx, local, prep)
	addCleanup(c)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return local, cleanup, nil
}

// prepareRunnerDescriptorPath returns a local filesystem path for the descriptor JSON.
func prepareRunnerDescriptorPath(ctx context.Context, docPath string) (local string, cleanup func(), err error) {
	docPath = strings.TrimSpace(docPath)
	if docPath == "" {
		return "", nil, fmt.Errorf("empty descriptor path")
	}
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	if !isRemoteSource(docPath) {
		if abs, absErr := filepath.Abs(docPath); absErr == nil {
			docPath = abs
		}
		return docPath, func() {}, nil
	}

	raw, err := readMenuBytesCtx(ctx, docPath)
	if err != nil {
		return "", nil, fmt.Errorf("descriptor %s: %w", docPath, err)
	}
	patched, err := patchDescriptorRelativeURLs(docPath, raw)
	if err != nil {
		return "", nil, fmt.Errorf("descriptor %s: %w", docPath, err)
	}

	f, err := os.CreateTemp("", "launcher-desc-*.json")
	if err != nil {
		return "", nil, err
	}
	path := f.Name()
	if _, err := f.Write(patched); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	return path, func() { _ = os.Remove(path) }, nil
}

func patchDescriptorRelativeURLs(source string, raw []byte) ([]byte, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	changed := false
	for _, key := range []string{"url"} {
		rawVal, ok := doc[key]
		if !ok || len(rawVal) == 0 {
			continue
		}
		var s string
		if err := json.Unmarshal(rawVal, &s); err != nil || strings.TrimSpace(s) == "" {
			continue
		}
		resolved := resolveMenuSource(source, s)
		if resolved == s {
			continue
		}
		b, err := json.Marshal(resolved)
		if err != nil {
			return nil, err
		}
		doc[key] = b
		changed = true
	}

	// Support playlist-style descriptors: { "items": [ "a.mp3", {"url":"b.mp3","title":"…"}, ... ] }
	// by resolving relative URLs against the descriptor source URL/path, same as single "url".
	if rawItems, ok := doc["items"]; ok && len(rawItems) > 0 {
		var arr []json.RawMessage
		if err := json.Unmarshal(rawItems, &arr); err == nil && len(arr) > 0 {
			for i, el := range arr {
				// items[] can be a string URL...
				var s string
				if err := json.Unmarshal(el, &s); err == nil {
					s = strings.TrimSpace(s)
					if s == "" {
						continue
					}
					resolved := resolveMenuSource(source, s)
					if resolved == s {
						continue
					}
					b, err := json.Marshal(resolved)
					if err != nil {
						return nil, err
					}
					arr[i] = b
					changed = true
					continue
				}
				// ...or an object with "url".
				var m map[string]json.RawMessage
				if err := json.Unmarshal(el, &m); err != nil {
					continue
				}
				rawURL, ok := m["url"]
				if !ok || len(rawURL) == 0 {
					continue
				}
				var u string
				if err := json.Unmarshal(rawURL, &u); err != nil {
					continue
				}
				u = strings.TrimSpace(u)
				if u == "" {
					continue
				}
				resolved := resolveMenuSource(source, u)
				if resolved == u {
					continue
				}
				b, err := json.Marshal(resolved)
				if err != nil {
					return nil, err
				}
				m["url"] = b
				enc, err := json.Marshal(m)
				if err != nil {
					return nil, err
				}
				arr[i] = enc
				changed = true
			}
			if changed {
				enc, err := json.Marshal(arr)
				if err != nil {
					return nil, err
				}
				doc["items"] = enc
			}
		}
	}
	if !changed {
		return raw, nil
	}
	return json.Marshal(doc)
}

func descriptorJSONBool(doc map[string]json.RawMessage, key string) bool {
	raw, ok := doc[key]
	if !ok || len(raw) == 0 {
		return false
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strings.EqualFold(strings.TrimSpace(s), "true")
	}
	return false
}

func descriptorJSONString(doc map[string]json.RawMessage, key string) (string, error) {
	raw, ok := doc[key]
	if !ok || len(raw) == 0 {
		return "", fmt.Errorf("missing %q", key)
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return strings.TrimSpace(s), nil
}

// writeRunnerDescriptorWithURL copies descriptor JSON to a temp file with url set to resourcePath (does not mutate source).
func writeRunnerDescriptorWithURL(sourcePath, resourcePath string, doc map[string]json.RawMessage) (tempPath string, cleanup func(), err error) {
	encoded, err := json.Marshal(resourcePath)
	if err != nil {
		return "", nil, err
	}
	doc["url"] = encoded
	out, err := json.Marshal(doc)
	if err != nil {
		return "", nil, err
	}
	f, err := os.CreateTemp("", "launcher-desc-*.json")
	if err != nil {
		return "", nil, err
	}
	path := f.Name()
	if _, err := f.Write(out); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	_ = sourcePath
	return path, func() { _ = os.Remove(path) }, nil
}

func resolveDownloadableResourceURL(doc map[string]json.RawMessage) (string, error) {
	url, err := descriptorJSONString(doc, "url")
	if err != nil {
		return "", fmt.Errorf("downloadable descriptor: %w", err)
	}
	if isRemoteSource(url) {
		return url, nil
	}
	if st, err := os.Stat(url); err == nil && !st.IsDir() && st.Size() > 0 {
		return url, nil
	}
	return "", fmt.Errorf("downloadable is true but url is missing or not available: %q", url)
}

// applyDescriptorDownloadable caches/fetches url when downloadable is true; returns a temp descriptor for the runner.
func applyDescriptorDownloadable(ctx context.Context, descPath string, prep *PrepCallbacks) (string, func(), error) {
	raw, err := os.ReadFile(descPath)
	if err != nil {
		return descPath, nil, err
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return descPath, nil, fmt.Errorf("invalid descriptor JSON: %w", err)
	}
	if !descriptorJSONBool(doc, "downloadable") {
		return descPath, nil, nil
	}
	if err := prep.errIfCanceled(); err != nil {
		return descPath, nil, err
	}

	resourceURL, err := resolveDownloadableResourceURL(doc)
	if err != nil {
		return descPath, nil, err
	}
	if !isRemoteSource(resourceURL) {
		return writeRunnerDescriptorWithURL(descPath, resourceURL, doc)
	}

	cachePath, cacheErr := cachedResourcePath(resourceURL)
	cached := cacheErr == nil && resourceCacheHit(cachePath)

	ui := prep.UI
	progress := prep.Progress
	if progress != nil {
		if cached {
			progress(ui.CacheReady, 100)
		} else {
			progress(formatDownloadProgressMessage(ui, -1), -1)
		}
	}
	if !cached {
		fmt.Fprintf(os.Stderr, "%s%s\n", launcherStatusPrefix, formatDownloadProgressMessage(ui, -1))
	}

	lastPct := -99
	suffix := tempSuffixForURL(resourceURL, ".bin")
	progressFn := reportDownloadProgress(progress, &lastPct, ui)
	localRes, err := getOrDownloadResource(ctx, resourceURL, suffix, progressFn)
	if err != nil {
		return descPath, nil, fmt.Errorf("resource %s: %w", resourceURL, err)
	}
	if err := prep.errIfCanceled(); err != nil {
		return descPath, nil, err
	}
	if progress != nil && !cached {
		progress(formatDownloadProgressMessage(ui, 100), 100)
	}
	if abs, absErr := filepath.Abs(localRes); absErr == nil {
		localRes = abs
	}
	return writeRunnerDescriptorWithURL(descPath, localRes, doc)
}
