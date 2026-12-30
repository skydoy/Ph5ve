# Ph5ve Autoloader

## EN

Runs **inside** the HenKatio jailbreak page, after the chain succeeds, and loads the ELF payloads listed in its config — no PC needed afterwards.

### What it is

- `autoloader.js` exposes `window.Ph5veAutoloader = { init, start, stop }`.
- Original clean-room JS for Ph5ve (no third-party code copied); public autoloader projects were only consulted for their config-driven, post-jailbreak architecture.
- Theme follows Ph5ve: cyan `#21d9f3`, pink `#ff2d91`, background `#070b16`, text `#eaf3ff`.

### How it works

1. `init(config)` stores `{ enabled, delayMs, payloads: [{ name, file, delayMs? }] }`.
2. `start()` walks the list **sequentially**, pausing `delayMs` before each payload (per-payload `delayMs` overrides the global value).
3. Each file is fetched same-origin with a timeout (`Promise.race`) and handed to the dispatch step.
4. Every step is logged with timestamps in `<pre id="ph5ve-autoload-log">` (created if missing; `console.log` always too).
5. `try/catch` per payload: one failure is logged `FAIL`, skipped, and the remaining payloads still run.
6. `window.__ph5veAutoloadDone` is set when the run finishes; `stop()` aborts between payloads.

### Integration (to apply later — not done here)

Copy `autoloader.js` next to the JB page, load it after the chain scripts, and init + start only from the jailbreak-success path:

```html
<script src="autoloader.js"></script>
<script>
  Ph5veAutoloader.init({
    enabled: true,
    delayMs: 1000,
    payloads: [
      { name: "example", file: "/api/payloads/example.elf" }
    ]
  });
  // call start() only after the HenKatio chain reports success:
  // Ph5veAutoloader.start();
</script>
```

Paths: a relative `file` resolves against the page URL; `/…` and absolute URLs are used as given. Ready-made example: `autoloader.example.json` (etaHEN/kstuff only as `_note` examples).

### Honest limits

- Requires the jailbreak **once** first — it runs after the chain, never instead of it.
- PS5 **13.60 has no chain here**, so the autoloader never runs there.
- **TODO(validate-on-console):** no payload-dispatch (elfldr handoff) primitive is confirmed in the HenKatio page yet; fetching a file ≠ executing it until that handoff is confirmed on hardware (see `dispatchPayload()` in `autoloader.js`).
- Validate on real hardware before trusting it.

## PT

Corre **dentro** da page de jailbreak HenKatio, depois de a chain ter sucesso, e carrega os payloads ELF listados na config — sem PC depois disso.

### O que é

- `autoloader.js` expõe `window.Ph5veAutoloader = { init, start, stop }`.
- JS original clean-room para o Ph5ve (sem código de terceiros copiado); os projectos públicos de autoloader serviram só como referência de arquitectura (config + sequência pós-jailbreak).
- Tema Ph5ve: ciano `#21d9f3`, rosa `#ff2d91`, fundo `#070b16`, texto `#eaf3ff`.

### Como funciona

1. `init(config)` guarda `{ enabled, delayMs, payloads: [{ name, file, delayMs? }] }`.
2. `start()` percorre a lista **sequencialmente**, com pausa `delayMs` antes de cada payload (`delayMs` por payload substitui o valor global).
3. Cada ficheiro é descarregado same-origin com timeout (`Promise.race`) e entregue ao passo de dispatch.
4. Cada passo é registado com timestamp num `<pre id="ph5ve-autoload-log">` (criado se faltar; sempre também `console.log`).
5. `try/catch` por payload: uma falha é registada `FAIL`, ignorada, e os restantes payloads continuam a carregar.
6. `window.__ph5veAutoloadDone` é definido quando a corrida termina; `stop()` aborta entre payloads.

### Integração (a aplicar depois — não feita aqui)

Copia `autoloader.js` para junto da page JB, carrega-o depois dos scripts da chain, e faz init + start apenas no caminho de sucesso do jailbreak:

