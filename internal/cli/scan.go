package cli

import "fmt"

func runScan(arguments []string) int {
	fmt.Printf("%v started\n", scanCommand)
	return ExitOK
}
