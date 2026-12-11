package credential

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"bwsenv/internal/config"
)

func nativeGet(alias string) (string, error) {
	output, err := security("", "find-generic-password", "-s", service, "-a", alias, "-w")
	return strings.TrimSpace(string(output)), err
}

func nativeSet(alias, token string) error {
	if !config.ValidAlias(alias) {
		return ErrUnavailable
	}
	// Hex is the security tool's documented binary input format. Send its
	// interactive command through stdin so the token stays out of argv.
	input := fmt.Sprintf("add-generic-password -U -s %s -a %s -X %x\n", service, alias, token)
	_, err := security(input, "-i")
	return err
}

func nativeDelete(alias string) error {
	_, err := security("", "delete-generic-password", "-s", service, "-a", alias)
	return err
}

func security(input string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/security", args...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(input)
	cmd.Env = make([]string, 0)
	for _, pair := range os.Environ() {
		name, _, _ := strings.Cut(pair, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "BWS_") {
			cmd.Env = append(cmd.Env, pair)
		}
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err == nil {
		return output, nil
	}
	if strings.Contains(stderr.String(), "could not be found in the keychain") {
		return nil, ErrMissing
	}
	return nil, ErrUnavailable
}
