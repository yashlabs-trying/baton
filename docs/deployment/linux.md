# Linux service (systemd)

A minimal, hardened systemd setup for a release archive.

## 1. Install

```bash
sudo useradd --system --home /opt/baton --shell /usr/sbin/nologin baton
sudo mkdir -p /opt/baton /etc/baton
sudo tar xzf baton_0.3.0-rc.1_linux_amd64.tar.gz -C /opt/baton --strip-components=1
sudo cp /opt/baton/configs/baton.yaml /etc/baton/baton.yaml     # then edit it
```

In `/etc/baton/baton.yaml` set an absolute profiles path and your upstream:

```yaml
server:
  addr: "127.0.0.1:8080"            # behind a reverse proxy; ":8080" to listen on all interfaces
  profiles_dir: "/opt/baton/profiles/models"
```

Secrets go in an environment file readable only by root:

```bash
sudo install -m 600 /dev/null /etc/baton/baton.env
echo "BATON_TOKEN=$(openssl rand -hex 32)" | sudo tee -a /etc/baton/baton.env >/dev/null
```

Validate:

```bash
sudo -u baton /opt/baton/batonctl configcheck -config /etc/baton/baton.yaml
```

## 2. Unit file

`/etc/systemd/system/baton.service`:

```ini
[Unit]
Description=Baton inference gateway
After=network-online.target
Wants=network-online.target

[Service]
User=baton
Group=baton
WorkingDirectory=/opt/baton
EnvironmentFile=/etc/baton/baton.env
ExecStart=/opt/baton/baton -config /etc/baton/baton.yaml
Restart=on-failure
RestartSec=2
TimeoutStopSec=30
KillSignal=SIGTERM
LimitNOFILE=65536

NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
PrivateDevices=true
ProtectKernelTunables=true
ProtectControlGroups=true
RestrictSUIDSGID=true
CapabilityBoundingSet=
# ReadWritePaths=/var/lib/baton   # only if you enable sessions.journal_path there

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now baton
journalctl -u baton -f
```

`TimeoutStopSec` must exceed `server.shutdown_timeout` (15 s by default) so a
stop drains in-flight requests instead of killing them. To listen on a port
below 1024 without root, add `AmbientCapabilities=CAP_NET_BIND_SERVICE` (and
put the same capability in `CapabilityBoundingSet`), or use a reverse proxy.

## Upgrade and removal

Upgrade: extract the new archive over `/opt/baton`, run `configcheck`, then
`sudo systemctl restart baton`.

Remove: `sudo systemctl disable --now baton`, delete
`/etc/systemd/system/baton.service`, `/opt/baton` and `/etc/baton`, then
`sudo userdel baton`.

This unit is provided as a starting point; it was not part of the release
verification.
