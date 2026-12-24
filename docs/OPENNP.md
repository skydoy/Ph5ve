# OpenNP dentro do Ph5ve

Resumo do que foi adicionado a partir das ideias de `Docs/OpenNP` (Play-Mesh), que hoje vive em `Brand/OpenNP/` (logótipo, lockups, banner) e `Docs/OpenNP/{README,README.pt,ARCHITECTURE}.md`.

## Identidade

| Elemento | Valor |
|---|---|
| Marca | **OpenNP · Play-Mesh** (símbolo hexágono com botão de play formado por nós) |
| Ciano "Open" | `#21d9f3` |
| Rosa "NP" | `#ff2d91` |
| Fundo / texto | `#070b16` / `#eaf3ff` |
| Linha / secundário | `#183449` / `#8190aa` |
| Área no instalador | `http://<host>:8080/np/` (servida pelo core Go) |

O símbolo em SVG é usado na página `/np/`; não há marcas de terceiros.

## O que está implementado (fase 0 + parte da 1)

| Capacidade do OpenNP | Estado | Onde / API |
|---|---|---|
| Contas e identidade | ✅ (nick + palavra-passe, token bearer opaco) | `POST /np/api/register`, `POST /np/api/login` |
| Presença | ✅ (heartbeat + `online` < 30 s) | `POST /np/api/heartbeat`, `GET /np/api/users` |
| Lobbies / matchmaking | ✅ (criar, listar, entrar, sair, expulsar, lotação, sala de convidado) | `GET|POST /np/api/rooms`, `GET /np/api/rooms/{id}`, `POST .../join|leave|kick` |
| Signaling para WebRTC | ✅ WebSocket por sala, reencaminha offer/answer/ICE só dentro da mesma sala | `GET /np/ws?room=<id>&token=<token>` |
| Relay de tráfego (TURN) | ❌ (o tráfego de jogo fica P2P direto; relay exige VPS) | roadmap |
| Federação entre hubs | 🟡 semente: diário `federation.jsonl` com todos os eventos | `-np-state <pasta>` |
| Loja / conteúdo | ❌ | roadmap |
| Adaptadores por jogo | ❌ | roadmap |

Página `/np/`: entrar/criar conta, criar sala (nome, jogo, lotação), lista de lobbies, botão de entrar. O painel em `/` ganha um cartão com contas, online e lobbies (`/api/status` inclui o campo `np`).

### Exemplo rápido (API)

```bash
BASE=http://127.0.0.1:8080/np
TOKEN=$(curl -s -X POST $BASE/api/register -H 'Content-Type: application/json' \
  -d '{"nick":"Skydoy","password":"segredo1"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
ROOM=$(curl -s -X POST $BASE/api/rooms -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"name":"EA FC","game":"EA FC 26","max":4}' \
  | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
curl -s -H "Authorization: Bearer $TOKEN" -X POST $BASE/api/rooms/$ROOM/join
```

No jogo, os dois consoles ligam-se por WebRTC/ICE usando o `/np/ws` só para trocar candidatos; os pacotes do jogo seguem em directo (ou por relay no futuro).

## Decisões e limites (honestos)

- Sem base de dados: utilizadores/salas/tokens vivem em memória; reiniciar o host limpa tudo (o diário `federation.jsonl` regista os eventos para replay/federação futura).
- Hash de palavra-passe: `SHA-256(salt + ":" + pass)` da stdlib; suficiente para um hub LAN de confiança, **substituir por argon2id** quando houver contas federadas.
- Sem e-mail nem recuperação de palavra-passe.
- WebSocket aceita qualquer `Origin` (é LAN/local); não expor o `-admin-port` à internet.
- Token em `localStorage` na página `/np/` (LAN, dispositivo pessoal).

## Roadmap sugerido

1. **Fase 1 completa** — persistir utilizadores/salas em JSON/SQLite; rate limit no registo/login; limite de mensagens por WebSocket.
2. **Fase 2** — STUN/TURN (ex.: coturn) e um relay mínimo; detecção de NAT e preferência por directo.
3. **Fase 3** — adaptadores por título (redirect de domínios + emulação de protocolo), começando por jogos LAN/host.
4. **Fase 4** — federação entre hubs via `federation.jsonl`/assinaturas; reputação; relay regional.
5. **Fase 5** — loja de homebrew com manifestos assinados.
