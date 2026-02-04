# Setting up homescout on a Raspberry Pi (Tailscale exit node + Tailscale Drive)

This guide walks through installing and running **homescout** on a Raspberry Pi from scratch: clone the repo on the Pi, build and install the binary, configure it, share the data directory with **Tailscale Drive** (Taildrive), and schedule device scans and speedtests. The Pi is assumed to be (or become) a **Tailscale exit node** so it is always on the tailnet; Taildrive is used so another machine (e.g. a VPS, server, or your laptop) can read the JSON/JSONL output without SSH or rsync.

## Prerequisites

- **Raspberry Pi 4** (or 3B+), connected via **Ethernet** to your LAN.
- **Raspberry Pi OS** (64-bit recommended) installed and updated.
- **Tailscale** installed and the Pi logged into your tailnet (see [Install Tailscale](https://tailscale.com/kb/1017/install)).
- **Tailscale 1.64.0 or later** (required for Taildrive). Check with `tailscale version`.
- (Optional) Pi configured as an **exit node** so other devices can use it for egress; see [Set up an exit node](https://tailscale.com/kb/1103/exit-nodes).

## 1. Install Tailscale and (optional) set up exit node

If Tailscale is not installed:

```bash
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up
```

Follow the auth link to join your tailnet. To advertise the Pi as an exit node (optional):

```bash
sudo tailscale set --advertise-exit-node
```

Then in the [Tailscale admin console](https://login.tailscale.com/admin/machines), approve the device and enable “Use as exit node” for it.

## 2. Enable Taildrive in your tailnet policy

Taildrive must be enabled in your **tailnet policy file** (ACL). You need **Owner, Admin, or Network admin** to edit it.

1. Open [Edit policies](https://login.tailscale.com/admin/acls) (or your equivalent policy editor).
2. Add **node attributes** so devices can share and access Taildrive folders. For example, allow all members to share and access:

   ```json
   "nodeAttrs": [
     {
       "target": ["autogroup:member"],
       "attr": ["drive:share", "drive:access"]
     }
     ]
   ```

3. Add a **grant** so members can access each other’s shares. For example, read-write to all shares:

   ```json
   "grants": [
     {
       "src": ["*"],
       "dst": ["*"],
       "app": {
         "tailscale.com/cap/drive": [{ "shares": ["*"], "access": "rw" }]
       }
     }
   ]
   ```

Save the policy. For more options (e.g. restrict who can share, or use specific share names), see [Taildrive · Tailscale Docs](https://tailscale.com/kb/1369/taildrive).

## 3. Install Go on the Pi

homescout is written in Go and must be built on the Pi (or cross-compiled). Raspberry Pi OS often does not ship a recent Go; install Go 1.21+ manually.

```bash
# Example: install Go 1.22 for linux/arm64
cd /tmp
wget https://go.dev/dl/go1.22.4.linux-arm64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.4.linux-arm64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

For 32-bit OS (armv7), use the `linux-armv6l` tarball instead.

## 4. Clone the repo and build

Clone the homescout repo and build the binary:

```bash
git clone https://github.com/nick-neely/homescout.git
cd homescout
make build
```

Build as your normal user (so `go` is in your PATH), then install with `sudo` (writing to `/usr/local/bin` needs root):

```bash
sudo make install-pi
```

Verify:

```bash
homescout --help
```

## 5. Create config and output directories

Create a config directory and the directory that will hold homescout output (and later be shared via Taildrive):

```bash
sudo mkdir -p /etc/homescout
sudo mkdir -p /var/lib/homescout
sudo chown "$USER" /var/lib/homescout
```

Copy the sample config and install it (adjust the path if you cloned elsewhere):

```bash
sudo cp ~/homescout/config.sample.yaml /etc/homescout/config.yaml
```

Edit `/etc/homescout/config.yaml` if you need to change defaults (e.g. `output_dir`, `subnet`, `speedtest_every_n_scans`).

(Optional) Create an empty or sample known-devices file so the path exists (adjust `~/homescout` if you cloned elsewhere):

```bash
sudo cp ~/homescout/known_devices.sample.yaml /etc/homescout/known_devices.yaml
sudo chown root:root /etc/homescout/known_devices.yaml
```

Edit `/etc/homescout/known_devices.yaml` to add friendly names (and optional `notes`, `hostname`, `vendor`) for devices by MAC or IP.

## 6. Share the output directory with Tailscale Drive

Taildrive lets other devices on your tailnet access a folder on the Pi. Share the homescout data directory so a VPS, server, or any other machine on the tailnet can read `current.json`, `history/*.jsonl`, and `speedtests.jsonl` without SSH.

On the Pi:

```bash
tailscale drive share homescout /var/lib/homescout
```

List shares on the Pi to confirm (this shows only shares from _this_ machine):

```bash
tailscale drive list
```

**Accessing the share from another device (VPS, server, laptop, etc.):**  
To open the Pi’s share you connect to **Taildrive’s WebDAV server** from the other device. Taildrive is available at a fixed address on every Tailscale-connected device: **`http://100.100.100.100:8080`**. You’ll see a folder per machine; inside the Pi’s folder you’ll see the `homescout` share.

**Windows — map the drive:**

1. Open **File Explorer** → **This PC**.
2. Click **Map network drive** (or **Computer** tab → **Map network drive**).
3. Choose a drive letter (e.g. Z:).
4. In **Folder**, enter: `http://100.100.100.100:8080`  
   (If Windows refuses HTTP WebDAV, use a small tool like [RaiDrive](https://www.raidrive.com/) and add a WebDAV site with that URL.)
5. Finish the wizard. You may be prompted to sign in—use **Guest** or leave blank if your tailnet allows it.
6. In the new drive you’ll see a folder with your tailnet name; open it → your Pi’s hostname → **homescout**. That’s where `current.json`, `history/`, and `speedtests.jsonl` appear once homescout has run.

**macOS:**  
**Finder** → **Go** → **Connect to Server** (or Cmd+K). Enter `http://100.100.100.100:8080`, connect as **Guest**. Browse to `<tailnet>/<pi-hostname>/homescout`.

**Linux (VPS, server, or other):**  
Mount via WebDAV with `davfs2` or use a file manager that supports WebDAV (e.g. GNOME Files: “Other Locations” → “Connect to Server”, then `dav://100.100.100.100:8080`), or use command-line tools (e.g. `rclone` or `curl`) to read files from `http://100.100.100.100:8080/<tailnet>/<pi-hostname>/homescout/`.

**Mount with davfs2 (Linux):**

From the machine where you want to access the Pi's share, use the **Pi's Tailscale IP** (e.g. `100.64.0.5` — find it in the Tailscale admin or with `tailscale status` from the Pi). Then:

```bash
# Install davfs2 (Debian/Ubuntu/Raspberry Pi OS)
sudo apt update
sudo apt install davfs2

# Allow your user to mount (optional; then log out and back in)
sudo usermod -aG davfs2 $USER

# Create a mount point
mkdir -p ~/taildrive

# Mount the Pi's Taildrive (replace <PI_IP> with the Pi's Tailscale 100.x.x.x)
mount -t davfs http://<PI_IP>:8080 ~/taildrive
```

Example if the Pi's Tailscale IP is `100.64.0.5`:

```bash
mount -t davfs http://100.64.0.5:8080 ~/taildrive
```

Then open `~/taildrive` and go to `<tailnet>/<pi-hostname>/homescout` for the shared homescout data. To unmount:

```bash
umount ~/taildrive
```

If you didn't add your user to the `davfs2` group, run the `mount` command with `sudo`.

## 7. Schedule device scans and speedtests

You can run homescout in two ways: as a **long-lived daemon** with `--schedule` (recommended), or via **cron**.

### Option A: Scheduled daemon (recommended)

With `--schedule`, homescout runs as a single long-lived process: it performs a scan immediately, then every `scan_interval_hint` seconds (e.g. 300 = 5 minutes). Speedtests run automatically every `speedtest_every_n_scans` scans (e.g. 12 → about hourly when scanning every 5 min). No cron needed.

Run it as a systemd service so it restarts on reboot and on failure:

Create the service file (this writes `/etc/systemd/system/homescout.service`):

```bash
sudo tee /etc/systemd/system/homescout.service << 'EOF'
[Unit]
Description=Homescout device and speedtest monitor
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/homescout --config /etc/homescout/config.yaml --schedule
Restart=on-failure
RestartSec=60
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF
```

Optional: expose Prometheus metrics (e.g. for Grafana) by adding `--metrics-addr :9090` to `ExecStart` and opening port 9090 as needed.

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now homescout
sudo journalctl -u homescout -f
```

### Option B: Cron

If you prefer separate cron jobs instead of a long-running process:

```bash
sudo crontab -e
```

Add:

```cron
# Device scan every 5 minutes
*/5 * * * * /usr/local/bin/homescout --config /etc/homescout/config.yaml >> /var/log/homescout.log 2>&1

# Speedtest on the hour
0 * * * * /usr/local/bin/homescout --config /etc/homescout/config.yaml --with-speedtest >> /var/log/homescout.log 2>&1
```

Alternatively, use a systemd **timer** (oneshot service + timer) as in the main [README](../README.md#systemd).

## 8. Run once and verify

Run a single scan (and optionally a speedtest) to confirm everything works:

```bash
homescout --config /etc/homescout/config.yaml --with-speedtest
```

Check that the output directory was written:

```bash
ls -la /var/lib/homescout/
cat /var/lib/homescout/current.json | head -50
```

Then from another device on the tailnet, open Taildrive (`100.100.100.100:8080`) and confirm you can see the same `homescout` share and files.

**Exporting data:** To pull speedtest or device history for analysis (e.g. on your laptop), use:

- Speedtests: `homescout --config /etc/homescout/config.yaml --export-days 30 --format csv`
- Device history: `homescout --config /etc/homescout/config.yaml --export-devices-days 30 --format json`

## 9. Optional: run as a dedicated user

You can do this at any time, including after you’ve already been running homescout. For a cleaner setup, run homescout as a dedicated user:

```bash
sudo useradd -r -s /bin/false homescout
sudo chown -R homescout:homescout /var/lib/homescout
```

- **If using Option A (systemd service):** add `User=homescout` to the `[Service]` block of `/etc/systemd/system/homescout.service`, then `sudo systemctl daemon-reload` and `sudo systemctl restart homescout`. Ensure the `homescout` user can read `/etc/homescout/config.yaml` and `/etc/homescout/known_devices.yaml` (e.g. world-readable or `chown` to a group the user is in).
- **If using Option B (cron):** use `crontab -u homescout -e` with the same cron lines.

## Troubleshooting

- **Taildrive share not visible**  
  Ensure Tailscale is 1.64.0+ (`tailscale version`), the tailnet policy has the correct `nodeAttrs` and `grants` for Taildrive, and the Pi has been restarted or Tailscale restarted after policy changes.

- **“no network interface detected”**  
  homescout needs a non-loopback IPv4 interface (e.g. Ethernet). It does not support Windows. Run on the Pi over Ethernet.

- **Permission denied writing to `/var/lib/homescout`**  
  Ensure the user running the cron job owns (or can write to) that directory: e.g. `sudo chown -R $USER /var/lib/homescout`.

- **Speedtest fails**  
  Speedtest requires outbound internet. If the Pi is an exit node, ensure it can reach the internet; run once with `--with-speedtest` and check `/var/log/homescout.log`.

## References

- [Tailscale: Set up an exit node](https://tailscale.com/kb/1103/exit-nodes)
- [Tailscale: Taildrive (share folders)](https://tailscale.com/kb/1369/taildrive)
- [homescout README](../README.md) — config options, deployment, analysis examples
