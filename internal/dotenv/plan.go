package dotenv

import (
	"slices"

	"bwsenv/internal/environment"
)

// Comparison states describe the relationship of one key.
const (
	LocalOnly  = "local-only"
	RemoteOnly = "remote-only"
	Changed    = "changed"
	Unchanged  = "unchanged"
)

// Change describes a comparison without retaining a secret value.
type Change struct {
	Key   string `json:"key"`
	State string `json:"state"`
}

// Compare classifies all keys in deterministic order.
func Compare(local map[string]string, remote []environment.Entry) []Change {
	keys := make(map[string]bool)
	existing := make(map[string]string, len(remote))
	for _, entry := range remote {
		keys[entry.Key], existing[entry.Key] = true, entry.Value
	}
	for key := range local {
		keys[key] = true
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	slices.Sort(ordered)
	result := make([]Change, 0, len(keys))
	for _, key := range ordered {
		left, hasLeft := local[key]
		right, hasRight := existing[key]
		state := Unchanged
		switch {
		case !hasLeft:
			state = RemoteOnly
		case !hasRight:
			state = LocalOnly
		case left != right:
			state = Changed
		}
		result = append(result, Change{Key: key, State: state})
	}
	return result
}
