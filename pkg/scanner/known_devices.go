package scanner

import (
	"bufio"
	"os"
	"strings"
)

type KnownDevice struct {
	MAC      string
	IP       string
	Name     string
	Notes    string
	Hostname string
	Vendor   string
}

func LoadKnownDevices(path string) ([]KnownDevice, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseKnownDevicesYAML(file)
}

func ApplyKnownDevices(devices []Device, known []KnownDevice) []Device {
	if len(known) == 0 || len(devices) == 0 {
		return devices
	}
	byMAC := make(map[string]KnownDevice)
	byIP := make(map[string]KnownDevice)
	for _, entry := range known {
		if entry.MAC != "" {
			byMAC[normalizeMAC(entry.MAC)] = entry
		}
		if entry.IP != "" {
			byIP[entry.IP] = entry
		}
	}
	for i := range devices {
		device := &devices[i]
		knownEntry := KnownDevice{}
		if device.MAC != "" {
			if entry, ok := byMAC[normalizeMAC(device.MAC)]; ok {
				knownEntry = entry
			}
		}
		if knownEntry == (KnownDevice{}) && device.IP != "" {
			if entry, ok := byIP[device.IP]; ok {
				knownEntry = entry
			}
		}
		if knownEntry == (KnownDevice{}) {
			continue
		}
		if device.Name == "" {
			device.Name = knownEntry.Name
		}
		if device.Notes == "" {
			device.Notes = knownEntry.Notes
		}
		if device.Hostname == "" {
			device.Hostname = knownEntry.Hostname
		}
		if device.Vendor == "" || device.Vendor == "Unknown" {
			device.Vendor = knownEntry.Vendor
		}
	}
	return devices
}

func parseKnownDevicesYAML(file *os.File) ([]KnownDevice, error) {
	var devices []KnownDevice
	var current *KnownDevice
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
			if current != nil {
				devices = append(devices, *current)
			}
			current = &KnownDevice{}
			line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
			if line == "" {
				continue
			}
		}
		if current == nil {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"'`)
		switch key {
		case "mac":
			current.MAC = value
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
	if current != nil {
		devices = append(devices, *current)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return devices, nil
}
