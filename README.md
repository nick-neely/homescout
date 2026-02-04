# homescout

Network device & speed monitor for Raspberry Pi. Discovers LAN devices via ARP/ping, tracks internet performance, and writes durable JSON logs for downstream analysis. Built for Tailscale exit nodes, designed for reliability over real-time. Written in Go.

## Features

- ARP discovery + bounded-concurrency ping sweep for a /24 subnet.
- MAC vendor lookup with an embedded trimmed IEEE OUI list.
- Reverse DNS hostname resolution where possible.
- Speedtest metrics via `github.com/showwin/speedtest-go`.
- Atomic `current.json` plus append-only JSONL logs for history and speedtests.
- Retention controls and optional gzip compression of old history files.

## Build

```bash
GOOS=linux GOARCH=arm64 go build -o homescout ./cmd/homescout
```

Or use the Makefile:

```bash
make build
```

## Install (Raspberry Pi)

```bash
make install-pi
```

## Cron examples

Run device scan every 5 minutes and speedtest hourly:

```cron
*/5 * * * * /usr/local/bin/homescout --config /etc/homescout/config.yaml >> /var/log/homescout.log 2>&1
0 * * * * /usr/local/bin/homescout --config /etc/homescout/config.yaml --with-speedtest >> /var/log/homescout.log 2>&1
```

## Systemd example

```ini
[Unit]
Description=Homescout device scan

[Service]
Type=oneshot
ExecStart=/usr/local/bin/homescout --config /etc/homescout/config.yaml
```

## Configuration

`config.yaml` is a simple key/value YAML:

```yaml
output_dir: /var/lib/homescout
subnet: auto
scan_interval_hint: 300
speedtest_every_n_scans: 12
retention_days: 30
speedtest_retention_days: 90
history_compression_days: 7
known_devices_file: /etc/homescout/known_devices.yaml
```

Environment overrides use `HOMESCOUT_` prefixes, e.g. `HOMESCOUT_OUTPUT_DIR`.

## Output layout

```
/var/lib/homescout/
  current.json
  history/
    2026-02-03.jsonl
  speedtests.jsonl
```

- `current.json` is an atomic replacement of the latest scan.
- `history/*.jsonl` appends one line per scan (UTC date-rotated).
- `speedtests.jsonl` is a dedicated append-only log for time-series analysis.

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

## Tailscale Drive / rsync sync

With Tailscale Drive:

```bash
tailscale drive share /var/lib/homescout
```

Or with rsync over Tailscale:

```bash
rsync -avz /var/lib/homescout/ oraclevm:/data/homescout/
```

## Known devices

See `known_devices.sample.yaml` for a friendly-name mapping format.
