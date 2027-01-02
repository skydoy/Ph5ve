# Firmware-Kompatibilität (Urteil zu 13.60)

[English](COMPATIBILITY.md) · [Português](COMPATIBILITY.pt.md) · **Deutsch**

## Eingebettete Jailbreak-Kette (HenKatio)

| PS5-Firmware | Eingebettete Kette | Hinweise |
|---|---|---|
| 14.00 | funktioniert | in `SUPPORTED_FIRMWARES`, Dateien in `offsets/` und `calibration/` |
| 14.10 | funktioniert | gleich |
| 14.20 | funktioniert | gleich |
| 14.22 | funktioniert | gleich |
| 14.23 | funktioniert | Offsets aus der Geometrie von 14.20/14.22 abgeleitet (`offsets/14.23.js`) |
| 14.40 | funktioniert | vom Team hinzugefügt und getestet; Offsets/Kalibrierung in `JB-Henkatio/V1.0` (nicht in den kstuff-ng-Headern) |
| 14.42 | funktioniert | vom Team hinzugefügt und getestet; Offsets/Kalibrierung in `JB-Henkatio/V1.0` (nicht in den kstuff-ng-Headern) |
| 13.60 | **von HenKatio nicht unterstützt** | Seite öffnet, Kette bricht mit "Unsupported firmware" ab |

### Belege

- `JB-Henkatio/src/firmware/supported.js` definiert `SUPPORTED_FIRMWARES = ['14.00', '14.10', '14.20', '14.22', '14.23', '14.40', '14.42']`.
- Nur diese Versionen haben Dateien in `src/firmware/offsets/` und `src/firmware/calibration/`; `offsets/14.23.js` zeigt, dass die Kette aus der Geometrie von 14.20/14.22 abgeleitet ist.
- `src/main.js` (~Zeilen 84-98) lädt `supported.js`; bei jeder anderen Firmware protokolliert es `Firmware <ver> is not supported by HenKatio.`, setzt den Status auf "Unsupported firmware" und stoppt die Kette, bevor Offsets geladen werden.
- Auf 13.60 öffnet die Seite also noch, aber die Kette bricht vor dem Laden der Offsets ab. Nicht behaupten, dass HenKatio auf 13.60 funktioniert.

## Was auf 13.60 weiterhin funktioniert

| Funktion | Auf 13.60 |
|---|---|
| DNS-Hijack (DND) von der Adresse des Benutzerhandbuchs | funktioniert |
| Lokaler HTTPS-Server (Jailbreak-Seite) | funktioniert |
| Update-Firewall (DNS + Router-Exporte) | funktioniert |
| Hive Proxy (`closed` / `open`) | funktioniert |
| OpenNP (`/np/`) | funktioniert |
| LG-TV-Export | funktioniert |
| Eingebettete HenKatio-Kette | **nein** — öffnet, bricht dann ab |

## Ph5ve mit 13.60 nutzen

Zeige mit `-jb-dir` auf deine eigene 13.60-Host-Seite (beliebiger statischer Ordner mit einer `index.html`) statt auf die eingebettete Seite:

```bash
ph5ve -jb-dir ./host-13.60 -mode firewall
```

Auf der PS5 DNS = Hive-IP und/oder Proxy = Hive-IP:8088 setzen (mit dem Gateway kann Proxy Server leer bleiben). `-jb-dir` ersetzt nur die ausgelieferte Seite; DNS-Hijack, Update-Firewall, Hive Proxy und OpenNP funktionieren weiter.

## Hinweis zur Testkit-Forschung

Die Testkit-Forschung des Teams zu 13.60 existiert (`kstuff-ng` hat 13.60-Offsets; Kernel-Kampagne für 13.60 und 14.22), aber die HenKatio-Browser-Kette **wurde auf 13.60 nicht validiert** — keine Behauptung aufstellen, dass sie dort funktioniert.
