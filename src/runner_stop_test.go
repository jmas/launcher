package main

import "testing"

func TestRunnerExitIsFailureStopped(t *testing.T) {
	if runnerExitIsFailure(errRunnerStopped, "") {
		t.Fatal("remote stop should not count as failure")
	}
}
