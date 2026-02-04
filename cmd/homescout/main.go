package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"os"
	"time"

	"homescout/pkg/output"
	"homescout/pkg/scanner"
	"homescout/pkg/speedtest"
)

type Config struct {
	DataDir                string `json:"data_dir"`
	Interface              string `json:"interface"`
	PingConcurrency        int    `json:"ping_concurrency"`
	PingTimeoutSeconds     int    `json:"ping_timeout_seconds"`
	LookupVendors          bool   `json:"lookup_vendors"`
	HistoryRetentionDays   int    `json:"history_retention_days"`
	SpeedtestRetentionDays int    `json:"speedtest_retention_days"`
	RunSpeedtest           bool   `json:"run_speedtest"`
}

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
	cfg := Config{
		DataDir:                "data",
		PingConcurrency:        64,
		PingTimeoutSeconds:     1,
		LookupVendors:          true,
		HistoryRetentionDays:   30,
		SpeedtestRetentionDays: 90,
		RunSpeedtest:           false,
	}

	configPath := flag.String("config", "", "path to JSON config file")
	dataDir := flag.String("data-dir", cfg.DataDir, "data output directory")
	iface := flag.String("interface", "", "network interface name")
	pingConcurrency := flag.Int("ping-concurrency", cfg.PingConcurrency, "ping sweep concurrency")
	pingTimeout := flag.Int("ping-timeout", cfg.PingTimeoutSeconds, "ping timeout in seconds")
	lookupVendors := flag.Bool("lookup-vendors", cfg.LookupVendors, "lookup MAC vendors")
	historyRetention := flag.Int("history-retention-days", cfg.HistoryRetentionDays, "days to keep history")
	speedRetention := flag.Int("speedtest-retention-days", cfg.SpeedtestRetentionDays, "days to keep speedtests")
	runSpeedtest := flag.Bool("speedtest", cfg.RunSpeedtest, "run speedtest")
	flag.Parse()

	setFlags := map[string]bool{}
	flag.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if *configPath != "" {
		loaded, err := loadConfig(*configPath)
		if err != nil {
			log.Fatalf("failed to load config: %v", err)
		}
		cfg = loaded
	}

	if setFlags["data-dir"] {
		cfg.DataDir = *dataDir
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
	if setFlags["history-retention-days"] {
		cfg.HistoryRetentionDays = *historyRetention
	}
	if setFlags["speedtest-retention-days"] {
		cfg.SpeedtestRetentionDays = *speedRetention
	}
	if setFlags["speedtest"] {
		cfg.RunSpeedtest = *runSpeedtest
	}

	ctx := context.Background()
	scannerClient := scanner.New(scanner.Config{
		Interface:       cfg.Interface,
		PingConcurrency: cfg.PingConcurrency,
		PingTimeout:     time.Duration(cfg.PingTimeoutSeconds) * time.Second,
		LookupVendors:   cfg.LookupVendors,
	})

	result, err := scannerClient.Scan(ctx)
	if err != nil {
		if errors.Is(err, scanner.ErrNoNetwork) {
			log.Printf("no network interface detected: %v", err)
			os.Exit(0)
		}
		log.Fatalf("scan failed: %v", err)
	}

	writer, err := output.NewWriter(output.Config{
		DataDir:                cfg.DataDir,
		HistoryRetentionDays:   cfg.HistoryRetentionDays,
		SpeedtestRetentionDays: cfg.SpeedtestRetentionDays,
	})
	if err != nil {
		log.Fatalf("output init failed: %v", err)
	}

	scanOutput := ScanOutput{
		Timestamp: result.ScannedAt,
		Network:   result.Network,
		Devices:   result.Devices,
	}

	if err := writer.WriteCurrent(ctx, scanOutput); err != nil {
		log.Fatalf("write current failed: %v", err)
	}
	if err := writer.AppendHistory(ctx, scanOutput, scanOutput.Timestamp); err != nil {
		log.Fatalf("append history failed: %v", err)
	}

	if cfg.RunSpeedtest {
		speedResult, err := speedtest.Run(ctx)
		if err != nil {
			log.Printf("speedtest failed: %v", err)
			return
		}
		speedOutput := SpeedtestOutput{
			Timestamp: time.Now().UTC(),
			Result:    speedResult,
		}
		if err := writer.AppendSpeedtest(ctx, speedOutput, speedOutput.Timestamp); err != nil {
			log.Printf("append speedtest failed: %v", err)
		}
	}
}

func loadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
