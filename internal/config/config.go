// Package config loads and validates the non-secret bwsenv configuration.
package config

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"bwsenv/internal/environment"

	"github.com/pelletier/go-toml/v2"
)

const (
	// Version is the supported configuration schema version.
	Version = 1
	// LocalName is the application configuration filename.
	LocalName = ".bwsenv.toml"
	maxSize   = 1 << 20
)

// Global stores project and credential references and local trust fingerprints.
type Global struct {
	Version        int                   `toml:"version"`
	DefaultProject string                `toml:"default_project,omitempty"`
	Credentials    map[string]Credential `toml:"credentials,omitempty"`
	Projects       map[string]Project    `toml:"projects,omitempty"`
	Trust          map[string]string     `toml:"trust,omitempty"`
}

// Credential identifies a region and an alias used by the OS keychain.
type Credential struct {
	Region string `toml:"region"`
}

// Project maps an alias to one physical project and either a credential or a region.
type Project struct {
	ID         string `toml:"id"`
	Credential string `toml:"credential,omitempty"`
	Region     string `toml:"region,omitempty"`
}

// Local stores application preferences. It has no authentication fields.
type Local struct {
	Version       int        `toml:"version"`
	Project       string     `toml:"project"`
	App           string     `toml:"app"`
	IncludeShared bool       `toml:"include_shared"`
	Dotenv        Dotenv     `toml:"dotenv,omitempty"`
	Validation    Validation `toml:"validation,omitempty"`
}

// Dotenv records an optional path relative to the application directory.
type Dotenv struct {
	File string `toml:"file,omitempty"`
}

// Validation records names for the later validation workflow.
type Validation struct {
	Required []string `toml:"required,omitempty"`
	NonEmpty []string `toml:"non_empty,omitempty"`
}

var (
	aliasPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	uuidPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	hashPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ValidAlias reports whether an alias can be stored in config or a keychain.
func ValidAlias(alias string) bool { return aliasPattern.MatchString(alias) }

// ValidUUID reports whether a project ID is a full UUID.
func ValidUUID(id string) bool { return uuidPattern.MatchString(id) }

// ValidRegion reports whether BWS can route to this approved cloud region.
func ValidRegion(region string) bool { return region == "us" || region == "eu" }

// Validate checks schema and references without including values in errors.
func (g Global) Validate() error {
	if g.Version != Version {
		return errors.New("unsupported global configuration version")
	}
	for alias, credential := range g.Credentials {
		if !ValidAlias(alias) || !ValidRegion(credential.Region) {
			return errors.New("invalid credential alias or region in global configuration")
		}
	}
	for alias, project := range g.Projects {
		if !ValidAlias(alias) || !ValidUUID(project.ID) {
			return errors.New("invalid project alias or UUID in global configuration")
		}
		if project.Credential == "" {
			if !ValidRegion(project.Region) {
				return errors.New("invalid project region in global configuration")
			}
		} else if project.Region != "" {
			return errors.New("project cannot specify both a credential and a region")
		} else if _, ok := g.Credentials[project.Credential]; !ok {
			return errors.New("unknown project credential in global configuration")
		}
	}
	if g.DefaultProject != "" {
		if _, ok := g.Projects[g.DefaultProject]; !ok {
			return errors.New("unknown default project in global configuration")
		}
	}
	for pathHash, digest := range g.Trust {
		if !hashPattern.MatchString(pathHash) || !hashPattern.MatchString(digest) {
			return errors.New("invalid trust entry in global configuration")
		}
	}
	return nil
}

// Validate checks supported local metadata without accessing application files.
func (l Local) Validate() error {
	if l.Version != Version || !ValidAlias(l.Project) {
		return errors.New("local configuration requires version 1 and a valid project alias")
	}
	if err := environment.ValidateApp(l.App); err != nil {
		return err
	}
	if l.Dotenv.File != "" {
		name := l.Dotenv.File
		if !filepath.IsLocal(name) || name == "." || path.Clean(name) != name ||
			strings.ContainsAny(name, `\:`) || strings.ContainsFunc(name, unicode.IsControl) {
			return errors.New("dotenv file must be a clean relative path within the application directory")
		}
	}
	for _, keys := range [][]string{l.Validation.Required, l.Validation.NonEmpty} {
		seen := make(map[string]bool)
		for _, key := range keys {
			if environment.ValidateKey(key) != nil || seen[key] {
				return errors.New("invalid or duplicate local validation key")
			}
			seen[key] = true
		}
	}
	return nil
}

// ProjectAliases returns aliases in prompt and output order.
func (g Global) ProjectAliases() []string { return sortedKeys(g.Projects) }

// CredentialAliases returns aliases in output order.
func (g Global) CredentialAliases() []string { return sortedKeys(g.Credentials) }

func sortedKeys[V any](entries map[string]V) []string {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func decode(data []byte, target any) error {
	return toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(target)
}

func read(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("configuration must be a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, errors.New("configuration changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if len(data) > maxSize {
		return nil, errors.New("configuration too large")
	}
	return data, err
}
