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

const (
	currentFileName   = "current.json"
	speedtestFileName = "speedtests.jsonl"
	historyDirName    = "history"
	speedtestDirName  = "speedtests"
)

func EnsureDirs(baseDir string) error {
	historyDir := filepath.Join(baseDir, historyDirName)
	if err := os.MkdirAll(historyDir, 0o755); err != nil {
		return fmt.Errorf("create history dir: %w", err)
	}
	speedtestDir := filepath.Join(baseDir, speedtestDirName)
	if err := os.MkdirAll(speedtestDir, 0o755); err != nil {
		return fmt.Errorf("create speedtest dir: %w", err)
	}
	return nil
}

func WriteCurrent(baseDir string, snapshot Snapshot) error {
	path := filepath.Join(baseDir, currentFileName)
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal current snapshot: %w", err)
	}
	data = append(data, '\n')
	return writeFileAtomic(path, data, 0o644)
}

func AppendHistory(baseDir string, record any, timestamp time.Time) error {
	filePath := filepath.Join(baseDir, historyDirName, timestamp.Format("2006-01-02")+".jsonl")
	line, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal history: %w", err)
	}
	line = append(line, '\n')
	return appendFile(filePath, line)
}

func AppendSpeedtest(baseDir string, result SpeedtestResult) error {
	filePath := filepath.Join(baseDir, speedtestFileName)
	line, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal speedtest: %w", err)
	}
	line = append(line, '\n')
	return appendFile(filePath, line)
}

func LoadCurrent(baseDir string) (*Snapshot, error) {
	path := filepath.Join(baseDir, currentFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read current snapshot: %w", err)
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, fmt.Errorf("decode current snapshot: %w", err)
	}
	return &snapshot, nil
}

func LoadSpeedtests(baseDir string) ([]SpeedtestResult, error) {
	var results []SpeedtestResult
	if err := readSpeedtestsFile(filepath.Join(baseDir, speedtestFileName), &results); err != nil {
		return results, err
	}

	speedtestDir := filepath.Join(baseDir, speedtestDirName)
	entries, err := os.ReadDir(speedtestDir)
	if err != nil && !os.IsNotExist(err) {
		return results, fmt.Errorf("read speedtest dir: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".jsonl") && !strings.HasSuffix(name, ".jsonl.gz") {
			continue
		}
		path := filepath.Join(speedtestDir, name)
		if err := readSpeedtestsFile(path, &results); err != nil {
			return results, err
		}
	}
	return results, nil
}

