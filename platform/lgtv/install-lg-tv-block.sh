#!/usr/bin/env bash
# Installs/removes the block of LG updates, telemetry and ads on the TV.
#
# Two ways to use it:
#   A) ON THE TV ITSELF (webOS with Homebrew Channel + root/ssh, e.g. via ares/putty):
#        sh install-lg-tv-block.sh install lg-tv-hosts.txt
#        sh install-lg-tv-block.sh remove
#      (backs up /etc/hosts to /mnt/usr/ph5ve/hosts.backup once)
#   B) ON THE ROUTER / PI-HOLE / ADGUARD: use the file exported by the Ph5ve
#      panel instead (dnsmasq.conf / adguard-home.txt / lg-tv-hosts.txt), which
#      does not need root on the TV. This is the recommended way; A is for those
#      who have root on the TV.
set -euo pipefail

HOSTS="${HOSTS_FILE:-/etc/hosts}"
BACKUP_DIR="${BACKUP_DIR:-/mnt/usr/ph5ve}"
BEGIN="# >>> ph5ve lg-tv block >>>"
END="# <<< ph5ve lg-tv block <<<"

usage() {
  echo "Usage: $0 install <lg-tv-hosts.txt> | remove" >&2
  exit 2
}

CMD="${1:-}"
case "$CMD" in
  install)
    LIST="${2:-}"
    [ -f "$LIST" ] || { echo "Error: list not found: $LIST (export lg-tv-hosts.txt from the Ph5ve panel)" >&2; exit 1; }
    if ! touch "$HOSTS" 2>/dev/null; then
      echo "Error: no permission to write $HOSTS (run as root on the TV)." >&2
      exit 1
    fi
    mkdir -p "$BACKUP_DIR" 2>/dev/null || true
    if [ ! -f "$BACKUP_DIR/hosts.backup" ]; then
      cp "$HOSTS" "$BACKUP_DIR/hosts.backup" || true
      echo "[*] Original backup in $BACKUP_DIR/hosts.backup"
    fi
    TMP="$(mktemp)"
    # Remove the previous block, if any.
    awk -v b="$BEGIN" -v e="$END" '$0==b{skip=1;next} $0==e{skip=0;next} !skip{print}' "$HOSTS" > "$TMP"
    {
      echo ""
      echo "$BEGIN"
      grep -v '^#' "$LIST" | grep -v '^[[:space:]]*$'
      echo "$END"
    } >> "$TMP"
    cat "$TMP" > "$HOSTS"
    rm -f "$TMP"
    # Flush the webOS DNS cache, if available.
    if command -v luna-send >/dev/null 2>&1; then
      luna-send -n 1 -f luna://com.webos.service.connectionmanager/flushDNSCache '{}' 2>/dev/null || true
    fi
    echo "[+] LG block applied to $HOSTS ($(grep -c '^0.0.0.0 ' "$HOSTS" || true) domains)."
    ;;
  remove)
    [ -f "$HOSTS" ] || { echo "Error: $HOSTS does not exist" >&2; exit 1; }
    TMP="$(mktemp)"
    awk -v b="$BEGIN" -v e="$END" '$0==b{skip=1;next} $0==e{skip=0;next} !skip{print}' "$HOSTS" > "$TMP"
    cat "$TMP" > "$HOSTS"
    rm -f "$TMP"
    echo "[+] Ph5ve block removed from $HOSTS."
    ;;
  *) usage ;;
esac
