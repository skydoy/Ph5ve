# Ph5ve installers

Ph5ve ships as two binaries that sit next to each other:

- **ph5ve** — the daemon (panel, DNS/HTTPS firewall, jailbreak host).
- **ph5ve-tray** — a tiny tray / menu-bar launcher. It starts the daemon as a
  hidden child, opens the panel in your browser (reading the port the daemon
  records in `status.json`), and can run at login. Menu: Open panel, Start,
  Stop, Run at startup, Quit.

The daemon still works perfectly on its own (service, CLI, headless box). The
tray is just a friendly front door for desktops.

## Why the daemon isn't built in CI

The real HenKatio jailbreak page, cert and offsets live only on the
maintainer's machine, so the shippable `ph5ve` binary is built there with
`build/build.ps1` and uploaded as the release's `Ph5ve-<os>-<arch>.zip` assets.
CI never sees the jailbreak, so it only builds the **tray + installers** and
wraps them around the daemon it downloads from that release.

## Release flow

1. On the maintainer's machine: `build\build.ps1 -Version X -Targets all`, zip
   each `dist\<platform>\` as `Ph5ve-<os>-<arch>.zip`, and publish a GitHub
   release `vX` with those zips (the auto-update in the panel needs them).
2. Publishing the release triggers `.github/workflows/release-installers.yml`,
   which builds the tray per-OS, pulls the matching daemon zip, and attaches:
   - `Ph5ve-Setup-X.exe` (Windows, Inno Setup — user install, no admin)
   - `Ph5ve-macos-<arch>-X.dmg` (drag Ph5ve.app to Applications; menu-bar agent)
   - `Ph5ve-linux-amd64-X.tar.gz` (unpack, then `./install-desktop.sh`)

## Building an installer locally (Windows)

```powershell
build\build.ps1 -Version X -Targets windows-amd64   # makes ph5ve.exe + ph5ve-tray.exe
build\package.ps1 -Version X                         # needs: winget install JRSoftware.InnoSetup
# -> dist\installers\Ph5ve-Setup-X.exe
```

## Headless Linux (Pi, server — no desktop)

No tray there. Use the systemd service: unpack the tarball and
`sudo ./install.sh ./ph5ve` (see `platform/linux/`).

## Upgrading from a pre-0.2.1 Ph5ve

Single-instance startup only stops an older Ph5ve that wrote the lock file, i.e.
one from 0.2.1 or later. If a build from **before** single-instance is still
running when you launch the new one, it won't be picked up — kill that old
process once (or reboot). From then on every launch records the lock and the
next start replaces it cleanly.

## Signing (final polish, needs the maintainer's accounts)

Unsigned builds raise SmartScreen (Windows) and Gatekeeper (macOS) warnings.
Code-signing certificates (Authenticode / Apple Developer ID + notarization)
are the last step and need paid developer accounts; wire them into the workflow
as secrets when available.
