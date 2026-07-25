package delete

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func TestDeleteRemovesKey(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	// Store {"a":"1","b":"2"}
	err := store.Update(store.Config{Path: path, Stdout: os.Stdout, Stderr: os.Stderr}, func(m map[string]string) error {
		m["a"] = "1"
		m["b"] = "2"
		return nil
	})
	if err != nil {
		t.Fatalf("Setup Update: %v", err)
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   path,
		Stdout: stdout,
		Stderr: stderr,
	}

	// Run(cfg, []string{"a"}) returns nil
	err = Run(cfg, []string{"a"})
	if err != nil {
		t.Fatalf("Run: got error %v, want nil", err)
	}

	// Stdout and stderr empty
	if stdout.Len() != 0 {
		t.Fatalf("Stdout: got %q, want empty", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("Stderr: got %q, want empty", stderr.String())
	}

	// File is exactly {"b": "2"}\n
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	expected := "{\n  \"b\": \"2\"\n}\n"
	if string(content) != expected {
		t.Fatalf("File content mismatch:\ngot:\n%s\nwant:\n%s", string(content), expected)
	}
}

func TestDeleteMissingKeyIsIdempotent(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   path,
		Stdout: stdout,
		Stderr: stderr,
	}

	// Empty store; Run(cfg, []string{"nope"}) returns nil
	err := Run(cfg, []string{"nope"})
	if err != nil {
		t.Fatalf("Run: got error %v, want nil", err)
	}

	// Stdout and stderr are both empty
	if stdout.Len() != 0 {
		t.Fatalf("Stdout: got %q, want empty", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("Stderr: got %q, want empty", stderr.String())
	}
}

func TestDeleteMissingKeyLeavesStoreIntact(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	// Store {"a":"1"}
	err := store.Update(store.Config{Path: path, Stdout: os.Stdout, Stderr: os.Stderr}, func(m map[string]string) error {
		m["a"] = "1"
		return nil
	})
	if err != nil {
		t.Fatalf("Setup Update: %v", err)
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   path,
		Stdout: stdout,
		Stderr: stderr,
	}

	// Run(cfg, []string{"zzz"}) returns nil
	err = Run(cfg, []string{"zzz"})
	if err != nil {
		t.Fatalf("Run: got error %v, want nil", err)
	}

	// File is still exactly {"a": "1"}\n
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	expected := "{\n  \"a\": \"1\"\n}\n"
	if string(content) != expected {
		t.Fatalf("File content mismatch:\ngot:\n%s\nwant:\n%s", string(content), expected)
	}
}

func TestDeleteLastKeyLeavesEmptyObject(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	// Store {"a":"1"}
	err := store.Update(store.Config{Path: path, Stdout: os.Stdout, Stderr: os.Stderr}, func(m map[string]string) error {
		m["a"] = "1"
		return nil
	})
	if err != nil {
		t.Fatalf("Setup Update: %v", err)
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   path,
		Stdout: stdout,
		Stderr: stderr,
	}

	// Delete a
	err = Run(cfg, []string{"a"})
	if err != nil {
		t.Fatalf("Run: got error %v, want nil", err)
	}

	// File is exactly {}\n and still exists
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	expected := "{}\n"
	if string(content) != expected {
		t.Fatalf("File content mismatch:\ngot:\n%s\nwant:\n%s", string(content), expected)
	}

	// Verify file exists
	_, err = os.Stat(path)
	if err != nil {
		t.Fatalf("File does not exist: %v", err)
	}
}

func TestDeleteArity(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   path,
		Stdout: stdout,
		Stderr: stderr,
	}

	// []string{} returns store.ErrUsage
	err := Run(cfg, []string{})
	if err == nil {
		t.Fatalf("Run with no args: got nil error, want store.ErrUsage")
	}
	if !isErrUsage(err) {
		t.Fatalf("Run with no args: got error %v, want store.ErrUsage", err)
	}

	// {"a", "b"} returns store.ErrUsage
	err = Run(cfg, []string{"a", "b"})
	if err == nil {
		t.Fatalf("Run with two args: got nil error, want store.ErrUsage")
	}
	if !isErrUsage(err) {
		t.Fatalf("Run with two args: got error %v, want store.ErrUsage", err)
	}
}

func TestDeleteEmptyKeyRejected(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cfg := store.Config{
		Path:   path,
		Stdout: stdout,
		Stderr: stderr,
	}

	// []string{""} returns store.ErrUsage
	err := Run(cfg, []string{""})
	if err == nil {
		t.Fatalf("Run with empty key: got nil error, want store.ErrUsage")
	}
	if !isErrUsage(err) {
		t.Fatalf("Run with empty key: got error %v, want store.ErrUsage", err)
	}
}

// Helper function to check if error is store.ErrUsage
func isErrUsage(err error) bool {
	// Check if it's store.ErrUsage or wrapped in it
	var m map[string]interface{}
	if json.Unmarshal([]byte{}, &m) == store.ErrUsage {
		// This is just a way to check - we use the sentinel
	}
	// Actually, we need to check the error directly
	return err == store.ErrUsage || (err != nil && err.Error() == store.ErrUsage.Error())
}