func RetainHistory(baseDir string, retentionDays int, compressDays int) error {
	if retentionDays <= 0 {
		return nil
	}
	historyDir := filepath.Join(baseDir, historyDirName)
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		return fmt.Errorf("read history dir: %w", err)
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -retentionDays)
	compressCutoff := time.Now().UTC().AddDate(0, 0, -compressDays)

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".jsonl") || strings.HasSuffix(name, ".jsonl.gz") {
			baseName := strings.TrimSuffix(strings.TrimSuffix(name, ".gz"), ".jsonl")
			date, err := time.Parse("2006-01-02", baseName)
			if err != nil {
				continue
			}
			path := filepath.Join(historyDir, name)
			if date.Before(cutoff) {
				_ = os.Remove(path)
				continue
			}
			if compressDays > 0 && date.Before(compressCutoff) && strings.HasSuffix(name, ".jsonl") {
				if err := gzipFile(path); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func RetainSpeedtests(baseDir string, retentionDays int, archiveDays int, archiveCompressionDays int) error {
	if retentionDays <= 0 {
		return nil
	}
	filePath := filepath.Join(baseDir, speedtestFileName)
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read speedtests: %w", err)
	}
	defer file.Close()

	cutoff := time.Now().UTC().AddDate(0, 0, -retentionDays)
	archiveCutoff := time.Time{}
	if archiveDays > 0 {
		archiveCutoff = time.Now().UTC().AddDate(0, 0, -archiveDays)
	}
	var kept []SpeedtestResult
	archiveBuckets := make(map[string][]SpeedtestResult)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var result SpeedtestResult
		if err := json.Unmarshal(scanner.Bytes(), &result); err != nil {
			continue
		}
		if result.Timestamp.After(cutoff) {
			if !archiveCutoff.IsZero() && result.Timestamp.Before(archiveCutoff) {
				key := result.Timestamp.Format("2006-01-02")
				archiveBuckets[key] = append(archiveBuckets[key], result)
			} else {
				kept = append(kept, result)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan speedtests: %w", err)
	}

	sort.Slice(kept, func(i, j int) bool {
		return kept[i].Timestamp.Before(kept[j].Timestamp)
	})

	var builder strings.Builder
	encoder := json.NewEncoder(&builder)
	for _, result := range kept {
		if err := encoder.Encode(result); err != nil {
			return fmt.Errorf("encode speedtests: %w", err)
		}
	}
	if err := writeFileAtomic(filePath, []byte(builder.String()), 0o644); err != nil {
		return err
	}

	if len(archiveBuckets) > 0 {
		archiveDir := filepath.Join(baseDir, speedtestDirName)
		if err := os.MkdirAll(archiveDir, 0o755); err != nil {
			return fmt.Errorf("create speedtest dir: %w", err)
		}
		for date, results := range archiveBuckets {
			path := filepath.Join(archiveDir, date+".jsonl")
			var archiveBuilder strings.Builder
			archiveEncoder := json.NewEncoder(&archiveBuilder)
			for _, result := range results {
				if err := archiveEncoder.Encode(result); err != nil {
					return fmt.Errorf("encode speedtest archive: %w", err)
				}
			}
			if err := appendFile(path, []byte(archiveBuilder.String())); err != nil {
				return fmt.Errorf("append speedtest archive: %w", err)
			}
		}
	}

	if archiveCompressionDays > 0 {
		if err := compressSpeedtestArchives(baseDir, archiveCompressionDays); err != nil {
			return err
		}
	}

	return nil
}

func readSpeedtestsFile(path string, results *[]SpeedtestResult) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read speedtests: %w", err)
	}
	defer file.Close()

	var reader io.Reader = file
	if strings.HasSuffix(path, ".gz") {
		gzReader, err := gzip.NewReader(file)
		if err != nil {
			return fmt.Errorf("open gzip speedtests: %w", err)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var result SpeedtestResult
		if err := json.Unmarshal(scanner.Bytes(), &result); err != nil {
			continue
		}
		*results = append(*results, result)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan speedtests: %w", err)
	}
	return nil
}

func compressSpeedtestArchives(baseDir string, compressDays int) error {
	if compressDays <= 0 {
		return nil
	}
	speedtestDir := filepath.Join(baseDir, speedtestDirName)
	entries, err := os.ReadDir(speedtestDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read speedtest dir: %w", err)
	}

	compressCutoff := time.Now().UTC().AddDate(0, 0, -compressDays)
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		baseName := strings.TrimSuffix(name, ".jsonl")
		date, err := time.Parse("2006-01-02", baseName)
		if err != nil {
			continue
		}
		if date.Before(compressCutoff) {
			path := filepath.Join(speedtestDir, name)
			if err := gzipFile(path); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		_ = os.Remove(temp.Name())
		return fmt.Errorf("write temp: %w", err)
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(temp.Name())
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Chmod(temp.Name(), perm); err != nil {
		return fmt.Errorf("chmod temp: %w", err)
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return fmt.Errorf("rename temp: %w", err)
	}
	return nil
}

func appendFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open append file: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("append write: %w", err)
	}
	return nil
}

func gzipFile(path string) error {
	input, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open for gzip: %w", err)
	}
	defer input.Close()

	outputPath := path + ".gz"
	output, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create gzip file: %w", err)
	}
	defer output.Close()

	writer := gzip.NewWriter(output)
	if _, err := io.Copy(writer, input); err != nil {
		writer.Close()
		return fmt.Errorf("gzip copy: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("close gzip: %w", err)
	}

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove original: %w", err)
	}
	return nil
}
