package output

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

func CountHistoryEntries(outputDir string) (int, error) {
	historyDir := filepath.Join(outputDir, "history")
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		path := filepath.Join(historyDir, entry.Name())
		file, err := os.Open(path)
		if err != nil {
			return 0, err
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			total++
		}
		if err := scanner.Err(); err != nil {
			_ = file.Close()
			return 0, err
		}
		if err := file.Close(); err != nil {
			return 0, err
		}
	}
	return total, nil
}
