# Ph5ve — nomes e ideias

## 1. Nomes sugeridos para o projeto (instalador)

O nome atual do repositório é **Ph5ve**. Alternativas, por tom:

| Nome | Ideia por trás | Quando preferir |
|---|---|---|
| **Ph5ve** (atual) | "Open + PS5 + hive" (colmeia/casa): instalador + nuvem comunitária OpenNP | manter como marca principal |
| **PS5Hive Installer** | colmeia de consolas ligadas (OpenNP) e "instalador" explícito | público mais técnico |
| **OnePS5** | "um ficheiro, uma PS5, zero configuração" | marketing mais simples |
| **PS5Kit** / **PS5 Offline Kit** | sublinha o pacote tudo-em-um offline (DNS+HTTPS+firewall) | quem procura "offline" |
| **HenKatio Installer** | alinha com a cadeia HenKatio (Skydoy & KernelKatio) já embutida | dentro da cena de jailbreak |
| **PlayMesh Installer** | alinha com a marca OpenNP · Play-Mesh | se o OpenNP for o produto principal |
| **BunkerPS5** | "bunker": protege a PS5 de atualizações e aloja o jailbreak | foco no firewall |

Recomendação: manter **Ph5ve** como nome, com o subtítulo **"Instalador offline e firewall para PS5 · por Skydoy & KernelKatio"**; dentro do instalador, a secção comunitária chama-se **OpenNP (Play-Mesh)**.

## 2. Como as ideias do OpenNP entraram aqui

Implementado no core (`core/internal/np`), ver `docs/OPENNP.md`:
marca e paleta Play-Mesh, contas, presença, lobbies, signaling WebRTC por sala, diário de federação e cartão no painel. O relay TURN, adaptadores de jogos e loja ficam no roadmap (dependem de VPS/banda).

## 3. Ideias por plataforma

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
- DNS "sempre ligado": desvia `manuals.playstation.net` para o IP do host Ph5ve, bloqueia `d*01.ps4/ps5.update.playstation.net` e CDN, reencaminha o resto.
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

### Outras ideias transversais
- **Instalador "um clique" por sistema**: `.bat` (feito), `.desktop` + systemd (feito), `.apk`, imagem `.img` para Raspberry Pi, script para OpenWrt (pacote `luci-app-ph5ve`), Docker (`--network host`).
- **QR code no painel** com `https://IP/` e com o IP para copiar para a PS5.
- **Página `/guia`** imprimível (passo a passo com imagens) para partilhar com amigos.
- **Bloco "estado do jailbreak"**: ler os logs do WebProcess? (não há API; usar `/beacon` se usares o servidor de testes do Testkit).
- **Firewall por IP (camada 3)**: opcional para impedir que a PS5 use IPs de update já conhecidos (arriscado quebra PSN se os IPs forem partilhados; só com lista própria).
- **Modo estudo**: `-dns-port 5353` + `-admin-port 8080` sem tocar em 53/443 para testar no mesmo PC.
- **i18n**: PT/EN/ES nos textos do painel e da página `/np/`.
- **Segurança**: trocar hash de palavra-passe para argon2id; rate limit no registo/login; `-admin-bind 127.0.0.1` para fechar o painel a estranhos.

## 4. Roadmap curto

1. APK: compilar num PC com Android Studio e anexar a `dist/android/`; testar em aparelho com e sem root.
2. ESP32: testar o sketch em hardware com a PS5; juntar portal de configuração.
3. OpenNP: persistência, rate limit e relay TURN (VPS pequena).
4. Instaladores: `.desktop`, `.app` macOS, imagem Raspberry Pi, pacote OpenWrt.
5. i18n e guia ilustrado no painel.
