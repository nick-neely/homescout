package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadKnownDevices(path string) ([]KnownDevice, error) {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var devices []KnownDevice
	var current KnownDevice

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "devices:") {
			continue
		}
		if strings.HasPrefix(line, "-") {
			if current.Name != "" || current.MAC != "" || current.IP != "" {
				devices = append(devices, current)
			}
			current = KnownDevice{}
			line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
			if line == "" {
				continue
			}
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), "\"")
		switch key {
		case "mac":
			current.MAC = normalizeMAC(value)
		case "ip":
			current.IP = value
		case "name":
			current.Name = value
		case "notes":
			current.Notes = value
		case "hostname":
			current.Hostname = value
		case "vendor":
			current.Vendor = value
		}
	}
	if err := scanner.Err(); err != nil {
		return devices, fmt.Errorf("read known devices: %w", err)
	}
	if current.Name != "" || current.MAC != "" || current.IP != "" {
		devices = append(devices, current)
	}
	return devices, nil
}
