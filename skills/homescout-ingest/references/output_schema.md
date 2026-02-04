# Homescout Output Schema

This reference summarizes the JSON structures used in Homescout output files.

## Snapshot (`current.json` and history JSONL entries)

Top-level keys:

- `metadata` (object): scan metadata
- `devices` (array): device records for the scan
- `speedtest` (object, optional): speedtest results when included
- `stats` (object): scan-level statistics

## Metadata

- `version` (string): Homescout version
- `scan_id` (string): unique scan ID
- `scan_type` (string): scan type descriptor
- `timestamp` (RFC3339 string): scan time in UTC
- `hostname` (string): host running Homescout
- `tailscale_ip` (string, optional): tailscale IP of host
- `local_ip` (string): local IP of host
- `subnet_scanned` (string): CIDR scanned
- `scan_duration_ms` (number): scan duration in milliseconds
- `device_count` (number): total devices in scan
- `speedtest_included` (boolean): true when speedtest is present
- `rolling_avg_7d` (number, optional): 7-day rolling average (Mbps)
- `percentile_95` (number, optional): 95th percentile (Mbps)

## Device

- `ip` (string): device IP
- `mac` (string, optional): MAC address
- `vendor` (string, optional): vendor from OUI lookup
- `hostname` (string, optional): hostname from scan
- `friendly_name` (string, optional): configured friendly name
- `notes` (string, optional): configured notes
- `status` (string): online/offline
- `status_changed_at` (RFC3339 string): when status last changed
- `status_duration_seconds` (number): duration in current status
- `response_time_ms` (number, optional): response time in ms
- `first_seen` (RFC3339 string): first observed time
- `last_seen` (RFC3339 string): last observed time
- `last_seen_age_seconds` (number): age since last seen
- `times_seen` (number): total sightings

## Speedtest

- `timestamp` (RFC3339 string): speedtest time
- `server` (string): server name
- `server_id` (string): server ID
- `latency_ms` (number): latency in ms
- `jitter_ms` (number): jitter in ms
- `download_mbps` (number): download speed
- `upload_mbps` (number): upload speed
- `degraded` (boolean, optional): degraded flag

## Stats

- `total_devices_ever_seen` (number): total unique devices
- `new_devices_this_scan` (number): new devices in this scan
- `offline_devices` (number): offline devices in this scan
- `avg_response_time_ms` (number): average response time
