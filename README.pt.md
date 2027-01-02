![Ph5ve - o hive da PS5 - instalador offline + firewall](assets/banner.pt.svg)

![PS5 firmware](https://img.shields.io/badge/PS5-14.00--14.42-21d9f3?style=for-the-badge&labelColor=070b16)
![executável único](https://img.shields.io/badge/execut%C3%A1vel-%C3%BAnico-ff2d91?style=for-the-badge&labelColor=070b16)
![offline + firewall](https://img.shields.io/badge/offline-%2B%20firewall-21d9f3?style=for-the-badge&labelColor=070b16)
![OpenNP integrado](https://img.shields.io/badge/OpenNP-integrado-ff2d91?style=for-the-badge&labelColor=070b16)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-support-ff9a3c?style=for-the-badge&labelColor=070b16)](https://ko-fi.com/skydoy)
[![Discord](https://img.shields.io/badge/Discord-join-5865F2?style=for-the-badge&labelColor=070b16&logo=discord&logoColor=white)](https://discord.gg/ztw6d7rhjQ)

[English](README.md) · **Português** · [Deutsch](README.de.md)

# Ph5ve

**Instalador offline + firewall de atualizações para PS5** — um único executável (core Go) com a mesma experiência em Windows, Linux, macOS, Android (Termux/APK) e outros aparelhos, mais o mini-hub comunitário **OpenNP (Play-Mesh)** integrado, o **Hive Proxy** (colmeia fechada por omissão), o script de gateway Linux e exportações de firewall para routers e TV LG.

> **Escopo:** PS5 firmware **14.00 / 14.10 / 14.20 / 14.22 / 14.23 / 14.40 / 14.42** (cadeia HenKatio, `JB-Henkatio/V1.0`, embutida no binário). Só para consolas que sejam tuas. Não atualizes o firmware da PS5.

**Apoia o projeto:** se o Ph5ve ou o OpenNP te são úteis, podes ajudar a pagar servidores e hardware de teste em [ko-fi.com/skydoy](https://ko-fi.com/skydoy).

**Comunidade:** dúvidas, ajuda e novidades no [Discord do Ph5ve](https://discord.gg/ztw6d7rhjQ).

---

## O que faz

| Componente | Função |
|---|---|
| **DNS (porta 53, UDP+TCP)** | O endereço do Manual do utilizador → IP desta máquina (Guia do Utilizador abre o jailbreak). Servidores de download de atualizações PS5/PS4 → NXDOMAIN. No modo `firewall`, o resto é reencaminhado para o upstream (PSN/jogos continuam). |
| **HTTPS (443)** | Serve a página HenKatio (certificado para o endereço do Manual do utilizador) com `elfldr.elf` e todos os assets embutidos, ou uma pasta de página de jailbreak externa indicada com `-jb-dir` (qualquer site estático com `index.html`). `/document/...` redireciona para `/`. Ficheiros sensíveis (`cert.pem`, `key.pem`, etc.) nunca são servidos. |
| **HTTP (80)** | Reencaminha para HTTPS (pode ser desligado). |
| **Painel local (`http://IP:8080/`)** | Estado em tempo real, contadores, registos, o IP a usar na PS5, o cartão **Hive Proxy** (botões de política, lista de permitidos, fluxos, `GET /api/proxy`, `POST /api/proxy/mode`, `/api/proxy/allow`, `/api/proxy/remove`) e **exportações prontas**: `dnsmasq.conf`, `adguard-home.txt`, `hosts.txt` (Pi-hole/hosts) e `lg-tv-hosts.txt` (TV LG). |
| **Hive Proxy (8088)** | Um único listener TCP para a PS5: proxy HTTP (`CONNECT` + HTTP com URI absoluto), HTTP simples e TLS transparente com sniffing de SNI (sem desencriptação). `closed` = colmeia fechada (só a colmeia/OpenNP e a lista de permitidos); `open` = tudo exceto as listas de bloqueio. O script de gateway Linux em `platform/linux/gateway/` força todo o tráfego da PS5 (incluindo o que ignora proxy) pela colmeia. |
| **OpenNP (`/np/`)** | Mini-hub Play-Mesh: contas, presença, lobbies e signaling WebSocket para WebRTC entre pares. Diário de federação opcional (`-np-state`). |

### Modos

- **`offline`** (por omissão): a PS5 só fala com este aparelho — sem internet, sem atualizações.
- **`firewall`**: a PS5 mantém internet (PSN, loja, jogos), mas os servidores de atualização de firmware ficam inacessíveis. A lista bloqueia apenas os servidores de download de firmware e os CDN Akamai; os hosts de lista de versões (`f...`) ficam de fora para não dar erro `NW-102312-9` no teste de ligação PSN.

### Hive Proxy (colmeia fechada)

- **Colmeia fechada por omissão:** `-proxy-port 8088` (0 desliga) e `-proxy-mode closed` bloqueiam tudo o que vem da PS5 exceto a própria colmeia/OpenNP (IPs locais + localhost) e as entradas da lista de permitidos. As listas de bloqueio ganham sempre.
- **Modo aberto:** `-proxy-mode open` permite tudo exceto as listas de bloqueio — p. ex. atualizações de firmware, e todos os serviços Sony/PSN com `-block updates,all`.
- **Um listener, três entradas:** proxy HTTP (`CONNECT` + HTTP com URI absoluto) para a definição "Servidor proxy" da PS5, HTTP simples e TLS transparente com sniffing de SNI (sem desencriptação; usado pelo gateway Linux). Os registos vão para o painel com origem `PROXY`.
- **Na PS5:** Definições → Rede → Configurar ligação à Internet → Definições avançadas → Servidor proxy = IP da colmeia, porta `8088` (mantém DNS = IP da colmeia como antes). No cartão do painel **Hive Proxy · PS5 traffic**: botões de política (Colmeia fechada / Abrir tudo menos bloqueio), adicionar/remover hosts permitidos, contadores e os últimos fluxos (hora, tipo, destino, veredicto, motivo, bytes).
- **Gateway Linux** (`platform/linux/gateway/ph5ve-gateway.sh`, nftables; `--ps5 <ip> --wan <iface> --proxy-port --dns-port --policy closed|open`): a colmeia passa a ser o router da PS5 — redireciona DNS (53) para o DNS da colmeia, redireciona TCP 80/443 para o Hive Proxy (SNI), descarta UDP 443 (QUIC) e TCP 853 (DoT); em `closed` mais nada da PS5 é reencaminhado, em `open` a PS5 é NATeada normalmente. Para forçar todo o tráfego, incluindo o que ignora um proxy: só Linux/Raspberry Pi com root + nftables (`platform/linux/gateway/README.md`, `platform/linux/README.md`); no Windows usa a definição de proxy da PS5 acima.

### Suporte de firmware

- A cadeia HenKatio embutida suporta **PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40 e 14.42** (`SUPPORTED_FIRMWARES` em `JB-Henkatio/src/firmware/supported.js`; offsets e calibração só existem para estas — 14.40/14.42 foram adicionadas e testadas pela equipa). Em qualquer outro firmware regista "Firmware X is not supported by HenKatio", define o estado "Unsupported firmware" e aborta a cadeia.
- **13.60 não é suportado pelo HenKatio.** Em 13.60 o resto do Ph5ve continua a funcionar — desvio de DNS, host HTTPS, firewall de atualizações, Hive Proxy, OpenNP e exportação LG TV — e `-jb-dir` pode servir uma página de host 13.60 externa.
- Detalhes: [`docs/COMPATIBILITY.pt.md`](docs/COMPATIBILITY.pt.md).

---

## Início rápido (Windows)

1. Duplo clique em `dist\windows-amd64\START-Ph5ve.bat` (aceita o pedido de administrador: precisa das portas 53 e 443).
2. A janela mostra o **IP desta máquina**. O painel abre em `http://localhost:8080/`.
3. Na PS5: **Definições → Rede → Configurar ligação à Internet → editar a ligação** → **DNS primário** = esse IP, **DNS secundário** = vazio.
4. **Definições → Guia do Utilizador** → o jailbreak abre sozinho. Espera pelo painel de Logs da PS5.
5. Depois do jailbreak: restaura o DNS da PS5 (ou usa o modo `firewall` com `-mode firewall`).

Sem administrador: `ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0` e abre `https://IP:8443/` na PS5 (aceita o aviso de certificado). O bloqueio de atualizações passa a ser feito no router com os ficheiros exportados.

## Linha de comandos (core)

```
ph5ve [-mode offline|firewall] [-ip auto|<IPv4>] [-dns-port 53]
           [-https-port 443] [-http-port 80] [-admin-port 8080]
           [-proxy-port 8088] [-proxy-mode closed|open] [-proxy-allow host1,host2]
           [-upstream 9.9.9.9:53,1.1.1.1:53] [-block updates,all,lg-tv]
           [-null-ip] [-np=true|false] [-np-guest=true|false]
           [-np-state pasta] [-jb-dir pasta] [-config ficheiro.json] [-version]
```

- `-mode` — `offline` (por omissão) ou `firewall`.
- `-ip auto` — escolhe o melhor IPv4 local (interfaces de hotspot/AP e `.1` são preferidas). Usa `-ip` para forçar.
- `-proxy-port` — porta TCP do Hive Proxy (`8088` por omissão; `0` desliga).
- `-proxy-mode` — `closed` (por omissão: colmeia fechada, só colmeia/OpenNP + lista de permitidos) ou `open` (tudo exceto as listas de bloqueio).
- `-proxy-allow` — hosts separados por vírgula com que se semeia a lista de permitidos da colmeia fechada (também editável no painel).
- `-jb-dir` — pasta com uma página de jailbreak externa (qualquer site estático com `index.html`) servida em HTTPS em vez do site HenKatio embutido (p. ex. página de host 13.60); vazio = HenKatio embutido.
- `-jb-url` - reverse proxy de um host de jailbreak externo através do hive em vez de servir uma pasta (alternativa ao `-jb-dir`; ex.: host 13.60 remoto).
- `-block` — `updates` (por omissão), `all` (todos os serviços PlayStation/PSN/Sony), `lg-tv` (atualizações, telemetria e anúncios da LG), `none`.
- `-null-ip` — responde `0.0.0.0`/`::` em vez de NXDOMAIN aos domínios bloqueados.
- `-np` / `-np-guest` — liga/desliga o OpenNP em `/np/` (precisa de `-admin-port` > 0).
- `-config` — ficheiro JSON com os mesmos nomes de campos do `Config` (flags sobrepõem-se ao ficheiro).

Exemplo (Linux com `setcap` ou systemd com `CAP_NET_BIND_SERVICE`):

```bash
sudo setcap cap_net_bind_service=+ep ./dist/linux-amd64/ph5ve
./dist/linux-amd64/ph5ve -mode firewall -block updates,lg-tv -np-state /var/lib/ph5ve
```

Serviço systemd + instalador: `platform/linux/`. Gateway Linux (router da PS5 via nftables, root): `platform/linux/gateway/` — ver `platform/linux/gateway/README.md` e `platform/linux/README.md`.

---

## Firewall no router (sempre ligado)

O painel em `/` tem a secção **Firewall para router / outros aparelhos**:

| Ficheiro | Onde usar |
|---|---|
| `dnsmasq.conf` | OpenWrt, Pi-hole (dnsmasq), roteadores com dnsmasq |
| `adguard-home.txt` | AdGuard Home (o rewrite do Guia é criado na interface; há nota no ficheiro) |
| `hosts.txt` | Ficheiros hosts, Pi-hole como adlist |
| `lg-tv-hosts.txt` | Proteção da TV LG sem root (hosts ou lista) |

Assim a PS5 (e a TV LG) fica protegida mesmo com o PC/telemóvel desligado.

## OpenNP (Play-Mesh) — rede comunitária

A ideia do `Docs/OpenNP` (brand `Brand/OpenNP`, paleta ciano `#21d9f3` / rosa `#ff2d91` / fundo `#070b16`, hub REST+WebSocket com relay para NATs difíceis) passa a ser uma **função do instalador**:

- `/np/` — página Play-Mesh (entrar/criar conta, lobbies, entrar numa sala).
- `POST /np/api/register` · `POST /np/api/login` · `POST /np/api/heartbeat` · `GET /np/api/users`
- `GET|POST /np/api/rooms` · `GET /np/api/rooms/{id}` · `POST /np/api/rooms/{id}/join|leave|kick`
- `GET /np/ws?room=<id>&token=<token>` — WebSocket de **signaling** (offer/answer/ICE) para WebRTC entre pares; o hub só reencaminha candidatos dentro da mesma sala.
- `GET /np/api/stats` — também aparece no `/api/status` (campo `np`) e no painel.
- Diário `federation.jsonl` (`-np-state <pasta>`) com todos os eventos (registo, login, salas, ws) para federação/relay futura.

Detalhe do que está e do que falta: [`docs/OPENNP.pt.md`](docs/OPENNP.pt.md).

## Marca e logo

- Nome: **Ph5ve** em todas as línguas e ficheiros.
- Logo: **hexágono + 5** (`assets/logo.svg`, `assets/logo.png`, `assets/lockup.svg`) — gradiente ciano→rosa sobre `#070b16`.
- Kit: `assets/banner.svg/.png`, `assets/social.svg/.png`, `assets/favicon.ico`, `assets/favicon.png`, `assets/apple-touch-icon.png`; página `index.html`.

## Estrutura

```
Ph5ve/
├── core/                  core Go (binário único, sem CGO)
│   ├── main.go
│   └── internal/
│       ├── admin/         painel local (HTML+JSON) e ligação ao OpenNP
│       ├── app/           configuração, IP local, arranque/paragem
│       ├── data/          listas embutidas (hijack, updates, all, lg-tv)
│       ├── dns/           servidor DNS (UDP+TCP, cache, regras)
│       ├── exports/       dnsmasq, AdGuard Home, hosts, TV LG
│       ├── logbus/        logs em memória + stdout
│       ├── np/            OpenNP mini-hub (contas, lobbies, WebSocket)
│       ├── proxy/         Hive Proxy (HTTP/CONNECT/TLS-SNI, colmeia fechada)
│       ├── web/           site HTTPS + redirect HTTP
│       └── webroot/       assets embutidos (site HenKatio + TLS)
├── build/                 build.ps1 (Windows) e build.sh (Linux/macOS)
├── dist/                  binários compilados (windows-amd64, linux-*, ...)
├── platform/
│   ├── windows/           START-Ph5ve.bat + README.txt
│   ├── linux/             ph5ve.service + install.sh + gateway/ (nftables)
│   ├── android/           projeto Android (APK) + jniLibs por ABI
│   ├── esp32/             firmware DNS "sempre ligado" (Arduino/PlatformIO)
│   └── lgtv/              script de bloqueio LG para webOS com root
└── docs/
    ├── OPENNP.md          integração OpenNP: feito vs falta (EN/PT/DE)
    ├── IDEAS.md           nomes, ideias por plataforma, roadmap (EN/PT/DE)
    └── COMPATIBILITY.md   suporte de firmware PS5 (EN/PT/DE)
```

## Build

Requer Go 1.22+ (testado com 1.27.5).

```powershell
# Windows (PowerShell): compila e copia platform\windows para dist\windows-amd64
.\build\build.ps1 -Version 0.1.1 -Targets windows-amd64 -Go C:\caminho\go.exe
# Todos: windows-amd64, linux-amd64/arm64/arm, darwin-amd64/arm64, android-*
.\build\build.ps1 -Targets all
```

```bash
# Linux/macOS
./build/build.sh all
```

O script copia `../JB-Henkatio/V1.0` (site: `index.html`, `styles.css`, `src/`, `elfldr.elf`, logo, zip) e `cert.pem`/`key.pem` para `core/internal/webroot/assets/` — tudo fica embutido no executável. Sem CGO. Testes: `cd core && go test ./...`.

## Plataformas

| Plataforma | Estado | Como |
|---|---|---|
| Windows | ✅ compilado e testado (fumo); Hive Proxy funciona pela definição de proxy da PS5 (sem script de gateway) | `dist/windows-amd64/` |
| Linux (x64/arm64/arm) | ✅ build + unit + systemd; script de gateway (nftables, router da PS5) para root + Linux/Raspberry Pi | `build/build.sh`, `platform/linux/`, `platform/linux/gateway/` |
| macOS (x64/arm64) | ✅ build | `build/build.sh darwin-arm64` |
| Android | ⚠️ core compila (`linux/arm64` etc.) e projeto APK completo incluído; **APK não compilado aqui** (sem SDK) | `platform/android/README.md` (APK ou Termux) |
| ESP32 | ⚠️ sketch DNS incluído (**não testado em hardware**) | `platform/esp32/README.md` |
| TV LG webOS | ✅ export hosts + script para TV com root; router sem root | `platform/lgtv/README.md` |
| iOS | ❌ não é hospedeiro viável (sem instalação fora da loja); usa PC/Android como host | `docs/IDEAS.pt.md` |

## Segurança e limites

- Certificado TLS com chave privada embutida (mesmo modelo do `JB-Henkatio/V1.0`): serve só na LAN, para o certificado auto-assinado do endereço do Manual do utilizador.
- O mini-hub OpenNP usa palavras-passe com SHA-256 + salt (stdlib) e tokens em memória: é um hub LAN de fase 0/1, não uma conta federada de produção.
- O Hive Proxy não desencripta HTTPS: filtra e registra por domínio/SNI/DNS/IP (metadados + bytes).
- Nada aqui contorna licenciamento, DRM ou distribui conteúdo protegido; não redistribuir firmware nem chaves da Sony.

## Obrigado

### [KernelKatio](https://github.com/Kernelkatio88) · [BreadJS](https://github.com/BreadJS)

OG ScriptKid · Snow Stone · [ssstaris](https://github.com/actuallyssstaris) · RICHARD 7 · R. · TFujiwara · [OVERDRIVE](https://github.com/cloudx99)

## Apoiantes

Obrigado a todos os que ajudam a manter os hubs de teste online. Quem apoia todos os meses no [Ko-fi](https://ko-fi.com/skydoy) pode ter aqui o seu nome, e os Patron podem juntar um link.

_Ainda não há nomes. O teu pode ser o primeiro._
