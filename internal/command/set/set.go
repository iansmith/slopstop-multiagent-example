package set

import (
	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func Run(cfg store.Config, args []string) error {
	if len(args) != 2 {
		return store.ErrUsage
	}

	key := args[0]
	if key == "" {
		return store.ErrUsage
	}

	value := args[1]

	return store.Update(cfg, func(m map[string]string) error {
		m[key] = value
		return nil
	})
}
