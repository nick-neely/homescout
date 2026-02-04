package metrics

import (
	"fmt"
	"net/http"
	"sync"

	"homescout/pkg/output"
)

// Collector stores the latest snapshot for metrics emission.
type Collector struct {
	mu         sync.RWMutex
	snapshot   *output.Snapshot
	scansTotal int64
}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) Update(snapshot output.Snapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.snapshot = &snapshot
	c.scansTotal++
}

func (c *Collector) Handler() http.Handler {
	return http.HandlerFunc(c.serveHTTP)
}

func (c *Collector) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/metrics" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")

	c.mu.RLock()
	snapshot := c.snapshot
	scansTotal := c.scansTotal
	c.mu.RUnlock()

	fmt.Fprintln(w, "# HELP homescout_scans_total Total number of completed scans.")
	fmt.Fprintln(w, "# TYPE homescout_scans_total counter")
	fmt.Fprintf(w, "homescout_scans_total %d\n", scansTotal)

	if snapshot == nil {
		return
	}

	fmt.Fprintln(w, "# HELP homescout_last_scan_timestamp_seconds Unix timestamp of the last scan.")
	fmt.Fprintln(w, "# TYPE homescout_last_scan_timestamp_seconds gauge")
	fmt.Fprintf(w, "homescout_last_scan_timestamp_seconds %d\n", snapshot.Metadata.Timestamp.Unix())

	fmt.Fprintln(w, "# HELP homescout_scan_duration_ms Duration of the last scan in milliseconds.")
	fmt.Fprintln(w, "# TYPE homescout_scan_duration_ms gauge")
	fmt.Fprintf(w, "homescout_scan_duration_ms %d\n", snapshot.Metadata.ScanDurationMS)

	fmt.Fprintln(w, "# HELP homescout_device_count Count of devices in the last scan.")
	fmt.Fprintln(w, "# TYPE homescout_device_count gauge")
	fmt.Fprintf(w, "homescout_device_count %d\n", snapshot.Metadata.DeviceCount)

	fmt.Fprintln(w, "# HELP homescout_device_offline_count Count of offline devices in the last scan.")
	fmt.Fprintln(w, "# TYPE homescout_device_offline_count gauge")
	fmt.Fprintf(w, "homescout_device_offline_count %d\n", snapshot.Stats.OfflineDevices)

	online := snapshot.Metadata.DeviceCount - snapshot.Stats.OfflineDevices
	fmt.Fprintln(w, "# HELP homescout_device_online_count Count of online devices in the last scan.")
	fmt.Fprintln(w, "# TYPE homescout_device_online_count gauge")
	fmt.Fprintf(w, "homescout_device_online_count %d\n", online)

	fmt.Fprintln(w, "# HELP homescout_device_new_count Count of new devices in the last scan.")
	fmt.Fprintln(w, "# TYPE homescout_device_new_count gauge")
	fmt.Fprintf(w, "homescout_device_new_count %d\n", snapshot.Stats.NewDevicesThisScan)

	fmt.Fprintln(w, "# HELP homescout_avg_response_time_ms Average ping response time in milliseconds.")
	fmt.Fprintln(w, "# TYPE homescout_avg_response_time_ms gauge")
	fmt.Fprintf(w, "homescout_avg_response_time_ms %.2f\n", snapshot.Stats.AvgResponseTimeMS)

	if snapshot.Speedtest != nil {
		writeSpeedtestMetrics(w, snapshot.Speedtest)
	}
}

func writeSpeedtestMetrics(w http.ResponseWriter, speedtest *output.SpeedtestResult) {
	fmt.Fprintln(w, "# HELP homescout_speedtest_timestamp_seconds Unix timestamp of the last speedtest.")
	fmt.Fprintln(w, "# TYPE homescout_speedtest_timestamp_seconds gauge")
	fmt.Fprintf(w, "homescout_speedtest_timestamp_seconds %d\n", speedtest.Timestamp.Unix())

	fmt.Fprintln(w, "# HELP homescout_speedtest_latency_ms Last speedtest latency in milliseconds.")
	fmt.Fprintln(w, "# TYPE homescout_speedtest_latency_ms gauge")
	fmt.Fprintf(w, "homescout_speedtest_latency_ms %.2f\n", speedtest.LatencyMS)

	fmt.Fprintln(w, "# HELP homescout_speedtest_jitter_ms Last speedtest jitter in milliseconds.")
	fmt.Fprintln(w, "# TYPE homescout_speedtest_jitter_ms gauge")
	fmt.Fprintf(w, "homescout_speedtest_jitter_ms %.2f\n", speedtest.JitterMS)

	fmt.Fprintln(w, "# HELP homescout_speedtest_download_mbps Last speedtest download throughput in Mbps.")
	fmt.Fprintln(w, "# TYPE homescout_speedtest_download_mbps gauge")
	fmt.Fprintf(w, "homescout_speedtest_download_mbps %.2f\n", speedtest.DownloadMbps)

	fmt.Fprintln(w, "# HELP homescout_speedtest_upload_mbps Last speedtest upload throughput in Mbps.")
	fmt.Fprintln(w, "# TYPE homescout_speedtest_upload_mbps gauge")
	fmt.Fprintf(w, "homescout_speedtest_upload_mbps %.2f\n", speedtest.UploadMbps)

	fmt.Fprintln(w, "# HELP homescout_speedtest_degraded Whether the last speedtest is degraded (1 = true).")
	fmt.Fprintln(w, "# TYPE homescout_speedtest_degraded gauge")
	if speedtest.Degraded {
		fmt.Fprintln(w, "homescout_speedtest_degraded 1")
	} else {
		fmt.Fprintln(w, "homescout_speedtest_degraded 0")
	}
}
