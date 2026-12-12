package main

import (
	"fmt"
	"log/slog"
	"os"
	"pacsctl/internal/cli"
	"pacsctl/internal/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(cli.ExitError)
	}

	deps := cli.Deps{
		Logger: logger,
		Config: cfg,
	}
	logger.Info("starting pacsctl")
	os.Exit(cli.Run(os.Args[1:], deps))
}
