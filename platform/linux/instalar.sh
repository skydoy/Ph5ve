#!/usr/bin/env bash
# Instala o Ph5ve como servico systemd em /opt/ph5ve.
# Uso (Linux com systemd):
#   sudo ./instalar.sh /caminho/para/ph5ve
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then
  echo "Corre com sudo: sudo ./instalar.sh /caminho/para/ph5ve" >&2
  exit 1
fi

BIN="${1:-./ph5ve}"
if [ ! -f "$BIN" ]; then
  echo "Binário não encontrado: $BIN" >&2
  exit 1
fi

DIR="$(cd "$(dirname "$0")" && pwd)"
install -d -m 755 /opt/ph5ve
install -m 755 "$BIN" /opt/ph5ve/ph5ve
install -m 644 "$DIR/ph5ve.service" /etc/systemd/system/ph5ve.service
# Permite abrir 53 e 443 sem root (o serviço também usa ambient capabilities).
setcap 'cap_net_bind_service=+ep' /opt/ph5ve/ph5ve || true

systemctl daemon-reload
systemctl enable --now ph5ve.service
sleep 1
systemctl --no-pager --full status ph5ve.service | head -n 15

echo
echo "Painel:  http://<IP-DESTA-MAQUINA>:8080/"
echo "OpenNP:  http://<IP-DESTA-MAQUINA>:8080/np/"
echo "Logs:    journalctl -u ph5ve -f"
echo "Parar:   sudo systemctl stop ph5ve"
