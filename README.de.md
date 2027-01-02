![Ph5ve - o hive da PS5 - Offline-Installer + Firewall](assets/banner.de.svg)

![PS5-Firmware](https://img.shields.io/badge/PS5-14.00--14.42-21d9f3?style=for-the-badge&labelColor=070b16)
![einzelne Datei](https://img.shields.io/badge/Datei-einzelne-ff2d91?style=for-the-badge&labelColor=070b16)
![Offline + Firewall](https://img.shields.io/badge/offline-%2B%20firewall-21d9f3?style=for-the-badge&labelColor=070b16)
![OpenNP integriert](https://img.shields.io/badge/OpenNP-integriert-ff2d91?style=for-the-badge&labelColor=070b16)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-support-ff9a3c?style=for-the-badge&labelColor=070b16)](https://ko-fi.com/skydoy)
[![Discord](https://img.shields.io/badge/Discord-join-5865F2?style=for-the-badge&labelColor=070b16&logo=discord&logoColor=white)](https://discord.gg/ztw6d7rhjQ)

# Ph5ve

[English](README.md) · [Português](README.pt.md) · **Deutsch**

**Offline-Installer + Firmware-Update-Firewall für PS5** — eine einzige ausführbare Datei (Go-Core) mit derselben Erfahrung unter Windows, Linux, macOS und Android (Termux/APK), plus dem integrierten Community-Mini-Hub **OpenNP (Play-Mesh)**, dem **Hive Proxy** (standardmäßig geschlossener Hive), dem Linux-Gateway-Skript und Firewall-Exporten für Router und LG-TVs.

> **Geltungsbereich:** PS5-Firmware **14.00 / 14.10 / 14.20 / 14.22 / 14.23 / 14.40 / 14.42** (HenKatio-Kette, `JB-Henkatio/V1.0`, im Binary eingebettet). Nur für Konsolen in deinem Besitz. Aktualisiere die PS5-Firmware nicht.

Repo: **https://github.com/skydoy/Ph5ve** · Projektseite: **https://skydoy.github.io/Ph5ve/** · Lizenz: MIT · Team: Skydoy & KernelKatio.

**Projekt unterstützen:** Wenn dir Ph5ve oder OpenNP nützt, kannst du auf [ko-fi.com/skydoy](https://ko-fi.com/skydoy) helfen, Server und Testhardware zu bezahlen.

**Community:** Fragen, Hilfe und Neuigkeiten gibt es im [Ph5ve-Discord](https://discord.gg/ztw6d7rhjQ).

---

## Was es macht

| Komponente | Zweck |
|---|---|
| **DNS (Port 53, UDP+TCP)** | Die Adresse des Benutzerhandbuchs → IP dieses Geräts (Benutzerhandbuch öffnet den Jailbreak). PS5/PS4-Update-Downloadserver → NXDOMAIN. Im Modus `firewall` geht alles andere an den Upstream (PSN/Spiele funktionieren weiter). |
| **HTTPS (443)** | Liefert die HenKatio-Seite (Zertifikat für die Adresse des Benutzerhandbuchs) mit `elfldr.elf` und allen Assets eingebettet, oder einen externen Jailbreak-Seitenordner aus `-jb-dir` (jede statische Seite mit `index.html`). `/document/...` leitet auf `/` um. Sensible Dateien (`cert.pem`, `key.pem` usw.) werden nie ausgeliefert. |
| **HTTP (80)** | Leitet auf HTTPS um (abschaltbar). |
| **Lokales Panel (`http://IP:8080/`)** | Live-Status, Zähler, Logs, die IP für die PS5, die **Hive-Proxy**-Karte (Policy-Buttons, Whitelist, Flows, `GET /api/proxy`, `POST /api/proxy/mode`, `/api/proxy/allow`, `/api/proxy/remove`) und **fertige Exporte**: `dnsmasq.conf`, `adguard-home.txt`, `hosts.txt` (Pi-hole/hosts) und `lg-tv-hosts.txt` (LG-TV). |
| **Hive Proxy (8088)** | Ein TCP-Listener für die PS5: HTTP-Proxy (`CONNECT` + absolute-URI-HTTP), reines HTTP und transparentes TLS mit SNI-Sniffing (keine Entschlüsselung). `closed` = geschlossener Hive (nur Hive/OpenNP und Whitelist); `open` = alles außer den Blocklisten. Linux-Gateway-Skript in `platform/linux/gateway/` zwingt den gesamten PS5-Verkehr (auch was einen Proxy ignoriert) durch den Hive. |
| **OpenNP (`/np/`)** | Play-Mesh-Mini-Hub: Konten, Präsenz, Lobbys und WebSocket-Signaling für WebRTC zwischen Peers. Optionales Föderations-Journal (`-np-state`). |

### Modi

- **`offline`** (Standard): die PS5 spricht nur mit diesem Gerät — kein Internet, keine Updates.
- **`firewall`**: die PS5 behält Internet (PSN, Store, Spiele), aber Firmware-Update-Server sind unerreichbar. Die Liste blockiert nur die Firmware-Downloadserver und das Akamai-CDN; Update-Listen-Hosts (`f...`) bleiben frei, damit der PSN-Verbindungstest nicht mit `NW-102312-9` scheitert.

### Hive Proxy (geschlossener Hive)

- **Geschlossener Hive als Standard:** `-proxy-port 8088` (0 deaktiviert) und `-proxy-mode closed` blockieren alles von der PS5 außer dem Hive selbst/OpenNP (lokale IPs + localhost) und den Whitelist-Einträgen. Blocklisten gewinnen immer.
- **Offener Modus:** `-proxy-mode open` erlaubt alles außer den Blocklisten — z. B. Firmware-Updates, und mit `-block updates,all` alle Sony/PSN-Dienste.
- **Ein Listener, drei Zugänge:** HTTP-Proxy (`CONNECT` + absolute-URI-HTTP) für die PS5-Einstellung „Proxy-Server", reines HTTP und transparentes TLS mit SNI-Sniffing (keine Entschlüsselung; vom Linux-Gateway genutzt). Logs gehen mit Quelle `PROXY` ins Panel.
- **Auf der PS5:** Einstellungen → Netzwerk → Internetverbindung einrichten → Erweiterte Einstellungen → Proxy-Server = Hive-IP, Port `8088` (DNS = Hive-IP wie bisher). In der Panel-Karte **Hive Proxy · PS5 traffic**: Policy-Buttons (Geschlossener Hive / Alles außer Blockliste öffnen), Whitelist-Hosts hinzufügen/entfernen, Zähler und die letzten Flows (Zeit, Typ, Ziel, Urteil, Grund, Bytes).
- **Linux-Gateway** (`platform/linux/gateway/ph5ve-gateway.sh`, nftables; `--ps5 <ip> --wan <iface> --proxy-port --dns-port --policy closed|open`): der Hive wird zum Router der PS5 — leitet DNS (53) an den Hive-DNS um, leitet TCP 80/443 an den Hive Proxy um (SNI), verwirft UDP 443 (QUIC) und TCP 853 (DoT); bei `closed` wird sonst nichts von der PS5 weitergeleitet, bei `open` wird die PS5 normal genattet. Um den gesamten Verkehr zu erzwingen, auch was einen Proxy ignoriert: nur Linux/Raspberry Pi mit Root + nftables (`platform/linux/gateway/README.md`, `platform/linux/README.md`); unter Windows die PS5-Proxy-Einstellung oben nutzen.

### Firmware-Unterstützung

- Die eingebettete HenKatio-Kette unterstützt **PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40 und 14.42** (`SUPPORTED_FIRMWARES` in `JB-Henkatio/src/firmware/supported.js`; Offsets und Kalibrierung existieren nur dafür — 14.40/14.42 wurden vom Team hinzugefügt und getestet). Bei jeder anderen Firmware loggt sie „Firmware X is not supported by HenKatio", setzt den Status „Unsupported firmware" und bricht die Kette ab.
- **13.60 wird von HenKatio nicht unterstützt.** Auf 13.60 funktioniert der Rest von Ph5ve weiter — DNS-Hijack, HTTPS-Host, Update-Firewall, Hive Proxy, OpenNP und LG-TV-Export — und `-jb-dir` kann eine externe 13.60-Host-Seite ausliefern.
- Details: [`docs/COMPATIBILITY.de.md`](docs/COMPATIBILITY.de.md).

---

## Schnellstart (Windows)

1. Doppelklick auf `dist\windows-amd64\START-Ph5ve.bat` (Administrator bestätigen: braucht Ports 53 und 443).
2. Das Fenster zeigt die **IP dieses Rechners**. Das Panel öffnet unter `http://localhost:8080/`.
3. Auf der PS5: **Einstellungen → Netzwerk → Internetverbindung einrichten → Verbindung bearbeiten** → **Primärer DNS** = diese IP, **Sekundärer DNS** = leer.
4. **Einstellungen → Benutzerhandbuch** → der Jailbreak öffnet sich von selbst. Beobachte das Logs-Panel der PS5.
5. Nach dem Jailbreak: DNS der PS5 zurücksetzen (oder `firewall`-Modus mit `-mode firewall`).

Ohne Admin: `ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0` und auf der PS5 `https://IP:8443/` öffnen (Zertifikatswarnung akzeptieren). Das Update-Blocking läuft dann über den Router mit den exportierten Dateien.

## Kommandozeile (Core)

```
ph5ve [-mode offline|firewall] [-ip auto|<IPv4>] [-dns-port 53]
      [-https-port 443] [-http-port 80] [-admin-port 8080]
      [-proxy-port 8088] [-proxy-mode closed|open] [-proxy-allow host1,host2]
      [-upstream 9.9.9.9:53,1.1.1.1:53] [-block updates,all,lg-tv]
      [-null-ip] [-np=true|false] [-np-guest=true|false]
      [-np-state ordner] [-jb-dir ordner] [-config datei.json] [-version]
```

- `-mode` — `offline` (Standard) oder `firewall`.
- `-ip auto` — wählt die beste lokale IPv4 (Hotspot/AP-Schnittstellen und `.1`-Adressen bevorzugt). Mit `-ip` festlegen.
- `-proxy-port` — TCP-Port des Hive Proxy (Standard `8088`; `0` deaktiviert ihn).
- `-proxy-mode` — `closed` (Standard: geschlossener Hive, nur Hive/OpenNP + Whitelist) oder `open` (alles außer den Blocklisten).
- `-proxy-allow` — kommagetrennte Hosts, mit denen die Whitelist des geschlossenen Hives vorbefüllt wird (auch im Panel bearbeitbar).
- `-jb-dir` — Ordner mit einer externen Jailbreak-Seite (jede statische Seite mit `index.html`), per HTTPS statt der eingebetteten HenKatio-Seite ausgeliefert (z. B. eine 13.60-Host-Seite); leer = eingebettetes HenKatio.
- `-jb-url` - Reverse-Proxy einer externen Jailbreak-Host-URL durch den Hive statt eines Ordners (Alternative zu `-jb-dir`; z. B. ein entfernter 13.60-Host).
- `-block` — `updates` (Standard), `all` (alle PlayStation/PSN/Sony-Dienste), `lg-tv` (LG-Updates, Telemetrie und Werbung), `none`.
- `-null-ip` — antwortet `0.0.0.0`/`::` statt NXDOMAIN für blockierte Domains.
- `-np` / `-np-guest` — OpenNP unter `/np/` ein/aus (braucht `-admin-port` > 0).
- `-config` — JSON-Datei mit denselben `Config`-Feldnamen (Flags überschreiben die Datei).

Beispiel (Linux mit `setcap` oder systemd mit `CAP_NET_BIND_SERVICE`):

```bash
sudo setcap cap_net_bind_service=+ep ./dist/linux-amd64/ph5ve
./dist/linux-amd64/ph5ve -mode firewall -block updates,lg-tv -np-state /var/lib/ph5ve
```

systemd-Unit + Installer: `platform/linux/`. Linux-Gateway (PS5-Router via nftables, Root): `platform/linux/gateway/` — siehe `platform/linux/gateway/README.md` und `platform/linux/README.md`.

---

## Router-Firewall (immer aktiv)

Das Panel unter `/` hat einen Abschnitt **Firewall für Router / andere Geräte**:

| Datei | Einsatzort |
|---|---|
| `dnsmasq.conf` | OpenWrt, Pi-hole (dnsmasq), Router mit dnsmasq |
| `adguard-home.txt` | AdGuard Home (das Rewrite für das Benutzerhandbuch wird in der Oberfläche erstellt; Hinweis in der Datei) |
| `hosts.txt` | Hosts-Dateien, Pi-hole als Adlist |
| `lg-tv-hosts.txt` | LG-TV-Schutz ohne Root (Hosts oder Liste) |

So bleiben PS5 (und der LG-TV) geschützt, auch wenn PC/Handy aus sind.

## OpenNP (Play-Mesh) — Community-Netzwerk

Die Idee aus `Docs/OpenNP` (Marke `Brand/OpenNP`, Cyan `#21d9f3` / Pink `#ff2d91` / Hintergrund `#070b16`, REST+WebSocket-Hub mit Relay für schwierige NATs) ist jetzt eine **Funktion des Installers**:

- `/np/` — Play-Mesh-Seite (anmelden/Konto erstellen, Lobbys, Raum beitreten).
- `POST /np/api/register` · `POST /np/api/login` · `POST /np/api/heartbeat` · `GET /np/api/users`
- `GET|POST /np/api/rooms` · `GET /np/api/rooms/{id}` · `POST /np/api/rooms/{id}/join|leave|kick`
- `GET /np/ws?room=<id>&token=<token>` — **Signaling**-WebSocket (Offer/Answer/ICE) für WebRTC zwischen Peers; der Hub leitet Kandidaten nur innerhalb desselben Raums weiter.
- `GET /np/api/stats` — auch in `/api/status` (Feld `np`) und im Panel.
- Journal `federation.jsonl` (`-np-state <Ordner>`) mit allen Ereignissen (Registrierung, Login, Räume, WS) für künftige Föderation/Relay.

Was fertig ist und was fehlt: [`docs/OPENNP.de.md`](docs/OPENNP.de.md).

## Marke und Logo

- Name: **Ph5ve** in jeder Sprache und jedem Asset.
- Logo: **Hexagon + 5** (`assets/logo.svg`, `assets/logo.png`, `assets/lockup.svg`) — Cyan-zu-Pink-Verlauf auf `#070b16`.
- Kit: `assets/banner.svg/.png` (1280x320), `assets/social.svg/.png` (1280x640), `assets/favicon.ico`, `assets/favicon.png`, `assets/apple-touch-icon.png`.
- Landing-Page: `index.html` (GitHub Pages).
- Palette: Cyan `#21d9f3`, Pink `#ff2d91`, Hintergrund `#070b16`, Text `#eaf3ff`, Linie `#183449`, gedämpft `#8190aa`.

## Struktur

```
Ph5ve/
├── core/                  Go-Core (ein Binary, kein CGO)
│   ├── main.go
│   └── internal/
│       ├── admin/         lokales Panel (HTML+JSON) und OpenNP-Mount
│       ├── app/           Konfiguration, lokale IP, Start/Stopp
│       ├── data/          eingebettete Listen (hijack, updates, all, lg-tv)
│       ├── dns/           DNS-Server (UDP+TCP, Cache, Regeln)
│       ├── exports/       dnsmasq, AdGuard Home, hosts, LG-TV
│       ├── logbus/        Logs im Speicher + stdout
│       ├── np/            OpenNP-Mini-Hub (Konten, Lobbys, WebSocket)
│       ├── proxy/         Hive Proxy (HTTP/CONNECT/TLS-SNI, geschlossener Hive)
│       ├── web/           HTTPS-Seite + HTTP-Redirect
│       └── webroot/       eingebettete Assets (HenKatio-Seite + TLS)
├── build/                 build.ps1 (Windows) und build.sh (Linux/macOS)
├── dist/                  kompilierte Binaries (nicht versioniert)
├── assets/                Banner, Social, Logo, Favicon, Lockup (SVG + PNG)
├── index.html             Landing-Page (GitHub Pages)
├── platform/
│   ├── windows/           START-Ph5ve.bat + README.txt
│   ├── linux/             ph5ve.service + install.sh + gateway/ (nftables)
│   ├── android/           Android-Projekt (APK) + jniLibs pro ABI
│   ├── esp32/             Always-on-DNS-Firmware (Arduino/PlatformIO)
│   └── lgtv/              LG-Blockier-Skript für gerootetes webOS
└── docs/
    ├── OPENNP.md          OpenNP-Integration: fertig vs. offen (EN/PT/DE)
    ├── IDEAS.md           Namen, Ideen pro Plattform, Roadmap (EN/PT/DE)
    └── COMPATIBILITY.md   PS5-Firmware-Unterstützung (EN/PT/DE)
```

## Build

Benötigt Go 1.22+ (getestet mit 1.27.5).

```powershell
# Windows (PowerShell): kompiliert und kopiert platform\windows nach dist\windows-amd64
.\build\build.ps1 -Version 0.1.1 -Targets windows-amd64 -Go C:\pfad\zu\go.exe
# Alle: windows-amd64, linux-amd64/arm64/arm, darwin-amd64/arm64, android-*
.\build\build.ps1 -Targets all
```

```bash
# Linux/macOS
./build/build.sh all
```

Das Skript kopiert `../JB-Henkatio/V1.0` (Seite: `index.html`, `styles.css`, `src/`, `elfldr.elf`, Logo, Zip) und `cert.pem`/`key.pem` nach `core/internal/webroot/assets/` — alles wird ins Binary eingebettet. Kein CGO. Tests: `cd core && go test ./...`.

## Plattformen

| Plattform | Status | Wie |
|---|---|---|
| Windows | ✅ kompiliert und per Smoke-Test geprüft; Hive Proxy läuft über die PS5-Proxy-Einstellung (kein Gateway-Skript) | `dist/windows-amd64/` |
| Linux (x64/arm64/arm) | ✅ Build + Unit-Tests + systemd; Gateway-Skript (nftables, PS5-Router) für Root + Linux/Raspberry Pi | `build/build.sh`, `platform/linux/`, `platform/linux/gateway/` |
| macOS (x64/arm64) | ✅ Build | `build/build.sh darwin-arm64` |
| Android | ⚠️ Core baut (`linux/arm64` usw.) und komplettes APK-Projekt enthalten; **APK hier nicht gebaut** (kein SDK) | `platform/android/README.md` |
| ESP32 | ⚠️ DNS-Sketch enthalten (**nicht auf Hardware getestet**) | `platform/esp32/README.md` |
| LG webOS TV | ✅ Hosts-Export + Skript für gerootete TVs; Router ohne Root | `platform/lgtv/README.md` |
| iOS | ❌ kein praktikabler Host (keine Installation außerhalb des Stores); PC/Android als Host nutzen | `docs/IDEAS.de.md` |

## Sicherheit und Grenzen

- TLS-Zertifikat mit eingebettetem privatem Schlüssel (gleiches Modell wie `JB-Henkatio/V1.0`): nur LAN, für das selbstsignierte Zertifikat des Benutzerhandbuchs.
- Der OpenNP-Mini-Hub nutzt gesalzene SHA-256-Passwörter (stdlib) und Tokens im Speicher: ein LAN-Hub der Phase 0/1, kein produktives föderiertes Kontosystem.
- Der Hive Proxy entschlüsselt kein HTTPS: Filterung und Logging nach Domain/SNI/DNS/IP (Metadaten + Bytes).
- Nichts hier umgeht Lizenzierung oder DRM oder verbreitet geschützte Inhalte; Firmware oder Sony-Schlüssel nicht weiterverbreiten.

## Danke

### [KernelKatio](https://github.com/Kernelkatio88) · [BreadJS](https://github.com/BreadJS)

OG ScriptKid · Snow Stone · [ssstaris](https://github.com/actuallyssstaris) · RICHARD 7 · R. · TFujiwara · [OVERDRIVE](https://github.com/cloudx99)

## Unterstützer

Danke an alle, die helfen, die Test-Hubs online zu halten. Wer monatlich auf [Ko-fi](https://ko-fi.com/skydoy) unterstützt, kann hier genannt werden. Patrons können zusätzlich einen Link angeben.

_Noch keine Namen. Deiner kann der erste sein._
