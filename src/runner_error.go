package main

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// runnerFailureAlert — текст для модалки після помилки runner.
type runnerFailureAlert struct {
	Title   string
	Context string // назва пункту меню
	Message string
	Details string // технічні деталі (коротко)
}

func (st *launcherState) openRunnerFailureAlert(a runnerFailureAlert) {
	st.Mode = menuUIModeErrorAlert
	st.AlertTitle = strings.TrimSpace(a.Title)
	st.AlertContext = strings.TrimSpace(a.Context)
	st.AlertBody = strings.TrimSpace(a.Message)
	st.AlertDetails = strings.TrimSpace(a.Details)
	st.Banner = ""
	playUINotificationSound()
	st.latchActionKeysUntilRelease()
}

func (st *launcherState) errorAlertBodyLines() []string {
	var lines []string
	if st.AlertContext != "" {
		lines = append(lines, st.AlertContext)
	}
	if st.AlertBody != "" {
		lines = append(lines, st.AlertBody)
	}
	if st.AlertDetails != "" {
		lines = append(lines, st.AlertDetails)
	}
	return lines
}

// runnerExitIsFailure — показувати модалку лише якщо runner повідомив про помилку (ERROR: у stderr)
// або ненульовий код виходу без «тихого» quit (напр. RetroArch exit 1 після Esc).
func runnerExitIsFailure(err error, stderr string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errRunnerStopped) {
		return false
	}
	if len(extractERRORLines(stderr)) > 0 {
		return true
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false
	}
	return true
}

func runnerFailureAlertFor(_kind, itemLabel, docPath string, err error, stderr string, ui uiStrings) runnerFailureAlert {
	title := runnerFailureTitle(ui)
	ctx := strings.TrimSpace(itemLabel)
	if ctx == "" {
		ctx = descriptorLabel(docPath)
	}

	stderr = cleanRunnerStderr(stderr)
	userLines := extractERRORLines(stderr)
	scriptLines := extractScriptMessages(stderr)

	var message string
	switch {
	case len(userLines) > 0:
		message = strings.Join(userLines, "\n")
	case len(scriptLines) > 0:
		message = strings.TrimSpace(scriptLines[len(scriptLines)-1])
	case err != nil:
		message = humanizeRunnerErr(err, ui)
	default:
		message = ui.RunnerFailedGeneric
	}

	if message == "" {
		message = ui.RunnerFailedGeneric
	}

	details := pickRunnerDetails(err, stderr, userLines, scriptLines)
	return runnerFailureAlert{
		Title:   title,
		Context: ctx,
		Message: message,
		Details: details,
	}
}

func runnerFailureTitle(ui uiStrings) string {
	if strings.TrimSpace(ui.RunnerFailedTitle) != "" {
		return ui.RunnerFailedTitle
	}
	return ui.AlertTitle
}

func descriptorLabel(docPath string) string {
	docPath = strings.TrimSpace(docPath)
	if docPath == "" {
		return ""
	}
	base := filepath.Base(docPath)
	if ext := filepath.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	base = strings.ReplaceAll(base, "-", " ")
	base = strings.ReplaceAll(base, "_", " ")
	return strings.TrimSpace(base)
}

var (
	reERRORPrefix  = regexp.MustCompile(`(?i)^ERROR:\s*`)
	reScriptPrefix = regexp.MustCompile(`^[A-Za-z0-9_.-]+\.sh:\s*`)
	reExitStatus   = regexp.MustCompile(`(?i)^(?:exit status|signal:|waitid:|wait:).*`)
	reGoWaitNoise  = regexp.MustCompile(`(?i)^(?:wait|waitpid).*`)
)

func cleanRunnerStderr(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	// Drop runner status protocol lines; they are UI control messages, not user-facing errors.
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, launcherStatusPrefix) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func extractERRORLines(stderr string) []string {
	var out []string
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if reERRORPrefix.MatchString(line) {
			msg := strings.TrimSpace(reERRORPrefix.ReplaceAllString(line, ""))
			if msg != "" {
				out = append(out, msg)
			}
		}
	}
	return out
}

func extractScriptMessages(stderr string) []string {
	var out []string
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || reERRORPrefix.MatchString(line) {
			continue
		}
		if reExitStatus.MatchString(line) || reGoWaitNoise.MatchString(line) {
			continue
		}
		if reScriptPrefix.MatchString(line) {
			line = strings.TrimSpace(reScriptPrefix.ReplaceAllString(line, ""))
		}
		if line != "" && !isNoiseStderrLine(line) {
			out = append(out, line)
		}
	}
	return out
}

func isNoiseStderrLine(line string) bool {
	lower := strings.ToLower(line)
	if strings.Contains(lower, "exit status") {
		return true
	}
	if strings.HasPrefix(lower, "signal:") {
		return true
	}
	if strings.Contains(lower, "runner timeout") && strings.Contains(lower, "exit status") {
		return true
	}
	return false
}

func humanizeRunnerErr(err error, ui uiStrings) string {
	if err == nil {
		return ""
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if msg := mapExitCode(exitErr.ExitCode(), ui); msg != "" {
			return msg
		}
		return ui.RunnerExitUnexpected
	}
	msg := err.Error()
	if strings.Contains(msg, "runner timeout") {
		return ui.RunnerLauncherTimeout
	}
	if strings.Contains(strings.ToLower(msg), "exit status") {
		return ui.RunnerExitUnexpected
	}
	if strings.Contains(msg, "start runner") {
		return ui.RunnerStartFailed
	}
	return shortLabel(msg, 200)
}

func mapExitCode(code int, ui uiStrings) string {
	switch code {
	case 1:
		return "" // prefer stderr message
	case 2:
		return ui.RunnerBadUsage
	case 127:
		return ui.RunnerStartFailed
	}
	return ""
}

func pickRunnerDetails(err error, stderr string, errorLines, scriptLines []string) string {
	if len(errorLines) > 0 || len(scriptLines) > 0 {
		return ""
	}
	stderr = cleanRunnerStderr(stderr)
	if stderr == "" && err == nil {
		return ""
	}
	if stderr != "" {
		lines := nonEmptyLines(stderr)
		if len(lines) > 0 {
			last := lines[len(lines)-1]
			if !isNoiseStderrLine(last) && len(last) < 120 {
				return last
			}
		}
		tail := shortLabel(stderr, 160)
		if tail != "" && !isNoiseStderrLine(tail) {
			return tail
		}
	}
	if err != nil {
		msg := err.Error()
		if !isNoiseStderrLine(msg) {
			return shortLabel(msg, 160)
		}
	}
	return ""
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// linkResolveAlert — помилка завантаження JSON (не runner).
func linkResolveAlert(src string, err error, ui uiStrings) runnerFailureAlert {
	msg := err.Error()
	lower := strings.ToLower(msg)
	body := ui.LinkOpenFailed
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		body = ui.MenuLoadTimeout
	case strings.Contains(lower, "missing type"), strings.Contains(lower, "invalid type"):
		body = ui.LinkInvalidType
	case strings.Contains(lower, "no items"):
		body = ui.LinkEmptyMenu
	case strings.Contains(lower, "http"), strings.Contains(lower, "connection"), strings.Contains(lower, "network"), strings.HasPrefix(lower, "rom "):
		body = ui.LinkNetwork
	}
	return runnerFailureAlert{
		Title:   ui.AlertTitle,
		Context: filepath.Base(strings.TrimSpace(src)),
		Message: body,
		Details: shortLabel(msg, 180),
	}
}
