package bws

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func findExecutable() (string, error) {
	path, err := exec.LookPath("bws")
	if err != nil || !filepath.IsAbs(path) {
		return "", errors.New("official bws executable not found on an absolute PATH entry")
	}
	return path, nil
}

var versionPattern = regexp.MustCompile(`^bws 2\.([0-9]+)\.[0-9]+$`)

// CheckDependency verifies the supported BWS CLI contract without authenticating.
func CheckDependency(ctx context.Context) error {
	path, err := findExecutable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Env = subprocessEnv(os.Environ(), "")
	cmd.WaitDelay = time.Second
	output, err := cmd.Output()
	if err != nil {
		return errors.New("cannot check the official bws version")
	}
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(string(output)))
	if len(match) > 0 {
		if minor, err := strconv.Atoi(match[1]); err == nil && minor >= 1 {
			return nil
		}
	}
	return errors.New("incompatible bws version. Install official bws 2.1 or later in the 2.x series")
}
