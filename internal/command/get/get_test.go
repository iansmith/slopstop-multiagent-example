package get

import (
	"bytes"
	"errors"
	"testing"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func TestGetPrintsBareValue(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/db.json"

	// Store {"alpha":"1"}
	cfg := store.Config{
		Path:   dbPath,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
	}
	err := store.Update(cfg, func(m map[string]string) error {
		m["alpha"] = "1"
		return nil
	})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Run get
	stdout := new(bytes.Buffer)
	cfg.Stdout = stdout
	err = Run(cfg, []string{"alpha"})

	// Assert
	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}
	if got := stdout.String(); got != "1\n" {
		t.Errorf("Expected stdout to be %q, got %q", "1\n", got)
	}
}

func TestGetEmptyValue(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/db.json"

	cfg := store.Config{
		Path:   dbPath,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
	}
	err := store.Update(cfg, func(m map[string]string) error {
		m["k"] = ""
		return nil
	})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	stdout := new(bytes.Buffer)
	cfg.Stdout = stdout
	err = Run(cfg, []string{"k"})

	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}
	if got := stdout.String(); got != "\n" {
		t.Errorf("Expected stdout to be %q, got %q", "\n", got)
	}
}

func TestGetValueWithSpaces(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/db.json"

	cfg := store.Config{
		Path:   dbPath,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
	}
	err := store.Update(cfg, func(m map[string]string) error {
		m["k"] = "a b\tc"
		return nil
	})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	stdout := new(bytes.Buffer)
	cfg.Stdout = stdout
	err = Run(cfg, []string{"k"})

	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}
	if got := stdout.String(); got != "a b\tc\n" {
		t.Errorf("Expected stdout to be %q, got %q", "a b\tc\n", got)
	}
}

func TestGetMissingKey(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/db.json"

	// Create empty store
	cfg := store.Config{
		Path:   dbPath,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
	}
	err := store.Update(cfg, func(m map[string]string) error {
		return nil
	})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	stdout := new(bytes.Buffer)
	cfg.Stdout = stdout
	err = Run(cfg, []string{"nope"})

	if err == nil {
		t.Errorf("Expected non-nil error, got nil")
	}
	if errors.Is(err, store.ErrUsage) {
		t.Errorf("Expected error to NOT be ErrUsage, but it is")
	}
	if err != nil && err.Error() != "key not found: nope" {
		t.Errorf("Expected error message to be %q, got %q", "key not found: nope", err.Error())
	}
	if got := stdout.String(); got != "" {
		t.Errorf("Expected stdout to be empty, got %q", got)
	}
}

func TestGetArity(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/db.json"

	cfg := store.Config{
		Path:   dbPath,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
	}

	tests := [][]string{
		{},
		{"a", "b"},
	}

	for _, args := range tests {
		err := Run(cfg, args)
		if !errors.Is(err, store.ErrUsage) {
			t.Errorf("For args %v, expected ErrUsage, got %v", args, err)
		}
	}
}

func TestGetEmptyKeyRejected(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/db.json"

	cfg := store.Config{
		Path:   dbPath,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
	}

	err := Run(cfg, []string{""})

	if !errors.Is(err, store.ErrUsage) {
		t.Errorf("Expected ErrUsage, got %v", err)
	}
}
