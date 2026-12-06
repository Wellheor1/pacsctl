package cli

import (
	"context"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"pacsctl/internal/config"
	"pacsctl/internal/inventory"
	"pacsctl/internal/scanner"
	"path/filepath"
	"time"
)

const (
	flagSubnet     = "subnet"
	flagOutputFile = "output-file"
)

type scanOptions struct {
	subnet     string
	outputFile string
}

func runScan(arguments []string) int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitError
	}

	options, err := parseScanArguments(arguments, cfg)
	if err != nil {
		return ExitUsageError
	}

	err = validateScanOptions(options)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitUsageError
	}
	outputFilePath := resolveScanOutputPath(cfg, options.outputFile)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	results, err := scanner.ScanSubnetParallel(ctx, options.subnet)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitError
	}

	if err = inventory.WriteScanJSON(outputFilePath, options.subnet, results); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ExitError
	}

	fmt.Fprintf(os.Stderr, "wrote %s (%d hosts)\n", outputFilePath, len(results))
	printScanResults(results)
	return ExitOK
}

func parseScanArguments(arguments []string, cfg config.Config) (scanOptions, error) {
	flagSet := flag.NewFlagSet(scanCommand, flag.ContinueOnError)
	flagSet.SetOutput(os.Stderr)

	var options scanOptions
	flagSet.StringVar(&options.subnet, flagSubnet, "", "subnet to scan")
	flagSet.StringVar(&options.outputFile, flagOutputFile, "", "JSON output path (default: "+cfg.ScanJSONPath()+")")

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
		return fmt.Errorf("scan: invalid --subnet: %w", err)
	}

	if options.outputFile == "" {
		return nil
	}
	path := filepath.Clean(options.outputFile)
	if filepath.Ext(path) != ".json" {
		return fmt.Errorf("scan: --output-file must be a .json file")
	}
	if filepath.Base(path) == "." {
		return fmt.Errorf("scan: --output-file must be a file path")
	}

	dir := filepath.Dir(path)
	if dir != "." {
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("scan: output-file directory: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("scan: output-file directory is not a directory")
		}
	}
	return nil
}

func printScanResults(results []scanner.HostResult) {
	fmt.Printf("found %d hosts\n", len(results))
	for _, host := range results {
		fmt.Printf("Host: %v, Open ports: %v\n", host.IP, host.Ports)
	}
}
