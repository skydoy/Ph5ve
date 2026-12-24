# Ph5ve — Ideen und Roadmap

[English](IDEAS.md) · [Português](IDEAS.pt.md) · **Deutsch**

## 1. Name und Logo

- **Name: Ph5ve** — fest, in jeder Sprache und jedem Asset. Keine anderen Namen.
- **Emblem:** der Schild (`brand/ph5ve-shield.svg`) ist gültig; die anderen liegen in `brand/options/` (Galerie: `options.html`) zur Auswahl:
  #0 Schild · #1 Hexagon + 5 · #2 Wabe · #3 PS5-Kachel · #4 Nest · #5 Honigtropfen · #6 Kit-Box · #7 Schwarm.
- Nach der Wahl: Banner + `social` + Favicon + Landing-Page (gleiches Layout wie `skydoy/ps5-1422-pup-decrypt-unpack`).

## 2. OpenNP (Play-Mesh) als Ph5ve-Funktion

Bereits im Core (`core/internal/np`): Marke/Palette, Konten, Präsenz, Lobbys, WebRTC-Signaling pro Raum, Föderations-Journal und eine Karte im Panel. TURN-Relay, Spiel-Adapter und Store bleiben auf der Roadmap (brauchen VPS/Bandbreite). Details: `docs/OPENNP.de.md`.

## 3. Nächstes Feature: alles durch den Hive

**Geschlossener Hive (Standard):** die PS5 darf nur mit Hive/OpenNP sprechen; alles andere wird abgelehnt, mit bearbeitbarer Whitelist im Panel.

1. **Hive Proxy** (`-proxy-port 8088`): HTTP- + CONNECT-Proxy für die PS5 („Proxy-Server" in den Netzwerkeinstellungen der PS5). Derselbe Listener akzeptiert auch transparentes TLS (SNI) und reines HTTP (Host), damit ein Gateway dorthin umleiten kann. Protokolliert jeden Flow (Host, Port, Urteil, Bytes, Dauer) im Panel; Modi `closed` / `open` („alles außer Updates"); Whitelist über `/api/proxy/*`. Läuft überall, kein Root.
2. **Linux-Gateway** (`platform/linux/gateway/`): der Hive wird zum Router der PS5 — nftables-NAT, DNS zwangsweise zum Hive, TCP 80/443 DNAT zum Proxy, UDP 443 (QUIC) verworfen, damit TLS über den Proxy läuft, Forward-Policy drop für die PS5 außer freigegeben. Deckt Verkehr ab, der einen Proxy ignoriert.
3. Ehrliche Grenze: HTTPS-Inhalte werden nicht entschlüsselt (Retail-PS5 hat keinen eigenen CA-Store); Filterung nach Domain/SNI/DNS/IP, Logging sind Metadaten + Bytes.

## 4. Ideen pro Plattform

### Windows / Linux / macOS (PC) — läuft heute
- `dist/windows-amd64/INICIAR-Ph5ve.bat` elevates zu Admin und startet.
- **Watchdog/Autostart**: geplante Aufgabe mit `-mode firewall` (gleiches Muster wie `JB-Henkatio/V1.0/install-service.ps1`).
- **System-Tray** mit Status (aus `/api/status`) und „Panel öffnen".
- **Offline-Auto-Update**: `.zip` mit SHA-256-signierter `versions.json`.
- **Nur-Firewall-Modus** (`-https-port 0 -admin-port 8080`): Always-on-Gerät nur für DNS + Blocking.

### Android (Handy, Hotspot) — Projekt enthalten, APK nicht gebaut
- Core baut für `arm64`/`arm`/`x86_64`; das APK-Projekt startet ihn als Foreground-Service aus `jniLibs/libph5ve.so`.
- **Mit Root**: DNS 53 und HTTPS 443 auf dem Hotspot → PS5 braucht nur DNS = Handy-IP.
- **Ohne Root**: HTTPS auf `8443`, DNS auf `5353`; Jailbreak über `https://IP:8443/`, Update-Blocking über den Panel-Export am Router.
- Als Nächstes: Quick-Settings-Kachel, Zähler in der Benachrichtigung, Hotspot automatisch, `-np-state` im App-Ordner.

### ESP32 / ESP8266 — DNS-Sketch enthalten (nicht auf Hardware getestet)
- Always-on-DNS: `manuals.playstation.net` → Host-IP, `d*01.ps4/ps5.update.playstation.net` + CDN blockiert, Rest weitergeleitet.
- Notfall-AP `Ph5ve` (`192.168.4.1`) ohne WiFi.
- Ausbau: Captive Portal für WiFi, Status-LED, Blocklist von `/api/export/hosts.txt` holen, Ethernet/W5500-Variante. Nur ESP32-S3 mit PSRAM, falls je HTTPS/Seite (~1,1 MB Assets) ausgeliefert werden soll.

### LG webOS TV — Export + Skript enthalten
- **Ohne Root (empfohlen)**: `dnsmasq.conf` / `lg-tv-hosts.txt` / `adguard-home.txt` am Router anwenden.
- **Mit Root** (Homebrew Channel + ssh): `platform/lgtv/instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt` schreibt einen verwalteten Block in `/etc/hosts` mit Backup und Entfernung.
- „LG-TV-Jailbreak": webOS hat den Homebrew Channel über Developer Mode (Apps, kein Root). Echtes Root hängt von Exploits pro Version ab. Beides ist nicht universell.
- Ideen: Homebrew-App „Ph5ve companion" mit Host-Status + QR zum Panel; Update-Blocking für weitere Marken (Samsung Tizen, Android TV) aus denselben Exporten.

### iOS
- Kein praktikabler Host/Installer (Sideload läuft nach 7 Tagen ab). PC/Android als Host nutzen; iPhone nur als Hotspot oder um das Panel in Safari zu öffnen.

## 5. Querschnittsideen

- **Ein-Klick-Installer pro System**: `.bat` (fertig), `.desktop` + systemd (fertig), `.apk`, Raspberry-Pi-Image, OpenWrt-Paket, Docker (`--network host`).
- **QR-Code** im Panel mit `https://IP/` und der IP für die PS5.
- **Druckbare `/guide`-Seite** (Schritt für Schritt) zum Teilen.
- **L3-Firewall nach IP** (optional) für bekannte Update-IPs (riskant für PSN bei geteilten IPs; nur eigene Liste).
- **Labor-Modus**: nur hohe Ports (kein Admin) zum Testen am selben PC.
- **i18n**: PT/EN/ES in Panel- und `/np/`-Texten (Doku bereits EN/PT/DE).
- **Sicherheit**: argon2id für Passwörter, Rate-Limit bei Registrierung/Login, Option `-admin-bind 127.0.0.1`.

## 6. Kurze Roadmap

1. Logo wählen → Banner, Landing-Page, GitHub Pages, Assets.
2. Hive Proxy (geschlossener Hive + Whitelist + Panel) und Linux-Gateway-Skript.
3. APK in Android Studio bauen; mit und ohne Root testen.
4. ESP32 auf Hardware + Captive Portal.
5. OpenNP: Persistenz, Rate-Limit, TURN-Relay.
6. i18n und illustrierter Guide.
