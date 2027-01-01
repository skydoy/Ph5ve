[English](PAYLOAD-MANAGER.md) · [Português](PAYLOAD-MANAGER.pt.md) · **Deutsch**

# Payload Manager

Der Payload Manager speichert ELF-/Binärdateien auf dem Ph5ve-Host, liefert sie über das Admin-Panel aus und sendet (finale API, siehe unten) eine ELF an eine PS5, die auf TCP-Port **9021** lauscht. Er ist nur Ablage und Sender: Er führt selbst keinen Jailbreak auf der Konsole aus.

## Wozu er dient

- Payload-Dateien an einem Ort (`files/`, siehe unten) sammeln statt sie über Festplatten zu jagen.
- Sie über die Panel-Karte oder die API unten auflisten, hochladen und entfernen.
- Eine gespeicherte Datei unter `GET /api/payloads/{file}` herunterladen/ausliefern.
- Eine gespeicherte ELF direkt an eine jailgebreakte PS5 unter `<ip>:9021` senden: `POST /api/payloads/send`.

## API-Endpunkte

Alle Routen leben auf dem Server des Admin-Panels (Standard `http://<hive-ip>:8080/`). JSON-Antworten nutzen `Content-Type: application/json; charset=utf-8` und `Cache-Control: no-store`.

| Methode | Pfad | Body / Query | Antwort |
|---|---|---|---|
| GET | `/api/payloads` | — | `{"total":N,"payloads":[{"name","file","size","created"},…]}` |
| POST | `/api/payloads` | multipart/form-data: `payload` (Datei), optional `name` | `{"ok":true,"name":"…"}` · 400 `{"error":"…"}` |
| DELETE | `/api/payloads?name=<name>` | Query `name` (Pflicht) | `{"ok":true\|false}` · 400, wenn `name` fehlt |
| GET | `/api/payloads/{file}` | nur Dateiname, keine Pfadtrenner | Dateibytes (`application/octet-stream` für `.elf`/`.bin`/`.dat`) · 404 wenn nicht vorhanden · 403 bei Traversal |
| POST | `/api/payloads/send` **(finale API)** | JSON `{"name":"<payload>","ip":"<ps5-ip>"}` | `{"ok":true,"bytes":N}` · 400 ungültiger Name/IP oder Payload nicht gefunden · 502 Verbindungs-/Sende-Fehler · 405 kein POST |

> **`/api/payloads/send` ist Teil der finalen API.** Sie öffnet eine TCP-Verbindung zu `<ip>:9021` und streamt die gesamte gespeicherte Datei, die `name` benennt, und liefert die Bytezahl zurück; die Konsole muss bereits jailgebreakt sein und auf 9021 lauschen. Fehler liefern `{"ok":false,"error":"…"}`.

Details zum Upload: Das Dateifeld heißt `payload`; ein optionales Formularfeld `name` überschreibt den Basisnamen aus dem hochgeladenen Dateinamen (bereinigt: Pfadtrenner, `..` und `:` entfernt, nur `[A-Za-z0-9._-]` behalten). Das Multipart-Formular wird mit einem In-Memory-Limit von 32 MB geparst (`ParseMultipartForm`). `created` ist die Änderungszeit der Datei im Format `JJJJ-MM-TT HH:MM:SS`.

## Beispiel

```powershell
curl.exe -F "payload=@exemplo.elf" -F "name=exemplo" http://<hive-ip>:8080/api/payloads
curl.exe http://<hive-ip>:8080/api/payloads
curl.exe -X DELETE "http://<hive-ip>:8080/api/payloads?name=exemplo"
```

## Nutzung im Panel

Die Karte **Payload Manager** im Dashboard (`http://<hive-ip>:8080/`) zeigt jeden gespeicherten Payload mit Dateiname und Größe in KB und bietet eine **Dateiauswahl** (akzeptiert `.elf`, `.bin`, `.dat`, `.txt`, `.json`, Bilder, `.css`, `.js`/`.mjs`), einen optionalen **Namen** (gespeicherter Name; Standard ist der Basisname der hochgeladenen Datei), ein optionales Freitextfeld **Note** (die aktuelle API speichert oder liefert `note` noch nicht zurück — als UI-Platzhalter behandeln, siehe Grenzen), einen **Upload**-Button (sendet die Datei; die Liste aktualisiert sich bei Erfolg) und einen **Remove**-Button pro Payload (fragt zur Bestätigung und löscht dann Eintrag und Datei auf der Platte). Falls die Karte in deinem Build nicht sichtbar ist, nutze die API direkt — es sind dieselben Routen, die die Karte aufruft.

## Firmware-Kompatibilität

- Der Payload Manager läuft **auf dem Ph5ve-Host** (dem PC/der Hive), daher liefert er Dateien auf jeder Firmware gleich aus: Er hat keine eigenen Firmware-Offsets.
- Ein Payload **ausführen** ist etwas anderes: Die PS5 muss bereits jailgebreakt sein und auf Port 9021 lauschen. Die eingebettete **HenKatio**-Kette von Ph5ve deckt **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 und 14.42** ab.
- Auf **13.60** oder jeder anderen Firmware außerhalb dieser fünf Versionen lieferst du deinen eigenen Host/deine eigene Kette via `-jb-dir` (siehe [Der Jailbreak-Slot](JB-SLOT.de.md)) — Ph5ve liefert die Datei aus, er bringt keinen Exploit mit. Vollständige Matrix: [Kompatibilität](COMPATIBILITY.de.md).

## Der Ordner `files/` und `-jb-dir`

- Standard-Payload-Ordner: **`files/`**, relativ zum Arbeitsverzeichnis, aus dem Ph5ve gestartet wird. Er wird bei Bedarf automatisch angelegt und beim Start eingescannt: Jede nicht versteckte Datei wird ein Payload mit ihrem Basisnamen — eine Datei per Hand hineinlegen genügt, kein Upload nötig. Unterordner werden ignoriert; gelistet werden nur Dateien auf oberster Ebene.
- Mit **`-jb-dir <Ordner>`** wird dieser Ordner statt `files/` als Payload-Ordner genutzt (er ist zugleich der Ordner des Jailbreak-Slots). Beachte, dass Hostseiten-Dateien und Payloads in diesem Modus am selben Ort liegen.

## Sicherheit und ehrliche Grenzen

- **Nur LAN.** Panel und API sind für dein lokales Netz gedacht; lege Port 8080 (oder 9021 auf der PS5) nicht ins Internet. Diese Routen haben keine Authentifizierung.
- **Pfad-Traversal wird abgelehnt**: Namen mit `..` oder `/` werden abgelehnt (403 beim Download), und Upload-Namen werden bereinigt. Die Download-Route liest nur innerhalb des Payload-Ordners.
- **Serviere niemals Schlüssel oder Geheimnisse aus `files/`** — alles dort kann von jedem im LAN per `GET /api/payloads/{file}` abgerufen werden.
- Grenzen: `note` wird noch nicht gespeichert/zurückgeliefert; es gibt keine Authentifizierung pro Datei, keine Malware-Prüfung und keine Inhaltsvalidierung — Ph5ve speichert und leitet Bytes genau so weiter, wie sie gegeben werden. Nutze nur Payloads, denen du vertraust, und nur auf deiner eigenen Konsole.

## Siehe auch

- [Der Jailbreak-Slot (`-jb-dir` / `-jb-url`)](JB-SLOT.de.md)
- [Kompatibilität](COMPATIBILITY.de.md)
