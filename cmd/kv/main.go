package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	deletecmd "github.com/iansmith/slopstop-multiagent-example/internal/command/delete"
	"github.com/iansmith/slopstop-multiagent-example/internal/command/export"
	"github.com/iansmith/slopstop-multiagent-example/internal/command/get"
	"github.com/iansmith/slopstop-multiagent-example/internal/command/list"
	"github.com/iansmith/slopstop-multiagent-example/internal/command/set"
	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func main() {
	// Parse global flags before verb
	fs := flag.NewFlagSet("kv", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	filePath := fs.String("file", "", "path to store file")

	if err := fs.Parse(os.Args[1:]); err != nil {
		printUsage()
		os.Exit(2)
	}

	args := fs.Args()
	if len(args) == 0 {
		printUsage()
		os.Exit(2)
	}

	verb := args[0]
	verbArgs := args[1:]

	// Resolve store path
	storePath := resolvePath(*filePath, "")

	cfg := store.Config{
		Path:   storePath,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	var err error
	switch verb {
	case "set":
		err = set.Run(cfg, verbArgs)
	case "get":
		err = get.Run(cfg, verbArgs)
	case "delete":
		err = deletecmd.Run(cfg, verbArgs)
	case "list":
		err = list.Run(cfg, verbArgs)
	case "export":
		err = export.Run(cfg, verbArgs)
	default:
		printUsage()
		os.Exit(2)
	}

	// Map error to exit code
	if err == nil {
		os.Exit(0)
	}

	if errors.Is(err, store.ErrUsage) {
		_, _ = fmt.Fprintf(cfg.Stderr, "kv: %v\n", err)
		os.Exit(2)
	}

	_, _ = fmt.Fprintf(cfg.Stderr, "kv: %v\n", err)
	os.Exit(1)
}

func printUsage() {
	_, _ = fmt.Fprintf(os.Stderr, "usage: kv [--file <path>] <verb> [args...]\n")
}

func resolvePath(flagPath string, _ string) string {
	// Flag takes precedence
	if flagPath != "" {
		return makeAbsolute(flagPath)
	}

	// Environment variable
	envPath := os.Getenv("KV_STORE")
	if envPath != "" {
		return makeAbsolute(envPath)
	}

	// Default
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, "kv.json")
}

func makeAbsolute(p string) string {
	abs, _ := filepath.Abs(p)
	return abs
}
