package process

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
)

// ExitError carries the child status to the main entry point.
type ExitError struct{ Code int }

func (e ExitError) Error() string { return "child process exited unsuccessfully" }

// Prepare validates the command and resolves the executable before fetching secrets.
func Prepare(ctx context.Context, args []string, shell string) (*exec.Cmd, error) {
	if len(args) == 0 || args[0] == "" {
		return nil, errors.New("provide a command after --")
	}
	for _, arg := range args {
		if strings.IndexByte(arg, 0) >= 0 {
			return nil, errors.New("command argument contains a null byte")
		}
	}
	if shell == "" {
		path, err := exec.LookPath(args[0])
		if err != nil {
			return nil, errors.New("cannot resolve command executable")
		}
		child := exec.CommandContext(ctx, path, args[1:]...)
		child.Args[0] = args[0]
		return child, nil
	}
	if len(args) != 1 {
		return nil, errors.New("--shell requires one quoted command string after --")
	}
	if strings.IndexByte(shell, 0) >= 0 {
		return nil, errors.New("shell path contains a null byte")
	}
	path, err := exec.LookPath(shell)
	if err != nil {
		return nil, errors.New("cannot resolve shell executable")
	}
	flag := "-c"
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(shell)), ".exe")
	switch name {
	case "cmd":
		return prepareCmdShell(ctx, path, args[0])
	case "powershell", "pwsh":
		flag = "-Command"
	}
	return exec.CommandContext(ctx, path, flag, args[0]), nil
}

// Execute starts the child with its supplied streams, environment and current directory.
func Execute(child *exec.Cmd, env []string, stdin io.Reader, stdout, stderr io.Writer) error {
	child.Env, child.Stdin, child.Stdout, child.Stderr = env, stdin, stdout, stderr
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, childSignals...)
	defer signal.Stop(signals)
	if err := child.Start(); err != nil {
		return errors.New("cannot start child process")
	}

	done := make(chan struct{})
	forwarded := make(chan struct{})
	go func() {
		defer close(forwarded)
		for {
			select {
			case sig := <-signals:
				forwardSignal(child.Process, sig)
			case <-done:
				return
			}
		}
	}()
	err := child.Wait()
	close(done)
	<-forwarded
	var status *exec.ExitError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &status):
		return ExitError{Code: exitCode(status)}
	default:
		return errors.New("cannot wait for child process")
	}
}
