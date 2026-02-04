# Prometheus + Grafana setup for homescout metrics

homescout can expose Prometheus-style metrics when started with `--metrics-addr :9090` (or set `metrics_addr: ":9090"` in config). This guide covers running Prometheus and Grafana so you can scrape and visualize those metrics. The Pi is assumed to be on your Tailscale network so you can reach it from another machine (e.g. a VPS or server) or run everything on the Pi and access Grafana over Tailscale.

## Prerequisites

- homescout running with metrics enabled:
  - Either add `--metrics-addr :9090` to the systemd `ExecStart` (see [Raspberry Pi setup](raspberry-pi-tailscale-setup.md)), or set `metrics_addr: ":9090"` in your config and restart.
- The metrics endpoint is `http://<homescout-host>:9090/metrics`. If homescout runs on a Pi on Tailscale, use the Pi’s **Tailscale IP** (e.g. `100.x.x.x`) from any other device on the tailnet.

## Metrics exposed by homescout

| Metric                                  | Type    | Description                      |
| --------------------------------------- | ------- | -------------------------------- |
| `homescout_scans_total`                 | counter | Total completed scans            |
| `homescout_last_scan_timestamp_seconds` | gauge   | Unix time of last scan           |
| `homescout_scan_duration_ms`            | gauge   | Last scan duration (ms)          |
| `homescout_device_count`                | gauge   | Devices in last scan             |
| `homescout_device_online_count`         | gauge   | Online devices                   |
| `homescout_device_offline_count`        | gauge   | Offline devices                  |
| `homescout_device_new_count`            | gauge   | New devices in last scan         |
| `homescout_avg_response_time_ms`        | gauge   | Average ping response (ms)       |
| `homescout_speedtest_timestamp_seconds` | gauge   | Last speedtest time (if run)     |
| `homescout_speedtest_latency_ms`        | gauge   | Last speedtest latency (ms)      |
| `homescout_speedtest_jitter_ms`         | gauge   | Last speedtest jitter (ms)       |
| `homescout_speedtest_download_mbps`     | gauge   | Last speedtest download (Mbps)   |
| `homescout_speedtest_upload_mbps`       | gauge   | Last speedtest upload (Mbps)     |
| `homescout_speedtest_degraded`          | gauge   | 1 if last speedtest was degraded |

---

## Option A: Prometheus + Grafana on another machine (e.g. a VPS or server)

Run Prometheus and Grafana on a server that is on the same Tailscale network as the Pi. Prometheus scrapes the Pi’s metrics over Tailscale; you use Grafana on that server.

### 1. Install Prometheus

Example on a Linux server (adjust version/arch as needed):

```bash
cd /tmp
wget https://github.com/prometheus/prometheus/releases/download/v2.47.0/prometheus-2.47.0.linux-amd64.tar.gz
tar -xzf prometheus-2.47.0.linux-amd64.tar.gz
sudo mv prometheus-2.47.0.linux-amd64 /opt/prometheus
```

Create a config that scrapes homescout. Replace `<PI_TAILSCALE_IP>` with your Pi’s Tailscale IP (e.g. `100.64.0.1`):

```yaml
# /opt/prometheus/prometheus.yml
global:
  scrape_interval: 30s

scrape_configs:
  - job_name: homescout
    static_configs:
      - targets: ["<PI_TAILSCALE_IP>:9090"]
```

Run Prometheus (or use a systemd unit):

```bash
cd /opt/prometheus
./prometheus --config.file=prometheus.yml --storage.tsdb.path=./data --web.listen-address=:9091
```

Use a different port (e.g. 9091) if 9090 is already in use. Prometheus UI: `http://<server>:9091`.

### 2. Install Grafana

Follow [Grafana install](https://grafana.com/docs/grafana/latest/setup-grafana/install/) for your OS. Example (Debian/Ubuntu):

```bash
sudo apt-get install -y software-properties-common
sudo add-apt-repository "deb https://packages.grafana.com/oss/deb stable main"
sudo apt-get update
sudo apt-get install grafana
sudo systemctl enable --now grafana-server
```

Default URL: `http://<server>:3000`. Default login: `admin` / `admin` (change on first use).

### 3. Add Prometheus as a data source in Grafana

1. In Grafana: **Connections** → **Data sources** → **Add data source** → **Prometheus**.
2. **URL**: `http://localhost:9091` (if Prometheus is on the same host) or `http://<prometheus-host>:9091`.
3. **Save & test**.

### 4. Create a dashboard

- **Dashboards** → **New** → **New dashboard** → **Add visualization**.
- Select the Prometheus data source.
- Example queries:
  - Device count over time: `homescout_device_count`
  - Download speed (last speedtest): `homescout_speedtest_download_mbps`
  - Scan duration: `homescout_scan_duration_ms`
  - Total scans: `increase(homescout_scans_total[1h])` or `homescout_scans_total`

Save the dashboard when done.

---

## Option B: Prometheus + Grafana on the Pi

Run Prometheus and Grafana on the same Pi as homescout. Prometheus scrapes `localhost:9090`; you open Grafana in your browser via the Pi’s Tailscale IP.

### 1. Enable metrics in homescout

Ensure homescout is started with `--metrics-addr :9090` (e.g. in the systemd unit). Restart the service if needed.

### 2. Install Prometheus on the Pi

Example for Raspberry Pi (arm64):

```bash
cd /tmp
wget https://github.com/prometheus/prometheus/releases/download/v2.47.0/prometheus-2.47.0.linux-arm64.tar.gz
tar -xzf prometheus-2.47.0.linux-arm64.tar.gz
sudo mv prometheus-2.47.0.linux-arm64 /opt/prometheus
```

Config that scrapes local homescout:

```yaml
# /opt/prometheus/prometheus.yml
global:
  scrape_interval: 30s

scrape_configs:
  - job_name: homescout
    static_configs:
      - targets: ["127.0.0.1:9090"]
```

Run Prometheus (e.g. via systemd). Use a different port for Prometheus UI if needed (e.g. `--web.listen-address=:9091`).

### 3. Install Grafana on the Pi

Use the [Grafana ARM install](https://grafana.com/docs/grafana/latest/setup-grafana/install/). For Raspberry Pi OS (Debian):

```bash
sudo apt-get install -y software-properties-common
sudo add-apt-repository "deb https://packages.grafana.com/oss/deb stable main"
sudo apt-get update
sudo apt-get install grafana
sudo systemctl enable --now grafana-server
```

### 4. Add Prometheus and open Grafana over Tailscale

1. In Grafana (on the Pi): **Connections** → **Data sources** → **Prometheus** → URL `http://127.0.0.1:9091` (or whatever port Prometheus uses) → **Save & test**.
2. From your laptop or another device on Tailscale, open a browser and go to `http://<PI_TAILSCALE_IP>:3000` to use Grafana.

Create panels using the same metric names as in Option A.

---

## Security note

The homescout `/metrics` endpoint has no authentication. It’s intended for a trusted Prometheus on the same network or over Tailscale. Don’t expose the metrics port to the public internet.

---

## References

- [Prometheus documentation](https://prometheus.io/docs/)
- [Grafana documentation](https://grafana.com/docs/grafana/latest/)
- [Raspberry Pi + Tailscale setup](raspberry-pi-tailscale-setup.md) — enabling `--metrics-addr` in the homescout service
