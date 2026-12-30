# Ph5ve — ideias e roadmap

[English](IDEAS.md) · **Português** · [Deutsch](IDEAS.de.md)

## 1. Nome e logo

- **Nome: Ph5ve** - fixo, em todas as línguas e ficheiros.
- **Logo: hexágono + 5** (`assets/logo.svg`, `assets/lockup.svg`) - escolhido; as outras opções foram descartadas.
- Kit em `assets/`: `banner.svg/.png` (1280x320), `social.svg/.png` (1280x640), `favicon.ico/png`, `apple-touch-icon.png`; página `index.html` (GitHub Pages, mesmo layout do `skydoy/ps5-1422-pup-decrypt-unpack`).

## 2. OpenNP (Play-Mesh) como função do Ph5ve

Já está no core (`core/internal/np`): marca/paleta, contas, presença, lobbies, signaling WebRTC por sala, diário de federação e um cartão no painel. O relay TURN, adaptadores de jogos e loja ficam no roadmap (precisam de VPS/banda). Detalhes: `docs/OPENNP.pt.md`.

## 3. Tudo através da colmeia — Hive Proxy + gateway Linux (FEITO)

**Colmeia fechada (por omissão, implementada):** a PS5 só pode falar com a colmeia/OpenNP; todo o resto é recusado, com uma lista de permitidos editável no painel.

1. **Hive Proxy** (`-proxy-port 8088`, `-proxy-mode closed|open`, `-proxy-allow host1,host2`) — implementado em `core/internal/proxy/`: um listener TCP com proxy HTTP + CONNECT para a definição "Servidor proxy" da PS5, HTTP simples e TLS transparente com sniffing de SNI (sem desencriptação; usado pelo gateway). `closed` permite só a colmeia/IPs locais + lista de permitidos; `open` permite tudo exceto as listas de bloqueio (`-block updates,all` bloqueia atualizações de firmware e todos os serviços Sony/PSN). Cada fluxo (hora, tipo, destino, veredicto, motivo, bytes) fica registado no cartão do painel **Hive Proxy · tráfego da PS5** (`GET /api/proxy`, `POST /api/proxy/mode`, `/api/proxy/allow`, `/api/proxy/remove`); os registos levam a origem `PROXY`. Funciona em todo o lado, sem root.
2. **Gateway Linux** (`platform/linux/gateway/ph5ve-gateway.sh`, nftables; ver `platform/linux/gateway/README.md` e `platform/linux/README.md`): a colmeia passa a ser o router da PS5 — DNS (53) redirecionado para o DNS da colmeia, TCP 80/443 redirecionado para o Hive Proxy (SNI), UDP 443 (QUIC) descartado e TCP 853 (DoT) descartado; em `closed` mais nada é reencaminhado, em `open` a PS5 é NATeada normalmente. Cobre tráfego que ignora um proxy. Só Linux/Raspberry Pi com root + nftables; no Windows usa-se a definição de proxy da PS5.
3. Limite honesto: o conteúdo HTTPS não é desencriptado (a PS5 retail não tem loja de CAs personalizada); a filtragem é por domínio/SNI/DNS/IP e o registo são metadados + bytes.

## 4. Ideias por plataforma

### Windows / Linux / macOS (PC) — já funciona
- `dist/windows-amd64/INICIAR-Ph5ve.bat` eleva para admin e abre.
- **Watchdog/arranque automático**: tarefa agendada `schtasks` chamando o exe com `-mode firewall` (mesmo padrão do `install-service.ps1` do HenKatio V1.0).
- **Bandeja do sistema**: ícone com estado (HTTP `/api/status`) e abrir painel.
- **Auto-update offline**: pacote `.zip` com `versions.json` assinado (SHA-256) para atualizar o exe sem internet.
- **Modo "só firewall"** (`-https-port 0 -admin-port 8080`): PC/router sempre ligado sem servir o jailbreak; só DNS + bloqueio.

### Android (telemóvel, hotspot) — projeto incluído, APK por compilar
- O core corre em `arm64`/`arm`/`x86_64`; o APK incluído arranca-o como serviço em primeiro plano e embute-o em `jniLibs`.
- **Com root**: usa DNS 53 e HTTPS 443 no hotspot → a PS5 só precisa do DNS = IP do telemóvel.
- **Sem root**: HTTPS em `8443` e DNS em `5353`; o jailbreak abre por `https://IP:8443/` e o bloqueio de atualizações vai por export do painel para o router.
- Ideias seguintes: QS Tile "Ligar Ph5ve", notificação com contadores, modo hotspot automático (ligar AP ao iniciar), `-np-state` na pasta da app.

