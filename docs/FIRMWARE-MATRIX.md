# Firmware matrix

**English** · [Português](FIRMWARE-MATRIX.pt.md) · [Deutsch](FIRMWARE-MATRIX.de.md)
## The honest answer

**HenKatio's embedded chain runs on PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40 and 14.42.**
Editing a list does not make it run on any other firmware: every PS5 firmware has
different kernel and WebKit offsets and its own exploits, so adding a name to
`SUPPORTED_FIRMWARES` without matching offset/calibration files and a real chain
only changes the error message. On 13.60 and older the page still opens, but
`src/main.js` aborts with `Firmware <ver> is not supported by HenKatio` and the
status `Unsupported firmware`. Those versions need their own public chain/tool
hosted by you. Nothing was tested on console for them here: "not verified in this repo".
## Compatibility matrix

Versions come from `compat/firmwares.json` (the firmware names found in the repo:
the 72 `Repos/kstuff-ng/src/core/offsets/*.h` headers, 1.00 to 14.23).

| Firmware | HenKatio embedded | How to use with Ph5ve |
|---|---|---|
| 14.00, 14.10, 14.20, 14.22, 14.23, 14.40, 14.42 | **Yes** | Embedded page (default). 14.40/14.42 added and tested by the team (offsets/calibration in `JB-Henkatio/V1.0`, not in the kstuff-ng headers). Optional `-jb-dir <folder-per-version>` only to override with your own host page. |
| 7.00–13.60 (e.g. 7.00, 9.00, 10.01, 11.00, 12.70, 13.60) | No | `-jb-dir <folder-per-version>` (e.g. `jb/13.60/index.html`), or a `-jb-dir` single folder, or `-jb-url <url>` with your own host page. Relapse is listed for PS5 7.00–13.60 in `Research/repos-web-summary.md` (not bundled, not verified in this repo). |
| 3.00–6.50 (e.g. 3.00, 4.03, 5.50, 6.50) | No | `-jb-dir <folder-per-version>`, `-jb-dir <single folder>` or `-jb-url <url>`. kstuff-ng headers exist; wobkot is listed for PS5 3.00–13.60 in `Research/repos-web-summary.md` (not bundled, not verified in this repo). |
| 1.00–2.70 (e.g. 1.00, 2.00, 2.70) | No | `-jb-dir <folder-per-version>`, `-jb-dir <single folder>` or `-jb-url <url>`. Only kstuff-ng offset headers are evidenced; no public chain for these is named in `Research/repos-web-summary.md` (not verified in this repo). |
| 14.24–14.39, 14.41, 14.43 and newer | No | Not enumerated in this repo (kstuff-ng headers end at `14_23.h`); not verified in this repo. Use `-jb-dir` or `-jb-url` once you hold a chain. |
## Per-firmware routing

The new package `core/internal/fwrouter` serves a different static folder per PS5
firmware, read from the HTTP User-Agent, and falls back to the embedded HenKatio site.
It is wired to the `-jb-dir` root; the layout is:

```text
jb/
  14.22/index.html    # optional override for 14.22
  13.60/index.html    # host page for 13.60
ph5ve -jb-dir ./jb
```

- Drop host folders at `<jb-root>/<version>/index.html` (e.g. `jb/13.60/index.html`).
  Ph5ve reads `PlayStation 5/<version>` (or `PS5/<version>`) from the User-Agent and
  serves that folder via `web.NewSite(os.DirFS(dir), log).Handler()`.
- Unknown firmware, a firmware without a folder, or no User-Agent → fallback
  (the embedded HenKatio site). A flat `-jb-dir` with `index.html` at its top level keeps working.
- Debug override: `?fw=<version>` (e.g. `https://<hive>/?fw=13.60`) is accepted **only
  from loopback** (127.0.0.1 / ::1). Remote PS5 clients cannot use it.
- Versions must match `^\d+\.\d+$`; values such as `../../etc` are rejected.
## Evidence sources

- `JB-Henkatio/V1.0/src/firmware/supported.js`: `SUPPORTED_FIRMWARES = ['14.00', '14.10', '14.20', '14.22', '14.23', '14.40', '14.42']`.
- `JB-Henkatio/V1.0/src/firmware/offsets/` and `calibration/`: files exist only for those five
  versions (mirrored in `core/internal/webroot/assets/jb/src/firmware/`).
- `JB-Henkatio/V1.0/src/main.js` (~lines 84–98): loads `supported.js` and aborts other firmwares.
- `Repos/kstuff-ng/src/core/offsets/`: offset headers 1.00–14.23; its `README.md` declares a
  release range of 1.00–13.60 (FPKG only; `FPKG_FW_14_PLUS=1` is experimental and not a jailbreak).
- `Research/repos-web-summary.md`: public PS5 ceiling is 13.60 (Relapse, wobkot, kstuff-ng,
  ps5debug-NG); HEN payloads such as etaHEN need kernel R/W from an external exploit already.
- `compat/firmwares.json`: machine-readable list; firmware names are evidenced, not tested by us.
- Testkit kernel research (`Research/kernel/`): campaigns for 13.60 and 14.22, not a validated
  HenKatio browser chain for 13.60.
## Security notes

- `?fw=` is honoured only from loopback; version strings are validated before any path join,
  so the router cannot be steered outside the jailbreak root.
- Folders are served by `web.Site` (GET/HEAD only, `no-store`, denies dotfiles, `logs` and TLS keys).
- `-jb-dir` and `-jb-url` only replace the served page; DNS hijack, update firewall, Hive Proxy
  and OpenNP keep working. They are mutually exclusive.
- Host only code you trust: an external page runs in the PS5 browser with the same origin.
