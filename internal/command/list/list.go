package list

import (
	"flag"
	"fmt"
	"sort"

	"github.com/iansmith/slopstop-multiagent-example/internal/store"
)

func Run(cfg store.Config, args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(cfg.Stderr)

	shortFlag := fs.Bool("v", false, "show values")
	longFlag := fs.Bool("values", false, "show values")

	if err := fs.Parse(args); err != nil {
		return store.ErrUsage
	}

	if fs.NArg() > 0 {
		return store.ErrUsage
	}

	data, err := store.View(cfg)
	if err != nil {
		return err
	}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	showValues := *shortFlag || *longFlag
	for _, k := range keys {
		var line string
		if showValues {
			line = fmt.Sprintf("%s\t%s\n", k, data[k])
		} else {
			line = fmt.Sprintf("%s\n", k)
		}
		if _, err := fmt.Fprint(cfg.Stdout, line); err != nil {
			return err
		}
	}

	return nil
}
