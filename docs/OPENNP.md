# OpenNP inside Ph5ve

**English** · [Português](OPENNP.pt.md) · [Deutsch](OPENNP.de.md)

Summary of what was added from the `Docs/OpenNP` ideas (Play-Mesh), which live in `Brand/OpenNP/` (logo, lockups, banner) and `Docs/OpenNP/{README,README.pt,ARCHITECTURE}.md`.

## Identity

| Element | Value |
|---|---|
| Brand | **OpenNP · Play-Mesh** (hexagon with a play button made of network nodes) |
| Cyan "Open" | `#21d9f3` |
| Pink "NP" | `#ff2d91` |
| Background / text | `#070b16` / `#eaf3ff` |
| Line / muted | `#183449` / `#8190aa` |
| Location in the installer | `http://<host>:8080/np/` (served by the Go core) |

The emblem in `/np/` uses SVG; no third-party marks.

## What is implemented (phase 0 + part of phase 1)

| OpenNP capability | Status | Where / API |
|---|---|---|
| Accounts and identity | ✅ (nick + password, opaque bearer token) | `POST /np/api/register`, `POST /np/api/login` |
| Presence | ✅ (heartbeat + `online` < 30 s) | `POST /np/api/heartbeat`, `GET /np/api/users` |
| Lobbies / matchmaking | ✅ (create, list, join, leave, kick, capacity, guest room) | `GET|POST /np/api/rooms`, `GET /np/api/rooms/{id}`, `POST .../join|leave|kick` |
| WebRTC signaling | ✅ WebSocket per room, relays offer/answer/ICE only inside the same room | `GET /np/ws?room=<id>&token=<token>` |
| Traffic relay (TURN) | ❌ (game traffic stays direct P2P; relay needs a VPS) | roadmap |
| Federation between hubs | 🟡 seed: `federation.jsonl` journal with every event | `-np-state <dir>` |
| Store / content | ❌ | roadmap |
| Per-game adapters | ❌ | roadmap |

The `/np/` page: sign in / create account, create a room (name, game, capacity), lobby list, join button. The panel at `/` gets a card with accounts, online and lobbies (`/api/status` includes the `np` field).

### Quick API example

```bash
BASE=http://127.0.0.1:8080/np
TOKEN=$(curl -s -X POST $BASE/api/register -H 'Content-Type: application/json' \
  -d '{"nick":"Skydoy","password":"segredo1"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
ROOM=$(curl -s -X POST $BASE/api/rooms -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"name":"EA FC","game":"EA FC 26","max":4}' \
  | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
curl -s -H "Authorization: Bearer $TOKEN" -X POST $BASE/api/rooms/$ROOM/join
```

In the game, both consoles connect through WebRTC/ICE using `/np/ws` only to exchange candidates; game packets go direct (or through a relay in the future).

## Decisions and honest limits

- No database: users/rooms/tokens live in memory; restarting the host clears everything (the `federation.jsonl` journal records events for future replay/federation).
- Password hash: `SHA-256(salt + ":" + pass)` from the stdlib; enough for a trusted LAN hub, **replace with argon2id** once accounts federate.
- No e-mail and no password recovery.
- WebSocket accepts any `Origin` (it is local/LAN); never expose `-admin-port` to the internet.
- Token in `localStorage` on the `/np/` page (LAN, personal device).

## Suggested roadmap

1. **Complete phase 1** — persist users/rooms in JSON/SQLite; rate limit register/login; per-WebSocket message limit.
2. **Phase 2** — STUN/TURN (e.g. coturn) and a minimal relay; NAT detection and direct-path preference.
3. **Phase 3** — per-title adapters (domain redirect + protocol emulation), starting with LAN/host games.
4. **Phase 4** — federation between hubs through `federation.jsonl`/signatures; reputation; regional relay.
5. **Phase 5** — homebrew store with signed manifests.
