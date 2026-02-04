package output

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// HistoryRecord is a single scan record from history JSONL.
type HistoryRecord struct {
	ScanID      string           `json:"scan_id"`
	Timestamp   time.Time        `json:"timestamp"`
	DeviceCount int              `json:"device_count"`
	Devices     []Device         `json:"devices"`
	Speedtest   *SpeedtestResult `json:"speedtest,omitempty"`
}

// LoadHistoryDays loads history records from the last N days (inclusive).
func LoadHistoryDays(baseDir string, days int) ([]HistoryRecord, error) {
	if days <= 0 {
		return nil, nil
	}
	historyDir := filepath.Join(baseDir, historyDirName)
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read history dir: %w", err)
	}

	cutoff := time.Now().UTC().AddDate(0, 0, -days)
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".jsonl") && !strings.HasSuffix(name, ".jsonl.gz") {
			continue
		}
		baseName := strings.TrimSuffix(strings.TrimSuffix(name, ".gz"), ".jsonl")
		date, err := time.Parse("2006-01-02", baseName)
		if err != nil {
			continue
		}
		if date.Before(cutoff) {
			continue
		}
		files = append(files, filepath.Join(historyDir, name))
	}

	sort.Strings(files)
	var records []HistoryRecord
	for _, path := range files {
		if err := readHistoryFile(path, &records, cutoff); err != nil {
			return records, err
		}
	}
	return records, nil
}

func readHistoryFile(path string, records *[]HistoryRecord, cutoff time.Time) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open history: %w", err)
	}
	defer file.Close()

	var reader io.Reader = file
	if strings.HasSuffix(path, ".gz") {
		gzReader, err := gzip.NewReader(file)
		if err != nil {
			return fmt.Errorf("open gzip history: %w", err)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var record HistoryRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			continue
		}
		if record.Timestamp.After(cutoff) || record.Timestamp.Equal(cutoff) {
			*records = append(*records, record)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan history: %w", err)
	}
	return nil
}
