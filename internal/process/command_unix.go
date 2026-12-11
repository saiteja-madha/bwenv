//go:build !windows

package process

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
)

var childSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}

func forwardSignal(child *os.Process, sig os.Signal) { _ = child.Signal(sig) }

func exitCode(err *exec.ExitError) int {
	if status, ok := err.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return err.ExitCode()
}

func prepareCmdShell(context.Context, string, string) (*exec.Cmd, error) {
	return nil, errors.New("cmd shell is supported on Windows")
}
