package cli

import (
	"context"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"pacsctl/internal/scanner"
	"time"
)

const (
	flagSubnet = "subnet"
)

type scanOptions struct {
	subnet string
}

func runScan(arguments []string) int {
	options, err := parseScanArguments(arguments)
	if err != nil {
		return ExitUsageError
	}

	validateError := validateScanOptions(options)
	if validateError != nil {
		fmt.Fprintln(os.Stderr, validateError)
		return ExitUsageError
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	results, err := scanner.ScanSubnetWithContext(ctx, options.subnet)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitError
	}

	printScanResults(results)
	return ExitOK
}

func parseScanArguments(arguments []string) (scanOptions, error) {
	flagSet := flag.NewFlagSet(scanCommand, flag.ContinueOnError)
	flagSet.SetOutput(os.Stderr)

	var options scanOptions
	flagSet.StringVar(&options.subnet, flagSubnet, "", "subnet to scan")

	if err := flagSet.Parse(arguments); err != nil {
		return scanOptions{}, err
	}
	return options, nil
}

func validateScanOptions(options scanOptions) error {
	if options.subnet == "" {
		return fmt.Errorf("subnet flag is required")
	}
	if _, err := netip.ParsePrefix(options.subnet); err != nil {
		return fmt.Errorf("scan: invalid --subnet: %v", err)
	}
	return nil
}

func printScanResults(results []scanner.HostResult) {
	fmt.Printf("found %d hosts\n", len(results))
	for _, host := range results {
		fmt.Println(host.IP, host.Ports)
	}
}
