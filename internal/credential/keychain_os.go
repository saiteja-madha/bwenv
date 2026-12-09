//go:build !darwin

package credential

import (
	"errors"
	"os"
	"runtime"

	"github.com/zalando/go-keyring"
)

func nativeGet(alias string) (string, error) {
	if !canUseKeyring() {
		return "", ErrUnavailable
	}
	token, err := keyring.Get(service, alias)
	return token, safeError(err)
}

func nativeSet(alias, token string) error {
	if !canUseKeyring() {
		return ErrUnavailable
	}
	return safeError(keyring.Set(service, alias, token))
}

func nativeDelete(alias string) error {
	if !canUseKeyring() {
		return ErrUnavailable
	}
	return safeError(keyring.Delete(service, alias))
}

func canUseKeyring() bool {
	if runtime.GOOS != "linux" {
		return true
	}
	// The D-Bus library will otherwise try to run dbus-launch on PATH.
	address := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	return address != "" && address != "autolaunch:"
}

func safeError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, keyring.ErrNotFound):
		return ErrMissing
	default:
		return ErrUnavailable
	}
}
