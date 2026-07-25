package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func buildKVBinary(t *testing.T, tmpDir string) string {
	binaryPath := filepath.Join(tmpDir, "kv")
	cmd := exec.Command("go", "build", "-o", binaryPath, ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to build kv binary: %v\n%s", err, output)
	}
	return binaryPath
}

func runKV(t *testing.T, binaryPath string, workDir string, env []string, args ...string) (int, string, string) {
	cmd := exec.Command(binaryPath, args...)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), env...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("Failed to run command: %v", err)
	}

	return exitCode, stdout.String(), stderr.String()
}

func TestEndToEndRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := buildKVBinary(t, tmpDir)
	workDir := t.TempDir()

	// kv set alpha 1 → exit 0, stdout empty
	exitCode, stdout, stderr := runKV(t, binaryPath, workDir, nil, "set", "alpha", "1")
	if exitCode != 0 {
		t.Fatalf("set alpha 1: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}
	if stdout != "" {
		t.Fatalf("set alpha 1: expected empty stdout, got %q", stdout)
	}

	// kv get alpha → exit 0, stdout exactly "1\n"
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "get", "alpha")
	if exitCode != 0 {
		t.Fatalf("get alpha: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}
	if stdout != "1\n" {
		t.Fatalf("get alpha: expected stdout %q, got %q", "1\n", stdout)
	}

	// kv set beta 2 → exit 0
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "set", "beta", "2")
	if exitCode != 0 {
		t.Fatalf("set beta 2: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}

	// kv list → stdout exactly "alpha\nbeta\n"
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "list")
	if exitCode != 0 {
		t.Fatalf("list: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}
	if stdout != "alpha\nbeta\n" {
		t.Fatalf("list: expected stdout %q, got %q", "alpha\nbeta\n", stdout)
	}

	// kv list -v → stdout exactly "alpha\t1\nbeta\t2\n"
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "list", "-v")
	if exitCode != 0 {
		t.Fatalf("list -v: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}
	if stdout != "alpha\t1\nbeta\t2\n" {
		t.Fatalf("list -v: expected stdout %q, got %q", "alpha\t1\nbeta\t2\n", stdout)
	}

	// kv export out.json → exit 0
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "export", "out.json")
	if exitCode != 0 {
		t.Fatalf("export out.json: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}

	// Check out.json contents
	outFile := filepath.Join(workDir, "out.json")
	content, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("Failed to read out.json: %v", err)
	}
	expectedJSON := "{\n  \"alpha\": \"1\",\n  \"beta\": \"2\"\n}\n"
	if string(content) != expectedJSON {
		t.Fatalf("export: expected JSON %q, got %q", expectedJSON, string(content))
	}

	// kv delete alpha → exit 0
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "delete", "alpha")
	if exitCode != 0 {
		t.Fatalf("delete alpha: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}

	// kv get alpha → exit 1
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "get", "alpha")
	if exitCode != 1 {
		t.Fatalf("get alpha (after delete): expected exit 1, got %d", exitCode)
	}

	// kv delete alpha again → exit 0 (idempotent)
	exitCode, stdout, stderr = runKV(t, binaryPath, workDir, nil, "delete", "alpha")
	if exitCode != 0 {
		t.Fatalf("delete alpha (idempotent): expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}
}

func TestEndToEndExitCodesAndErrorFormat(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := buildKVBinary(t, tmpDir)
	workDir := t.TempDir()

	// kv with no args → exit 2
	exitCode, _, _ := runKV(t, binaryPath, workDir, nil)
	if exitCode != 2 {
		t.Fatalf("kv (no args): expected exit 2, got %d", exitCode)
	}

	// kv bogus → exit 2
	exitCode, _, _ = runKV(t, binaryPath, workDir, nil, "bogus")
	if exitCode != 2 {
		t.Fatalf("kv bogus: expected exit 2, got %d", exitCode)
	}

	// kv set onlyonekey → exit 2 (incomplete verb args)
	exitCode, _, _ = runKV(t, binaryPath, workDir, nil, "set", "onlyonekey")
	if exitCode != 2 {
		t.Fatalf("kv set onlyonekey: expected exit 2, got %d", exitCode)
	}

	// kv get missing → exit 1 with stderr exactly "kv: key not found: missing\n"
	exitCode, _, stderr := runKV(t, binaryPath, workDir, nil, "get", "missing")
	if exitCode != 1 {
		t.Fatalf("kv get missing: expected exit 1, got %d", exitCode)
	}
	if stderr != "kv: key not found: missing\n" {
		t.Fatalf("kv get missing: expected stderr %q, got %q", "kv: key not found: missing\n", stderr)
	}
}

func TestEndToEndPathPrecedence(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := buildKVBinary(t, tmpDir)
	workDir := t.TempDir()

	// env KV_STORE=<tmp>/env.json, argv kv set x 1
	// → writes <tmp>/env.json; no kv.json exists in working directory
	envStoreFile := filepath.Join(tmpDir, "env.json")
	env1 := []string{"KV_STORE=" + envStoreFile}
	exitCode, _, stderr := runKV(t, binaryPath, workDir, env1, "set", "x", "1")
	if exitCode != 0 {
		t.Fatalf("set x 1 with KV_STORE: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}

	// Check that env.json exists at the env path
	if _, err := os.Stat(envStoreFile); err != nil {
		t.Fatalf("Expected env.json at %q, but it doesn't exist: %v", envStoreFile, err)
	}

	// Check that kv.json doesn't exist in working directory
	workDirStore := filepath.Join(workDir, "kv.json")
	if _, err := os.Stat(workDirStore); err == nil {
		t.Fatalf("Unexpected kv.json in working directory at %q", workDirStore)
	}

	// env KV_STORE=<tmp>/env.json, argv kv --file <tmp>/flag.json set y 2
	// → writes <tmp>/flag.json; <tmp>/env.json is unchanged
	flagFile := filepath.Join(tmpDir, "flag.json")
	env2 := []string{"KV_STORE=" + envStoreFile}

	// Read current env.json to verify it doesn't change
	envBefore, err := os.ReadFile(envStoreFile)
	if err != nil {
		t.Fatalf("Failed to read env.json before flag test: %v", err)
	}

	exitCode, _, stderr = runKV(t, binaryPath, workDir, env2, "--file", flagFile, "set", "y", "2")
	if exitCode != 0 {
		t.Fatalf("set y 2 with --file: expected exit 0, got %d (stderr: %s)", exitCode, stderr)
	}

	// Check that flag.json exists
	if _, err := os.Stat(flagFile); err != nil {
		t.Fatalf("Expected flag.json at %q, but it doesn't exist: %v", flagFile, err)
	}

	// Check that env.json is unchanged
	envAfter, err := os.ReadFile(envStoreFile)
	if err != nil {
		t.Fatalf("Failed to read env.json after flag test: %v", err)
	}
	if !bytes.Equal(envBefore, envAfter) {
		t.Fatalf("env.json was modified when --file flag should have taken precedence")
	}
}
