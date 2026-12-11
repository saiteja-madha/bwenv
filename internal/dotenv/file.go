package dotenv

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Destination pins a directory and checks the file state before installation.
type Destination struct {
	root     *os.Root
	name     string
	existing os.FileInfo
}

// OpenDestination rejects special files and symlinked destination components.
func OpenDestination(path string) (*Destination, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, errors.New("invalid dotenv destination")
	}
	name := filepath.Base(absolute)
	if !filepath.IsLocal(name) || name == "." || strings.Contains(name, ":") {
		return nil, errors.New("invalid dotenv destination filename")
	}
	root, err := openDirectory(filepath.Dir(absolute))
	if err != nil {
		return nil, err
	}
	existing, err := root.Lstat(name)
	if (err != nil && !errors.Is(err, os.ErrNotExist)) || (existing != nil && !existing.Mode().IsRegular()) {
		_ = root.Close()
		return nil, errors.New("dotenv destination must be a regular file")
	}
	return &Destination{root: root, name: name, existing: existing}, nil
}

func openDirectory(path string) (*os.Root, error) {
	volume := filepath.VolumeName(path)
	root, err := os.OpenRoot(volume + string(filepath.Separator))
	if err != nil {
		return nil, errors.New("cannot open dotenv destination volume")
	}
	parts := strings.FieldsFunc(path[len(volume):], func(r rune) bool {
		return r < 128 && os.IsPathSeparator(byte(r))
	})
	for _, part := range parts {
		before, err := root.Lstat(part)
		if err != nil || !before.IsDir() {
			_ = root.Close()
			return nil, errors.New("dotenv destination directory must exist and cannot traverse symlinks")
		}
		next, err := root.OpenRoot(part)
		_ = root.Close()
		if err != nil {
			return nil, errors.New("cannot open dotenv destination directory")
		}
		opened, err := next.Stat(".")
		if err != nil || !os.SameFile(before, opened) {
			_ = next.Close()
			return nil, errors.New("dotenv destination directory changed while opening")
		}
		root = next
	}
	return root, nil
}

// Exists reports whether replacement requires authorization.
func (d *Destination) Exists() bool { return d.existing != nil }

// Close releases the pinned destination directory.
func (d *Destination) Close() error { return d.root.Close() }

// Write installs the complete file with owner-only permissions where supported.
func (d *Destination) Write(data []byte) error {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return errors.New("cannot allocate a staging filename")
	}
	tmp := ".bwsenv-" + hex.EncodeToString(random[:])
	file, err := d.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return errors.New("cannot stage dotenv output")
	}
	defer func() { _ = d.root.Remove(tmp) }()
	_, writeErr := file.Write(data)
	syncErr := file.Sync()
	closeErr := file.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		return errors.New("cannot write dotenv output")
	}
	if d.existing == nil {
		err = d.root.Link(tmp, d.name)
	} else {
		current, err := d.root.Lstat(d.name)
		if err != nil || !current.Mode().IsRegular() || !os.SameFile(d.existing, current) {
			return errors.New("dotenv destination changed before replacement")
		}
		return d.install(tmp)
	}
	if err != nil {
		return errors.New("cannot create dotenv destination without overwriting")
	}
	return nil
}

func (d *Destination) install(tmp string) error {
	if err := d.root.Rename(tmp, d.name); err != nil {
		return errors.New("cannot replace dotenv destination")
	}
	return nil
}