```html
<script src="autoloader.js"></script>
<script>
  Ph5veAutoloader.init({
    enabled: true,
    delayMs: 1000,
    payloads: [
      { name: "example", file: "/api/payloads/example.elf" }
    ]
  });
  // chamar start() apenas depois de a chain HenKatio ter sucesso:
  // Ph5veAutoloader.start();
</script>
```

Caminhos: `file` relativo resolve-se face ao URL da page; `/…` e URLs absolutos são usados como estão. Exemplo pronto: `autoloader.example.json` (etaHEN/kstuff só como exemplos em `_note`).

### Limites honestos

- Requer o jailbreak **uma vez** primeiro — corre depois da chain, nunca em vez dela.
- Na PS5 **13.60 não há chain aqui**, logo o autoloader nunca corre aí.
- **TODO(validate-on-console):** nenhuma primitiva de dispatch (handoff para o elfldr) está confirmada na page HenKatio; descarregar um ficheiro ≠ executá-lo até esse handoff ser confirmado em hardware (ver `dispatchPayload()` em `autoloader.js`).
- Validar em hardware real antes de confiar.

## DE

Läuft **in** der HenKatio-Jailbreak-Seite, nach erfolgreicher Chain, und lädt die in der Config gelisteten ELF-Payloads — danach ist kein PC mehr nötig.

### Was es ist

- `autoloader.js` stellt `window.Ph5veAutoloader = { init, start, stop }` bereit.
- Eigenes Clean-Room-JS für Ph5ve (kein Fremdcode kopiert); öffentliche Autoloader-Projekte wurden nur für ihre Architektur (Config-Liste + Ablauf nach dem Jailbreak) konsultiert.
- Ph5ve-Theme: Cyan `#21d9f3`, Rosa `#ff2d91`, Hintergrund `#070b16`, Text `#eaf3ff`.

### So funktioniert es

1. `init(config)` speichert `{ enabled, delayMs, payloads: [{ name, file, delayMs? }] }`.
2. `start()` durchläuft die Liste **sequenziell** mit `delayMs`-Pause vor jeder Payload (Payload-`delayMs` ersetzt den globalen Wert).
3. Jede Datei wird same-origin mit Timeout (`Promise.race`) geladen und an den Dispatch-Schritt übergeben.
4. Jeder Schritt wird mit Zeitstempel in `<pre id="ph5ve-autoload-log">` protokolliert (wird erstellt, falls fehlend; immer auch `console.log`).
5. `try/catch` pro Payload: Ein Fehler wird als `FAIL` protokolliert und übersprungen; die übrigen Payloads laufen weiter.
6. `window.__ph5veAutoloadDone` wird gesetzt, wenn der Lauf endet; `stop()` bricht zwischen Payloads ab.

### Integration (später anzuwenden — hier nicht umgesetzt)

`autoloader.js` neben die JB-Seite kopieren, nach den Chain-Skripten laden und Init + Start nur im Jailbreak-Erfolgspfad aufrufen:

```html
<script src="autoloader.js"></script>
<script>
  Ph5veAutoloader.init({
    enabled: true,
    delayMs: 1000,
    payloads: [
      { name: "example", file: "/api/payloads/example.elf" }
    ]
  });
  // start() erst aufrufen, wenn die HenKatio-Chain Erfolg meldet:
  // Ph5veAutoloader.start();
</script>
```

Pfade: Relative `file`-Angaben lösen gegen die Seiten-URL auf; `/…` und absolute URLs werden unverändert verwendet. Fertiges Beispiel: `autoloader.example.json` (etaHEN/kstuff nur als `_note`-Beispiele).

### Ehrliche Grenzen

- Erfordert einmalig zuerst den Jailbreak — läuft nach der Chain, nie statt ihr.
- PS5 **13.60 hat hier keine Chain**, der Autoloader läuft dort nie.
- **TODO(validate-on-console):** Noch ist kein Payload-Dispatch-Primitiv (Übergabe an elfldr) in der HenKatio-Seite bestätigt; eine Datei zu laden ≠ sie auszuführen, bis diese Übergabe auf Hardware bestätigt ist (siehe `dispatchPayload()` in `autoloader.js`).
- Vor dem Vertrauen auf echter Hardware validieren.
