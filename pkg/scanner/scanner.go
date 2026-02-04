package scanner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrNoNetwork = errors.New("no active network interface")

const (
	defaultPingConcurrency = 64
	defaultPingTimeout     = 1 * time.Second
)

type Config struct {
	Interface       string
	Subnet          string
	PingConcurrency int
	PingTimeout     time.Duration
	LookupVendors   bool
}

type Device struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac,omitempty"`
	Hostname  string `json:"hostname,omitempty"`
	Vendor    string `json:"vendor,omitempty"`
	Reachable bool   `json:"reachable"`
}

type Result struct {
	ScannedAt time.Time `json:"scanned_at"`
	Network   string    `json:"network"`
	Devices   []Device  `json:"devices"`
}

type Scanner struct {
	cfg Config
}

func New(cfg Config) *Scanner {
	if cfg.PingConcurrency <= 0 {
		cfg.PingConcurrency = defaultPingConcurrency
	}
	if cfg.PingTimeout <= 0 {
		cfg.PingTimeout = defaultPingTimeout
	}
	return &Scanner{cfg: cfg}
}

func (s *Scanner) Scan(ctx context.Context) (Result, error) {
	var ipNet *net.IPNet
	if s.cfg.Subnet != "" {
		_, parsed, err := net.ParseCIDR(s.cfg.Subnet)
		if err != nil {
			return Result{}, err
		}
		ipNet = parsed
	} else {
		_, detected, err := pickInterface(s.cfg.Interface)
		if err != nil {
			return Result{}, err
		}
		if detected == nil {
			return Result{}, ErrNoNetwork
		}
		ipNet = detected
	}
	addresses, err := hostsInCIDR(ipNet)
	if err != nil {
		return Result{}, err
	}

	reachable := s.pingSweep(ctx, addresses)
	arpEntries := readARPTable(s.cfg.Interface)

	devices := mergeDevices(reachable, arpEntries, s.cfg.LookupVendors)
	sort.Slice(devices, func(i, j int) bool {
		return devices[i].IP < devices[j].IP
	})

	return Result{
		ScannedAt: time.Now().UTC(),
		Network:   ipNet.String(),
		Devices:   devices,
	}, nil
}

func pickInterface(name string) (*net.Interface, *net.IPNet, error) {
	var ifaces []net.Interface
	if name != "" {
		iface, err := net.InterfaceByName(name)
		if err != nil {
			return nil, nil, err
		}
		ifaces = []net.Interface{*iface}
	} else {
		all, err := net.Interfaces()
		if err != nil {
			return nil, nil, err
		}
		ifaces = all
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			ipv4 := ipNet.IP.To4()
			if ipv4 == nil {
				continue
			}
			return &iface, &net.IPNet{IP: ipv4, Mask: ipNet.Mask}, nil
		}
	}
	return nil, nil, ErrNoNetwork
}

func hostsInCIDR(ipNet *net.IPNet) ([]net.IP, error) {
	if ipNet == nil {
		return nil, errors.New("missing network")
	}
	ip := ipNet.IP.Mask(ipNet.Mask)
	var hosts []net.IP
	for ip := ip; ipNet.Contains(ip); ip = nextIP(ip) {
		copyIP := make(net.IP, len(ip))
		copy(copyIP, ip)
		hosts = append(hosts, copyIP)
	}
	if len(hosts) <= 2 {
		return nil, fmt.Errorf("network too small: %s", ipNet.String())
	}
	return hosts[1 : len(hosts)-1], nil
}

func nextIP(ip net.IP) net.IP {
	next := make(net.IP, len(ip))
	copy(next, ip)
	for j := len(next) - 1; j >= 0; j-- {
		next[j]++
		if next[j] != 0 {
			break
		}
	}
	return next
}

