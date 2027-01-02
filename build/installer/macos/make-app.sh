#!/usr/bin/env bash
# Assemble Ph5ve.app (menu-bar agent) and a .dmg from already-built binaries.
# Expects, next to each other:  ph5ve  ph5ve-tray
#
# Usage:
#   build/installer/macos/make-app.sh <bindir> <version> <outdir>
# e.g. build/installer/macos/make-app.sh dist/darwin-arm64 0.2.1 dist/installers
set -euo pipefail

BINDIR="${1:?bindir}"; VERSION="${2:?version}"; OUTDIR="${3:?outdir}"
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
ICNS="$ROOT/build/assets/ph5ve.icns"

for f in ph5ve ph5ve-tray; do
  [ -f "$BINDIR/$f" ] || { echo "missing $BINDIR/$f" >&2; exit 1; }
done

WORK="$(mktemp -d)"; trap 'rm -rf "$WORK"' EXIT
APP="$WORK/Ph5ve.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

install -m 755 "$BINDIR/ph5ve-tray" "$APP/Contents/MacOS/ph5ve-tray"
install -m 755 "$BINDIR/ph5ve"      "$APP/Contents/MacOS/ph5ve"
[ -f "$ICNS" ] && cp "$ICNS" "$APP/Contents/Resources/ph5ve.icns"

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>Ph5ve</string>
  <key>CFBundleDisplayName</key><string>Ph5ve</string>
  <key>CFBundleIdentifier</key><string>com.ph5ve.app</string>
  <key>CFBundleVersion</key><string>${VERSION}</string>
  <key>CFBundleShortVersionString</key><string>${VERSION}</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleExecutable</key><string>ph5ve-tray</string>
  <key>CFBundleIconFile</key><string>ph5ve.icns</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSUIElement</key><true/>
</dict></plist>
PLIST

mkdir -p "$OUTDIR"
OUTDIR="$(cd "$OUTDIR" && pwd)"
ARCH="$(basename "$BINDIR" | sed 's/^darwin-//')"
DMG="$OUTDIR/Ph5ve-macos-${ARCH}-${VERSION}.dmg"
rm -f "$DMG"
# Plain drag-to-Applications layout.
STAGE="$WORK/dmg"; mkdir -p "$STAGE"
cp -R "$APP" "$STAGE/"
ln -s /Applications "$STAGE/Applications"
hdiutil create -volname "Ph5ve" -srcfolder "$STAGE" -ov -format UDZO "$DMG" >/dev/null
echo "[+] $DMG"
