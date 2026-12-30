[English](AUTOLOADER.md) · [Português](AUTOLOADER.pt.md) · **Deutsch**

# Ph5ve Autoloader

Vollständige Dokumentation (EN / PT / DE):
[`../platform/autoloader/README.md`](../platform/autoloader/README.md)

## Kurze Fassung

- `platform/autoloader/autoloader.js` läuft **in** der HenKatio-
  Jailbreak-Seite, nach erfolgreicher Chain, und lädt die ELF-Payloads
  aus der Config sequenziell — danach ist kein PC mehr nötig.
- Es stellt `window.Ph5veAutoloader = { init(config), start(), stop() }` bereit.
- `init` speichert `{ enabled, delayMs, payloads: [{ name, file, delayMs? }] }`.
- `start()` lädt jede Payload same-origin (Timeout via `Promise.race`),
  pausiert `delayMs` zwischen den Payloads, protokolliert Zeitstempel
  in `<pre id="ph5ve-autoload-log">` und isoliert Fehler pro Payload.
- `window.__ph5veAutoloadDone` markiert das Ende; `stop()` bricht ab.
- Beispiel-Config: `platform/autoloader/autoloader.example.json`
  (etaHEN/kstuff nur als `_note`-Beispiele, nichts ist enthalten).

## Ehrliche Grenzen

- Erfordert einmalig zuerst den Jailbreak; läuft nach der Chain.
- PS5 **13.60 hat hier keine Chain**, deshalb läuft er dort nie.
- **TODO(validate-on-console):** Das Dispatch-Primitiv (Übergabe an
  elfldr) ist in der HenKatio-Seite noch nicht bestätigt — eine Datei
  zu laden ist nicht dasselbe wie sie auszuführen. Auf Hardware testen.

## Status

Erstellt, aber **noch nicht integriert**: Niemand hat den HenKatio-Index
oder bestehenden Code geändert. Integrationsschritte und das genaue
Snippet stehen im oben verlinkten README.
