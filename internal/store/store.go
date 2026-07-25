package store

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

var ErrUsage = errors.New("usage error")
var ErrNotImplemented = errors.New("command not implemented")

type Config struct {
	Path   string
	Stdout io.Writer
	Stderr io.Writer
}

func View(cfg Config) (map[string]string, error) {
	content, err := os.ReadFile(cfg.Path)
	if err != nil {
		// Missing file is not an error
		if os.IsNotExist(err) {
			return make(map[string]string), nil
		}
		return nil, err
	}

	// Zero-byte file is also not an error
	if len(content) == 0 {
		return make(map[string]string), nil
	}

	var m map[string]string
	if err := json.Unmarshal(content, &m); err != nil {
		return nil, errors.New("store file is corrupt: " + cfg.Path)
	}

	if m == nil {
		m = make(map[string]string)
	}

	return m, nil
}

func Update(cfg Config, fn func(map[string]string) error) error {
	// Acquire lock
	if err := lock(cfg.Path); err != nil {
		return err
	}
	defer unlock(cfg.Path)

	// Load current state
	m, err := View(cfg)
	if err != nil {
		return err
	}

	// Call closure to modify
	if err := fn(m); err != nil {
		return err
	}

	// Encode to JSON
	data := Marshal(m)

	// Write to temp file
	tmpFile, err := os.CreateTemp(filepath.Dir(cfg.Path), ".tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return err
	}
	tmpFile.Close()

	// Set permissions on temp file
	if err := os.Chmod(tmpPath, 0600); err != nil {
		os.Remove(tmpPath)
		return err
	}

	// Atomic rename
	if err := os.Rename(tmpPath, cfg.Path); err != nil {
		os.Remove(tmpPath)
		return err
	}

	return nil
}

func Marshal(m map[string]string) []byte {
	if m == nil {
		m = make(map[string]string)
	}

	// json.MarshalIndent handles sorting keys and formatting
	data, _ := json.MarshalIndent(m, "", "  ")
	data = append(data, '\n')
	return data
}
