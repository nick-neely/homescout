package scanner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"homescout/pkg/output"
)

var ErrNoNetwork = errors.New("no network interface detected")

// KnownDevice represents a friendly mapping.
type KnownDevice struct {
	MAC      string
	IP       string
	Name     string
	Notes    string
	Hostname string
	Vendor   string
}

type ScanResult struct {
	Devices   []output.Device
	Subnet    string
	LocalIP   string
	Timestamp time.Time
	Duration  time.Duration
	Stats     output.Stats
	DeviceMap map[string]output.Device
}

func Scan(ctx context.Context, subnet string, known []KnownDevice, previous *output.Snapshot) (ScanResult, error) {
	if runtime.GOOS == "windows" {
		return ScanResult{}, errors.New("scanner not supported on windows")
	}

	localIP, detectedSubnet, err := detectLocalIP(subnet)
	if err != nil {
		return ScanResult{}, err
	}
	if subnet == "auto" {
		subnet = detectedSubnet
	}

	start := time.Now()
	scanTime := start.UTC()
	arpEntries := arpScan(ctx)
	responsive := pingSweep(ctx, subnet)

	knownMap := mapKnownDevices(known)
	previousMap := buildPreviousMap(previous)

	devices := mergeResults(responsive, arpEntries, knownMap, previousMap, scanTime)
	stats := computeStats(devices, previousMap)

	return ScanResult{
		Devices:   devices,
		Subnet:    subnet,
		LocalIP:   localIP,
		Timestamp: scanTime,
		Duration:  time.Since(start),
		Stats:     stats,
		DeviceMap: previousMap,
	}, nil
}

func detectLocalIP(subnet string) (string, string, error) {
	localIP, detectedSubnet, err := detectLocalIPFromSystem()
	if err != nil {
		return "", "", err
	}
	if subnet != "auto" {
		_, _, err := net.ParseCIDR(subnet)
		if err != nil {
			return "", "", fmt.Errorf("parse subnet: %w", err)
		}
		return localIP, subnet, nil
	}
	return localIP, detectedSubnet, nil
}

func detectLocalIPFromSystem() (string, string, error) {
	cmd := exec.Command("ip", "-4", "addr", "show")
	output, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("detect subnet: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "inet ") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			cidr := fields[1]
			if strings.HasPrefix(cidr, "127.") {
				continue
			}
			ip, _, err := net.ParseCIDR(cidr)
			if err != nil {
				continue
			}
			return ip.String(), cidr, nil
		}
	}
	return "", "", ErrNoNetwork
}

func arpScan(ctx context.Context) map[string]string {
	entries := make(map[string]string)
	if runtime.GOOS == "windows" {
		return entries
	}

	commands := [][]string{
		{"ip", "neigh"},
		{"arp", "-an"},
	}

	for _, args := range commands {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		parseARPOutput(string(out), entries)
		if len(entries) > 0 {
			break
		}
	}
	if len(entries) == 0 {
		log.Printf("arp scan produced no entries")
	}
	return entries
}

func parseARPOutput(output string, entries map[string]string) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.Contains(line, "lladdr") {
			fields := strings.Fields(line)
			if len(fields) < 5 {
				continue
			}
			ip := fields[0]
			mac := fields[4]
			entries[ip] = normalizeMAC(mac)
			continue
		}
		if strings.HasPrefix(line, "?") && strings.Contains(line, " at ") {
			parts := strings.Split(line, " ")
			if len(parts) < 4 {
				continue
			}
			ip := strings.Trim(parts[1], "()")
			mac := parts[3]
			entries[ip] = normalizeMAC(mac)
		}
	}
}

func pingSweep(ctx context.Context, subnet string) map[string]int64 {
	responsive := make(map[string]int64)
	_, cidr, err := net.ParseCIDR(subnet)
	if err != nil {
		return responsive
	}

	ips := hosts(cidr)
	var mu sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 64)

	for _, ip := range ips {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			select {
			case semaphore <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-semaphore }()

			start := time.Now()
			cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", "1", ip)
			if err := cmd.Run(); err != nil {
				return
			}
			latency := time.Since(start).Milliseconds()

			mu.Lock()
			responsive[ip] = latency
			mu.Unlock()
		}(ip)
	}

	wg.Wait()
	return responsive
}

func hosts(cidr *net.IPNet) []string {
	var ips []string
	ip := cidr.IP.To4()
	if ip == nil {
		return ips
	}
	mask := cidr.Mask
	network := ip.Mask(mask)
	broadcast := make(net.IP, len(network))
	copy(broadcast, network)
	for i := range broadcast {
		broadcast[i] |= ^mask[i]
	}

	for ip := incrementIP(network); !ip.Equal(broadcast); ip = incrementIP(ip) {
		ips = append(ips, ip.String())
	}
	return ips
}

func incrementIP(ip net.IP) net.IP {
	dup := make(net.IP, len(ip))
	copy(dup, ip)
	for i := len(dup) - 1; i >= 0; i-- {
		dup[i]++
		if dup[i] != 0 {
			break
		}
	}
	return dup
}

