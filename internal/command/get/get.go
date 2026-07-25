package get

import (
	"errors"
	"fmt"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func Run(cfg store.Config, args []string) error {
	if len(args) != 1 {
		return store.ErrUsage
	}

	key := args[0]
	if key == "" {
		return store.ErrUsage
	}

	data, err := store.View(cfg)
	if err != nil {
		return err
	}

	value, exists := data[key]
	if !exists {
		return errors.New("key not found: " + key)
	}

	_, err = fmt.Fprint(cfg.Stdout, value+"\n")
	return err
}
