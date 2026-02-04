# homescout
Network device &amp; speed monitor for Raspberry Pi. Discovers LAN devices via ARP/ping, tracks internet performance, and writes durable JSON logs for downstream analysis. Built for Tailscale exit nodes, designed for reliability over real-time. Written in Go.

## Build
```bash
make build
```

## Test
```bash
make test
```

## Install (Raspberry Pi)
```bash
make install-pi
```

## Configuration
homescout reads a simple YAML config file and supports environment overrides (`HOMESCOUT_` prefix).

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

### Known devices
Optional known-device metadata can be merged into scan output via `known_devices_path`. The loader understands a simple list of entries with `mac`, `ip`, `name`, `notes`, `hostname`, or `vendor` fields.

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

Vendor lookups are resolved locally from the embedded, trimmed IEEE OUI database (no network calls required).

## Cron example
Run a scan every 10 minutes and a speedtest every 8 scans:
```cron
*/10 * * * * /usr/local/bin/homescout -config /etc/homescout/config.yaml
```

## systemd example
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

## Tailscale Drive / rsync notes
- **Tailscale Drive**: point `output_dir` to a mounted Taildrive path and let homescout write JSON logs directly.
- **rsync**: sync `/var/lib/homescout` to another host for analysis.
  ```bash
  rsync -avz /var/lib/homescout/ user@server:/srv/homescout/
  ```

## Example queries
List currently reachable devices:
```bash
jq -r '.devices[] | select(.reachable) | "\(.ip) \(.mac) \(.vendor) \(.name)"' /var/lib/homescout/current.json
```

Show devices seen in the last 24 hours:
```bash
jq -r '.devices[] | "\(.ip) \(.mac) \(.vendor) \(.name)"' /var/lib/homescout/history/*.json | sort -u
```

Summarize speedtest history:
```bash
jq -r '"\(.timestamp) down=\(.result.download.Mbps) up=\(.result.upload.Mbps) ping=\(.result.ping.Latency)"' /var/lib/homescout/speedtests/*.json
```
