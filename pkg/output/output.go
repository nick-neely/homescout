package output

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	OutputDir              string
	HistoryRetentionDays   int
	SpeedtestRetentionDays int
}

type Writer struct {
	cfg Config
}

func NewWriter(cfg Config) (*Writer, error) {
	if cfg.OutputDir == "" {
		cfg.OutputDir = "data"
	}
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(cfg.OutputDir, "history"), 0o755); err != nil {
		return nil, err
	}
	return &Writer{cfg: cfg}, nil
}

func (w *Writer) WriteCurrent(ctx context.Context, v any) error {
	_ = ctx
	path := filepath.Join(w.cfg.OutputDir, "current.json")
	payload, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, payload)
}

func (w *Writer) AppendHistory(ctx context.Context, v any, timestamp time.Time) error {
	_ = ctx
	date := timestamp.UTC().Format("2006-01-02")
	path := filepath.Join(w.cfg.OutputDir, "history", fmt.Sprintf("%s.jsonl", date))
	if err := appendJSONLine(path, v); err != nil {
		return err
	}
	return w.pruneHistory(timestamp)
}

func (w *Writer) AppendSpeedtest(ctx context.Context, v any, timestamp time.Time) error {
	_ = ctx
	path := filepath.Join(w.cfg.OutputDir, "speedtests.jsonl")
	if err := appendJSONLine(path, v); err != nil {
		return err
	}
	return w.pruneSpeedtests(timestamp)
}

func appendJSONLine(path string, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Write(append(payload, '\n')); err != nil {
		return err
	}
	return nil
}

func writeFileAtomic(path string, payload []byte) error {
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, "current-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	if _, err := tmpFile.Write(payload); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	return os.Rename(tmpFile.Name(), path)
}

func (w *Writer) pruneHistory(now time.Time) error {
	if w.cfg.HistoryRetentionDays <= 0 {
		return nil
	}
	cutoff := now.AddDate(0, 0, -w.cfg.HistoryRetentionDays)
	entries, err := os.ReadDir(filepath.Join(w.cfg.OutputDir, "history"))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		dateStr := strings.TrimSuffix(name, ".jsonl")
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		if date.Before(cutoff) {
			_ = os.Remove(filepath.Join(w.cfg.OutputDir, "history", name))
		}
	}
	return nil
}

func (w *Writer) pruneSpeedtests(now time.Time) error {
	if w.cfg.SpeedtestRetentionDays <= 0 {
		return nil
	}
	path := filepath.Join(w.cfg.OutputDir, "speedtests.jsonl")
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	cutoff := now.AddDate(0, 0, -w.cfg.SpeedtestRetentionDays)
	var kept []string
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		var payload struct {
			Timestamp time.Time `json:"timestamp"`
		}
		if err := json.Unmarshal([]byte(line), &payload); err != nil {
			continue
		}
		if payload.Timestamp.After(cutoff) {
			kept = append(kept, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(kept) == 0 {
		return os.Remove(path)
	}
	return writeFileAtomic(path, []byte(strings.Join(kept, "\n")+"\n"))
}
