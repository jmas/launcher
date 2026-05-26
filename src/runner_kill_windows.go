//go:build windows

package main

import "os/exec"

func configureRunnerCommand(cmd *exec.Cmd) {}

func killRunnerCommand(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
