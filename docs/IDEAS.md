# Ph5ve — ideas and roadmap

**English** · [Português](IDEAS.pt.md) · [Deutsch](IDEAS.de.md)

## 1. Name and logo

- **Name: Ph5ve** - fixed, in every language and asset.
- **Logo: hexagon + 5** (`assets/logo.svg`, `assets/lockup.svg`) - chosen; the other emblem options were discarded.
- Kit in `assets/`: `banner.svg/.png` (1280x320), `social.svg/.png` (1280x640), `favicon.ico/png`, `apple-touch-icon.png`; landing page `index.html` (GitHub Pages, same layout as `skydoy/ps5-1422-pup-decrypt-unpack`).

## 2. OpenNP (Play-Mesh) as a Ph5ve feature

Already in the core (`core/internal/np`): brand/palette, accounts, presence, lobbies, per-room WebRTC signaling, federation journal and a card in the panel. TURN relay, game adapters and the store stay on the roadmap (they need a VPS/bandwidth). Details: `docs/OPENNP.md`.

## 3. Everything through the hive — Hive Proxy + Linux gateway (DONE)

**Closed hive (default, implemented):** the PS5 may talk only to the hive/OpenNP; everything else is refused, with an editable allowlist in the panel.

1. **Hive Proxy** (`-proxy-port 8088`, `-proxy-mode closed|open`, `-proxy-allow host1,host2`) — implemented in `core/internal/proxy/`: one TCP listener with HTTP + CONNECT proxy for the PS5 "Proxy Server" setting, plain HTTP and transparent TLS with SNI sniffing (no decryption; used by the gateway). `closed` allows only the hive/local IPs + allowlist; `open` allows everything except the blocklists (`-block updates,all` blocks firmware updates and all Sony/PSN). Every flow (time, type, destination, verdict, reason, bytes) is logged in the panel card **Hive Proxy · tráfego da PS5** (`GET /api/proxy`, `POST /api/proxy/mode`, `/api/proxy/allow`, `/api/proxy/remove`); logs carry source `PROXY`. Works everywhere, no root.
2. **Linux gateway** (`platform/linux/gateway/ph5ve-gateway.sh`, nftables; see `platform/linux/gateway/README.md` and `platform/linux/README.md`): the hive becomes the PS5 router — DNS (53) redirected to the hive DNS, TCP 80/443 redirected to the Hive Proxy (SNI), UDP 443 (QUIC) dropped and TCP 853 (DoT) dropped; in `closed` nothing else is forwarded, in `open` the PS5 is NATed normally. Covers traffic that ignores a proxy. Linux/Raspberry Pi with root + nftables only; on Windows the PS5 proxy setting is used.
3. Honest limit: HTTPS content is not decrypted (retail PS5 has no custom CA store); filtering is by domain/SNI/DNS/IP, logging is metadata + bytes.

## 4. Ideas per platform

### Windows / Linux / macOS (PC) — works today
- `dist/windows-amd64/INICIAR-Ph5ve.bat` elevates to admin and opens.
- **Watchdog/autostart**: scheduled task calling the exe with `-mode firewall` (same pattern as `JB-Henkatio/V1.0/install-service.ps1`).
- **System tray** icon with status (from `/api/status`) and "open panel".
- **Offline auto-update**: `.zip` with a SHA-256-signed `versions.json`.
- **Firewall-only mode** (`-https-port 0 -admin-port 8080`): always-on device that only runs DNS + blocking.

### Android (phone, hotspot) — project included, APK not built
- Core builds for `arm64`/`arm`/`x86_64`; the included APK project runs it as a foreground service from `jniLibs/libph5ve.so`.
- **With root**: DNS 53 and HTTPS 443 on the hotspot → PS5 only needs DNS = phone IP.
- **Without root**: HTTPS on `8443`, DNS on `5353`; jailbreak via `https://IP:8443/`, update blocking via the panel export on the router.
- Next: Quick Settings tile, counters in the notification, auto-enable hotspot, `-np-state` in the app folder.

### ESP32 / ESP8266 — DNS sketch included (not tested on hardware)
- Always-on DNS: `manuals.playstation.net` → host IP, `d*01.ps4/ps5.update.playstation.net` + CDN blocked, rest forwarded.
- Emergency AP `Ph5ve` (`192.168.4.1`) when there is no WiFi.
- Evolution: captive portal to configure WiFi, status LED, fetch the blocklist from `/api/export/hosts.txt`, Ethernet/W5500 variant. Only ESP32-S3 with PSRAM if it ever serves HTTPS/page (~1.1 MB assets).

### LG webOS TV — export + script included
- **Without root (recommended)**: apply `dnsmasq.conf` / `lg-tv-hosts.txt` / `adguard-home.txt` on the router.
- **With root** (Homebrew Channel + ssh): `platform/lgtv/instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt` writes a managed block in `/etc/hosts` with backup and removal.
- "LG TV jailbreak": webOS has Homebrew Channel via Developer Mode (apps, not root). Real root depends on exploits per version. Neither is universal.
- Ideas: homebrew app "Ph5ve companion" showing host status + QR to the panel; block updates for other brands (Samsung Tizen, Android TV) from the same exports.

### iOS
- Not a viable host/installer (sideload expires in 7 days). Use a PC/Android as host; iPhone only as hotspot or to open the panel in Safari.

## 5. Cross-cutting ideas

- **One-click installer per system**: `.bat` (done), `.desktop` + systemd (done), `.apk`, Raspberry Pi image, OpenWrt package, Docker (`--network host`).
- **QR code** in the panel with `https://IP/` and the IP to copy to the PS5.
- **Printable `/guide`** page (step by step) to share with friends.
- **L3 firewall by IP** (optional) to drop known update IPs (risky for PSN if shared; own list only).
- **Lab mode**: high ports only (no admin) to test on the same PC.
- **i18n**: PT/EN/ES in the panel and `/np/` texts (docs already EN/PT/DE).
- **Security**: argon2id for passwords, rate limit on register/login, `-admin-bind 127.0.0.1` option.

## 6. Short roadmap

1. Choose logo → banner, landing page, GitHub Pages, assets. (done)
2. Hive Proxy (closed hive + allowlist + panel) and Linux gateway script. (done — see section 3)
3. Build APK in Android Studio; test with and without root.
4. ESP32 on hardware + captive portal.
5. OpenNP: persistence, rate limit, TURN relay.
6. i18n and illustrated guide.
