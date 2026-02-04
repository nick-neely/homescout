package output

import "time"

// Snapshot is the primary output JSON structure.
type Snapshot struct {
	Metadata  Metadata         `json:"metadata"`
	Devices   []Device         `json:"devices"`
	Speedtest *SpeedtestResult `json:"speedtest,omitempty"`
	Stats     Stats            `json:"stats"`
}

type Metadata struct {
	Version           string    `json:"version"`
	ScanID            string    `json:"scan_id"`
	ScanType          string    `json:"scan_type"`
	Timestamp         time.Time `json:"timestamp"`
	Hostname          string    `json:"hostname"`
	TailscaleIP       string    `json:"tailscale_ip,omitempty"`
	LocalIP           string    `json:"local_ip"`
	SubnetScanned     string    `json:"subnet_scanned"`
	ScanDurationMS    int64     `json:"scan_duration_ms"`
	DeviceCount       int       `json:"device_count"`
	SpeedtestIncluded bool      `json:"speedtest_included"`
	RollingAvg7D      float64   `json:"rolling_avg_7d,omitempty"`
	Percentile95      float64   `json:"percentile_95,omitempty"`
}

type Device struct {
	IP                    string    `json:"ip"`
	MAC                   string    `json:"mac,omitempty"`
	Vendor                string    `json:"vendor,omitempty"`
	Hostname              string    `json:"hostname,omitempty"`
	FriendlyName          string    `json:"friendly_name,omitempty"`
	Notes                 string    `json:"notes,omitempty"`
	Status                string    `json:"status"`
	StatusChangedAt       time.Time `json:"status_changed_at"`
	StatusDurationSeconds int64     `json:"status_duration_seconds"`
	ResponseTimeMS        int64     `json:"response_time_ms,omitempty"`
	FirstSeen             time.Time `json:"first_seen"`
	LastSeen              time.Time `json:"last_seen"`
	LastSeenAgeSeconds    int64     `json:"last_seen_age_seconds"`
	TimesSeen             int       `json:"times_seen"`
}

type SpeedtestResult struct {
	Timestamp    time.Time `json:"timestamp"`
	Server       string    `json:"server"`
	ServerID     string    `json:"server_id"`
	LatencyMS    float64   `json:"latency_ms"`
	JitterMS     float64   `json:"jitter_ms"`
	DownloadMbps float64   `json:"download_mbps"`
	UploadMbps   float64   `json:"upload_mbps"`
	Degraded     bool      `json:"degraded,omitempty"`
}

type Stats struct {
	TotalDevicesEverSeen int     `json:"total_devices_ever_seen"`
	NewDevicesThisScan   int     `json:"new_devices_this_scan"`
	OfflineDevices       int     `json:"offline_devices"`
	AvgResponseTimeMS    float64 `json:"avg_response_time_ms"`
}
