package cli

import (
	"fmt"
	"log/slog"
	"os"
	"pacsctl/internal/config"
)

// Exit-коды процесса.
const (
	ExitOK         = 0
	ExitError      = 1
	ExitUsageError = 2
)

type Deps struct {
	Logger *slog.Logger
	Config config.Config
}

func Run(arguments []string, deps Deps) int {
	if len(arguments) == 0 {
		PrintUsage(os.Stderr)
		return ExitUsageError
	}
	firstArgument := arguments[0]
	switch firstArgument {
	case "-h", "--help", "help":
		PrintUsage(os.Stdout)
	case "-v", "--version":
		fmt.Println("0.0")
	case discoverCommand:
		return runDiscover(deps, arguments[1:])
	default:
		_, _ = fmt.Fprintf(os.Stderr, "unknown argument '%s'\n", firstArgument)
		PrintUsage(os.Stderr)
		return ExitUsageError
	}
	return ExitOK
}
