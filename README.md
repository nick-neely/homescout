# homescout

Network device and speed monitor for Raspberry Pi (or any Linux host). Discovers LAN devices via ARP and ping, tracks internet performance with periodic speedtests, and writes durable JSON/JSONL logs for downstream analysis. Built for Tailscale exit nodes; designed for reliability over real-time. Written in Go.

## Requirements

- **Go 1.21+** to build.
- **Linux** recommended: ARP and ping-based discovery are disabled on Windows.
- Optional: `ip neigh` or `arp` for MAC resolution; otherwise devices are still listed by IP with best-effort hostname.

## Quick start

```bash
make build
./bin/homescout -config config.yaml
```

Without a config file, homescout uses defaults (e.g. `output_dir: data`, `subnet` from the first interface). Use `-config /path/to/config.yaml` for production.

## Output layout

All output lives under `output_dir` (default `data/`):

| Path                       | Description                                                  |
| -------------------------- | ------------------------------------------------------------ |
| `current.json`             | Latest scan: timestamp, network, devices (atomic overwrite). |
| `history/YYYY-MM-DD.jsonl` | One JSON object per line, one file per day (append-only).    |
| `speedtests.jsonl`         | One speedtest result per line (append-only).                 |

History and speedtest files are pruned automatically by retention settings.

## Commands

### Scan (default)

Run a device scan and optionally a speedtest:

```bash
homescout -config /etc/homescout/config.yaml
homescout -config /etc/homescout/config.yaml -with-speedtest   # force speedtest this run
```

Speedtest can also run automatically every N scans via config (`speedtest_every_n_scans`).

### Export

Export speedtest history to JSON or CSV (e.g. for dashboards or spreadsheets):

```bash
homescout export -config /etc/homescout/config.yaml -days 7 -format json
homescout export -config /etc/homescout/config.yaml -days 30 -format csv
```

Defaults: `-days 7`, `-format json`.

## Configuration

homescout reads a simple YAML config and supports environment overrides with the `HOMESCOUT_` prefix (e.g. `HOMESCOUT_OUTPUT_DIR`, `HOMESCOUT_SUBNET`). Order: defaults → YAML → env → CLI flags.

Example `config.yaml`:

```yaml
output_dir: /var/lib/homescout
subnet: 192.168.1.0/24
interface: eth0
ping_concurrency: 64
ping_timeout_seconds: 1
lookup_vendors: true
retention_days: 30
speedtest_retention_days: 90
speedtest_every_n_scans: 48
known_devices_path: /etc/homescout/known_devices.yaml
run_speedtest: false
```

| Key                        | Purpose                                                            |
| -------------------------- | ------------------------------------------------------------------ |
| `output_dir`               | Directory for `current.json`, `history/`, and `speedtests.jsonl`.  |
| `subnet`                   | CIDR to scan (e.g. `192.168.1.0/24`).                              |
| `interface`                | Network interface for ARP (optional).                              |
| `ping_concurrency`         | Max concurrent pings.                                              |
| `ping_timeout_seconds`     | Ping timeout in seconds.                                           |
| `lookup_vendors`           | Resolve MAC prefixes to vendor names (local OUI DB).               |
| `retention_days`           | Days to keep history files.                                        |
| `speedtest_retention_days` | Days to keep speedtest lines.                                      |
| `speedtest_every_n_scans`  | Run speedtest every N scans (0 = only when `-with-speedtest`).     |
| `known_devices_path`       | Optional YAML with friendly names/notes per device.                |
| `run_speedtest`            | If true, run speedtest on every scan (overrides every-N behavior). |

### Known devices

Optional metadata (names, notes) is merged into scan output from a file at `known_devices_path`. Entries can use `mac`, `ip`, `name`, `notes`, `hostname`, or `vendor`.

Example `/etc/homescout/known_devices.yaml`:

```yaml
devices:
  - mac: "AA:BB:CC:DD:EE:FF"
    name: "Living Room TV"
    notes: "Reserved DHCP lease"
  - ip: "192.168.1.20"
    name: "NAS"
    notes: "Synology"
```

Vendor lookups use an embedded, trimmed IEEE OUI database (no network calls).

## Deployment

### Cron

Run a scan every 10 minutes (speedtest frequency is controlled by `speedtest_every_n_scans` in config):

```cron
*/10 * * * * /usr/local/bin/homescout -config /etc/homescout/config.yaml
```

### systemd

`/etc/systemd/system/homescout.service`:

```ini
[Unit]
Description=HomeScout scan
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/homescout -config /etc/homescout/config.yaml
```

`/etc/systemd/system/homescout.timer`:

```ini
[Unit]
Description=Run homescout every 10 minutes

[Timer]
OnBootSec=2m
OnUnitActiveSec=10m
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
make install-pi
```

Builds and installs to `/usr/local/bin/homescout`.

## Syncing data

- **Tailscale Drive**: set `output_dir` to a mounted Taildrive path so JSON logs are written directly to the share.
- **rsync**: copy output to another host for analysis:

  ```bash
  rsync -avz /var/lib/homescout/ user@server:/srv/homescout/
  ```

## Example queries

List currently reachable devices:

```bash
jq -r '.devices[] | select(.reachable) | "\(.ip) \(.mac) \(.vendor) \(.name)"' /var/lib/homescout/current.json
```

Devices seen in history (e.g. last 24 hours via one day’s file):

```bash
jq -r '.devices[]? | "\(.ip) \(.mac) \(.vendor) \(.name)"' /var/lib/homescout/history/2025-02-03.jsonl | sort -u
```

Summarize speedtest history (latency ms, download/upload Mbps):

```bash
jq -r '"\(.timestamp) latency=\(.result.latency_ms)ms down=\(.result.download_bps/1e6) up=\(.result.upload_bps/1e6) Mbps \(.result.server)"' /var/lib/homescout/speedtests.jsonl
```

## Build and test

```bash
make build    # → bin/homescout
make test     # go test ./...
```