func (s *Scanner) pingSweep(ctx context.Context, hosts []net.IP) map[string]bool {
	limit := s.cfg.PingConcurrency
	sem := make(chan struct{}, limit)
	results := make(map[string]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, host := range hosts {
		ip := host.String()
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			if pingHost(ctx, ip, s.cfg.PingTimeout) {
				mu.Lock()
				results[ip] = true
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return results
}

func pingHost(ctx context.Context, ip string, timeout time.Duration) bool {
	if runtime.GOOS == "windows" {
		return false
	}
	seconds := int(timeout.Seconds())
	if seconds <= 0 {
		seconds = 1
	}
	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", fmt.Sprintf("%d", seconds), ip)
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

type arpEntry struct {
	IP  string
	MAC string
}

var (
	arpIPNeighRegex = regexp.MustCompile(`^(?P<ip>\S+)\s+dev\s+\S+\s+lladdr\s+(?P<mac>[0-9a-f:]{17})`)
	arpArpRegex     = regexp.MustCompile(`\((?P<ip>\S+)\)\s+at\s+(?P<mac>[0-9a-f:]{17})`)
)

func readARPTable(iface string) []arpEntry {
	if runtime.GOOS == "windows" {
		return nil
	}
	entries, err := readIPNeigh()
	if err == nil {
		return entries
	}
	return readARP()
}

func readIPNeigh() ([]arpEntry, error) {
	cmd := exec.Command("ip", "neigh")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseARPOutput(string(output), arpIPNeighRegex)
}

func readARP() []arpEntry {
	cmd := exec.Command("arp", "-an")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	entries, _ := parseARPOutput(string(output), arpArpRegex)
	return entries
}

func parseARPOutput(raw string, regex *regexp.Regexp) ([]arpEntry, error) {
	var entries []arpEntry
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := strings.ToLower(scanner.Text())
		match := regex.FindStringSubmatch(line)
		if len(match) == 0 {
			continue
		}
		ip := match[regex.SubexpIndex("ip")]
		mac := match[regex.SubexpIndex("mac")]
		entries = append(entries, arpEntry{IP: ip, MAC: mac})
	}
	return entries, scanner.Err()
}

func mergeDevices(reachable map[string]bool, arp []arpEntry, lookupVendors bool) []Device {
	devices := make(map[string]*Device)
	for ip := range reachable {
		devices[ip] = &Device{IP: ip, Reachable: true}
	}
	for _, entry := range arp {
		device, ok := devices[entry.IP]
		if !ok {
			device = &Device{IP: entry.IP}
			devices[entry.IP] = device
		}
		device.MAC = entry.MAC
		if lookupVendors {
			device.Vendor = lookupVendor(entry.MAC)
		}
	}
	for _, device := range devices {
		device.Hostname = reverseDNS(device.IP)
	}

	var list []Device
	for _, device := range devices {
		list = append(list, *device)
	}
	return list
}

func reverseDNS(ip string) string {
	addrs, err := net.LookupAddr(ip)
	if err != nil || len(addrs) == 0 {
		return ""
	}
	return strings.TrimSuffix(addrs[0], ".")
}

var (
	vendorCacheMu sync.Mutex
	vendorCache   = map[string]string{}
)

func lookupVendor(mac string) string {
	prefix := strings.ToUpper(strings.ReplaceAll(mac, ":", ""))
	if len(prefix) < 6 {
		return ""
	}
	prefix = prefix[:6]
	vendorCacheMu.Lock()
	if vendor, ok := vendorCache[prefix]; ok {
		vendorCacheMu.Unlock()
		return vendor
	}
	vendorCacheMu.Unlock()

	vendor := lookupVendorRemote(mac)
	if vendor == "" {
		vendor = "Unknown"
	}
	vendorCacheMu.Lock()
	vendorCache[prefix] = vendor
	vendorCacheMu.Unlock()
	return vendor
}

func lookupVendorRemote(mac string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "curl", "-fsS", fmt.Sprintf("https://api.macvendors.com/%s", mac))
	output, err := cmd.Output()
	if err != nil {
		log.Printf("vendor lookup failed for %s: %v", mac, err)
		return ""
	}
	return strings.TrimSpace(string(output))
}
