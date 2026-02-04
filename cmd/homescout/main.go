package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"homescout/pkg/analysis"
	"homescout/pkg/config"
	"homescout/pkg/metrics"
	"homescout/pkg/output"
	"homescout/pkg/scanner"
	"homescout/pkg/speedtest"
)

const version = "1.0.0"

func main() {
	var configPath string
	var withSpeedtest bool
	var scheduleScans bool
	var exportDays int
	var exportDeviceDays int
	var exportFormat string
	var metricsAddr string

	flag.StringVar(&configPath, "config", "", "Path to config YAML")
	flag.BoolVar(&withSpeedtest, "with-speedtest", false, "Force speedtest run")
	flag.BoolVar(&scheduleScans, "schedule", false, "Run scans on a fixed schedule")
	flag.IntVar(&exportDays, "export-days", 0, "Export last N days of speedtests")
	flag.IntVar(&exportDeviceDays, "export-devices-days", 0, "Export last N days of device history")
	flag.StringVar(&exportFormat, "format", "json", "Export format: json or csv")
	flag.StringVar(&metricsAddr, "metrics-addr", "", "Metrics listen address (e.g. :9090)")
	flag.Parse()

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid config: %v", err)
	}
	if err := output.EnsureDirs(cfg.OutputDir); err != nil {
		log.Fatalf("prepare output dir: %v", err)
	}

	ctx := context.Background()
	if exportDays > 0 {
		if err := exportSpeedtests(cfg.OutputDir, exportDays, exportFormat); err != nil {
			log.Fatalf("export speedtests: %v", err)
		}
		return
	}
	if exportDeviceDays > 0 {
		if err := exportDeviceHistory(cfg.OutputDir, exportDeviceDays, exportFormat); err != nil {
			log.Fatalf("export devices: %v", err)
		}
		return
	}

	if metricsAddr == "" {
		metricsAddr = cfg.MetricsAddr
	}

	var metricsCollector *metrics.Collector
	if metricsAddr != "" {
		metricsCollector = metrics.NewCollector()
		server := &http.Server{
			Addr:    metricsAddr,
			Handler: metricsCollector.Handler(),
		}
		go func() {
			log.Printf("metrics listening on %s", metricsAddr)
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("metrics server error: %v", err)
			}
		}()
	}

	knownDevices, err := scanner.LoadKnownDevices(cfg.KnownDevicesFile)
	if err != nil {
		log.Printf("known devices not loaded: %v", err)
	}

	if scheduleScans {
		cfg.ScheduleScans = true
	}

	if cfg.ScheduleScans {
		runScheduledScans(ctx, cfg, knownDevices, withSpeedtest, metricsCollector)
		return
	}

	snapshot, err := runScan(ctx, cfg, knownDevices, withSpeedtest)
	if err != nil {
		if errors.Is(err, scanner.ErrNoNetwork) {
			log.Printf("no network detected; exiting")
			return
		}
		log.Fatalf("scan failed: %v", err)
	}
	if metricsCollector != nil {
		metricsCollector.Update(*snapshot)
	}
}

func newScanID() string {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		now := time.Now().UnixNano()
		return fmt.Sprintf("%x", now)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", random[0:4], random[4:6], random[6:8], random[8:10], random[10:])
}

func tailscaleIP() string {
	cmd := exec.Command("tailscale", "ip", "-4")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func shouldRunSpeedtest(baseDir string, everyN int) bool {
	if everyN <= 0 {
		return false
	}
	count, err := countHistoryLines(baseDir, time.Now().UTC())
	if err != nil {
		return false
	}
	return count%everyN == 0
}

func countHistoryLines(baseDir string, timestamp time.Time) (int, error) {
	path := filepath.Join(baseDir, "history", timestamp.Format("2006-01-02")+".jsonl")
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 1, nil
		}
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 1
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}

func exportSpeedtests(baseDir string, days int, format string) error {
	results, err := output.LoadSpeedtests(baseDir)
	if err != nil {
		return err
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -days)
	var filtered []output.SpeedtestResult
	for _, result := range results {
		if result.Timestamp.After(cutoff) {
			filtered = append(filtered, result)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.Before(filtered[j].Timestamp)
	})

	switch strings.ToLower(format) {
	case "csv":
		writer := csv.NewWriter(os.Stdout)
		if err := writer.Write([]string{"timestamp", "latency_ms", "jitter_ms", "download_mbps", "upload_mbps", "server", "server_id"}); err != nil {
			return err
		}
		for _, result := range filtered {
			row := []string{
				result.Timestamp.Format(time.RFC3339),
				fmt.Sprintf("%.2f", result.LatencyMS),
				fmt.Sprintf("%.2f", result.JitterMS),
				fmt.Sprintf("%.2f", result.DownloadMbps),
				fmt.Sprintf("%.2f", result.UploadMbps),
				result.Server,
				result.ServerID,
			}
			if err := writer.Write(row); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	default:
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(filtered)
	}
}

type deviceHistoryRow struct {
	ScanID                string
	Timestamp             time.Time
	IP                    string
	MAC                   string
	Status                string
	StatusChangedAt       time.Time
	StatusDurationSeconds int64
	ResponseTimeMS        int64
	FirstSeen             time.Time
	LastSeen              time.Time
	LastSeenAgeSeconds    int64
	TimesSeen             int
	Hostname              string
	FriendlyName          string
	Vendor                string
	Notes                 string
}

func exportDeviceHistory(baseDir string, days int, format string) error {
	records, err := output.LoadHistoryDays(baseDir, days)
	if err != nil {
		return err
	}
	var rows []deviceHistoryRow
	for _, record := range records {
		for _, device := range record.Devices {
			rows = append(rows, deviceHistoryRow{
				ScanID:                record.ScanID,
				Timestamp:             record.Timestamp,
				IP:                    device.IP,
				MAC:                   device.MAC,
				Status:                device.Status,
				StatusChangedAt:       device.StatusChangedAt,
				StatusDurationSeconds: device.StatusDurationSeconds,
				ResponseTimeMS:        device.ResponseTimeMS,
				FirstSeen:             device.FirstSeen,
				LastSeen:              device.LastSeen,
				LastSeenAgeSeconds:    device.LastSeenAgeSeconds,
				TimesSeen:             device.TimesSeen,
				Hostname:              device.Hostname,
				FriendlyName:          device.FriendlyName,
				Vendor:                device.Vendor,
				Notes:                 device.Notes,
			})
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Timestamp.Equal(rows[j].Timestamp) {
			return rows[i].IP < rows[j].IP
		}
		return rows[i].Timestamp.Before(rows[j].Timestamp)
	})

	switch strings.ToLower(format) {
	case "csv":
		writer := csv.NewWriter(os.Stdout)
		header := []string{
			"scan_id", "timestamp", "ip", "mac", "status", "status_changed_at",
			"status_duration_seconds", "response_time_ms", "first_seen", "last_seen",
			"last_seen_age_seconds", "times_seen", "hostname", "friendly_name",
			"vendor", "notes",
		}
		if err := writer.Write(header); err != nil {
			return err
		}
		for _, row := range rows {
			record := []string{
				row.ScanID,
				row.Timestamp.Format(time.RFC3339),
				row.IP,
				row.MAC,
				row.Status,
				row.StatusChangedAt.Format(time.RFC3339),
				fmt.Sprintf("%d", row.StatusDurationSeconds),
				fmt.Sprintf("%d", row.ResponseTimeMS),
				row.FirstSeen.Format(time.RFC3339),
				row.LastSeen.Format(time.RFC3339),
				fmt.Sprintf("%d", row.LastSeenAgeSeconds),
				fmt.Sprintf("%d", row.TimesSeen),
				row.Hostname,
				row.FriendlyName,
				row.Vendor,
				row.Notes,
			}
			if err := writer.Write(record); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	default:
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(rows)
	}
}

func runScheduledScans(ctx context.Context, cfg config.Config, knownDevices []scanner.KnownDevice, withSpeedtest bool, metricsCollector *metrics.Collector) {
	ticker := time.NewTicker(cfg.ScanIntervalHint)
	defer ticker.Stop()

	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	run := func(forceSpeedtest bool) {
		snapshot, err := runScan(ctx, cfg, knownDevices, forceSpeedtest)
		if err != nil {
			if errors.Is(err, scanner.ErrNoNetwork) {
				log.Printf("no network detected; skipping scan")
				return
			}
			log.Printf("scan failed: %v", err)
			return
		}
		if metricsCollector != nil {
			metricsCollector.Update(*snapshot)
		}
	}

	run(withSpeedtest)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run(false)
		}
	}
}

func runScan(ctx context.Context, cfg config.Config, knownDevices []scanner.KnownDevice, withSpeedtest bool) (*output.Snapshot, error) {
	previous, err := output.LoadCurrent(cfg.OutputDir)
	if err != nil {
		log.Printf("load current snapshot failed: %v", err)
	}

	scanResult, err := scanner.Scan(ctx, cfg.Subnet, knownDevices, previous)
	if err != nil {
		return nil, err
	}

	shouldSpeedtest := withSpeedtest || shouldRunSpeedtest(cfg.OutputDir, cfg.SpeedtestEveryNScans)
	var speedtestResult *output.SpeedtestResult
	if shouldSpeedtest {
		result, err := speedtest.Run(ctx)
		if err != nil {
			log.Printf("speedtest failed: %v", err)
		} else {
			speedtestResult = result
			if err := output.AppendSpeedtest(cfg.OutputDir, *result); err != nil {
				log.Printf("append speedtest: %v", err)
			}
		}
	}

	speedtests, err := output.LoadSpeedtests(cfg.OutputDir)
	if err != nil {
		log.Printf("load speedtests: %v", err)
	}
	if speedtestResult != nil {
		speedtestResult.Degraded = analysis.Degraded(speedtests, 0.2)
	}

	rollingAvg := analysis.RollingAverage(speedtests, scanResult.Timestamp.AddDate(0, 0, -7))
	percentile95 := analysis.Percentile(speedtests, scanResult.Timestamp.AddDate(0, 0, -30), 95)

	hostname, _ := os.Hostname()
	metadata := output.Metadata{
		Version:           version,
		ScanID:            newScanID(),
		ScanType:          "device_scan",
		Timestamp:         scanResult.Timestamp,
		Hostname:          hostname,
		TailscaleIP:       tailscaleIP(),
		LocalIP:           scanResult.LocalIP,
		SubnetScanned:     scanResult.Subnet,
		ScanDurationMS:    scanResult.Duration.Milliseconds(),
		DeviceCount:       len(scanResult.Devices),
		SpeedtestIncluded: speedtestResult != nil,
		RollingAvg7D:      rollingAvg,
		Percentile95:      percentile95,
	}

	snapshot := output.Snapshot{
		Metadata:  metadata,
		Devices:   scanResult.Devices,
		Speedtest: speedtestResult,
		Stats:     scanResult.Stats,
	}

	if err := output.WriteCurrent(cfg.OutputDir, snapshot); err != nil {
		return nil, fmt.Errorf("write current snapshot: %w", err)
	}

	historyRecord := map[string]any{
		"scan_id":      metadata.ScanID,
		"timestamp":    metadata.Timestamp,
		"device_count": metadata.DeviceCount,
		"devices":      snapshot.Devices,
		"speedtest":    snapshot.Speedtest,
	}
	if err := output.AppendHistory(cfg.OutputDir, historyRecord, metadata.Timestamp); err != nil {
		log.Printf("append history: %v", err)
	}

	if err := output.RetainHistory(cfg.OutputDir, cfg.RetentionDays, cfg.HistoryCompressionDays); err != nil {
		log.Printf("retain history: %v", err)
	}
	if err := output.RetainSpeedtests(cfg.OutputDir, cfg.SpeedtestRetentionDays, cfg.SpeedtestArchiveDays, cfg.SpeedtestArchiveCompressionDays); err != nil {
		log.Printf("retain speedtests: %v", err)
	}
	return &snapshot, nil
}
