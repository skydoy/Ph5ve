[English](VALIDATION.md) · [Português](VALIDATION.pt.md) · **Deutsch**

# Ph5ve — Validierungs-Runbooks

Manuelle/Hardware-Checklisten. In dieser Windows/CI-Umgebung nicht vollständig beweisbar; echtes Ergebnis unten eintragen.

## Fakten (nicht raten)

- Eingebettete HenKatio-Chain: **PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40, 14.42**. 13.60/andere: `-jb-dir` oder `-jb-url` mit eigenem Host (Ph5ve liefert aus, kein Exploit enthalten). Siehe [COMPATIBILITY.de.md](COMPATIBILITY.de.md) und [FIRMWARE-MATRIX.de.md](FIRMWARE-MATRIX.de.md).
- Panel: `http://<PC-IP>:8080/`. Hive Proxy: `<PC-IP>:8088` (standardmäßig geschlossen). OpenNP: `/np/`. Payloads: `/api/payloads` (Upload/Liste/Download/Entfernen); an PS5 senden: `POST /api/payloads/send` `{"name","ip"}` → TCP 9021 (PS5 muss lauschen).
- Smoke (ohne PS5): `.\scripts\smoke-local.ps1 -Exe .\dist\windows-amd64\ph5ve.exe`.

## 1. PS5 14.22 / 14.23 (Windows, echte Konsole)

Voraussetzung: PS5 auf 14.22 oder 14.23, gleiches LAN wie PC, PC-Firewall erlaubt 53/80/443/8080/8088.

| Schritt | Aktion | Bestanden | Fehlgeschlagen |
|---|---|---|---|
| 1.1 | `dist\windows-amd64\START-Ph5ve.bat` als Admin starten (oder `ph5ve.exe`). | Panel zeigt PC-IP; DNS/HTTP/HTTPS/Admin/Proxy hören. | Port-Bind-Fehler / kein Panel. |
| 1.2 | PS5: Einstellungen → Netzwerk → Verbindung einrichten → Primärer DNS = PC-IP, sekundär leer. | Gespeichert. | — |
| 1.3 | PS5: Benutzerhandbuch öffnen. | Jailbreak-Seite lädt; Ph5ve-Log zeigt `GET /` an PS5. | Seite lädt nicht / DNS nicht umgeleitet. |
| 1.4 | JB-Ergebnis auf PS5 prüfen. | HenKatio läuft (erwartet für 14.22/14.23). | "Unsupported firmware" / Abbruch. |
| 1.5 | PS5: Netzwerk Erweitert → Proxy = PC-IP, Port 8088. Panel → Hive-Proxy-Karte. | Flows erscheinen; Closed blockiert nicht-allowlistete Hosts. | Keine Flows / Proxy nicht erreichbar. |
| 1.6 | Closed → Open im Panel umschalten (`/api/proxy/mode`). | Modus wechselt; Entscheidung passt. | Modus bleibt / API-Fehler. |
| 1.7 | Update-Block: PS5-Updateprüfung darf Sony-Update-Server nicht erreichen (offline/firewall je nach Modus). | Update blockiert / NXDOMAIN oder abgewiesen. | Update wird geladen. |

## 2. Payload Manager End-to-End

| Schritt | Aktion | Bestanden | Fehlgeschlagen |
|---|---|---|---|
| 2.1 | Panel öffnen, Karte Payload Manager sichtbar. | Karte zeigt Anzahl/Dateien. | Karte fehlt/versteckt. |
| 2.2 | Kleine `.elf` (oder erlaubte Datei) hochladen. | Datei erscheint; `GET /api/payloads` listet sie. | Fehler / nicht gelistet. |
| 2.3 | "Abrir" / `/api/payloads/<datei>` abrufen. | Download mit korrekten Bytes. | 404 / falscher Inhalt. |
| 2.4 | PS5-IP setzen, "Enviar p/ PS5" klicken, während ein Payload-Listener auf PS5:9021 läuft (z. B. elfldr bereit). | UI zeigt "Enviado: N bytes"; PS5 empfängt. | Verweigert/Timeout (PS5 muss lauschen). |
| 2.5 | Payload entfernen. | Aus Liste und `files/` (oder `-jb-dir`) entfernt. | Noch vorhanden. |
| 2.6 | Path-Traversal: `GET /api/payloads/../app.go`. | 403/404, kein Leak. | Dateiinhalt geliefert. |

