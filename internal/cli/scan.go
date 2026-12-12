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
)

const (
	flagSubnet     = "subnet"
	flagOutputFile = "output-file"
)

type scanOptions struct {
	subnet         string
	outputFilePath string
}

func runScan(deps Deps, arguments []string) int {
	log := deps.Logger.With("cmd", "scan")
	options, err := buildScanOptions(arguments, deps.Config)
	if err != nil {
		log.Error("failed to build options", "error", err)
		return ExitUsageError
	}

	ctx, cancel := context.WithTimeout(context.Background(), deps.Config.ScanTimeout)
	defer cancel()

	sc := scanner.NewScanner(log, deps.Config.ScanWorkers, deps.Config.ScanPorts, deps.Config.ScanDialTimeout)

	results, err := sc.ScanSubnetParallel(ctx, options.subnet)
	if err != nil {
		log.Error("Scan failed", "error", err)
		return ExitError
	}

	if err = inventory.WriteScanJSON(options.outputFilePath, options.subnet, results); err != nil {
		log.Error("Error writing scan results", "error", err)
		return ExitError
	}

	log.Info("Wrote inventory", "path", options.outputFilePath, "hosts", len(results))
	printScanResults(results)
	return ExitOK
}

func buildScanOptions(arguments []string, cfg config.Config) (scanOptions, error) {
	options, err := parseScanArguments(arguments, cfg)
	if err != nil {
		return scanOptions{}, fmt.Errorf("parse arguments: %w", err)
	}

	err = validateScanOptions(options)
	if err != nil {
		return scanOptions{}, fmt.Errorf("validate arguments: %w", err)
	}
	outputFilePath := resolveScanOutputPath(cfg, options.outputFilePath)
	return scanOptions{
		subnet:         options.subnet,
		outputFilePath: outputFilePath,
	}, nil
}

func parseScanArguments(arguments []string, cfg config.Config) (scanOptions, error) {
	flagSet := flag.NewFlagSet(scanCommand, flag.ContinueOnError)
	flagSet.SetOutput(os.Stderr)

	var options scanOptions
	flagSet.StringVar(&options.subnet, flagSubnet, "", "subnet to scan")
	flagSet.StringVar(&options.outputFilePath, flagOutputFile, "", "JSON output path (default: "+cfg.ScanJSONPath()+")")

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

	if options.outputFilePath == "" {
		return nil
	}
	path := filepath.Clean(options.outputFilePath)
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
