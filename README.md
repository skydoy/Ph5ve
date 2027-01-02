![Ph5ve - o hive da PS5 - instalador offline + firewall](assets/banner.svg)

![PS5 firmware](https://img.shields.io/badge/PS5-14.00--14.42-21d9f3?style=for-the-badge&labelColor=070b16)
![single executable](https://img.shields.io/badge/executable-single-ff2d91?style=for-the-badge&labelColor=070b16)
![offline + firewall](https://img.shields.io/badge/offline-%2B%20firewall-21d9f3?style=for-the-badge&labelColor=070b16)
![OpenNP built in](https://img.shields.io/badge/OpenNP-built%20in-ff2d91?style=for-the-badge&labelColor=070b16)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-support-ff9a3c?style=for-the-badge&labelColor=070b16)](https://ko-fi.com/skydoy)
[![Discord](https://img.shields.io/badge/Discord-join-5865F2?style=for-the-badge&labelColor=070b16&logo=discord&logoColor=white)](https://discord.gg/ztw6d7rhjQ)

# Ph5ve

**English** · [Português](README.pt.md) · [Deutsch](README.de.md)

**Offline installer + firmware-update firewall for PS5** — a single executable (Go core) with the same experience on Windows, Linux, macOS and Android (Termux/APK), plus the integrated community mini-hub **OpenNP (Play-Mesh)**, the **Hive Proxy** (closed hive by default), the Linux gateway script and firewall exports for routers and LG TVs.

> **Scope:** PS5 firmware **14.00 / 14.10 / 14.20 / 14.22 / 14.23 / 14.40 / 14.42** (HenKatio chain, `JB-Henkatio/V1.0`, embedded in the binary). Only for consoles you own. Do not update your PS5 firmware.

Repo: **https://github.com/skydoy/Ph5ve** · Project page: **https://skydoy.github.io/Ph5ve/** · License: MIT · Team: Skydoy & KernelKatio.

**Support the project:** if Ph5ve or OpenNP is useful to you, you can help pay for servers and test hardware at [ko-fi.com/skydoy](https://ko-fi.com/skydoy).

**Community:** questions, help and news are on the [Ph5ve Discord](https://discord.gg/ztw6d7rhjQ).

---

## What it does

| Component | Purpose |
|---|---|
| **DNS (port 53, UDP+TCP)** | The User's Guide address → this machine's IP (User's Guide opens the jailbreak). PS5/PS4 update download servers → NXDOMAIN. In `firewall` mode everything else is forwarded to the upstream (PSN/games keep working). |
| **HTTPS (443)** | Serves the HenKatio page (certificate for the User's Guide address) with `elfldr.elf` and all assets embedded, or an external jailbreak page folder given with `-jb-dir` (any static site with `index.html`). `/document/...` redirects to `/`. Sensitive files (`cert.pem`, `key.pem`, etc.) are never served. |
| **HTTP (80)** | Redirects to HTTPS (can be disabled). |
| **Local panel (`http://IP:8080/`)** | Live status, counters, logs, the IP to type on the PS5, the **Hive Proxy** card (policy buttons, allowlist, flows, `GET /api/proxy`, `POST /api/proxy/mode`, `/api/proxy/allow`, `/api/proxy/remove`) and **ready-made exports**: `dnsmasq.conf`, `adguard-home.txt`, `hosts.txt` (Pi-hole/hosts) and `lg-tv-hosts.txt` (LG TV). |
| **Hive Proxy (8088)** | One TCP listener for the PS5: HTTP proxy (`CONNECT` + absolute-URI HTTP), plain HTTP and transparent TLS with SNI sniffing (no decryption). `closed` = closed hive (only the hive/OpenNP and the allowlist); `open` = everything except the blocklists. Linux gateway script in `platform/linux/gateway/` forces all PS5 traffic (including what ignores a proxy) through the hive. |
| **OpenNP (`/np/`)** | Play-Mesh mini-hub: accounts, presence, lobbies and WebSocket signaling for WebRTC between peers. Optional federation journal (`-np-state`). |

### Modes

- **`offline`** (default): the PS5 only talks to this device — no internet, no updates.
- **`firewall`**: the PS5 keeps internet (PSN, store, games), but firmware update servers are unreachable. The list blocks only the firmware download servers and the Akamai CDN; update-list hosts (`f...`) are left alone so the PSN connection test does not fail with `NW-102312-9`.

### Hive Proxy (closed hive)

- **Closed hive by default:** `-proxy-port 8088` (0 disables) and `-proxy-mode closed` block everything from the PS5 except the hive itself/OpenNP (local IPs + localhost) and the allowlist entries. Blocklists always win.
- **Open mode:** `-proxy-mode open` allows everything except the blocklists — e.g. firmware updates, and all Sony/PSN services with `-block updates,all`.
- **One listener, three entry points:** HTTP proxy (`CONNECT` + absolute-URI HTTP) for the PS5 "Proxy Server" setting, plain HTTP, and transparent TLS with SNI sniffing (no decryption; used by the Linux gateway). Logs go to the panel with source `PROXY`.
- **On the PS5:** Settings → Network → Set Up Internet Connection → Advanced Settings → Proxy Server = hive IP, port `8088` (keep DNS = hive IP as before). In the panel card **Hive Proxy · PS5 traffic**: policy buttons (Closed hive / Open everything except blocklist), add/remove allowlist hosts, counters and the latest flows (time, type, destination, verdict, reason, bytes).
- **Linux gateway** (`platform/linux/gateway/ph5ve-gateway.sh`, nftables; `--ps5 <ip> --wan <iface> --proxy-port --dns-port --policy closed|open`): the hive becomes the PS5 router — redirects DNS (53) to the hive DNS, redirects TCP 80/443 to the Hive Proxy (SNI), drops UDP 443 (QUIC) and TCP 853 (DoT); in `closed` nothing else is forwarded, in `open` the PS5 is NATed normally. For forcing all traffic, including what ignores a proxy: Linux/Raspberry Pi with root + nftables only (`platform/linux/gateway/README.md`, `platform/linux/README.md`); on Windows use the PS5 proxy setting above.

### Firmware support

- The embedded HenKatio chain supports **PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40 and 14.42** (`SUPPORTED_FIRMWARES` in `JB-Henkatio/src/firmware/supported.js`; offsets and calibration exist only for these — 14.40/14.42 were added and tested by the team). On any other firmware it logs "Firmware X is not supported by HenKatio", sets status "Unsupported firmware" and aborts the chain.
- **13.60 is not supported by HenKatio.** On 13.60 the rest of Ph5ve still works — DNS hijack, HTTPS host, update firewall, Hive Proxy, OpenNP and LG TV export — and `-jb-dir` can serve an external 13.60 host page.
- Details: [`docs/COMPATIBILITY.md`](docs/COMPATIBILITY.md).

---

## Official ways to run Ph5ve

| Method | Status | How |
|---|---|---|
| **Windows (x64)** | Official / tested build target | Run `dist\windows-amd64\START-Ph5ve.bat` as admin (or `ph5ve.exe`). Build: `build/build.ps1 -Targets windows-amd64`. |
| **Linux (x64 / arm64 / arm, including Raspberry Pi)** | Official build target | Build/run the binary for your arch (`linux-amd64`, `linux-arm64`, `linux-arm`). Use `setcap cap_net_bind_service=+ep` or systemd (`platform/linux/`). |
| **macOS (Intel / Apple Silicon)** | Official build target | Build/run `darwin-amd64` or `darwin-arm64`. Run with sudo for ports 53/443, or use `-dns-port 5353 -https-port 8443 -http-port 0`. |
| **Android (Termux, arm64)** | Official build target (advanced) | Use the `android-arm64`/Linux arm64 binary inside Termux; run with alternate ports if needed. |
| **Android (APK)** | Project available (build with Android Studio) | Source project in `platform/android/` (requires Android Studio/SDK to build the APK). |
| **From source (Go, any supported OS)** | Official | `cd core && go run .` or build with `build/build.ps1` / `build/build.sh`. |
| **Linux gateway (nftables, companion)** | Official (Linux root) | Forces PS5 traffic through Hive Proxy: `platform/linux/gateway/ph5ve-gateway.sh` (see gateway README). |

Notes: for ports 53/80/443 you need admin/root/capabilities. On devices where privileged ports are not available, use alternate ports (`-dns-port 5353 -https-port 8443 -http-port 0`) and point the PS5 to the HTTPS port / export firewall rules.

## Quick start (Windows)

1. Double-click `dist\windows-amd64\START-Ph5ve.bat` (accept the administrator prompt: it needs ports 53 and 443).
2. The window shows **this machine's IP**. The panel opens at `http://localhost:8080/`.
3. On the PS5: **Settings → Network → Set Up Internet Connection → edit the connection** → **Primary DNS** = that IP, **Secondary DNS** = empty.
4. **Settings → User's Guide** → the jailbreak opens by itself. Watch the PS5 Logs panel.
5. After the jailbreak: restore the PS5 DNS (or use `firewall` mode with `-mode firewall`).

Without admin: `ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0` and open `https://IP:8443/` on the PS5 (accept the certificate warning). Update blocking then goes on the router using the exported files.

## Command line (core)

```
ph5ve [-mode offline|firewall] [-ip auto|<IPv4>] [-dns-port 53]
      [-https-port 443] [-http-port 80] [-admin-port 8080]
      [-proxy-port 8088] [-proxy-mode closed|open] [-proxy-allow host1,host2]
      [-upstream 9.9.9.9:53,1.1.1.1:53] [-block updates,all,lg-tv]
      [-null-ip] [-np=true|false] [-np-guest=true|false]
      [-np-state dir] [-jb-dir dir] [-jb-url url] [-config file.json] [-version]
```

- `-mode` — `offline` (default) or `firewall`.
- `-ip auto` — picks the best local IPv4 (hotspot/AP interfaces and `.1` addresses preferred). Use `-ip` to force one.
- `-proxy-port` — Hive Proxy TCP port (default `8088`; `0` disables it).
- `-proxy-mode` — `closed` (default: closed hive, only hive/OpenNP + allowlist) or `open` (everything except the blocklists).
- `-proxy-allow` — comma-separated hosts seeded into the closed-hive allowlist (also editable in the panel).
- `-jb-dir` — folder with an external jailbreak page (any static site with `index.html`) served on HTTPS instead of the embedded HenKatio site (e.g. a 13.60 host page); empty = embedded HenKatio.
- `-jb-url` - reverse-proxies an external jailbreak host URL through the hive instead of serving a folder (alternative to `-jb-dir`; e.g. a remote 13.60 host).
- `-block` — `updates` (default), `all` (every PlayStation/PSN/Sony service), `lg-tv` (LG updates, telemetry and ads), `none`.
- `-null-ip` — answer `0.0.0.0`/`::` instead of NXDOMAIN for blocked domains.
- `-np` / `-np-guest` — enable/disable OpenNP at `/np/` (needs `-admin-port` > 0).
- `-config` — JSON file with the same `Config` field names (flags override the file).

Example (Linux with `setcap` or systemd with `CAP_NET_BIND_SERVICE`):

```bash
sudo setcap cap_net_bind_service=+ep ./dist/linux-amd64/ph5ve
./dist/linux-amd64/ph5ve -mode firewall -block updates,lg-tv -np-state /var/lib/ph5ve
```

systemd unit + installer: `platform/linux/`. Linux gateway (PS5 router via nftables, root): `platform/linux/gateway/` — see `platform/linux/gateway/README.md` and `platform/linux/README.md`.

---

## Router firewall (always on)

The panel at `/` has a **Firewall for router / other devices** section:

| File | Where to use |
|---|---|
| `dnsmasq.conf` | OpenWrt, Pi-hole (dnsmasq), routers with dnsmasq |
| `adguard-home.txt` | AdGuard Home (the User's Guide rewrite is created in the UI; the file contains a note) |
| `hosts.txt` | Hosts files, Pi-hole as adlist |
| `lg-tv-hosts.txt` | LG TV protection without root (hosts or list) |

This keeps the PS5 (and the LG TV) protected even when the PC/phone is off.

## OpenNP (Play-Mesh) — community network

The idea from `Docs/OpenNP` (brand `Brand/OpenNP`, cyan `#21d9f3` / pink `#ff2d91` / background `#070b16`, REST+WebSocket hub with relay for hard NATs) is now a **feature of the installer**:

- `/np/` — Play-Mesh page (sign in / create account, lobbies, join a room).
- `POST /np/api/register` · `POST /np/api/login` · `POST /np/api/heartbeat` · `GET /np/api/users`
- `GET|POST /np/api/rooms` · `GET /np/api/rooms/{id}` · `POST /np/api/rooms/{id}/join|leave|kick`
- `GET /np/ws?room=<id>&token=<token>` — **signaling** WebSocket (offer/answer/ICE) for WebRTC between peers; the hub only forwards candidates inside the same room.
- `GET /np/api/stats` — also in `/api/status` (field `np`) and in the panel.
- `federation.jsonl` journal (`-np-state <dir>`) with every event (register, login, rooms, ws) for future federation/relay.

What is done and what is missing: [`docs/OPENNP.md`](docs/OPENNP.md).

## Brand and logo

- Name: **Ph5ve** in every language and every asset.
- Logo: **hexagon + 5** (`assets/logo.svg`, `assets/logo.png`, `assets/lockup.svg`) — cyan-to-pink gradient on #070b16.
- Kit: `assets/banner.svg/.png` (1280x320), `assets/social.svg/.png` (1280x640), `assets/favicon.ico`, `assets/favicon.png`, `assets/apple-touch-icon.png`.
- Landing page: `index.html` (GitHub Pages).
- Palette: cyan `#21d9f3`, pink `#ff2d91`, background `#070b16`, text `#eaf3ff`, line `#183449`, muted `#8190aa`.

## Structure

```
Ph5ve/
├── core/                  Go core (single binary, no CGO)
│   ├── main.go
│   └── internal/
│       ├── admin/         local panel (HTML+JSON) and OpenNP mount
│       ├── app/           configuration, local IP, start/stop
│       ├── data/          embedded lists (hijack, updates, all, lg-tv)
│       ├── dns/           DNS server (UDP+TCP, cache, rules)
│       ├── exports/       dnsmasq, AdGuard Home, hosts, LG TV
│       ├── logbus/        in-memory logs + stdout
│       ├── np/            OpenNP mini-hub (accounts, lobbies, WebSocket)
│       ├── proxy/         Hive Proxy (HTTP/CONNECT/TLS-SNI, closed hive)
│       ├── web/           HTTPS site + HTTP redirect
│       └── webroot/       embedded assets (HenKatio site + TLS)
├── build/                 build.ps1 (Windows) and build.sh (Linux/macOS)
├── dist/                  compiled binaries (not versioned)
├── assets/                banner, social, logo, favicon, lockup (SVG + PNG)
├── index.html             landing page (GitHub Pages)
├── platform/
│   ├── windows/           START-Ph5ve.bat + README.txt
│   ├── linux/             ph5ve.service + install.sh + gateway/ (nftables)
│   ├── android/           Android project (APK) + jniLibs per ABI
│   ├── esp32/             always-on DNS firmware (Arduino/PlatformIO)
│   └── lgtv/              LG blocking script for rooted webOS
└── docs/
    ├── OPENNP.md          OpenNP integration: done vs missing (EN/PT/DE)
    ├── IDEAS.md           names, ideas per platform, roadmap (EN/PT/DE)
    └── COMPATIBILITY.md   PS5 firmware support (EN/PT/DE)
```

## Build

Requires Go 1.22+ (tested with 1.27.5).

```powershell
# Windows (PowerShell): compiles and copies platform\windows into dist\windows-amd64
.\build\build.ps1 -Version 0.1.1 -Targets windows-amd64 -Go C:\path\to\go.exe
# All: windows-amd64, linux-amd64/arm64/arm, darwin-amd64/arm64, android-*
.\build\build.ps1 -Targets all
```

```bash
# Linux/macOS
./build/build.sh all
```

The script copies `../JB-Henkatio/V1.0` (site: `index.html`, `styles.css`, `src/`, `elfldr.elf`, logo, zip) and `cert.pem`/`key.pem` into `core/internal/webroot/assets/` — everything is embedded in the executable. No CGO. Tests: `cd core && go test ./...`.

## Platforms

| Platform | Status | How |
|---|---|---|
| Windows | ✅ compiled and smoke-tested; Hive Proxy works via the PS5 proxy setting (no gateway script) | `dist/windows-amd64/` |
| Linux (x64/arm64/arm) | ✅ build + unit tests + systemd; gateway script (nftables, PS5 router) for root + Linux/Raspberry Pi | `build/build.sh`, `platform/linux/`, `platform/linux/gateway/` |
| macOS (x64/arm64) | ✅ build | `build/build.sh darwin-arm64` |
| Android | ⚠️ core builds (`linux/arm64` etc.) and full APK project included; **APK not built here** (no SDK) | `platform/android/README.md` |
| ESP32 | ⚠️ DNS sketch included (**not tested on hardware**) | `platform/esp32/README.md` |
| LG webOS TV | ✅ hosts export + script for rooted TVs; router without root | `platform/lgtv/README.md` |
| iOS | ❌ not a viable host (no installs outside the store); use a PC/Android as host | `docs/IDEAS.md` |

## Security and limits

- TLS certificate with embedded private key (same model as `JB-Henkatio/V1.0`): LAN-only, for the self-signed User's Guide certificate.
- The OpenNP mini-hub uses salted SHA-256 passwords (stdlib) and in-memory tokens: it is a phase 0/1 LAN hub, not a production federated account system.
- The Hive Proxy does not decrypt HTTPS: it filters and logs by domain/SNI/DNS/IP (metadata + bytes).
- Nothing here bypasses licensing or DRM or distributes protected content; do not redistribute firmware or Sony keys.

## Thank you

### [KernelKatio](https://github.com/Kernelkatio88) · [BreadJS](https://github.com/BreadJS)

OG ScriptKid · Snow Stone · [ssstaris](https://github.com/actuallyssstaris) · RICHARD 7 · R. · TFujiwara · [OVERDRIVE](https://github.com/cloudx99)

## Supporters

Thank you to everyone who helps keep the test hubs online. Monthly supporters on [Ko-fi](https://ko-fi.com/skydoy) can have their name here, and Patrons can add a link.

_No names yet. Yours can be the first._
