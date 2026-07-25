package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestViewMissingFileIsEmpty(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "nonexistent.json")

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	m, err := View(cfg)
	if err != nil {
		t.Fatalf("View on nonexistent file: got error %v, want nil", err)
	}
	if m == nil {
		t.Fatalf("View on nonexistent file: got nil map, want non-nil")
	}
	if len(m) != 0 {
		t.Fatalf("View on nonexistent file: got map length %d, want 0", len(m))
	}
}

func TestZeroByteStoreIsEmptyNotCorrupt(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "empty.json")

	// Create zero-byte file
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create zero-byte file: %v", err)
	}
	_ = f.Close()

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	m, err := View(cfg)
	if err != nil {
		t.Fatalf("View on zero-byte file: got error %v, want nil", err)
	}
	if m == nil {
		t.Fatalf("View on zero-byte file: got nil map, want non-nil")
	}
	if len(m) != 0 {
		t.Fatalf("View on zero-byte file: got map length %d, want 0", len(m))
	}
}

func TestUpdateThenViewRoundTrip(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	// Update with one key
	err := Update(cfg, func(m map[string]string) error {
		m["a"] = "1"
		return nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	// View and check
	m, err := View(cfg)
	if err != nil {
		t.Fatalf("View after Update: %v", err)
	}
	if m["a"] != "1" {
		t.Fatalf("View after Update: got m[\"a\"]=%q, want \"1\"", m["a"])
	}
}

func TestUpdateFileMode(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	err := Update(cfg, func(m map[string]string) error {
		m["test"] = "value"
		return nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Fatalf("File mode: got %o, want 0600", perm)
	}
}

func TestCorruptStoreErrors(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "corrupt.json")

	// Write corrupt data
	err := os.WriteFile(path, []byte("not json"), 0644)
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	_, err = View(cfg)
	if err == nil {
		t.Fatalf("View on corrupt file: got nil error, want error")
	}

	errMsg := err.Error()
	if !contains(errMsg, "store file is corrupt") {
		t.Fatalf("Error message missing 'store file is corrupt': %v", err)
	}
	if !contains(errMsg, path) {
		t.Fatalf("Error message missing path: %v", err)
	}
	if starts(errMsg, "kv: ") {
		t.Fatalf("Error message should not start with 'kv: ': %v", err)
	}

	// Verify file unchanged
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile after error: %v", err)
	}
	if string(content) != "not json" {
		t.Fatalf("File was modified after error")
	}
}

func TestMarshalFormat(t *testing.T) {
	m := map[string]string{"b": "2", "a": "1"}
	result := Marshal(m)

	expected := "{\n  \"a\": \"1\",\n  \"b\": \"2\"\n}\n"
	if string(result) != expected {
		t.Fatalf("Marshal format mismatch:\ngot:\n%s\nwant:\n%s", string(result), expected)
	}
}

func TestMarshalEmpty(t *testing.T) {
	m := map[string]string{}
	result := Marshal(m)

	expected := "{}\n"
	if string(result) != expected {
		t.Fatalf("Marshal empty: got %q, want %q", string(result), expected)
	}
}

func TestMarshalNilMap(t *testing.T) {
	var m map[string]string
	result := Marshal(m)

	expected := "{}\n"
	if string(result) != expected {
		t.Fatalf("Marshal nil map: got %q, want %q", string(result), expected)
	}
}

func TestUpdateRollsBackOnClosureError(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	// First update: write initial data
	err := Update(cfg, func(m map[string]string) error {
		m["existing"] = "value"
		return nil
	})
	if err != nil {
		t.Fatalf("First Update: %v", err)
	}

	// Get the file content before rollback
	beforeContent, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile before: %v", err)
	}

	// Second update: fail within closure
	err = Update(cfg, func(m map[string]string) error {
		m["new"] = "data"
		return errors.New("simulated error")
	})
	if err == nil {
		t.Fatalf("Update with error in closure: got nil, want error")
	}

	// Verify file is unchanged
	afterContent, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile after: %v", err)
	}

	if string(beforeContent) != string(afterContent) {
		t.Fatalf("File was modified after closure error")
	}
}

func TestConcurrentUpdatesDoNotLoseWrites(t *testing.T) {
	tmpdir := t.TempDir()
	path := filepath.Join(tmpdir, "store.json")

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	var wg sync.WaitGroup
	const numGoroutines = 20

	// Launch 20 goroutines
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("k%d", idx)
			err := Update(cfg, func(m map[string]string) error {
				m[key] = fmt.Sprintf("v%d", idx)
				return nil
			})
			if err != nil {
				t.Errorf("Update %d: %v", idx, err)
			}
		}(i)
	}

	wg.Wait()

	// View final state
	m, err := View(cfg)
	if err != nil {
		t.Fatalf("Final View: %v", err)
	}

	// Check all 20 keys present
	if len(m) != numGoroutines {
		t.Fatalf("Concurrent updates: got %d keys, want %d", len(m), numGoroutines)
	}

	for i := 0; i < numGoroutines; i++ {
		key := fmt.Sprintf("k%d", i)
		if _, ok := m[key]; !ok {
			t.Errorf("Missing key: %s", key)
		}
	}
}

func TestErrUsageIsSentinel(t *testing.T) {
	wrapped := fmt.Errorf("x: %w", ErrUsage)
	if !errors.Is(wrapped, ErrUsage) {
		t.Fatalf("ErrUsage sentinel not recognized by errors.Is")
	}
}

func TestViewReadOnlyDirErrors(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root: permission checks do not apply")
	}

	dir, err := os.MkdirTemp("", "kv-readonly")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	defer func() {
		_ = os.Chmod(dir, 0700)
		_ = os.RemoveAll(dir)
	}()

	path := filepath.Join(dir, "kv.json")
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatalf("Chmod read-only: %v", err)
	}

	cfg := Config{
		Path:   path,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	m, err := View(cfg)
	if err == nil {
		t.Fatalf("View on read-only directory with missing store: got nil error and map %v, want an error", m)
	}
}

// Helper functions
func contains(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func starts(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}
