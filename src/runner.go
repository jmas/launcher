package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const runnerStderrCap = 16384

// errRunnerStopped — runner killed via remote Close or equivalent (not a failure).
var errRunnerStopped = errors.New("runner stopped")

// tailBuffer keeps the last cap bytes of runner stderr.
type tailBuffer struct {
	buf []byte
	cap int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	for _, b := range p {
		if len(t.buf) >= t.cap {
			t.buf = t.buf[1:]
		}
		t.buf = append(t.buf, b)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return string(t.buf) }

// runnersDir — LAUNCHER_RUNNERS_DIR, else runners/ біля exe, else runners/ (cwd).
func runnersDir() string {
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_RUNNERS_DIR")); d != "" {
		return d
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Join(filepath.Dir(exe), "runners")
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			return d
		}
	}
	if root := findProjectRoot(); root != "" {
		return filepath.Join(root, "runners")
	}
	return "runners"
}

func runnerScriptPath(runnerType string) (string, error) {
	t := strings.TrimSpace(runnerType)
	if t == "" {
		return "", fmt.Errorf("empty runner type")
	}
	script := filepath.Join(runnersDir(), t+".sh")
	if fi, err := os.Stat(script); err != nil {
		return "", fmt.Errorf("runner %q: %w (expected %s)", t, err, script)
	} else if fi.IsDir() {
		return "", fmt.Errorf("runner %q: %s is a directory", t, script)
	}
	return script, nil
}

func runnerTimeoutSec() time.Duration {
	v := strings.TrimSpace(os.Getenv("LAUNCHER_RUNNER_TIMEOUT_SEC"))
	if v == "" || v == "0" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

// runnerNoStatusHideDelay controls how long we keep the "Opening…" UI visible for
// runners that don't emit LAUNCHER_STATUS lines.
func runnerNoStatusHideDelay() time.Duration {
	v := strings.TrimSpace(os.Getenv("LAUNCHER_RUNNER_NO_STATUS_HIDE_DELAY_MS"))
	if v == "" {
		return 800 * time.Millisecond
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 800 * time.Millisecond
	}
	if n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Millisecond
}

// runRunner executes runners/<type>.sh. Runners may emit LAUNCHER_STATUS: … / LAUNCHER_STATUS: hide on stderr.
func runRunner(runnerType, localDescriptorPath string, hooks runnerExecHooks) (stderrTail string, err error) {
	script, err := runnerScriptPath(runnerType)
	if err != nil {
		return "", err
	}
	localDescriptorPath = strings.TrimSpace(localDescriptorPath)
	if localDescriptorPath == "" {
		return "", fmt.Errorf("empty descriptor path")
	}

	cmd := exec.Command("/bin/bash", script, localDescriptorPath)
	configureRunnerCommand(cmd)
	cmd.Env = os.Environ()
	cmd.Stdin = nil
	cmd.Stdout = nil

	tail := &tailBuffer{cap: runnerStderrCap}
	stderrR, stderrW := io.Pipe()
	cmd.Stderr = io.MultiWriter(os.Stderr, tail, stderrW)

	lineCh := make(chan string, 32)
	go func() {
		sc := bufio.NewScanner(stderrR)
		for sc.Scan() {
			lineCh <- sc.Text()
		}
		_ = sc.Err() // ignore; runner stderr is best-effort
		_ = stderrR.Close()
		close(lineCh)
	}()

	if err := cmd.Start(); err != nil {
		return tail.String(), fmt.Errorf("start runner: %w", err)
	}

	hidden := false
	status := ""
	if hooks.statusUI != nil {
		status = hooks.statusUI.ui.RunnerStarting
		if strings.TrimSpace(status) == "" {
			status = "Opening…"
		}
	}
	var hidePending atomic.Bool
	hideOnce := func() {
		if hidden {
			return
		}
		hidden = true
		if hooks.onHide != nil {
			hooks.onHide()
		}
	}
	requestHide := func() { hidePending.Store(true) }
	applyPendingHide := func() {
		if hidePending.CompareAndSwap(true, false) {
			hideOnce()
		}
	}
	if hooks.statusUI == nil {
		hideOnce()
	}

	var usesStatusProtocol atomic.Bool
	if hooks.statusUI != nil {
		go func() {
			delay := runnerNoStatusHideDelay()
			if delay <= 0 {
				return
			}
			time.Sleep(delay)
			if !usesStatusProtocol.Load() {
				requestHide()
			}
		}()
	}

	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		// Close the status pipe so the scanner goroutine can exit cleanly.
		_ = stderrW.Close()
		done <- err
	}()

	var stoppedByUser atomic.Bool
	if hooks.stopCh != nil {
		go func() {
			<-hooks.stopCh
			stoppedByUser.Store(true)
			killRunnerCommand(cmd)
		}()
	}

	poll := time.NewTicker(time.Second / time.Duration(menuTargetFPS()))
	defer poll.Stop()
	var spin float32

	runnerDoneErr := func(err error) error {
		if stoppedByUser.Load() {
			return errRunnerStopped
		}
		return err
	}

	wait := func(timer <-chan time.Time) (string, error) {
		for {
			select {
			case err := <-done:
				return tail.String(), runnerDoneErr(err)
			case line, ok := <-lineCh:
				if ok && parseLauncherStatusLine(line, &status, hideOnce) {
					usesStatusProtocol.Store(true)
				}
			case <-poll.C:
				applyPendingHide()
				rl.PollInputEvents()
				if hooks.statusUI != nil && !hidden && status != "" {
					spin += menuFrameDT() * 5.5
					hooks.statusUI.drawSpinner(status, spin)
				}
			case <-timer:
				killRunnerCommand(cmd)
				_ = <-done
				return tail.String(), fmt.Errorf("runner timeout after %s", runnerTimeoutSec())
			}
		}
	}

	if timeout := runnerTimeoutSec(); timeout > 0 {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		return wait(timer.C)
	}
	return wait(nil)
}
