package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePathDefault(t *testing.T) {
	oldEnv := os.Getenv("KV_STORE")
	defer func() {
		if oldEnv != "" {
			_ = os.Setenv("KV_STORE", oldEnv)
		} else {
			_ = os.Unsetenv("KV_STORE")
		}
	}()

	_ = os.Unsetenv("KV_STORE")

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}

	result := resolvePath("", "")
	expected := filepath.Join(cwd, "kv.json")

	if !filepath.IsAbs(result) {
		t.Fatalf("Resolved path is not absolute: %s", result)
	}

	if result != expected {
		t.Fatalf("resolvePath default: got %q, want %q", result, expected)
	}
}

func TestResolvePathEnv(t *testing.T) {
	oldEnv := os.Getenv("KV_STORE")
	defer func() {
		if oldEnv != "" {
			_ = os.Setenv("KV_STORE", oldEnv)
		} else {
			_ = os.Unsetenv("KV_STORE")
		}
	}()

	_ = os.Setenv("KV_STORE", "/tmp/env.json")

	result := resolvePath("", "")
	expected := "/tmp/env.json"

	if result != expected {
		t.Fatalf("resolvePath with env: got %q, want %q", result, expected)
	}
}

func TestResolvePathFlagBeatsEnv(t *testing.T) {
	oldEnv := os.Getenv("KV_STORE")
	defer func() {
		if oldEnv != "" {
			_ = os.Setenv("KV_STORE", oldEnv)
		} else {
			_ = os.Unsetenv("KV_STORE")
		}
	}()

	_ = os.Setenv("KV_STORE", "/tmp/env.json")

	result := resolvePath("/tmp/flag.json", "")
	expected := "/tmp/flag.json"

	if result != expected {
		t.Fatalf("resolvePath flag beats env: got %q, want %q", result, expected)
	}
}

func TestResolvePathEmptyEnvIgnored(t *testing.T) {
	oldEnv := os.Getenv("KV_STORE")
	defer func() {
		if oldEnv != "" {
			_ = os.Setenv("KV_STORE", oldEnv)
		} else {
			_ = os.Unsetenv("KV_STORE")
		}
	}()

	_ = os.Setenv("KV_STORE", "")

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}

	result := resolvePath("", "")
	expected := filepath.Join(cwd, "kv.json")

	if result != expected {
		t.Fatalf("resolvePath empty env: got %q, want %q", result, expected)
	}
}

func TestResolvePathRelativeMadeAbsolute(t *testing.T) {
	oldEnv := os.Getenv("KV_STORE")
	defer func() {
		if oldEnv != "" {
			_ = os.Setenv("KV_STORE", oldEnv)
		} else {
			_ = os.Unsetenv("KV_STORE")
		}
	}()

	_ = os.Setenv("KV_STORE", "sub/env.json")

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}

	result := resolvePath("", "")
	expected := filepath.Join(cwd, "sub", "env.json")

	if !filepath.IsAbs(result) {
		t.Fatalf("Resolved path is not absolute: %s", result)
	}

	if result != expected {
		t.Fatalf("resolvePath relative made absolute: got %q, want %q", result, expected)
	}
}
