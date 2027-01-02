# Firmware-Matrix

[English](FIRMWARE-MATRIX.md) · [Português](FIRMWARE-MATRIX.pt.md) · **Deutsch**
## Die ehrliche Antwort

**Die eingebettete HenKatio-Kette läuft auf PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40 und 14.42.**
Eine Listenänderung lässt sie auf keiner anderen Firmware laufen: Jede PS5-Firmware hat
andere Kernel- und WebKit-Offsets und eigene Exploits. Ein Name in `SUPPORTED_FIRMWARES`
ohne passende Offset-/Kalibrierungsdateien und echte Kette ändert nur die Fehlermeldung.
Auf 13.60 und älter öffnet die Seite zwar, aber `src/main.js` bricht mit
`Firmware <ver> is not supported by HenKatio` und dem Status `Unsupported firmware` ab.
Diese Versionen brauchen eine eigene öffentliche Kette bzw. ein eigenes Tool, das du
selbst hostest. Hier wurde dafür nichts auf einer Konsole getestet: „in diesem Repo nicht verifiziert“.
## Kompatibilitätsmatrix

Die Versionen stammen aus `compat/firmwares.json` (die im Repo gefundenen Firmware-Namen:
die 72 Header `Repos/kstuff-ng/src/core/offsets/*.h`, 1.00 bis 14.23).

| Firmware | HenKatio eingebettet | Verwendung mit Ph5ve |
|---|---|---|
| 14.00, 14.10, 14.20, 14.22, 14.23, 14.40, 14.42 | **Ja** | Eingebettete Seite (Standard). Optional `-jb-dir <ordner-pro-version>` nur zum Ersetzen durch eine eigene Host-Seite. |
| 7.00–13.60 (z. B. 7.00, 9.00, 10.01, 11.00, 12.70, 13.60) | Nein | `-jb-dir <ordner-pro-version>` (z. B. `jb/13.60/index.html`), oder `-jb-dir` mit einem einzelnen Ordner, oder `-jb-url <url>` mit eigener Host-Seite. Relapse ist in `Research/repos-web-summary.md` für PS5 7.00–13.60 genannt (nicht mitgeliefert, in diesem Repo nicht verifiziert). |
| 3.00–6.50 (z. B. 3.00, 4.03, 5.50, 6.50) | Nein | `-jb-dir <ordner-pro-version>`, `-jb-dir <einzelner Ordner>` oder `-jb-url <url>`. kstuff-ng-Header vorhanden; wobkot ist in `Research/repos-web-summary.md` für PS5 3.00–13.60 genannt (nicht mitgeliefert, in diesem Repo nicht verifiziert). |
| 1.00–2.70 (z. B. 1.00, 2.00, 2.70) | Nein | `-jb-dir <ordner-pro-version>`, `-jb-dir <einzelner Ordner>` oder `-jb-url <url>`. Nur kstuff-ng-Offset-Header belegt; keine öffentliche Kette dafür in `Research/repos-web-summary.md` genannt (in diesem Repo nicht verifiziert). |
| 14.40, 14.42 | **Ja** | Vom Team hinzugefügt und getestet; Offsets/Kalibrierung in `JB-Henkatio/V1.0`, beim Build eingebettet. Nicht durch die kstuff-ng-Header in diesem Repo belegt (die enden bei `14_23.h`). |
| 14.24–14.39, 14.41, 14.43 und neuer | Nein | In diesem Repo nicht erfasst; `-jb-dir` oder `-jb-url` nutzen, sobald eine Kette vorliegt. |
## Routing pro Firmware

Das neue Paket `core/internal/fwrouter` liefert je nach PS5-Firmware aus dem HTTP-User-Agent
einen anderen statischen Ordner aus und fällt auf die eingebettete HenKatio-Seite zurück.
Er ist an die `-jb-dir`-Wurzel angebunden; das Layout ist:

```text
jb/
  14.22/index.html    # optionale Überschreibung für 14.22
  13.60/index.html    # Host-Seite für 13.60
ph5ve -jb-dir ./jb
```

- Host-Ordner unter `<jb-root>/<version>/index.html` ablegen (z. B. `jb/13.60/index.html`).
  Ph5ve liest `PlayStation 5/<version>` (oder `PS5/<version>`) aus dem User-Agent und liefert
  diesen Ordner über `web.NewSite(os.DirFS(dir), log).Handler()` aus.
- Unbekannte Firmware, Firmware ohne Ordner oder kein User-Agent → Fallback (die eingebettete
  HenKatio-Seite). Ein flaches `-jb-dir` mit `index.html` auf oberster Ebene funktioniert weiter.
- Debug-Override: `?fw=<version>` (z. B. `https://<hive>/?fw=13.60`) wird **nur von Loopback**
  (127.0.0.1 / ::1) akzeptiert. Remote-PS5-Clients können ihn nicht nutzen.
- Versionen müssen `^\d+\.\d+$` entsprechen; Werte wie `../../etc` werden abgelehnt.
## Evidenzquellen

- `JB-Henkatio/V1.0/src/firmware/supported.js`: `SUPPORTED_FIRMWARES = ['14.00', '14.10', '14.20', '14.22', '14.23', '14.40', '14.42']`.
- `JB-Henkatio/V1.0/src/firmware/offsets/` und `calibration/`: Dateien nur für diese fünf Versionen
  (gespiegelt in `core/internal/webroot/assets/jb/src/firmware/`).
- `JB-Henkatio/V1.0/src/main.js` (~Zeilen 84–98): lädt `supported.js` und bricht bei anderen Firmwares ab.
- `Repos/kstuff-ng/src/core/offsets/`: Offset-Header 1.00–14.23; die `README.md` nennt einen
  Release-Bereich 1.00–13.60 (nur FPKG; `FPKG_FW_14_PLUS=1` ist experimentell und kein Jailbreak).
- `Research/repos-web-summary.md`: öffentliche PS5-Obergrenze ist 13.60 (Relapse, wobkot, kstuff-ng,
  ps5debug-NG); HEN-Payloads wie etaHEN brauchen bereits Kernel-R/W aus einem externen Exploit.
- `compat/firmwares.json`: maschinenlesbare Liste; Firmware-Namen sind belegt, nicht von uns getestet.
- Testkit-Kernel-Forschung (`Research/kernel/`): Kampagnen für 13.60 und 14.22, keine validierte
  HenKatio-Browser-Kette für 13.60.
## Sicherheitshinweise

- `?fw=` gilt nur von Loopback; Versionen werden vor jedem Pfad-Join geprüft, daher kann der
  Router nicht aus dem Jailbreak-Wurzelordner herausgelenkt werden.
- Ordner werden von `web.Site` ausgeliefert (nur GET/HEAD, `no-store`, lehnt Dotfiles, `logs` und TLS-Schlüssel ab).
- `-jb-dir` und `-jb-url` ersetzen nur die ausgelieferte Seite; DNS-Hijack, Update-Firewall,
  Hive Proxy und OpenNP funktionieren weiter. Sie schließen sich gegenseitig aus.
- Hoste nur Code, dem du vertraust: Eine externe Seite läuft im PS5-Browser mit derselben Origin.
