**English** · [Português](JB-SLOT.pt.md) · [Deutsch](JB-SLOT.de.md)

# The jailbreak slot (`-jb-dir` / `-jb-url`)

Ph5ve normally serves the embedded **HenKatio** page over the hijacked `manuals.playstation.net` HTTPS name (DNS points to the hive; TLS uses the embedded certificate for that name). The jailbreak slot replaces that page with one you supply, or reverse-proxies an existing external host through the hive.

## What each flag does

| Flag | What it does |
|---|---|
| `-jb-dir <folder>` | Serves that static folder at `/` instead of the embedded HenKatio page. It must contain `index.html`; assets come from the same folder. |
| `-jb-url <https://…>` | Reverse-proxies an external existing host URL through the hive, so the PS5 only ever talks to the hive. |

## When to use it

- **PS5 13.60** — the embedded chain only supports **14.00, 14.10, 14.20, 14.22 and 14.23**; on 13.60 it logs `Firmware X is not supported by HenKatio`, sets `Unsupported firmware` and aborts.
- Any other firmware outside those five versions, or a custom host you want to serve through the hijacked name.
- On 13.60 everything else in Ph5ve still works: DNS hijack, HTTPS host, update firewall, Hive Proxy and OpenNP.

## Preparing a host folder

- `index.html` at the folder root plus its assets, with **relative links** only (`./…`).
- A self-contained static site: no server-side code, no absolute filesystem paths.
- Ready scaffold: `platform/ps5-1360/` (drop your host into `platform/ps5-1360/files/`).

## Examples

```powershell
ph5ve -mode firewall -jb-dir C:\caminho\para\o\teu\host-1360   # your own host folder (index.html inside)
ph5ve -mode offline  -jb-dir platform\ps5-1360                 # scaffold: host in platform\ps5-1360\files\, open /files/index.html from the page
ph5ve -mode firewall -jb-url https://<host-1360-existente>     # reverse-proxy an existing 13.60 host URL
```

`-jb-url` is being wired into the core; if it is unavailable in your build, use `-jb-dir`. With `-proxy-mode closed` (optional `-proxy-port 8088`) the hive itself is always allowed, so the PS5 can load the page through the hive proxy.

## Security notes

- Ph5ve ships **no** 13.60 exploit; only run hosts/chains you trust, only on your own console.
- TLS still uses the embedded `manuals.playstation.net` certificate; `-jb-dir`/`-jb-url` do not change that.
- See `platform/ps5-1360/` for the scaffold page and `docs/COMPATIBILITY*.md` for the 13.60 verdict.
