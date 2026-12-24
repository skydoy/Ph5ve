![Ph5ve - o hive da PS5 - Offline-Installer + Firewall](assets/banner.de.svg)

![PS5-Firmware](https://img.shields.io/badge/PS5-14.00--14.23-21d9f3?style=for-the-badge&labelColor=070b16)
![einzelne Datei](https://img.shields.io/badge/Datei-einzelne-ff2d91?style=for-the-badge&labelColor=070b16)
![Offline + Firewall](https://img.shields.io/badge/offline-%2B%20firewall-21d9f3?style=for-the-badge&labelColor=070b16)
![OpenNP integriert](https://img.shields.io/badge/OpenNP-integriert-ff2d91?style=for-the-badge&labelColor=070b16)

# Ph5ve

[English](README.md) · [Português](README.pt.md) · **Deutsch**

**Offline-Installer + Firmware-Update-Firewall für PS5** — eine einzige ausführbare Datei (Go-Core) mit derselben Erfahrung unter Windows, Linux, macOS und Android (Termux/APK), plus dem integrierten Community-Mini-Hub **OpenNP (Play-Mesh)** und Firewall-Exporten für Router und LG-TVs.

> **Geltungsbereich:** PS5-Firmware **14.00 / 14.10 / 14.20 / 14.22 / 14.23** (HenKatio-Kette, `JB-Henkatio/V1.0`, im Binary eingebettet). Nur für Konsolen in deinem Besitz. Aktualisiere die PS5-Firmware nicht.

Repo: **https://github.com/skydoy/Ph5ve** · Projektseite: **https://skydoy.github.io/Ph5ve/** · Lizenz: MIT · Team: Skydoy & KernelKatio.

---

## Was es macht

| Komponente | Zweck |
|---|---|
| **DNS (Port 53, UDP+TCP)** | `manuals.playstation.net` → IP dieses Geräts (Benutzerhandbuch öffnet den Jailbreak). PS5/PS4-Update-Downloadserver → NXDOMAIN. Im Modus `firewall` geht alles andere an den Upstream (PSN/Spiele funktionieren weiter). |
| **HTTPS (443)** | Liefert die HenKatio-Seite (Zertifikat für `manuals.playstation.net`) mit `elfldr.elf` und allen Assets eingebettet. `/document/...` leitet auf `/` um. Sensible Dateien (`cert.pem`, `key.pem` usw.) werden nie ausgeliefert. |
| **HTTP (80)** | Leitet auf HTTPS um (abschaltbar). |
| **Lokales Panel (`http://IP:8080/`)** | Live-Status, Zähler, Logs, die IP für die PS5 und **fertige Exporte**: `dnsmasq.conf`, `adguard-home.txt`, `hosts.txt` (Pi-hole/hosts) und `lg-tv-hosts.txt` (LG-TV). |
| **OpenNP (`/np/`)** | Play-Mesh-Mini-Hub: Konten, Präsenz, Lobbys und WebSocket-Signaling für WebRTC zwischen Peers. Optionales Föderations-Journal (`-np-state`). |

### Modi

- **`offline`** (Standard): die PS5 spricht nur mit diesem Gerät — kein Internet, keine Updates.
- **`firewall`**: die PS5 behält Internet (PSN, Store, Spiele), aber Firmware-Update-Server sind unerreichbar. Die Liste blockiert nur `d<region>01.ps{4,5}.update.playstation.net` und das Akamai-CDN; Update-Listen-Hosts (`f...`) bleiben frei, damit der PSN-Verbindungstest nicht mit `NW-102312-9` scheitert.

> **Roadmap (als Nächstes):** *Hive Proxy* (geschlossener Hive: alles von der PS5 blockieren, Hive/OpenNP erlauben, Whitelist im Panel bearbeitbar) und das Linux-Gateway-Skript, damit der gesamte Verkehr — auch was einen Proxy ignoriert — durch den Hive läuft.

---

## Schnellstart (Windows)

1. Doppelklick auf `dist\windows-amd64\INICIAR-Ph5ve.bat` (Administrator bestätigen: braucht Ports 53 und 443).
2. Das Fenster zeigt die **IP dieses Rechners**. Das Panel öffnet unter `http://localhost:8080/`.
3. Auf der PS5: **Einstellungen → Netzwerk → Internetverbindung einrichten → Verbindung bearbeiten** → **Primärer DNS** = diese IP, **Sekundärer DNS** = leer.
4. **Einstellungen → Benutzerhandbuch** → der Jailbreak öffnet sich von selbst. Beobachte das Logs-Panel der PS5.
5. Nach dem Jailbreak: DNS der PS5 zurücksetzen (oder `firewall`-Modus mit `-mode firewall`).

Ohne Admin: `ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0` und auf der PS5 `https://IP:8443/` öffnen (Zertifikatswarnung akzeptieren). Das Update-Blocking läuft dann über den Router mit den exportierten Dateien.

## Kommandozeile (Core)

```
ph5ve [-mode offline|firewall] [-ip auto|<IPv4>] [-dns-port 53]
      [-https-port 443] [-http-port 80] [-admin-port 8080]
      [-upstream 9.9.9.9:53,1.1.1.1:53] [-block updates,all,lg-tv]
      [-null-ip] [-np=true|false] [-np-guest=true|false]
      [-np-state ordner] [-config datei.json] [-version]
```

- `-mode` — `offline` (Standard) oder `firewall`.
- `-ip auto` — wählt die beste lokale IPv4 (Hotspot/AP-Schnittstellen und `.1`-Adressen bevorzugt). Mit `-ip` festlegen.
- `-block` — `updates` (Standard), `all` (alle PlayStation/PSN/Sony-Dienste), `lg-tv` (LG-Updates, Telemetrie und Werbung), `none`.
- `-null-ip` — antwortet `0.0.0.0`/`::` statt NXDOMAIN für blockierte Domains.
- `-np` / `-np-guest` — OpenNP unter `/np/` ein/aus (braucht `-admin-port` > 0).
- `-config` — JSON-Datei mit denselben `Config`-Feldnamen (Flags überschreiben die Datei).

Beispiel (Linux mit `setcap` oder systemd mit `CAP_NET_BIND_SERVICE`):

```bash
sudo setcap cap_net_bind_service=+ep ./dist/linux-amd64/ph5ve
./dist/linux-amd64/ph5ve -mode firewall -block updates,lg-tv -np-state /var/lib/ph5ve
```

systemd-Unit + Installer: `platform/linux/`.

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
- Logo: **Hexagon + 5** (`assets/logo.svg`, `assets/logo.png`, `assets/lockup.svg`) — Cyan-zu-Pink-Verlauf auf `#070b16`. Andere Emblem-Optionen wurden verworfen.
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
│       ├── web/           HTTPS-Seite + HTTP-Redirect
│       └── webroot/       eingebettete Assets (HenKatio-Seite + TLS)
├── build/                 build.ps1 (Windows) und build.sh (Linux/macOS)
├── dist/                  kompilierte Binaries (nicht versioniert)
├── assets/                Banner, Social, Logo, Favicon, Lockup (SVG + PNG)`n├── index.html             Landing-Page (GitHub Pages)`n├── platform/
│   ├── windows/           INICIAR-Ph5ve.bat + LEIA-ME.txt
│   ├── linux/             ph5ve.service + instalar.sh
│   ├── android/           Android-Projekt (APK) + jniLibs pro ABI
│   ├── esp32/             Always-on-DNS-Firmware (Arduino/PlatformIO)
│   └── lgtv/              LG-Blockier-Skript für gerootetes webOS
└── docs/
    ├── OPENNP.md          OpenNP-Integration: fertig vs. offen (EN/PT/DE)
    └── IDEAS.md           Namen, Ideen pro Plattform, Roadmap (EN/PT/DE)
```

## Build

Benötigt Go 1.22+ (getestet mit 1.27.5).

```powershell
# Windows (PowerShell): kompiliert und kopiert platform\windows nach dist\windows-amd64
.\build\build.ps1 -Version 0.1.0 -Targets windows-amd64 -Go C:\pfad\zu\go.exe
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
| Windows | ✅ kompiliert und per Smoke-Test geprüft | `dist/windows-amd64/` |
| Linux (x64/arm64/arm) | ✅ Build + Unit-Tests + systemd | `build/build.sh`, `platform/linux/` |
| macOS (x64/arm64) | ✅ Build | `build/build.sh darwin-arm64` |
| Android | ⚠️ Core baut (`linux/arm64` usw.) und komplettes APK-Projekt enthalten; **APK hier nicht gebaut** (kein SDK) | `platform/android/README.md` |
| ESP32 | ⚠️ DNS-Sketch enthalten (**nicht auf Hardware getestet**) | `platform/esp32/README.md` |
| LG webOS TV | ✅ Hosts-Export + Skript für gerootete TVs; Router ohne Root | `platform/lgtv/README.md` |
| iOS | ❌ kein praktikabler Host (keine Installation außerhalb des Stores); PC/Android als Host nutzen | `docs/IDEAS.de.md` |

## Sicherheit und Grenzen

- TLS-Zertifikat mit eingebettetem privatem Schlüssel (gleiches Modell wie `JB-Henkatio/V1.0`): nur LAN, für das selbstsignierte Zertifikat `manuals.playstation.net`.
- Der OpenNP-Mini-Hub nutzt gesalzene SHA-256-Passwörter (stdlib) und Tokens im Speicher: ein LAN-Hub der Phase 0/1, kein produktives föderiertes Kontosystem.
- Nichts hier umgeht Lizenzierung oder DRM oder verbreitet geschützte Inhalte; Firmware oder Sony-Schlüssel nicht weiterverbreiten.
