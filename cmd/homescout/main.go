package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"homescout/pkg/analysis"
	"homescout/pkg/config"
	"homescout/pkg/output"
	"homescout/pkg/scanner"
	"homescout/pkg/speedtest"
)

type ScanOutput struct {
	Timestamp time.Time        `json:"timestamp"`
	Network   string           `json:"network"`
	Devices   []scanner.Device `json:"devices"`
}

type SpeedtestOutput struct {
	Timestamp time.Time        `json:"timestamp"`
	Result    speedtest.Result `json:"result"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "export" {
		return runExport(args[1:])
	}
	return runScan(args)
}

func runScan(args []string) error {
	defaultCfg := config.Default()
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	configPath := flags.String("config", "", "path to YAML config file")
	outputDir := flags.String("output-dir", defaultCfg.OutputDir, "output directory")
	subnet := flags.String("subnet", defaultCfg.Subnet, "subnet CIDR to scan")
	iface := flags.String("interface", defaultCfg.Interface, "network interface name")
	pingConcurrency := flags.Int("ping-concurrency", defaultCfg.PingConcurrency, "ping sweep concurrency")
	pingTimeout := flags.Int("ping-timeout", defaultCfg.PingTimeoutSeconds, "ping timeout in seconds")
	lookupVendors := flags.Bool("lookup-vendors", defaultCfg.LookupVendors, "lookup MAC vendors")
	retentionDays := flags.Int("retention-days", defaultCfg.RetentionDays, "days to keep history")
	speedRetention := flags.Int("speedtest-retention-days", defaultCfg.SpeedtestRetentionDays, "days to keep speedtests")
	speedtestEvery := flags.Int("speedtest-every-n-scans", defaultCfg.SpeedtestEveryNScans, "run speedtest every N scans")
	knownDevices := flags.String("known-devices-path", defaultCfg.KnownDevicesPath, "path to known devices file")
	withSpeedtest := flags.Bool("with-speedtest", false, "run speedtest after scan")
	speedtestFlag := flags.Bool("speedtest", false, "run speedtest after scan (deprecated)")
	if err := flags.Parse(args); err != nil {
		return err
	}

	setFlags := map[string]bool{}
	flags.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if setFlags["output-dir"] {
		cfg.OutputDir = *outputDir
	}
	if setFlags["subnet"] {
		cfg.Subnet = *subnet
	}
	if setFlags["interface"] {
		cfg.Interface = *iface
	}
	if setFlags["ping-concurrency"] {
		cfg.PingConcurrency = *pingConcurrency
	}
	if setFlags["ping-timeout"] {
		cfg.PingTimeoutSeconds = *pingTimeout
	}
	if setFlags["lookup-vendors"] {
		cfg.LookupVendors = *lookupVendors
	}
	if setFlags["retention-days"] {
		cfg.RetentionDays = *retentionDays
	}
	if setFlags["speedtest-retention-days"] {
		cfg.SpeedtestRetentionDays = *speedRetention
	}
	if setFlags["speedtest-every-n-scans"] {
		cfg.SpeedtestEveryNScans = *speedtestEvery
	}
	if setFlags["known-devices-path"] {
		cfg.KnownDevicesPath = *knownDevices
	}

	forceSpeedtest := cfg.RunSpeedtest
	if setFlags["with-speedtest"] {
		forceSpeedtest = *withSpeedtest
	}
	if setFlags["speedtest"] {
		forceSpeedtest = *speedtestFlag
	}

	ctx := context.Background()
	scannerClient := scanner.New(scanner.Config{
		Interface:       cfg.Interface,
		Subnet:          cfg.Subnet,
		PingConcurrency: cfg.PingConcurrency,
		PingTimeout:     time.Duration(cfg.PingTimeoutSeconds) * time.Second,
		LookupVendors:   cfg.LookupVendors,
	})

	result, err := scannerClient.Scan(ctx)
	if err != nil {
		if errors.Is(err, scanner.ErrNoNetwork) {
			log.Printf("no network interface detected: %v", err)
			return nil
		}
		return fmt.Errorf("scan failed: %w", err)
	}
	knownDevices, err := scanner.LoadKnownDevices(cfg.KnownDevicesPath)
	if err != nil {
		log.Printf("known devices load failed: %v", err)
	} else {
		result.Devices = scanner.ApplyKnownDevices(result.Devices, knownDevices)
	}

	writer, err := output.NewWriter(output.Config{
		OutputDir:              cfg.OutputDir,
		HistoryRetentionDays:   cfg.RetentionDays,
		SpeedtestRetentionDays: cfg.SpeedtestRetentionDays,
	})
	if err != nil {
		return fmt.Errorf("output init failed: %w", err)
	}

	scanOutput := ScanOutput{
		Timestamp: result.ScannedAt,
		Network:   result.Network,
		Devices:   result.Devices,
	}

	if err := writer.WriteCurrent(ctx, scanOutput); err != nil {
		return fmt.Errorf("write current failed: %w", err)
	}
	if err := writer.AppendHistory(ctx, scanOutput, scanOutput.Timestamp); err != nil {
		return fmt.Errorf("append history failed: %w", err)
	}

	shouldRunSpeedtest := forceSpeedtest
	if !shouldRunSpeedtest && cfg.SpeedtestEveryNScans > 0 {
		count, err := output.CountHistoryEntries(cfg.OutputDir)
		if err != nil {
			log.Printf("count history failed: %v", err)
		} else if count%cfg.SpeedtestEveryNScans == 0 {
			shouldRunSpeedtest = true
		}
	}

	if shouldRunSpeedtest {
		speedResult, err := speedtest.Run(ctx)
		if err != nil {
			log.Printf("speedtest failed: %v", err)
			return nil
		}
		speedOutput := SpeedtestOutput{
			Timestamp: time.Now().UTC(),
			Result:    speedResult,
		}
		if err := writer.AppendSpeedtest(ctx, speedOutput, speedOutput.Timestamp); err != nil {
			log.Printf("append speedtest failed: %v", err)
		}
	}
	return nil
}

func runExport(args []string) error {
	defaultCfg := config.Default()
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	configPath := flags.String("config", "", "path to YAML config file")
	outputDir := flags.String("output-dir", defaultCfg.OutputDir, "output directory")
	days := flags.Int("days", 7, "number of days of speedtest history to export")
	format := flags.String("format", "json", "output format: csv or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	setFlags := map[string]bool{}
	flags.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	if setFlags["output-dir"] {
		cfg.OutputDir = *outputDir
	}

	entries, err := analysis.LoadSpeedtests(cfg.OutputDir)
	if err != nil {
		return fmt.Errorf("load speedtests: %w", err)
	}
	windowed := analysis.FilterSpeedtests(entries, *days, time.Now().UTC())

	switch *format {
	case "json":
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(windowed); err != nil {
			return fmt.Errorf("write json: %w", err)
		}
	case "csv":
		writer := csv.NewWriter(os.Stdout)
		if err := writer.Write([]string{
			"timestamp",
			"latency_ms",
			"jitter_ms",
			"download_bps",
			"upload_bps",
			"server",
		}); err != nil {
			return fmt.Errorf("write csv header: %w", err)
		}
		for _, entry := range windowed {
			row := []string{
				entry.Timestamp.Format(time.RFC3339),
				fmt.Sprintf("%.2f", entry.Result.Latency),
				fmt.Sprintf("%.2f", entry.Result.Jitter),
				fmt.Sprintf("%.0f", entry.Result.Download),
				fmt.Sprintf("%.0f", entry.Result.Upload),
				entry.Result.Server,
			}
			if err := writer.Write(row); err != nil {
				return fmt.Errorf("write csv row: %w", err)
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return fmt.Errorf("flush csv: %w", err)
		}
	default:
		return fmt.Errorf("unsupported format: %s", *format)
	}
	return nil
}
