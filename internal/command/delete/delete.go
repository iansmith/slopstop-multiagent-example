package delete

import (
	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func Run(cfg store.Config, args []string) error {
	// Check argument count - must be exactly 1
	if len(args) != 1 {
		return store.ErrUsage
	}

	// Check if key is empty
	if args[0] == "" {
		return store.ErrUsage
	}

	key := args[0]

	// Use store.Update to delete the key
	err := store.Update(cfg, func(m map[string]string) error {
		// Delete the key if it exists (idempotent - no error if missing)
		delete(m, key)
		return nil
	})

	return err
}
