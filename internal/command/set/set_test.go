package set

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func TestSetStoresPair(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := store.Config{
		Path:   path,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	err := Run(cfg, []string{"alpha", "1"})
	if err != nil {
		t.Fatalf("Run returned error: %v, want nil", err)
	}

	content, err := readFile(path)
	if err != nil {
		t.Fatalf("Failed to read store file: %v", err)
	}

	expected := "{\n  \"alpha\": \"1\"\n}\n"
	if content != expected {
		t.Fatalf("Store file content mismatch:\ngot:\n%q\nwant:\n%q", content, expected)
	}

	if cfg.Stdout.(*bytes.Buffer).Len() != 0 {
		t.Fatalf("Stdout should be empty, got: %q", cfg.Stdout.(*bytes.Buffer).String())
	}

	if cfg.Stderr.(*bytes.Buffer).Len() != 0 {
		t.Fatalf("Stderr should be empty, got: %q", cfg.Stderr.(*bytes.Buffer).String())
	}
}

func TestSetOverwrites(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := store.Config{
		Path:   path,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Set alpha to 1
	err := Run(cfg, []string{"alpha", "1"})
	if err != nil {
		t.Fatalf("First Run returned error: %v, want nil", err)
	}

	// Overwrite alpha to 2
	cfg.Stdout = &bytes.Buffer{}
	cfg.Stderr = &bytes.Buffer{}
	err = Run(cfg, []string{"alpha", "2"})
	if err != nil {
		t.Fatalf("Second Run returned error: %v, want nil", err)
	}

	content, err := readFile(path)
	if err != nil {
		t.Fatalf("Failed to read store file: %v", err)
	}

	expected := "{\n  \"alpha\": \"2\"\n}\n"
	if content != expected {
		t.Fatalf("Store file content mismatch:\ngot:\n%q\nwant:\n%q", content, expected)
	}
}

func TestSetPreservesOtherKeys(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := store.Config{
		Path:   path,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Set a to 1
	err := Run(cfg, []string{"a", "1"})
	if err != nil {
		t.Fatalf("First Run returned error: %v, want nil", err)
	}

	// Set b to 2
	cfg.Stdout = &bytes.Buffer{}
	cfg.Stderr = &bytes.Buffer{}
	err = Run(cfg, []string{"b", "2"})
	if err != nil {
		t.Fatalf("Second Run returned error: %v, want nil", err)
	}

	content, err := readFile(path)
	if err != nil {
		t.Fatalf("Failed to read store file: %v", err)
	}

	expected := "{\n  \"a\": \"1\",\n  \"b\": \"2\"\n}\n"
	if content != expected {
		t.Fatalf("Store file content mismatch:\ngot:\n%q\nwant:\n%q", content, expected)
	}
}

func TestSetEmptyValueAllowed(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := store.Config{
		Path:   path,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	err := Run(cfg, []string{"k", ""})
	if err != nil {
		t.Fatalf("Run returned error: %v, want nil", err)
	}

	content, err := readFile(path)
	if err != nil {
		t.Fatalf("Failed to read store file: %v", err)
	}

	expected := "{\n  \"k\": \"\"\n}\n"
	if content != expected {
		t.Fatalf("Store file content mismatch:\ngot:\n%q\nwant:\n%q", content, expected)
	}
}

func TestSetEmptyKeyRejected(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := store.Config{
		Path:   path,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	err := Run(cfg, []string{"", "v"})
	if err == nil {
		t.Fatalf("Run returned nil, want error")
	}

	if !errors.Is(err, store.ErrUsage) {
		t.Fatalf("Run returned error %v, want store.ErrUsage", err)
	}

	// Verify no store file was created
	if fileExists(path) {
		t.Fatalf("Store file should not be created for empty key")
	}
}

func TestSetArity(t *testing.T) {
	tests := [][]string{
		{},              // No arguments
		{"k"},           // One argument
		{"a", "b", "c"}, // Three arguments
	}

	for _, args := range tests {
		tmpdir := t.TempDir()
		path := filepath.Join(tmpdir, "store.json")

		cfg := store.Config{
			Path:   path,
			Stdout: &bytes.Buffer{},
			Stderr: &bytes.Buffer{},
		}

		err := Run(cfg, args)
		if err == nil {
			t.Fatalf("Run with args %v returned nil, want error", args)
		}

		if !errors.Is(err, store.ErrUsage) {
			t.Fatalf("Run with args %v returned error %v, want store.ErrUsage", args, err)
		}
	}
}

func readFile(path string) (string, error) {
	content, err := store.View(store.Config{Path: path})
	if err != nil {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return string(store.Marshal(content)), nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
