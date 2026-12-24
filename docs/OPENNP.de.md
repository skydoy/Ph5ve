# OpenNP in Ph5ve

[English](OPENNP.md) · [Português](OPENNP.pt.md) · **Deutsch**

Zusammenfassung dessen, was aus den `Docs/OpenNP`-Ideen (Play-Mesh) übernommen wurde; die Marke liegt in `Brand/OpenNP/` (Logo, Lockups, Banner) und `Docs/OpenNP/{README,README.pt,ARCHITECTURE}.md`.

## Identität

| Element | Wert |
|---|---|
| Marke | **OpenNP · Play-Mesh** (Hexagon mit Play-Button aus Netzwerkknoten) |
| Cyan „Open" | `#21d9f3` |
| Pink „NP" | `#ff2d91` |
| Hintergrund / Text | `#070b16` / `#eaf3ff` |
| Linie / gedämpft | `#183449` / `#8190aa` |
| Ort im Installer | `http://<host>:8080/np/` (vom Go-Core ausgeliefert) |

Das Emblem in `/np/` ist SVG; keine Fremdmarken.

## Was umgesetzt ist (Phase 0 + Teil von Phase 1)

| OpenNP-Fähigkeit | Status | Wo / API |
|---|---|---|
| Konten und Identität | ✅ (Nick + Passwort, undurchsichtiges Bearer-Token) | `POST /np/api/register`, `POST /np/api/login` |
| Präsenz | ✅ (Heartbeat + `online` < 30 s) | `POST /np/api/heartbeat`, `GET /np/api/users` |
| Lobbys / Matchmaking | ✅ (erstellen, listen, beitreten, verlassen, kicken, Kapazität, Gastraum) | `GET|POST /np/api/rooms`, `GET /np/api/rooms/{id}`, `POST .../join|leave|kick` |
| WebRTC-Signaling | ✅ WebSocket pro Raum, leitet Offer/Answer/ICE nur innerhalb desselben Raums weiter | `GET /np/ws?room=<id>&token=<token>` |
| Verkehrs-Relay (TURN) | ❌ (Spielverkehr bleibt direktes P2P; Relay braucht einen VPS) | Roadmap |
| Föderation zwischen Hubs | 🟡 Keim: `federation.jsonl`-Journal mit allen Ereignissen | `-np-state <Ordner>` |
| Store / Inhalte | ❌ | Roadmap |
| Adapter pro Spiel | ❌ | Roadmap |

Seite `/np/`: anmelden / Konto erstellen, Raum erstellen (Name, Spiel, Kapazität), Lobby-Liste, Beitreten-Button. Das Panel unter `/` erhält eine Karte mit Konten, Online und Lobbys (`/api/status` enthält das Feld `np`).

### Kurzes API-Beispiel

```bash
BASE=http://127.0.0.1:8080/np
TOKEN=$(curl -s -X POST $BASE/api/register -H 'Content-Type: application/json' \
  -d '{"nick":"Skydoy","password":"segredo1"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
ROOM=$(curl -s -X POST $BASE/api/rooms -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"name":"EA FC","game":"EA FC 26","max":4}' \
  | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
curl -s -H "Authorization: Bearer $TOKEN" -X POST $BASE/api/rooms/$ROOM/join
```

Im Spiel verbinden sich beide Konsolen per WebRTC/ICE; `/np/ws` dient nur zum Kandidaten-Austausch; Spielpakete gehen direkt (oder künftig über ein Relay).

## Entscheidungen und ehrliche Grenzen

- Keine Datenbank: Nutzer/Räume/Tokens liegen im Speicher; ein Neustart des Hosts löscht alles (das `federation.jsonl`-Journal hält die Ereignisse für späteres Replay/Föderation fest).
- Passwort-Hash: `SHA-256(salt + ":" + pass)` aus der Stdlib; ausreichend für einen vertrauenswürdigen LAN-Hub, **durch argon2id ersetzen**, sobald Konten föderieren.
- Kein E-Mail, keine Passwort-Wiederherstellung.
- WebSocket akzeptiert jedes `Origin` (lokal/LAN); `-admin-port` nie ins Internet öffnen.
- Token in `localStorage` auf der `/np/`-Seite (LAN, persönliches Gerät).

## Vorgeschlagene Roadmap

1. **Phase 1 abschließen** — Nutzer/Räume in JSON/SQLite persistieren; Rate-Limit für Registrierung/Login; Nachrichtenlimit pro WebSocket.
2. **Phase 2** — STUN/TURN (z. B. coturn) und ein minimales Relay; NAT-Erkennung, direkter Weg bevorzugt.
3. **Phase 3** — Adapter pro Titel (Domain-Redirect + Protokoll-Emulation), beginnend mit LAN-/Host-Spielen.
4. **Phase 4** — Föderation zwischen Hubs über `federation.jsonl`/Signaturen; Reputation; regionales Relay.
5. **Phase 5** — Homebrew-Store mit signierten Manifesten.
