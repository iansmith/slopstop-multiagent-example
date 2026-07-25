package list

import (
	"bytes"
	"testing"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func TestListKeysSorted(t *testing.T) {
	tempDir := t.TempDir()
	storePath := tempDir + "/store.json"

	// Create store with out-of-order keys
	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	err := store.Update(cfg, func(m map[string]string) error {
		m["c"] = "3"
		m["a"] = "1"
		m["b"] = "2"
		return nil
	})
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg.Stdout = stdout
	cfg.Stderr = stderr

	result := Run(cfg, []string{})

	if result != nil {
		t.Errorf("Expected nil, got %v", result)
	}
	if stdout.String() != "a\nb\nc\n" {
		t.Errorf("Expected 'a\\nb\\nc\\n', got %q", stdout.String())
	}
}

func TestListValuesShortFlag(t *testing.T) {
	tempDir := t.TempDir()
	storePath := tempDir + "/store.json"

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	err := store.Update(cfg, func(m map[string]string) error {
		m["c"] = "3"
		m["a"] = "1"
		m["b"] = "2"
		return nil
	})
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg.Stdout = stdout
	cfg.Stderr = stderr

	result := Run(cfg, []string{"-v"})

	if result != nil {
		t.Errorf("Expected nil, got %v", result)
	}
	if stdout.String() != "a\t1\nb\t2\nc\t3\n" {
		t.Errorf("Expected 'a\\t1\\nb\\t2\\nc\\t3\\n', got %q", stdout.String())
	}
}

func TestListValuesLongFlag(t *testing.T) {
	tempDir := t.TempDir()
	storePath := tempDir + "/store.json"

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	err := store.Update(cfg, func(m map[string]string) error {
		m["c"] = "3"
		m["a"] = "1"
		m["b"] = "2"
		return nil
	})
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg.Stdout = stdout
	cfg.Stderr = stderr

	result := Run(cfg, []string{"--values"})

	if result != nil {
		t.Errorf("Expected nil, got %v", result)
	}
	if stdout.String() != "a\t1\nb\t2\nc\t3\n" {
		t.Errorf("Expected 'a\\t1\\nb\\t2\\nc\\t3\\n', got %q", stdout.String())
	}
}

func TestListEmptyStore(t *testing.T) {
	tempDir := t.TempDir()
	storePath := tempDir + "/store.json"

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   storePath,
		Stdout: stdout,
		Stderr: stderr,
	}

	result := Run(cfg, []string{})

	if result != nil {
		t.Errorf("Expected nil, got %v", result)
	}
	if stdout.String() != "" {
		t.Errorf("Expected empty string, got %q", stdout.String())
	}
}

func TestListRejectsPositionalArg(t *testing.T) {
	tempDir := t.TempDir()
	storePath := tempDir + "/store.json"

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   storePath,
		Stdout: stdout,
		Stderr: stderr,
	}

	result := Run(cfg, []string{"extra"})

	if result != store.ErrUsage {
		t.Errorf("Expected ErrUsage, got %v", result)
	}
	if stdout.String() != "" {
		t.Errorf("Expected empty stdout, got %q", stdout.String())
	}
}

func TestListRejectsUnknownFlag(t *testing.T) {
	tempDir := t.TempDir()
	storePath := tempDir + "/store.json"

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   storePath,
		Stdout: stdout,
		Stderr: stderr,
	}

	result := Run(cfg, []string{"-x"})

	if result != store.ErrUsage {
		t.Errorf("Expected ErrUsage, got %v", result)
	}
	if stdout.String() != "" {
		t.Errorf("Expected empty stdout, got %q", stdout.String())
	}
}
