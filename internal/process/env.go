// Package process assembles the child environment and executes a command.
package process

import (
	"fmt"
	"runtime"
	"sort"
	"strings"

	"bwsenv/internal/environment"
)

// Filter restricts which project variables are injected into a child.
type Filter struct {
	Only    map[string]bool
	Exclude map[string]bool
}

// ParseFilter validates comma-separated lists of case-sensitive key names.
func ParseFilter(only, exclude string) (Filter, error) {
	var filter Filter
	for _, list := range []struct {
		raw string
		dst *map[string]bool
	}{{only, &filter.Only}, {exclude, &filter.Exclude}} {
		if list.raw == "" {
			continue
		}
		*list.dst = make(map[string]bool)
		for _, rawKey := range strings.Split(list.raw, ",") {
			key := strings.TrimSpace(rawKey)
			if err := environment.ValidateKey(key); err != nil {
				return Filter{}, err
			}
			(*list.dst)[key] = true
		}
	}
	return filter, nil
}

// Environment overlays selected project entries on inherited environment values.
func Environment(inherited []string, entries []environment.Entry, filter Filter, clean bool, token string) ([]string, error) {
	return buildEnvironment(inherited, entries, filter, clean, token, runtime.GOOS == "windows")
}

func buildEnvironment(inherited []string, entries []environment.Entry, filter Filter, clean bool, token string, windows bool) ([]string, error) {
	canonical := func(key string) string {
		if windows {
			return strings.ToUpper(key)
		}
		return key
	}
	blocked := func(key, value string) bool {
		return strings.EqualFold(key, "BWS_ACCESS_TOKEN") || (token != "" && value == token)
	}

	values := make(map[string]string)
	for _, assignment := range inherited {
		// Windows can hold hidden drive-specific working-directory entries.
		offset := 0
		if windows && strings.HasPrefix(assignment, "=") {
			offset = 1
		}
		end := strings.IndexByte(assignment[offset:], '=')
		if end < 0 {
			continue
		}
		key, value := assignment[:end+offset], assignment[end+offset+1:]
		keepSystemRoot := windows && strings.EqualFold(key, "SYSTEMROOT")
		if blocked(key, value) || (clean && !keepSystemRoot) {
			continue
		}
		values[canonical(key)] = assignment
	}
	available := make(map[string]bool, len(entries))
	injected := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if blocked(entry.Key, entry.Value) {
			continue
		}
		available[entry.Key] = true
		if (len(filter.Only) != 0 && !filter.Only[entry.Key]) || filter.Exclude[entry.Key] {
			continue
		}
		upper := strings.ToUpper(entry.Key)
		if upper == "NODE_OPTIONS" || upper == "BASH_ENV" || upper == "ENV" ||
			strings.HasPrefix(upper, "LD_") || strings.HasPrefix(upper, "DYLD_") {
			return nil, fmt.Errorf("cannot inject environment key %s because it can alter executable startup", entry.Key)
		}
		key := canonical(entry.Key)
		if injected[key] {
			return nil, fmt.Errorf("case-insensitive collision between injected environment keys for %s", entry.Key)
		}
		injected[key] = true
		values[key] = entry.Key + "=" + entry.Value
	}
	for _, keys := range []map[string]bool{filter.Only, filter.Exclude} {
		var missing []string
		for key := range keys {
			if !available[key] {
				missing = append(missing, key)
			}
		}
		if len(missing) != 0 {
			sort.Strings(missing)
			return nil, fmt.Errorf("requested keys are unavailable for injection: %s", strings.Join(missing, ", "))
		}
	}
	if windows {
		if _, ok := values["SYSTEMROOT"]; !ok {
			// Prevent os/exec from re-inheriting a filtered SYSTEMROOT value.
			values["SYSTEMROOT"] = "SYSTEMROOT="
		}
	}

	result := make([]string, 0, len(values))
	for _, assignment := range values {
		result = append(result, assignment)
	}
	sort.Strings(result)
	return result, nil
}