### ESP32 / ESP8266 — sketch DNS incluído (não testado em hardware)
- DNS "sempre ligado": desvia o endereço do Manual do utilizador para o IP do host Ph5ve, bloqueia os servidores de download de firmware e CDN, reencaminha o resto.
- Modo AP de emergência `Ph5ve` (`192.168.4.1`) quando não há WiFi.
- Evoluções: portal cativo para configurar WiFi/senha sem recompilar; LED de estado; sincronizar a lista bloqueada por HTTP (`/api/export/hosts.txt`) a partir do PC; versão com Ethernet/W5500 para router; **só em ESP32-S3 com PSRAM** se um dia quiseres servir também HTTPS/página (os assets ~1,1 MB não cabem num ESP32 normal).
- Alternativa mais ambiciosa: ESP32 como **AP+STA com captive portal** para redes sem router configurável.

### TV LG webOS — export + script incluído
- **Sem root (recomendado)**: aplicar `dnsmasq.conf`/`lg-tv-hosts.txt`/`adguard-home.txt` no router (o painel exporta).
- **Com root** (Homebrew Channel + ssh): `platform/lgtv/instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt` escreve um bloco gerido em `/etc/hosts` com backup e remoção.
- "Jailbreak TV LG": o webOS tem Homebrew Channel via **Developer Mode** (apps homebrew; não é root). Root real depende de exploits por versão/patch (ex.: webOS 3.x–5.x, webOS 6/22+ mais fechado) — não há caminho universal honesto. Ideias: app homebrew "Ph5ve Companion" na TV para mostrar o IP/estado do host e QR para o painel; bloquear updates por DNS + desligar "Atualizações automáticas" nas definições.
- Ideia extra: **bloquear updates de outros aparelhos** (Samsung Tizen, Android TV) com os mesmos exports, gerando listas por marca.

### iOS
- Não é possível instalar um host/jailbreak fora da App Store como "instalador simples"; sideload expira em 7 dias.
- Alternativa: app **atalho** (Shortcuts) que abre o painel `http://IP:8080/` do PC/telemóvel Android, ou usar o iPhone apenas como hotspot + export do firewall para o router.

## 5. Ideias transversais

- **Instalador "um clique" por sistema**: `.bat` (feito), `.desktop` + systemd (feito), `.apk`, imagem `.img` para Raspberry Pi, script para OpenWrt (pacote `luci-app-ph5ve`), Docker (`--network host`).
- **QR code no painel** com `https://IP/` e com o IP para copiar para a PS5.
- **Página `/guia`** imprimível (passo a passo com imagens) para partilhar com amigos.
- **Bloco "estado do jailbreak"**: ler os logs do WebProcess? (não há API; usar `/beacon` se usares o servidor de testes do Testkit).
- **Firewall por IP (camada 3)**: opcional para impedir que a PS5 use IPs de update já conhecidos (arriscado quebra PSN se os IPs forem partilhados; só com lista própria).
- **Modo estudo**: `-dns-port 5353` + `-admin-port 8080` sem tocar em 53/443 para testar no mesmo PC.
- **i18n**: PT/EN/ES nos textos do painel e da página `/np/`.
- **Segurança**: trocar hash de palavra-passe para argon2id; rate limit no registo/login; `-admin-bind 127.0.0.1` para fechar o painel a estranhos.

## 6. Roadmap curto

1. Escolher logo → banner, landing page, GitHub Pages, assets. (feito)
2. Hive Proxy (colmeia fechada + lista de permitidos + painel) e script de gateway Linux. (feito — ver secção 3)
3. APK: compilar num PC com Android Studio e anexar a `dist/android/`; testar em aparelho com e sem root.
4. ESP32: testar o sketch em hardware com a PS5; juntar portal de configuração.
5. OpenNP: persistência, rate limit e relay TURN (VPS pequena).
6. Instaladores: `.desktop`, `.app` macOS, imagem Raspberry Pi, pacote OpenWrt; i18n e guia ilustrado no painel.
