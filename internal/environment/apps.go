package environment

import (
	"fmt"
	"sort"

	"bwsenv/internal/bws"
)

// AppRecord summarizes a stored namespace without exposing secret values.
type AppRecord struct {
	App  string `json:"app" yaml:"app"`
	Keys int    `json:"keys" yaml:"keys"`
}

// CollectApps returns validated namespaces in sorted order.
func CollectApps(secrets []bws.Secret, includeShared bool) ([]AppRecord, error) {
	counts := make(map[string]int)
	seen := make(map[string]bool)
	for _, secret := range secrets {
		app, _, ok := ParseStoredKey(secret.Key)
		if !ok || (app == SharedNamespace && !includeShared) {
			continue
		}
		if seen[secret.Key] {
			return nil, fmt.Errorf("duplicate stored key %s", secret.Key)
		}
		seen[secret.Key] = true
		counts[app]++
	}
	apps := make([]string, 0, len(counts))
	for app := range counts {
		apps = append(apps, app)
	}
	sort.Strings(apps)
	records := make([]AppRecord, 0, len(apps))
	for _, app := range apps {
		records = append(records, AppRecord{App: app, Keys: counts[app]})
	}
	return records, nil
}
