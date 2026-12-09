//go:build !darwin

package credential

import (
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestNativeRoundTripAndIsolation(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/fixture")
	keyring.MockInit()
	native := Native{}
	if err := native.Set("dev", "fixture-token"); err != nil {
		t.Fatal(err)
	}
	if _, err := native.Get("other"); !errors.Is(err, ErrMissing) {
		t.Fatalf("unexpected other credential result: %v", err)
	}
	if token, err := native.Get("dev"); err != nil || token != "fixture-token" {
		t.Fatal("keychain round trip failed")
	}
	if err := native.Delete("dev"); err != nil {
		t.Fatal(err)
	}
	if _, err := native.Get("dev"); !errors.Is(err, ErrMissing) {
		t.Fatalf("deleted credential remained available: %v", err)
	}
}

func TestNativeFailureRedaction(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/fixture")
	keyring.MockInitWithError(errors.New("upstream private-fixture"))
	native := Native{}
	_, getErr := native.Get("dev")
	for _, err := range []error{getErr, native.Set("dev", "fixture-token"), native.Delete("dev")} {
		if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), "private-fixture") {
			t.Fatalf("unsafe or unexpected keychain error: %v", err)
		}
	}
	for _, value := range []string{"", "contains space", "private-fixture\n", "token\x00"} {
		if err := ValidateToken(value); err == nil || strings.Contains(err.Error(), "private-fixture") {
			t.Fatalf("unsafe or unexpected token validation error: %v", err)
		}
	}
}

func TestLinuxKeychainDoesNotStartSessionBus(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Secret Service guard")
	}
	keyring.MockInit()
	native := Native{}
	for _, address := range []string{"", "autolaunch:"} {
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
		if err := native.Set("dev", "fixture-token"); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("unexpected keychain result without a session bus: %v", err)
		}
	}
}
