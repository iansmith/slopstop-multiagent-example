package export

import (
	"os"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func Run(cfg store.Config, args []string) error {
	if len(args) != 1 {
		return store.ErrUsage
	}

	destPath := args[0]

	// Read store with locking
	m, err := store.View(cfg)
	if err != nil {
		return err
	}

	// Get canonical JSON bytes
	data := store.Marshal(m)

	// Open file with proper flags to truncate existing or create new
	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}

	// Write data
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}

	// Close before chmod to ensure data is flushed
	if err := f.Close(); err != nil {
		return err
	}

	// Ensure permissions are exactly 0600 (important for existing files)
	if err := os.Chmod(destPath, 0600); err != nil {
		return err
	}

	return nil
}
