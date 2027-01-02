#!/usr/bin/env bash
# Desktop (tray) install of Ph5ve for the current user. No root needed.
# For a headless box (Pi, server) use install.sh (systemd) instead.
#
# Usage, from an unpacked Ph5ve-linux-amd64 folder (ph5ve + ph5ve-tray here):
#   ./install-desktop.sh
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
for f in ph5ve ph5ve-tray; do
  [ -f "$DIR/$f" ] || { echo "Missing $DIR/$f" >&2; exit 1; }
done

BIN="$HOME/.local/bin"
APPS="$HOME/.local/share/applications"
AUTO="$HOME/.config/autostart"
ICONS="$HOME/.local/share/icons/hicolor"

install -d "$BIN" "$APPS" "$AUTO"
install -m 755 "$DIR/ph5ve"      "$BIN/ph5ve"
install -m 755 "$DIR/ph5ve-tray" "$BIN/ph5ve-tray"

# Icons (whatever sizes shipped alongside).
for png in "$DIR"/ph5ve-*.png; do
  [ -f "$png" ] || continue
  sz="$(basename "$png" | sed -E 's/ph5ve-([0-9]+)\.png/\1/')"
  case "$sz" in [0-9]*) install -Dm644 "$png" "$ICONS/${sz}x${sz}/apps/ph5ve.png" ;; esac
done

# Exec=ph5ve-tray resolves via ~/.local/bin on PATH; use the absolute path to be safe.
sed "s|Exec=ph5ve-tray|Exec=$BIN/ph5ve-tray|" "$DIR/ph5ve.desktop" > "$APPS/ph5ve.desktop"
cp "$APPS/ph5ve.desktop" "$AUTO/ph5ve.desktop"
command -v update-desktop-database >/dev/null && update-desktop-database "$APPS" 2>/dev/null || true

echo "[+] Installed. Find 'Ph5ve' in your app menu, or run: ph5ve-tray"
echo "    (It starts at login; remove $AUTO/ph5ve.desktop to stop that.)"
echo "    Note: the tray needs libayatana-appindicator3 on most desktops."
