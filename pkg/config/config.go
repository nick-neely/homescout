package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const envPrefix = "HOMESCOUT_"

type Config struct {
	OutputDir              string `yaml:"output_dir"`
	Subnet                 string `yaml:"subnet"`
	SpeedtestEveryNScans   int    `yaml:"speedtest_every_n_scans"`
	RetentionDays          int    `yaml:"retention_days"`
	SpeedtestRetentionDays int    `yaml:"speedtest_retention_days"`
	KnownDevicesPath       string `yaml:"known_devices_path"`
	Interface              string `yaml:"interface"`
	PingConcurrency        int    `yaml:"ping_concurrency"`
	PingTimeoutSeconds     int    `yaml:"ping_timeout_seconds"`
	LookupVendors          bool   `yaml:"lookup_vendors"`
	RunSpeedtest           bool   `yaml:"run_speedtest"`
}

func Default() Config {
	return Config{
		OutputDir:              "data",
		PingConcurrency:        64,
		PingTimeoutSeconds:     1,
		LookupVendors:          true,
		RetentionDays:          30,
		SpeedtestRetentionDays: 90,
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path != "" {
		payload, err := os.Open(path)
		if err != nil {
			return Config{}, err
		}
		defer payload.Close()
		parsed, err := parseYAML(payload)
		if err != nil {
			return Config{}, err
		}
		applyYAML(&cfg, parsed)
	}
	if err := applyEnv(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyEnv(cfg *Config) error {
	if value, ok := lookupEnv("OUTPUT_DIR"); ok {
		cfg.OutputDir = value
	}
	if value, ok := lookupEnv("SUBNET"); ok {
		cfg.Subnet = value
	}
	if value, ok := lookupEnv("SPEEDTEST_EVERY_N_SCANS"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse %sSPEEDTEST_EVERY_N_SCANS: %w", envPrefix, err)
		}
		cfg.SpeedtestEveryNScans = parsed
	}
	if value, ok := lookupEnv("RETENTION_DAYS"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse %sRETENTION_DAYS: %w", envPrefix, err)
		}
		cfg.RetentionDays = parsed
	}
	if value, ok := lookupEnv("SPEEDTEST_RETENTION_DAYS"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse %sSPEEDTEST_RETENTION_DAYS: %w", envPrefix, err)
		}
		cfg.SpeedtestRetentionDays = parsed
	}
	if value, ok := lookupEnv("KNOWN_DEVICES_PATH"); ok {
		cfg.KnownDevicesPath = value
	}
	if value, ok := lookupEnv("INTERFACE"); ok {
		cfg.Interface = value
	}
	if value, ok := lookupEnv("PING_CONCURRENCY"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse %sPING_CONCURRENCY: %w", envPrefix, err)
		}
		cfg.PingConcurrency = parsed
	}
	if value, ok := lookupEnv("PING_TIMEOUT_SECONDS"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse %sPING_TIMEOUT_SECONDS: %w", envPrefix, err)
		}
		cfg.PingTimeoutSeconds = parsed
	}
	if value, ok := lookupEnv("LOOKUP_VENDORS"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("parse %sLOOKUP_VENDORS: %w", envPrefix, err)
		}
		cfg.LookupVendors = parsed
	}
	if value, ok := lookupEnv("RUN_SPEEDTEST"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("parse %sRUN_SPEEDTEST: %w", envPrefix, err)
		}
		cfg.RunSpeedtest = parsed
	}
	return nil
}

func lookupEnv(key string) (string, bool) {
	return os.LookupEnv(envPrefix + key)
}

func parseYAML(file *os.File) (map[string]string, error) {
	parsed := make(map[string]string)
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
		value = strings.Trim(value, `"'`)
		parsed[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return parsed, nil
}

func applyYAML(cfg *Config, values map[string]string) {
	if value, ok := values["output_dir"]; ok {
		cfg.OutputDir = value
	}
	if value, ok := values["subnet"]; ok {
		cfg.Subnet = value
	}
	if value, ok := values["speedtest_every_n_scans"]; ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.SpeedtestEveryNScans = parsed
		}
	}
	if value, ok := values["retention_days"]; ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.RetentionDays = parsed
		}
	}
	if value, ok := values["speedtest_retention_days"]; ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.SpeedtestRetentionDays = parsed
		}
	}
	if value, ok := values["known_devices_path"]; ok {
		cfg.KnownDevicesPath = value
	}
	if value, ok := values["interface"]; ok {
		cfg.Interface = value
	}
	if value, ok := values["ping_concurrency"]; ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.PingConcurrency = parsed
		}
	}
	if value, ok := values["ping_timeout_seconds"]; ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.PingTimeoutSeconds = parsed
		}
	}
	if value, ok := values["lookup_vendors"]; ok {
		if parsed, err := strconv.ParseBool(value); err == nil {
			cfg.LookupVendors = parsed
		}
	}
	if value, ok := values["run_speedtest"]; ok {
		if parsed, err := strconv.ParseBool(value); err == nil {
			cfg.RunSpeedtest = parsed
		}
	}
}
