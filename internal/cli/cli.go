package cli

import (
	"fmt"
	"os"
)

// Exit-коды процесса.
const (
	ExitOK         = 0
	ExitError      = 1
	ExitUsageError = 2
)

func Run(arguments []string) int {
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
	case scanCommand:
		return runScan(arguments[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown argument '%s'\n", firstArgument)
		PrintUsage(os.Stderr)
		return ExitUsageError
	}
	return ExitOK
}
