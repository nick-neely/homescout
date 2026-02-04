# homescout

Network device and speed monitor for Raspberry Pi (or any Linux host). Discovers LAN devices via ARP and ping, tracks internet performance with periodic speedtests, and writes durable JSON/JSONL logs for downstream analysis. Built for Tailscale exit nodes; designed for reliability over real-time. Written in Go.

## Requirements

- **Go 1.21+** to build.
- **Linux** recommended: ARP and ping-based discovery are disabled on Windows.
- Optional: `ip neigh` or `arp` for MAC resolution; otherwise devices are still listed by IP with best-effort hostname.

## Features

- ARP discovery + bounded-concurrency ping sweep for a /24 subnet.
- MAC vendor lookup with an embedded IEEE OUI database.
- Reverse DNS hostname resolution where possible.
- Speedtest metrics via `github.com/showwin/speedtest-go`.
- Atomic `current.json` plus append-only JSONL logs for history and speedtests.
- Retention controls and optional gzip compression of old history files.
- Optional scheduled scan cadence and Prometheus-style metrics endpoint.

## Quick start

```bash
make build
./bin/homescout --config config.yaml
```

Without a config file, homescout uses defaults (e.g. `output_dir: /var/lib/homescout`, `subnet: auto`). Use `--config /path/to/config.yaml` for production.

## Output layout

All output lives under `output_dir` (default `/var/lib/homescout`):

| Path                               | Description                                               |
| ---------------------------------- | --------------------------------------------------------- |
| `current.json`                     | Latest scan: metadata, devices, stats (atomic overwrite). |
| `history/YYYY-MM-DD.jsonl`         | One JSON object per line, one file per day (append-only). |
| `speedtests.jsonl`                 | One speedtest result per line (append-only).              |
| `speedtests/YYYY-MM-DD.jsonl(.gz)` | Archived speedtests (optional).                           |

History and speedtest files are pruned automatically by retention settings.

## Commands

### Scan (default)

Run a device scan and optionally a speedtest:

```bash
homescout --config /etc/homescout/config.yaml
homescout --config /etc/homescout/config.yaml --with-speedtest   # force speedtest this run
```

Speedtest can also run automatically every N scans via config (`speedtest_every_n_scans`).

### Export

Export speedtest history to JSON or CSV (e.g. for dashboards or spreadsheets):

```bash
homescout --config /etc/homescout/config.yaml --export-days 7 --format json
homescout --config /etc/homescout/config.yaml --export-days 30 --format csv
```

Defaults: `--export-days 7`, `--format json`.

Export device history from the last N days:

```bash
homescout --config /etc/homescout/config.yaml --export-devices-days 7 --format json
homescout --config /etc/homescout/config.yaml --export-devices-days 30 --format csv
```

### Schedule

Run homescout on a fixed cadence using the configured `scan_interval_hint`:

```bash
homescout --config /etc/homescout/config.yaml --schedule
```

### Metrics

Expose Prometheus-style metrics:

```bash
homescout --config /etc/homescout/config.yaml --metrics-addr :9090
```

## Configuration

homescout reads a simple YAML config and supports environment overrides with the `HOMESCOUT_` prefix (e.g. `HOMESCOUT_OUTPUT_DIR`, `HOMESCOUT_SUBNET`). Order: defaults → YAML → env → CLI flags. Copy `config.sample.yaml` to `config.yaml` to get started.

Example `config.yaml`:

```yaml
output_dir: /var/lib/homescout
subnet: auto
scan_interval_hint: 300
schedule_scans: false
metrics_addr: :9090
speedtest_every_n_scans: 12
retention_days: 30
speedtest_retention_days: 90
speedtest_archive_days: 30
speedtest_archive_compression_days: 90
history_compression_days: 7
known_devices_file: /etc/homescout/known_devices.yaml
```

| Key                                  | Purpose                                                           |
| ------------------------------------ | ----------------------------------------------------------------- |
| `output_dir`                         | Directory for `current.json`, `history/`, and `speedtests.jsonl`. |
| `subnet`                             | CIDR to scan (e.g. `192.168.1.0/24`) or `auto` to detect.         |
| `scan_interval_hint`                 | Scan cadence in seconds (metadata only).                          |
| `schedule_scans`                     | Enable scheduled scanning mode.                                   |
| `metrics_addr`                       | Listen address for Prometheus metrics (empty disables).           |
| `speedtest_every_n_scans`            | Run speedtest every N scans.                                      |
| `retention_days`                     | Days to keep history files.                                       |
| `speedtest_retention_days`           | Days to keep speedtest lines.                                     |
| `speedtest_archive_days`             | Archive speedtests older than N days into `speedtests/`.          |
| `speedtest_archive_compression_days` | Gzip archived speedtests older than N days.                       |
| `history_compression_days`           | Gzip history files older than N days (0 disables).                |
| `known_devices_file`                 | Optional YAML with friendly names/notes per device.               |

### Known devices

Optional metadata (names, notes, vendor overrides) is merged into scan output from a file at `known_devices_file`. Entries can use `mac`, `ip`, `name`, `notes`, `hostname`, or `vendor`. MAC entries take precedence.

Example `/etc/homescout/known_devices.yaml`:

```yaml
devices:
  - mac: "AA:BB:CC:DD:EE:FF"
    name: "Living Room TV"
    notes: "Reserved DHCP lease"
    vendor: "Samsung Electronics"
  - ip: "192.168.1.20"
    name: "NAS"
    hostname: "nas.local"
```

Vendor lookups use an embedded IEEE OUI database (no network calls).

## Deployment

### Cron

Run a scan every 5 minutes and speedtest hourly:

```cron
*/5 * * * * /usr/local/bin/homescout --config /etc/homescout/config.yaml >> /var/log/homescout.log 2>&1
0 * * * * /usr/local/bin/homescout --config /etc/homescout/config.yaml --with-speedtest >> /var/log/homescout.log 2>&1
```

### systemd

`/etc/systemd/system/homescout.service`:

```ini
[Unit]
Description=Homescout scan
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/homescout --config /etc/homescout/config.yaml
```

`/etc/systemd/system/homescout.timer`:

```ini
[Unit]
Description=Run homescout every 5 minutes

[Timer]
OnBootSec=2m
OnUnitActiveSec=5m
Persistent=true

[Install]
WantedBy=timers.target
```

Enable:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now homescout.timer
```

### Install on Raspberry Pi

```bash
make build
sudo make install-pi
```

Build as your user (so Go is in PATH), then install with sudo. Installs to `/usr/local/bin/homescout`.

## Syncing data

- **Tailscale Drive**: set `output_dir` to a mounted Taildrive path so JSON logs are written directly to the share.
- **rsync**: copy output to another host for analysis:

  ```bash
  rsync -avz /var/lib/homescout/ user@server:/srv/homescout/
  ```

## Analysis examples

Last 7 days of download Mbps:

```bash
tail -n 168 /var/lib/homescout/speedtests.jsonl | jq -s '.[].download_mbps'
```

Average download over all speedtests:

```bash
jq -s 'map(.download_mbps) | add/length' /var/lib/homescout/speedtests.jsonl
```

Filter by date:

```bash
grep "2026-02-0[1-7]" /var/lib/homescout/speedtests.jsonl
```

Export speedtests:

```bash
homescout --export-days 30 --format csv > speedtests.csv
```

## Build and test

```bash
make build    # → bin/homescout
make test     # go test ./...
```

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to get started and submit changes.

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