func mergeResults(responsive map[string]int64, arpEntries map[string]string, known map[string]KnownDevice, previous map[string]output.Device, scanTime time.Time) []output.Device {
	vendorLookup := loadOUI()
	seen := make(map[string]bool)
	var devices []output.Device

	for ip, latency := range responsive {
		mac := arpEntries[ip]
		vendor := ouiVendor(mac, vendorLookup)
		device := buildDevice(ip, mac, vendor, "online", latency, known, previous, scanTime)
		devices = append(devices, device)
		seen[ip] = true
	}

	for ip, mac := range arpEntries {
		if seen[ip] {
			continue
		}
		vendor := ouiVendor(mac, vendorLookup)
		device := buildDevice(ip, mac, vendor, "offline", 0, known, previous, scanTime)
		devices = append(devices, device)
	}

	for _, device := range previous {
		if _, ok := arpEntries[device.IP]; ok {
			continue
		}
		if _, ok := responsive[device.IP]; ok {
			continue
		}
		if device.Status != "offline" {
			device.Status = "offline"
			device.StatusChangedAt = scanTime
		}
		device.ResponseTimeMS = 0
		devices = append(devices, device)
	}

	sort.Slice(devices, func(i, j int) bool {
		return devices[i].IP < devices[j].IP
	})

	updateDeviceInsights(devices, scanTime)
	return devices
}

func buildDevice(ip, mac, vendor, status string, latency int64, known map[string]KnownDevice, previous map[string]output.Device, scanTime time.Time) output.Device {
	key := deviceKey(ip, mac)
	device, found := previous[key]
	if !found {
		device = output.Device{
			IP:              ip,
			MAC:             mac,
			Vendor:          vendor,
			Status:          status,
			StatusChangedAt: scanTime,
			FirstSeen:       scanTime,
			LastSeen:        scanTime,
			TimesSeen:       1,
		}
	} else {
		device.LastSeen = scanTime
		if device.Status != status {
			device.Status = status
			device.StatusChangedAt = scanTime
		} else if device.StatusChangedAt.IsZero() {
			device.StatusChangedAt = scanTime
		}
		if status == "online" {
			device.TimesSeen++
		}
		if device.MAC == "" {
			device.MAC = mac
		}
		if device.Vendor == "" {
			device.Vendor = vendor
		}
	}

	device.ResponseTimeMS = latency
	device.Hostname = resolveHostname(ip)
	if knownDevice, ok := known[key]; ok {
		if knownDevice.Name != "" {
			device.FriendlyName = knownDevice.Name
		}
		if knownDevice.Notes != "" {
			device.Notes = knownDevice.Notes
		}
		if knownDevice.Hostname != "" && device.Hostname == "" {
			device.Hostname = knownDevice.Hostname
		}
		if knownDevice.Vendor != "" && (device.Vendor == "" || strings.EqualFold(device.Vendor, "unknown")) {
			device.Vendor = knownDevice.Vendor
		}
	}

	return device
}

func updateDeviceInsights(devices []output.Device, scanTime time.Time) {
	for i := range devices {
		if devices[i].StatusChangedAt.IsZero() {
			devices[i].StatusChangedAt = scanTime
		}
		devices[i].StatusDurationSeconds = int64(scanTime.Sub(devices[i].StatusChangedAt).Seconds())
		devices[i].LastSeenAgeSeconds = int64(scanTime.Sub(devices[i].LastSeen).Seconds())
		if devices[i].LastSeenAgeSeconds < 0 {
			devices[i].LastSeenAgeSeconds = 0
		}
		if devices[i].StatusDurationSeconds < 0 {
			devices[i].StatusDurationSeconds = 0
		}
	}
}

func resolveHostname(ip string) string {
	addrs, err := net.LookupAddr(ip)
	if err != nil || len(addrs) == 0 {
		return ""
	}
	return strings.TrimSuffix(addrs[0], ".")
}

func deviceKey(ip, mac string) string {
	if mac != "" {
		return normalizeMAC(mac)
	}
	return ip
}

func normalizeMAC(mac string) string {
	return strings.ToLower(strings.ReplaceAll(mac, "-", ":"))
}

func buildPreviousMap(previous *output.Snapshot) map[string]output.Device {
	mapByKey := make(map[string]output.Device)
	if previous == nil {
		return mapByKey
	}
	for _, device := range previous.Devices {
		key := deviceKey(device.IP, device.MAC)
		mapByKey[key] = device
	}
	return mapByKey
}

func mapKnownDevices(known []KnownDevice) map[string]KnownDevice {
	mapping := make(map[string]KnownDevice)
	for _, device := range known {
		key := deviceKey(device.IP, device.MAC)
		mapping[key] = device
	}
	return mapping
}

func computeStats(devices []output.Device, previous map[string]output.Device) output.Stats {
	var totalResponse int64
	var responseCount int
	newDevices := 0
	offline := 0
	allSeen := make(map[string]bool)
	for key := range previous {
		allSeen[key] = true
	}

	for _, device := range devices {
		key := deviceKey(device.IP, device.MAC)
		allSeen[key] = true
		if _, ok := previous[key]; !ok {
			newDevices++
		}
		if device.Status == "offline" {
			offline++
		} else if device.ResponseTimeMS > 0 {
			responseCount++
			totalResponse += device.ResponseTimeMS
		}
	}

	avgResponse := 0.0
	if responseCount > 0 {
		avgResponse = float64(totalResponse) / float64(responseCount)
	}

	return output.Stats{
		TotalDevicesEverSeen: len(allSeen),
		NewDevicesThisScan:   newDevices,
		OfflineDevices:       offline,
		AvgResponseTimeMS:    avgResponse,
	}
}
