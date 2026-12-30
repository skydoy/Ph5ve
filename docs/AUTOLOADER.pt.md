[English](AUTOLOADER.md) · **Português** · [Deutsch](AUTOLOADER.de.md)

# Autoloader Ph5ve

Documentação completa (EN / PT / DE):
[`../platform/autoloader/README.md`](../platform/autoloader/README.md)

## Versão curta

- `platform/autoloader/autoloader.js` corre **dentro** da page de
  jailbreak HenKatio, depois de a chain ter sucesso, e carrega
  sequencialmente os payloads ELF da config — sem PC depois disso.
- Expõe `window.Ph5veAutoloader = { init(config), start(), stop() }`.
- `init` guarda `{ enabled, delayMs, payloads: [{ name, file, delayMs? }] }`.
- `start()` descarrega cada payload same-origin (timeout via
  `Promise.race`), pausa `delayMs` entre payloads, regista timestamps
  num `<pre id="ph5ve-autoload-log">` e isola falhas por payload.
- `window.__ph5veAutoloadDone` sinaliza o fim; `stop()` aborta a corrida.
- Config de exemplo: `platform/autoloader/autoloader.example.json`
  (etaHEN/kstuff só como exemplos em `_note`, nada incluído).

## Limites honestos

- Requer o jailbreak **uma vez** primeiro; corre depois da chain.
- Na PS5 **13.60 não há chain aqui**, por isso nunca corre aí.
- **TODO(validate-on-console):** a primitiva de dispatch (handoff para
  o elfldr) ainda não está confirmada na page HenKatio — descarregar
  um ficheiro não é o mesmo que executá-lo. Validar em hardware.

## Estado

Criado mas **ainda não integrado**: ninguém editou o index do HenKatio
nem qualquer código existente. Os passos de integração e o snippet
exacto estão no README acima.
