//go:build unix

package main

import (
	"os"
	"os/exec"
	"syscall"
)

func configureRunnerCommand(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: 0}
}

// killRunnerCommand stops the runner script and its children (mpv, emulators, …).
func killRunnerCommand(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pid := cmd.Process.Pid
	pgid, err := syscall.Getpgid(pid)
	if err != nil {
		_ = cmd.Process.Kill()
		return
	}
	if myPGID, err := syscall.Getpgid(os.Getpid()); err == nil && pgid == myPGID {
		// Child stayed in the launcher's process group — never kill -pgid (would kill the launcher).
		_ = cmd.Process.Kill()
		return
	}
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
}
