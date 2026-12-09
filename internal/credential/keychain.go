// Package credential provides native credential storage for machine tokens.
package credential

import (
	"errors"
	"strings"
)

const service = "bwsenv"

// ErrMissing indicates the credential alias has no locally saved token.
var ErrMissing = errors.New("no token saved in the OS keychain. Supply BWS_ACCESS_TOKEN or use bwsenv auth add")

// ErrUnavailable indicates the native credential store could not be used.
var ErrUnavailable = errors.New("OS keychain unavailable. Unlock or start the native credential service, or supply BWS_ACCESS_TOKEN")

// Store manages tokens in the native credential store.
type Store interface {
	Get(alias string) (string, error)
	Set(alias, token string) error
	Delete(alias string) error
}

// Native uses the login keychain, Credential Manager, or Secret Service.
type Native struct{}

// Get retrieves a token for the selected alias.
func (Native) Get(alias string) (string, error) {
	token, err := nativeGet(alias)
	if err != nil {
		return "", err
	}
	if err := ValidateToken(token); err != nil {
		return "", err
	}
	return token, nil
}

// Set saves one token using the native credential store.
func (Native) Set(alias, token string) error {
	if err := ValidateToken(token); err != nil {
		return err
	}
	return nativeSet(alias, token)
}

// Delete removes one locally stored token.
func (Native) Delete(alias string) error { return nativeDelete(alias) }

// ValidateToken rejects empty tokens and characters unsafe for the backend.
func ValidateToken(token string) error {
	if token == "" || len(token) > 1024 || strings.ContainsFunc(token, func(r rune) bool { return r < '!' || r > '~' }) {
		return errors.New("invalid or empty machine token")
	}
	return nil
}
