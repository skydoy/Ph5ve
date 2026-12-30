**English** · [Português](VALIDATION.pt.md) · [Deutsch](VALIDATION.de.md)

# Ph5ve — validation runbooks

Manual/hardware checklists. Nothing here can be fully proven in this Windows/CI environment; record the real result in the table at the end.

## Common facts (do not guess)

- Embedded HenKatio chain: **PS5 14.00, 14.10, 14.20, 14.22, 14.23 only**. 13.60/other firmwares: `-jb-dir` or `-jb-url` with your own host (Ph5ve serves it; it brings no exploit). See [COMPATIBILITY.md](COMPATIBILITY.md) and [FIRMWARE-MATRIX.md](FIRMWARE-MATRIX.md).
- Panel: `http://<PC-IP>:8080/`. Hive Proxy: `<PC-IP>:8088` (closed by default). OpenNP: `/np/`. Payloads: `/api/payloads` (upload/list/serve/remove); send to PS5: `POST /api/payloads/send` `{"name","ip"}` → TCP 9021 (PS5 must be listening).
- Smoke (no PS5): `.\scripts\smoke-local.ps1 -Exe .\dist\windows-amd64\ph5ve.exe`.

## 1. PS5 14.22 / 14.23 (Windows, real console)

Prereq: PS5 on 14.22 or 14.23, same LAN as PC, PC firewall allows 53/80/443/8080/8088.

| Step | Action | Pass | Fail |
|---|---|---|---|
| 1.1 | Run `dist\windows-amd64\START-Ph5ve.bat` as admin (or `ph5ve.exe`). | Panel prints PC IP; ports DNS/HTTP/HTTPS/Admin/Proxy listening. | Port bind error / no panel. |
| 1.2 | PS5: Settings → Network → set up connection → DNS Primary = PC IP, Secondary empty. | Saved. | — |
| 1.3 | PS5: open User's Guide. | Jailbreak page loads; Ph5ve logs show `GET /` served to PS5. | Page does not load / DNS not hijacked. |
| 1.4 | Watch JB result on PS5. | HenKatio runs (expected result for 14.22/14.23). | "Unsupported firmware" / chain abort. |
| 1.5 | PS5: Network Advanced → Proxy = PC IP, port 8088. Panel → Hive Proxy card. | Flows appear; mode Closed blocks non-allowlisted hosts. | No flows / proxy not reachable. |
| 1.6 | Toggle Closed → Open in panel (`/api/proxy/mode`). | Mode changes; traffic decision reflects mode. | Mode sticks / API error. |
| 1.7 | Block updates: confirm PS5 update check does not reach Sony update servers (offline/firewall mode as configured). | Update blocked / NXDOMAIN or refused per mode. | Update downloads. |

## 2. Payload Manager end-to-end

| Step | Action | Pass | Fail |
|---|---|---|---|
| 2.1 | Open panel, Payload Manager card visible. | Card shows, count 0 or existing files. | Card hidden/missing. |
| 2.2 | Upload a small `.elf` (or any allowed file) via the card. | File appears in list; `GET /api/payloads` shows it. | Upload error / not listed. |
| 2.3 | Click "Abrir" / fetch `/api/payloads/<file>`. | File downloads with correct bytes. | 404 / wrong content. |
| 2.4 | Set PS5 IP, click "Enviar p/ PS5" while a payload listener runs on PS5:9021 (e.g. elfldr ready). | UI shows "Enviado: N bytes"; PS5 receives payload. | Connection refused/timeout (note: PS5 must be listening). |
| 2.5 | Remove the payload. | Removed from list and `files/` (or `-jb-dir`). | Still present. |
| 2.6 | Path traversal attempt: `GET /api/payloads/../app.go`. | 403/404, no file leak. | File content returned. |

## 3. Autoloader (on-console) — PENDING INTEGRATION

Status: scaffold only (`platform/autoloader/`). Not wired into the embedded HenKatio page yet; not hardware-validated.

| Step | Action | Pass | Fail |
|---|---|---|---|
| 3.1 | Integrate per `platform/autoloader/README.md` (copy JS next to JB page, add `<script>` + `Ph5veAutoloader.init/start`). | Page loads with no JS error. | Syntax/runtime error. |
| 3.2 | After successful JB on 14.22/14.23, confirm autoloader fetches configured payloads from `/api/payloads/<file>`. | Log shows each fetch; no chain crash. | Chain crashes / no fetch. |
| 3.3 | Confirm actual payload execution on console. | Payload runs (requires confirmed elfldr handoff). | Fetch only, no execution — record TODO. |

## 4. Linux gateway (real root + nftables)

Prereq: Linux PC/Raspberry Pi, root, nftables, Ph5ve running on that host, PS5 using this host as gateway.

| Step | Action | Pass | Fail |
|---|---|---|---|
| 4.1 | `sudo ./platform/linux/gateway/ph5ve-gateway.sh setup --ps5 <PS5_IP> --wan <iface> --policy closed`. | nftables table `inet ph5ve` created; output shows rules. | nft missing / rule error. |
| 4.2 | `status`. | Shows table, `ip_forward`, PS5 rule, redirect 53/80/443. | Missing rules. |
| 4.3 | From PS5, browse; confirm DNS 53 and TCP 80/443 hit Hive Proxy; UDP 443 (QUIC) and TCP 853 (DoT) dropped. | Proxy flows visible; no direct QUIC/DoT leak. | Leak observed. |
| 4.4 | `teardown`. | Table removed; forwarding restored to prior state (note: ip_forward left as-is by design). | Rules remain. |

## 5. 13.60 with external host

| Step | Action | Pass | Fail |
|---|---|---|---|
| 5.1 | Prepare a folder with your own `index.html` (and assets). Run `ph5ve.exe -jb-dir C:\path\host`. | Ph5ve starts; logs "external page". | "index.html ... missing" error. |
| 5.2 | PS5 13.60: set DNS to PC, open User's Guide. | Your index.html is served. | Not served / wrong page. |
| 5.3 | Confirm honest limit. | No HenKatio chain executes (13.60 unsupported); only your host is served. | Any claim of embedded 13.60 JB. |
| 5.4 | (Optional) `-jb-url https://your-host` reverse proxy. | External host proxied through hive. | 502 / not proxied. |

## 6. Android / ESP32 / LG webOS

| Platform | Step | Pass | Fail |
|---|---|---|---|
| Android | Build `platform/android/` in Android Studio (SDK required), install APK, start service, point PS5 DNS to phone IP. | DNS/HTTPS serve like desktop core. | Build/install/runtime error. |
| Android (Termux) | Run arm64 Linux build on device with caps/ports as available. | Core starts. | Port/cap limitation. |
| ESP32 | Flash `platform/esp32/` sketch (hardware required); set it as DNS. | DNS hijack works for manuals. | Not tested / no WiFi/DNS. |
| LG webOS | Export `lg-tv-hosts.txt` from panel; apply per `platform/lgtv/README.md` (rooted) or router DNS. | LG update/telemetry domains blocked. | Domains still resolve. |

## Result log (fill by hand)

| Date | Firmware/device | Scenario | Pass/Fail | Notes |
|---|---|---|---|---|
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |