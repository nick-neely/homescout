package analysis

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"homescout/pkg/speedtest"
)

const rollingWindowDays = 7

type SpeedtestEntry struct {
	Timestamp time.Time        `json:"timestamp"`
	Result    speedtest.Result `json:"result"`
}

type SpeedtestStats struct {
	WindowDays     int     `json:"window_days"`
	Count          int     `json:"count"`
	AvgLatencyMs   float64 `json:"avg_latency_ms"`
	AvgJitterMs    float64 `json:"avg_jitter_ms"`
	AvgDownloadBps float64 `json:"avg_download_bps"`
	AvgUploadBps   float64 `json:"avg_upload_bps"`
	P95LatencyMs   float64 `json:"p95_latency_ms"`
	P95JitterMs    float64 `json:"p95_jitter_ms"`
	P95DownloadBps float64 `json:"p95_download_bps"`
	P95UploadBps   float64 `json:"p95_upload_bps"`
}

func LoadSpeedtests(outputDir string) ([]SpeedtestEntry, error) {
	path := filepath.Join(outputDir, "speedtests.jsonl")
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	var entries []SpeedtestEntry
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		var entry SpeedtestEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func FilterSpeedtests(entries []SpeedtestEntry, days int, now time.Time) []SpeedtestEntry {
	if days <= 0 {
		return entries
	}
	cutoff := now.AddDate(0, 0, -days)
	var filtered []SpeedtestEntry
	for _, entry := range entries {
		if entry.Timestamp.After(cutoff) {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

func RollingStats(entries []SpeedtestEntry, now time.Time) SpeedtestStats {
	windowed := FilterSpeedtests(entries, rollingWindowDays, now)
	stats := SpeedtestStats{WindowDays: rollingWindowDays, Count: len(windowed)}
	if len(windowed) == 0 {
		return stats
	}

	latencies := make([]float64, 0, len(windowed))
	jitters := make([]float64, 0, len(windowed))
	downloads := make([]float64, 0, len(windowed))
	uploads := make([]float64, 0, len(windowed))
	for _, entry := range windowed {
		stats.AvgLatencyMs += entry.Result.Latency
		stats.AvgJitterMs += entry.Result.Jitter
		stats.AvgDownloadBps += entry.Result.Download
		stats.AvgUploadBps += entry.Result.Upload
		latencies = append(latencies, entry.Result.Latency)
		jitters = append(jitters, entry.Result.Jitter)
		downloads = append(downloads, entry.Result.Download)
		uploads = append(uploads, entry.Result.Upload)
	}
	count := float64(len(windowed))
	stats.AvgLatencyMs /= count
	stats.AvgJitterMs /= count
	stats.AvgDownloadBps /= count
	stats.AvgUploadBps /= count

	stats.P95LatencyMs = percentile(latencies, 0.95)
	stats.P95JitterMs = percentile(jitters, 0.95)
	stats.P95DownloadBps = percentile(downloads, 0.95)
	stats.P95UploadBps = percentile(uploads, 0.95)
	return stats
}

func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	if len(sorted) == 1 {
		return sorted[0]
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	rank := p * float64(len(sorted)-1)
	lower := int(rank)
	upper := lower + 1
	frac := rank - float64(lower)
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	return sorted[lower] + frac*(sorted[upper]-sorted[lower])
}

func AnalyzeSpeedtests(outputDir string, now time.Time) (SpeedtestStats, error) {
	entries, err := LoadSpeedtests(outputDir)
	if err != nil {
		return SpeedtestStats{}, err
	}
	return RollingStats(entries, now), nil
}
