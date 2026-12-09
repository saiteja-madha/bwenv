package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
	"github.com/pelletier/go-toml/v2"
)

// Store is the global metadata file, with serialized updates.
type Store struct {
	Path string
}

// DefaultStore finds the global file using the operating system's config location.
func DefaultStore() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(dir) {
		return Store{}, errors.New("cannot locate the user configuration directory")
	}
	return Store{Path: filepath.Join(dir, "bwsenv", "config.toml")}, nil
}

// Load reads optional global configuration.
func (s Store) Load() (Global, error) {
	g := Global{}
	data, err := read(s.Path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		g.Version = Version
	case err != nil:
		return Global{}, errors.New("cannot read global configuration")
	case decode(data, &g) != nil:
		return Global{}, errors.New("invalid global TOML or unknown configuration field")
	}
	if err := g.Validate(); err != nil {
		return Global{}, err
	}
	if g.Credentials == nil {
		g.Credentials = make(map[string]Credential)
	}
	if g.Projects == nil {
		g.Projects = make(map[string]Project)
	}
	if g.Trust == nil {
		g.Trust = make(map[string]string)
	}
	return g, nil
}

// Update serializes global metadata changes and replaces the file atomically.
func (s Store) Update(change func(*Global) error) error {
	return s.UpdateWithRollback(change, nil)
}

// UpdateWithRollback undoes an associated keychain write if metadata cannot be saved.
func (s Store) UpdateWithRollback(change func(*Global) error, rollback func() error) error {
	return s.WithLock(func() error {
		g, err := s.Load()
		if err != nil {
			return err
		}
		if err := change(&g); err != nil {
			return err
		}
		err = g.Validate()
		if err == nil {
			err = write(s.Path, g)
		}
		if err != nil && rollback != nil && rollback() != nil {
			return errors.New("could not save global configuration or remove the newly saved token. Use bwsenv auth remove")
		}
		return err
	})
}

// WithLock serializes local updates, including writes to a referenced keychain item.
func (s Store) WithLock(operation func() error) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return errors.New("cannot create global configuration directory")
	}
	lock := flock.New(s.Path + ".lock")
	locked, err := lock.TryLock()
	if err != nil || !locked {
		return errors.New("cannot lock global configuration. Retry after other bwsenv updates finish")
	}
	defer func() { _ = lock.Close() }()
	return operation()
}

// LocalFile is one parsed snapshot of local configuration and its trust identity.
type LocalFile struct {
	Config   Local
	Location string
	Digest   string
}

// ReadLocal reads the current application's config once and fingerprints it.
func ReadLocal(dir string) (*LocalFile, error) {
	path := filepath.Join(dir, LocalName)
	data, err := read(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("cannot read local configuration")
	}
	return localSnapshot(path, data)
}

func localSnapshot(path string, data []byte) (*LocalFile, error) {
	var local Local
	if err := decode(data, &local); err != nil {
		return nil, errors.New("invalid local TOML or unknown configuration field")
	}
	if err := local.Validate(); err != nil {
		return nil, err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return nil, errors.New("cannot resolve application directory")
	}
	a := sha256.Sum256([]byte(filepath.Join(dir, LocalName)))
	b := sha256.Sum256(data)
	return &LocalFile{Config: local, Location: hex.EncodeToString(a[:]), Digest: hex.EncodeToString(b[:])}, nil
}

// CreateLocal writes the local config with create-only semantics.
func CreateLocal(dir string, local Local) (*LocalFile, error) {
	if err := local.Validate(); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, LocalName)
	data, err := toml.Marshal(local)
	if err != nil {
		return nil, errors.New("cannot encode local configuration")
	}
	snapshot, err := localSnapshot(path, data)
	if err != nil {
		return nil, err
	}
	if err := writeData(path, data, true); err != nil {
		return nil, err
	}
	return snapshot, nil
}

func write(path string, value any) error {
	data, err := toml.Marshal(value)
	if err != nil {
		return errors.New("cannot encode global configuration")
	}
	return writeData(path, data, false)
}

func writeData(path string, data []byte, exclusive bool) error {
	if len(data) > maxSize {
		return errors.New("configuration too large")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".bwsenv-*")
	if err != nil {
		return errors.New("cannot stage configuration")
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		return errors.New("cannot write configuration")
	}
	if exclusive {
		err = os.Link(f.Name(), path)
		if errors.Is(err, os.ErrExist) {
			return errors.New(".bwsenv.toml already exists")
		}
	} else {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.New("cannot install configuration file")
	}
	return nil
}
