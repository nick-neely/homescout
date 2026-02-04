package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultOutputDir             = "/var/lib/homescout"
	defaultSubnet                = "auto"
	defaultScanIntervalHint      = 300
	defaultSpeedtestEveryNScans  = 12
	defaultRetentionDays         = 30
	defaultSpeedtestRetention    = 90
	defaultKnownDevicesFile      = "/etc/homescout/known_devices.yaml"
	defaultHistoryCompressionAge = 7
	defaultMetricsAddr           = ""
	defaultSpeedtestArchiveDays  = 0
	defaultSpeedtestArchiveAge   = 0
)

// Config holds runtime settings.
type Config struct {
	OutputDir                       string
	Subnet                          string
	ScanIntervalHint                time.Duration
	ScheduleScans                   bool
	MetricsAddr                     string
	SpeedtestEveryNScans            int
	RetentionDays                   int
	SpeedtestRetentionDays          int
	SpeedtestArchiveDays            int
	SpeedtestArchiveCompressionDays int
	KnownDevicesFile                string
	HistoryCompressionDays          int
}

// LoadConfig loads configuration from a YAML-like file and environment overrides.
func LoadConfig(path string) (Config, error) {
	cfg := Config{
		OutputDir:                       defaultOutputDir,
		Subnet:                          defaultSubnet,
		ScanIntervalHint:                time.Duration(defaultScanIntervalHint) * time.Second,
		ScheduleScans:                   false,
		MetricsAddr:                     defaultMetricsAddr,
		SpeedtestEveryNScans:            defaultSpeedtestEveryNScans,
		RetentionDays:                   defaultRetentionDays,
		SpeedtestRetentionDays:          defaultSpeedtestRetention,
		SpeedtestArchiveDays:            defaultSpeedtestArchiveDays,
		SpeedtestArchiveCompressionDays: defaultSpeedtestArchiveAge,
		KnownDevicesFile:                defaultKnownDevicesFile,
		HistoryCompressionDays:          defaultHistoryCompressionAge,
	}

	if path != "" {
		if err := loadYAML(path, &cfg); err != nil {
			return cfg, err
		}
	}

	applyEnv(&cfg)
	return cfg, nil
}

func loadYAML(path string, cfg *Config) error {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		setValue(cfg, key, value)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	return nil
}

func setValue(cfg *Config, key, value string) {
	switch key {
	case "output_dir":
		cfg.OutputDir = value
	case "subnet":
		cfg.Subnet = value
	case "scan_interval_hint":
		if seconds, err := strconv.Atoi(value); err == nil {
			cfg.ScanIntervalHint = time.Duration(seconds) * time.Second
		}
	case "schedule_scans":
		if parsed, err := strconv.ParseBool(value); err == nil {
			cfg.ScheduleScans = parsed
		}
	case "metrics_addr":
		cfg.MetricsAddr = value
	case "speedtest_every_n_scans":
		if num, err := strconv.Atoi(value); err == nil {
			cfg.SpeedtestEveryNScans = num
		}
	case "retention_days":
		if days, err := strconv.Atoi(value); err == nil {
			cfg.RetentionDays = days
		}
	case "speedtest_retention_days":
		if days, err := strconv.Atoi(value); err == nil {
			cfg.SpeedtestRetentionDays = days
		}
	case "speedtest_archive_days":
		if days, err := strconv.Atoi(value); err == nil {
			cfg.SpeedtestArchiveDays = days
		}
	case "speedtest_archive_compression_days":
		if days, err := strconv.Atoi(value); err == nil {
			cfg.SpeedtestArchiveCompressionDays = days
		}
	case "known_devices_file":
		cfg.KnownDevicesFile = value
	case "history_compression_days":
		if days, err := strconv.Atoi(value); err == nil {
			cfg.HistoryCompressionDays = days
		}
	}
}

func applyEnv(cfg *Config) {
	getEnvString(&cfg.OutputDir, "HOMESCOUT_OUTPUT_DIR")
	getEnvString(&cfg.Subnet, "HOMESCOUT_SUBNET")
	getEnvDurationSeconds(&cfg.ScanIntervalHint, "HOMESCOUT_SCAN_INTERVAL_HINT")
	getEnvBool(&cfg.ScheduleScans, "HOMESCOUT_SCHEDULE_SCANS")
	getEnvString(&cfg.MetricsAddr, "HOMESCOUT_METRICS_ADDR")
	getEnvInt(&cfg.SpeedtestEveryNScans, "HOMESCOUT_SPEEDTEST_EVERY_N_SCANS")
	getEnvInt(&cfg.RetentionDays, "HOMESCOUT_RETENTION_DAYS")
	getEnvInt(&cfg.SpeedtestRetentionDays, "HOMESCOUT_SPEEDTEST_RETENTION_DAYS")
	getEnvInt(&cfg.SpeedtestArchiveDays, "HOMESCOUT_SPEEDTEST_ARCHIVE_DAYS")
	getEnvInt(&cfg.SpeedtestArchiveCompressionDays, "HOMESCOUT_SPEEDTEST_ARCHIVE_COMPRESSION_DAYS")
	getEnvString(&cfg.KnownDevicesFile, "HOMESCOUT_KNOWN_DEVICES_FILE")
	getEnvInt(&cfg.HistoryCompressionDays, "HOMESCOUT_HISTORY_COMPRESSION_DAYS")
}

func getEnvString(target *string, key string) {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		*target = value
	}
}

func getEnvInt(target *int, key string) {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			*target = parsed
		}
	}
}

func getEnvDurationSeconds(target *time.Duration, key string) {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			*target = time.Duration(parsed) * time.Second
		}
	}
}

func getEnvBool(target *bool, key string) {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			*target = parsed
		}
	}
}

// Validate performs a quick sanity check on configuration values.
func (c Config) Validate() error {
	if c.OutputDir == "" {
		return errors.New("output_dir is required")
	}
	if c.SpeedtestEveryNScans <= 0 {
		return errors.New("speedtest_every_n_scans must be positive")
	}
	if c.RetentionDays <= 0 {
		return errors.New("retention_days must be positive")
	}
	if c.SpeedtestRetentionDays <= 0 {
		return errors.New("speedtest_retention_days must be positive")
	}
	if c.SpeedtestArchiveDays < 0 {
		return errors.New("speedtest_archive_days must be zero or positive")
	}
	if c.SpeedtestArchiveCompressionDays < 0 {
		return errors.New("speedtest_archive_compression_days must be zero or positive")
	}
	return nil
}