## 3. Autoloader (auf der Konsole) — INTEGRATION AUSSTEHEND

Status: nur Scaffold (`platform/autoloader/`). Noch nicht in die eingebettete HenKatio-Seite verdrahtet; nicht auf Hardware validiert.

| Schritt | Aktion | Bestanden | Fehlgeschlagen |
|---|---|---|---|
| 3.1 | Integration laut `platform/autoloader/README.md` (JS kopieren, `<script>` + `Ph5veAutoloader.init/start`). | Seite lädt ohne JS-Fehler. | Syntax/Runtime-Fehler. |
| 3.2 | Nach erfolgreichem JB auf 14.22/14.23: konfigurierte Payloads von `/api/payloads/<file>` werden geholt. | Log zeigt jeden Fetch; kein Chain-Crash. | Crash / kein Fetch. |
| 3.3 | Echte Ausführung auf der Konsole bestätigen. | Payload läuft (benötigt bestätigten elfldr-Handoff). | Nur Fetch, keine Ausführung — TODO notieren. |

## 4. Linux-Gateway (echtes root + nftables)

Voraussetzung: Linux/Raspberry Pi, root, nftables, Ph5ve läuft dort, PS5 nutzt Host als Gateway.

| Schritt | Aktion | Bestanden | Fehlgeschlagen |
|---|---|---|---|
| 4.1 | `sudo ./platform/linux/gateway/ph5ve-gateway.sh setup --ps5 <PS5_IP> --wan <iface> --policy closed`. | Tabelle `inet ph5ve` erstellt; Regeln angezeigt. | nft fehlt / Regel-Fehler. |
| 4.2 | `status`. | Tabelle, `ip_forward`, PS5-Regel, Redirect 53/80/443. | Regeln fehlen. |
| 4.3 | PS5 surfen; DNS 53 und TCP 80/443 gehen zum Hive Proxy; UDP 443 (QUIC) und TCP 853 (DoT) fallen. | Flows sichtbar; kein QUIC/DoT-Leak. | Leak beobachtet. |
| 4.4 | `teardown`. | Tabelle entfernt (ip_forward bleibt absichtlich unverändert). | Regeln bleiben. |

## 5. 13.60 mit externem Host

| Schritt | Aktion | Bestanden | Fehlgeschlagen |
|---|---|---|---|
| 5.1 | Ordner mit eigener `index.html`. `ph5ve.exe -jb-dir C:\pfad\host`. | Ph5ve startet; Log "external page". | Fehler "index.html ... missing". |
| 5.2 | PS5 13.60: DNS auf PC, Benutzerhandbuch öffnen. | Eigene index.html wird ausgeliefert. | Nicht geliefert / falsche Seite. |
| 5.3 | Ehrliche Grenze bestätigen. | Keine HenKatio-Chain (13.60 nicht unterstützt); nur Host ausgeliefert. | Behauptung eingebetteter 13.60-JB. |
| 5.4 | (Optional) `-jb-url https://dein-host` Reverse Proxy. | Externer Host über Hive ausgeliefert. | 502 / kein Proxy. |

## 6. Android / ESP32 / LG webOS

| Plattform | Schritt | Bestanden | Fehlgeschlagen |
|---|---|---|---|
| Android | `platform/android/` in Android Studio bauen (SDK), APK installieren, Dienst starten, PS5-DNS auf Handy. | DNS/HTTPS wie Desktop-Core. | Build/Install/Laufzeit-Fehler. |
| Android (Termux) | arm64-Linux-Build auf Gerät ausführen (Ports/Caps je nach Möglichkeit). | Core startet. | Port/Cap-Einschränkung. |
| ESP32 | Sketch `platform/esp32/` flashen (Hardware); als DNS nutzen. | DNS-Hijack für manuals funktioniert. | Nicht getestet / kein WiFi/DNS. |
| LG webOS | `lg-tv-hosts.txt` aus Panel exportieren; laut `platform/lgtv/README.md` anwenden (root) oder Router-DNS. | LG-Update/Telemetrie-Domains blockiert. | Domains lösen auf. |

## Ergebnisprotokoll (von Hand ausfüllen)

| Datum | Firmware/Gerät | Szenario | Bestanden/Fehlgeschlagen | Notizen |
|---|---|---|---|---|
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |