//go:build !windows

package process

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

func TestExplicitShellAndSignaledStatus(t *testing.T) {
	var out bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child, err := Prepare(ctx, []string{"printf alpha | cat"}, "/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := Execute(child, os.Environ(), nil, &out, io.Discard); err != nil || out.String() != "alpha" {
		t.Fatalf("shell result %q, %v", out.String(), err)
	}
	child, err = Prepare(ctx, []string{"kill -TERM $$"}, "/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	var exit ExitError
	if err := Execute(child, os.Environ(), nil, io.Discard, io.Discard); !errors.As(err, &exit) || exit.Code != 143 {
		t.Fatalf("signal exit: %v", err)
	}
}

func TestForwardTargetedSignal(t *testing.T) {
	// Keep the test runner safe if a regression stops intercepting SIGTERM.
	guard := make(chan os.Signal, 1)
	signal.Notify(guard, syscall.SIGTERM)
	defer signal.Stop(guard)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child, err := Prepare(ctx, []string{"trap 'exit 37' TERM; printf x; while :; do sleep 0.1; done"}, "/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close() }()
	result := make(chan error, 1)
	go func() {
		result <- Execute(child, os.Environ(), nil, writer, io.Discard)
		_ = writer.Close()
	}()
	if _, err := io.ReadFull(reader, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	var exit ExitError
	if err := <-result; !errors.As(err, &exit) || exit.Code != 37 {
		t.Fatalf("forwarded signal: %v", err)
	}
}
