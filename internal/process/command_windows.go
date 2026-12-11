package process

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
)

var childSignals = []os.Signal{os.Interrupt}

// Console interrupts reach both the wrapper and child in their shared console.
func forwardSignal(*os.Process, os.Signal) {}

func exitCode(err *exec.ExitError) int { return err.ExitCode() }

func prepareCmdShell(ctx context.Context, shell, script string) (*exec.Cmd, error) {
	child := exec.CommandContext(ctx, shell)
	if child.Err != nil {
		return nil, errors.New("cannot resolve shell executable")
	}
	// cmd.exe parses /s /c using its own quoting rules.
	child.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: syscall.EscapeArg(child.Path) + ` /d /s /c "` + script + `"`,
	}
	return child, nil
}
