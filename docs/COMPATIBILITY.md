# Firmware compatibility (13.60 verdict)

**English** · [Português](COMPATIBILITY.pt.md) · [Deutsch](COMPATIBILITY.de.md)

## Embedded jailbreak chain (HenKatio)

| PS5 firmware | Embedded chain | Notes |
|---|---|---|
| 14.00 | works | in `SUPPORTED_FIRMWARES`, files in `offsets/` and `calibration/` |
| 14.10 | works | same |
| 14.20 | works | same |
| 14.22 | works | same |
| 14.23 | works | offsets derived from 14.20/14.22 geometry (`offsets/14.23.js`) |
| 14.40 | works | added and tested by the team; offsets/calibration in `JB-Henkatio/V1.0` (not in the kstuff-ng headers) |
| 14.42 | works | added and tested by the team; offsets/calibration in `JB-Henkatio/V1.0` (not in the kstuff-ng headers) |
| 13.60 | **not supported by HenKatio** | page opens, chain aborts with "Unsupported firmware" |

### Evidence

- `JB-Henkatio/src/firmware/supported.js` defines `SUPPORTED_FIRMWARES = ['14.00', '14.10', '14.20', '14.22', '14.23', '14.40', '14.42']`.
- Only those versions have files in `src/firmware/offsets/` and `src/firmware/calibration/`; `offsets/14.23.js` shows the chain is derived from 14.20/14.22 geometry.
- `src/main.js` (~lines 84-98) loads `supported.js`; for any other firmware it logs `Firmware <ver> is not supported by HenKatio.`, sets the status to "Unsupported firmware" and stops the chain before loading offsets.
- So on 13.60 the page still opens, but the chain aborts before any offsets are loaded. Do not claim HenKatio works on 13.60.

## What still works on 13.60

| Capability | On 13.60 |
|---|---|
| DNS (DND) hijack of the User's Guide address | works |
| Local HTTPS server (jailbreak page) | works |
| Update firewall (DNS + router exports) | works |
| Hive Proxy (`closed` / `open`) | works |
| OpenNP (`/np/`) | works |
| LG TV export | works |
| Embedded HenKatio chain | **no** — opens, then aborts |

## How to use Ph5ve with 13.60

Point `-jb-dir` at your own 13.60 host page (any static folder with an `index.html`) instead of the embedded site:

```bash
ph5ve -jb-dir ./host-13.60 -mode firewall
```

On the PS5 set DNS = hive IP and/or the proxy = hive IP:8088 (with the gateway, Proxy Server can stay empty). `-jb-dir` only replaces the served page; DNS hijack, update firewall, Hive Proxy and OpenNP keep working.

## Note on Testkit research

The team's Testkit research on 13.60 exists (`kstuff-ng` has 13.60 offsets; kernel campaign for 13.60 and 14.22), but the HenKatio browser chain **has not been validated on 13.60** — make no claim that it works.
