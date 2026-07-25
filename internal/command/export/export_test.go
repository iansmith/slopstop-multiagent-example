package export

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func TestExportWritesCanonicalBytes(t *testing.T) {
	// Setup: create a store with unsorted keys
	storeDir := t.TempDir()
	storePath := storeDir + "/store.json"
	outPath := storeDir + "/out.json"

	// Write initial store content
	err := os.WriteFile(storePath, []byte(`{"b":"2","a":"1"}`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Run export
	err = Run(cfg, []string{outPath})
	if err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	// Check destination content
	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	expected := "{\n  \"a\": \"1\",\n  \"b\": \"2\"\n}\n"
	if string(content) != expected {
		t.Errorf("content mismatch\nexpected:\n%q\ngot:\n%q", expected, string(content))
	}

	// Check stdout is empty
	if cfg.Stdout.(*bytes.Buffer).Len() != 0 {
		t.Errorf("stdout is not empty: %s", cfg.Stdout.(*bytes.Buffer).String())
	}
}

func TestExportOverwritesExisting(t *testing.T) {
	storeDir := t.TempDir()
	storePath := storeDir + "/store.json"
	outPath := storeDir + "/out.json"

	// Write initial store
	err := os.WriteFile(storePath, []byte(`{"b":"2","a":"1"}`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	// Pre-create destination with garbage at mode 0666
	err = os.WriteFile(outPath, []byte("garbage"), 0666)
	if err != nil {
		t.Fatal(err)
	}

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Run export
	err = Run(cfg, []string{outPath})
	if err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	// Check destination content
	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	expected := "{\n  \"a\": \"1\",\n  \"b\": \"2\"\n}\n"
	if string(content) != expected {
		t.Errorf("content mismatch\nexpected:\n%q\ngot:\n%q", expected, string(content))
	}

	// Check mode is exactly 0600
	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("file mode is %o, expected 0600", perm)
	}
}

func TestExportEmptyStore(t *testing.T) {
	storeDir := t.TempDir()
	storePath := storeDir + "/store.json"
	outPath := storeDir + "/out.json"

	// Don't create store file (missing store exports as empty)

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Run export
	err := Run(cfg, []string{outPath})
	if err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	// Check destination is exactly {}
	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	expected := "{}\n"
	if string(content) != expected {
		t.Errorf("content mismatch\nexpected:\n%q\ngot:\n%q", expected, string(content))
	}
}

func TestExportModeOnFreshPath(t *testing.T) {
	storeDir := t.TempDir()
	storePath := storeDir + "/store.json"
	outPath := storeDir + "/out.json"

	// Write initial store
	err := os.WriteFile(storePath, []byte(`{"b":"2","a":"1"}`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Run export to a fresh path
	err = Run(cfg, []string{outPath})
	if err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	// Check mode is exactly 0600
	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("file mode is %o, expected 0600", perm)
	}
}

func TestExportMissingParentDir(t *testing.T) {
	storeDir := t.TempDir()
	storePath := storeDir + "/store.json"
	outPath := storeDir + "/nope/out.json"

	// Write initial store
	err := os.WriteFile(storePath, []byte(`{"b":"2","a":"1"}`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Run export with missing parent directory
	err = Run(cfg, []string{outPath})
	if err == nil {
		t.Fatal("Run() should return error for missing parent directory")
	}

	// Check that error is NOT ErrUsage
	if errors.Is(err, store.ErrUsage) {
		t.Errorf("error should not be ErrUsage")
	}

	// Check that parent directory was not created
	if _, err := os.Stat(storeDir + "/nope"); err == nil {
		t.Errorf("parent directory should not have been created")
	}
}

func TestExportArity(t *testing.T) {
	storeDir := t.TempDir()
	storePath := storeDir + "/store.json"

	// Write initial store
	err := os.WriteFile(storePath, []byte(`{"b":"2","a":"1"}`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	cfg := store.Config{
		Path:   storePath,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}

	// Test with no arguments
	err = Run(cfg, []string{})
	if !errors.Is(err, store.ErrUsage) {
		t.Errorf("empty args should return ErrUsage, got: %v", err)
	}

	// Test with two arguments
	err = Run(cfg, []string{"a", "b"})
	if !errors.Is(err, store.ErrUsage) {
		t.Errorf("two args should return ErrUsage, got: %v", err)
	}
}
