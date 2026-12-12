package cli

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"pacsctl/internal/config"
	"pacsctl/internal/inventory"
	"pacsctl/internal/scanner"
	"path/filepath"
)

const (
	discoverFlagSubnet     = "subnet"
	discoverFlagOutputFile = "output-file"
)

type discoverOptions struct {
	subnet         string
	outputFilePath string
}

func runDiscover(deps Deps, arguments []string) int {
	log := deps.Logger.With("cmd", "discover")
	options, err := buildDiscoverOptions(arguments, deps.Config)
	if err != nil {
		log.Error("failed to build options", "error", err)
		return ExitUsageError
	}

	hosts, err := scanSubnet(log, deps.Config, options)
	if err != nil {
		log.Error("Scan failed", "error", err)
		return ExitError
	}
	// dicomServers, err := dicom.Filter(log, deps, hosts)
	// pacsServers, err := pacs.Identify(log, deps, dicomHosts)
	// for pacs range pacsServers {
	//     pacsData = pacs.collect()
	//     Здесь у кажого пакса (Orthanc и прочие) вызываются методы, которые собирают всю инфу о нем
	//}

	if err = inventory.WriteScanJSON(options.outputFilePath, options.subnet, hosts); err != nil {
		log.Error("Error writing scan results", "error", err)
		return ExitError
	}

	log.Info("Wrote inventory", "path", options.outputFilePath, "hosts", len(hosts))
	printDiscoverResults(hosts)
	return ExitOK
}

func buildDiscoverOptions(arguments []string, cfg config.Config) (discoverOptions, error) {
	options, err := parseDiscoverArguments(arguments, cfg)
	if err != nil {
		return discoverOptions{}, fmt.Errorf("parse arguments: %w", err)
	}

	err = validateDiscoverOptions(options)
	if err != nil {
		return discoverOptions{}, fmt.Errorf("validate arguments: %w", err)
	}
	outputFilePath := resolveScanOutputPath(cfg, options.outputFilePath)
	return discoverOptions{
		subnet:         options.subnet,
		outputFilePath: outputFilePath,
	}, nil
}

func parseDiscoverArguments(arguments []string, cfg config.Config) (discoverOptions, error) {
	flagSet := flag.NewFlagSet(discoverCommand, flag.ContinueOnError)
	flagSet.SetOutput(os.Stderr)

	var options discoverOptions
	flagSet.StringVar(&options.subnet, discoverFlagSubnet, "", "subnet to scan")
	flagSet.StringVar(&options.outputFilePath, discoverFlagOutputFile, "", "JSON output path (default: "+cfg.ScanJSONPath()+")")

	if err := flagSet.Parse(arguments); err != nil {
		return discoverOptions{}, err
	}
	return options, nil
}

func validateDiscoverOptions(options discoverOptions) error {
	if options.subnet == "" {
		return fmt.Errorf("subnet flag is required")
	}
	if _, err := netip.ParsePrefix(options.subnet); err != nil {
		return fmt.Errorf("discvoer: invalid --subnet: %w", err)
	}

	if options.outputFilePath == "" {
		return nil
	}
	path := filepath.Clean(options.outputFilePath)
	if filepath.Ext(path) != ".json" {
		return fmt.Errorf("discover: --output-file must be a .json file")
	}
	if filepath.Base(path) == "." {
		return fmt.Errorf("discover: --output-file must be a file path")
	}

	dir := filepath.Dir(path)
	if dir != "." {
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("discover: output-file directory: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("discover: output-file directory is not a directory")
		}
	}
	return nil
}

func scanSubnet(logger *slog.Logger, cfg config.Config, options discoverOptions) ([]scanner.HostResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ScanTimeout)
	defer cancel()

	sc := scanner.NewScanner(logger, cfg.ScanWorkers, cfg.ScanPorts, cfg.ScanDialTimeout)

	results, err := sc.ScanSubnetParallel(ctx, options.subnet)
	if err != nil {
		return results, err
	}
	return results, nil
}

func printDiscoverResults(results []scanner.HostResult) {
	fmt.Printf("found %d hosts\n", len(results))
	for _, host := range results {
		fmt.Printf("Host: %v, Open ports: %v\n", host.IP, host.Ports)
	}
}
