**English** · [Português](AUTOLOADER.pt.md) · [Deutsch](AUTOLOADER.de.md)

# Ph5ve Autoloader

Full documentation (EN / PT / DE):
[`../platform/autoloader/README.md`](../platform/autoloader/README.md)

## Short version

- `platform/autoloader/autoloader.js` runs **inside** the HenKatio
  jailbreak page, after the chain succeeds, and sequentially loads the
  ELF payloads from its config — no PC is needed afterwards.
- It exposes `window.Ph5veAutoloader = { init(config), start(), stop() }`.
- `init` stores `{ enabled, delayMs, payloads: [{ name, file, delayMs? }] }`.
- `start()` fetches each payload same-origin (timeout via
  `Promise.race`), pauses `delayMs` between payloads, logs timestamps
  to `<pre id="ph5ve-autoload-log">`, and isolates failures per payload.
- `window.__ph5veAutoloadDone` flags completion; `stop()` aborts the run.
- Example config: `platform/autoloader/autoloader.example.json`
  (etaHEN/kstuff appear there only as `_note` examples, not bundled).

## Honest limits

- Requires the jailbreak **once** first; it runs after the chain.
- PS5 **13.60 has no chain here**, so it never runs there.
- **TODO(validate-on-console):** the payload-dispatch (elfldr handoff)
  primitive is not confirmed in the HenKatio page yet — fetching a
  file is not the same as executing it. Validate on hardware.

## Status

Created but **not integrated yet**: nobody has edited the HenKatio
index or any existing code. Integration steps and the exact snippet
are in the README linked above.
