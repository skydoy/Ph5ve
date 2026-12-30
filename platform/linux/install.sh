#!/usr/bin/env bash
# Installs Ph5ve as a systemd service in /opt/ph5ve.
# Usage (Linux with systemd):
#   sudo ./install.sh /path/to/ph5ve
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then
  echo "Run with sudo: sudo ./install.sh /path/to/ph5ve" >&2
  exit 1
fi

BIN="${1:-./ph5ve}"
if [ ! -f "$BIN" ]; then
  echo "Binary not found: $BIN" >&2
  exit 1
fi

DIR="$(cd "$(dirname "$0")" && pwd)"
install -d -m 755 /opt/ph5ve
install -m 755 "$BIN" /opt/ph5ve/ph5ve
install -m 644 "$DIR/ph5ve.service" /etc/systemd/system/ph5ve.service
# Allows opening 53 and 443 without root (the service also uses ambient capabilities).
setcap 'cap_net_bind_service=+ep' /opt/ph5ve/ph5ve || true

systemctl daemon-reload
systemctl enable --now ph5ve.service
sleep 1
systemctl --no-pager --full status ph5ve.service | head -n 15

echo
echo "Panel:   http://<THIS-MACHINE-IP>:8080/"
echo "OpenNP:  http://<THIS-MACHINE-IP>:8080/np/"
echo "Logs:    journalctl -u ph5ve -f"
echo "Stop:    sudo systemctl stop ph5ve"
