// Package environment maps Bitwarden secrets to app-scoped environment entries.
package environment

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"bwsenv/internal/bws"
)

const (
	// Separator joins an app namespace with its environment key.
	Separator = "__"
	// SharedNamespace is the reserved shared app namespace.
	SharedNamespace = "shared"
)

var (
	appPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	keyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// NotFoundError reports a missing app/key combination.
type NotFoundError struct {
	App string
	Key string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("environment key %s/%s not found", e.App, e.Key)
}

// Entry is a Bitwarden secret normalized for one application environment.
type Entry struct {
	bws.Secret `yaml:",inline"`
	Source     string `json:"source" yaml:"source"`
}

// ValidateApp checks an application namespace.
func ValidateApp(app string) error {
	if app == SharedNamespace {
		return errors.New("shared is reserved")
	}
	if !appPattern.MatchString(app) {
		return errors.New("invalid app name: expected [a-z0-9][a-z0-9-]*")
	}
	return nil
}

// ValidateKey checks that a key is a portable environment variable name.
func ValidateKey(key string) error {
	if !keyPattern.MatchString(key) {
		return errors.New("invalid environment key: expected [A-Za-z_][A-Za-z0-9_]*")
	}
	return nil
}

// FullKey validates and joins an app and environment key.
func FullKey(app, key string) (string, error) {
	if err := ValidateApp(app); err != nil {
		return "", err
	}
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	return app + Separator + key, nil
}

// FullSharedKey validates a key for an explicit shared namespace operation.
func FullSharedKey(key string) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	return SharedNamespace + Separator + key, nil
}

// ParseStoredKey recognizes one application or shared namespace and preserves
// the complete environment key, including any leading or repeated underscores.
func ParseStoredKey(stored string) (namespace, key string, ok bool) {
	namespace, key, ok = strings.Cut(stored, Separator)
	if !ok || (namespace != SharedNamespace && ValidateApp(namespace) != nil) || ValidateKey(key) != nil {
		return "", "", false
	}
	return namespace, key, true
}

// Resolve returns exactly one app-specific secret.
func Resolve(secrets []bws.Secret, app, key string) (bws.Secret, error) {
	fullKey, err := FullKey(app, key)
	if err != nil {
		return bws.Secret{}, err
	}
	return resolve(secrets, app, key, fullKey)
}

func resolve(secrets []bws.Secret, app, key, fullKey string) (bws.Secret, error) {
	var matches []bws.Secret
	for _, secret := range secrets {
		if secret.Key == fullKey {
			matches = append(matches, secret)
		}
	}
	if len(matches) == 0 {
		return bws.Secret{}, &NotFoundError{App: app, Key: key}
	}
	if len(matches) > 1 {
		return bws.Secret{}, fmt.Errorf("duplicate environment key %s/%s", app, key)
	}
	if err := bws.ValidateValue(matches[0].Value); err != nil {
		return bws.Secret{}, err
	}
	return matches[0], nil
}

// Get resolves app-specific first, then shared when requested.
func Get(secrets []bws.Secret, app, key string, includeShared bool) (Entry, error) {
	secret, err := Resolve(secrets, app, key)
	if err == nil {
		return normalize(secret, app, "app"), nil
	}
	var notFound *NotFoundError
	if !includeShared || !errors.As(err, &notFound) {
		return Entry{}, err
	}
	secret, sharedErr := resolve(secrets, SharedNamespace, key, SharedNamespace+Separator+key)
	if sharedErr != nil {
		if errors.As(sharedErr, &notFound) {
			return Entry{}, err
		}
		return Entry{}, sharedErr
	}
	return normalize(secret, SharedNamespace, SharedNamespace), nil
}

// Merge builds the effective environment. Shared entries are loaded first and
// app entries override them. Duplicate keys within either source are errors.
func Merge(secrets []bws.Secret, app string, includeShared bool) ([]Entry, error) {
	if err := ValidateApp(app); err != nil {
		return nil, err
	}
	entries := make(map[string]Entry)
	if includeShared {
		shared, err := collect(secrets, SharedNamespace, SharedNamespace)
		if err != nil {
			return nil, err
		}
		for key, entry := range shared {
			entries[key] = entry
		}
	}
	appEntries, err := collect(secrets, app, "app")
	if err != nil {
		return nil, err
	}
	for key, entry := range appEntries {
		entries[key] = entry
	}

	return sortedEntries(entries), nil
}

func sortedEntries(entries map[string]Entry) []Entry {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]Entry, 0, len(keys))
	for _, key := range keys {
		result = append(result, entries[key])
	}
	return result
}

func collect(secrets []bws.Secret, app, source string) (map[string]Entry, error) {
	prefix := app + Separator
	entries := make(map[string]Entry)
	for _, secret := range secrets {
		if !strings.HasPrefix(secret.Key, prefix) {
			continue
		}
		key := strings.TrimPrefix(secret.Key, prefix)
		if err := ValidateKey(key); err != nil {
			return nil, fmt.Errorf("namespace %s contains an invalid stored key: %w", app, err)
		}
		if _, ok := entries[key]; ok {
			return nil, fmt.Errorf("duplicate environment key %s/%s", app, key)
		}
		if err := bws.ValidateValue(secret.Value); err != nil {
			return nil, err
		}
		entries[key] = normalize(secret, app, source)
	}
	return entries, nil
}

func normalize(secret bws.Secret, app, source string) Entry {
	secret.Key = strings.TrimPrefix(secret.Key, app+Separator)
	return Entry{Secret: secret, Source: source}
}

// Shared returns the entries owned by the shared namespace.
func Shared(secrets []bws.Secret) ([]Entry, error) {
	entries, err := collect(secrets, SharedNamespace, SharedNamespace)
	if err != nil {
		return nil, err
	}
	return sortedEntries(entries), nil
}

// ValidateStoredKeys rejects duplicate managed names in one project snapshot.
func ValidateStoredKeys(secrets []bws.Secret) error {
	seen := make(map[string]bool, len(secrets))
	for _, secret := range secrets {
		if _, _, valid := ParseStoredKey(secret.Key); !valid {
			continue
		}
		if seen[secret.Key] {
			return fmt.Errorf("duplicate stored key %s", secret.Key)
		}
		seen[secret.Key] = true
	}
	return nil
}
