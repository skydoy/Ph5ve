[English](VALIDATION.md) · **Português** · [Deutsch](VALIDATION.de.md)

# Ph5ve — runbooks de validação

Checklists manuais/de hardware. Nada disto pode ser totalmente provado neste ambiente Windows/CI; regista o resultado real na tabela no fim.

## Factos (não adivinhar)

- Cadeia HenKatio embutida: **apenas PS5 14.00, 14.10, 14.20, 14.22, 14.23**. 13.60/outras: `-jb-dir` ou `-jb-url` com host próprio (o Ph5ve serve; não traz exploit). Ver [COMPATIBILITY.pt.md](COMPATIBILITY.pt.md) e [FIRMWARE-MATRIX.pt.md](FIRMWARE-MATRIX.pt.md).
- Painel: `http://<IP-PC>:8080/`. Hive Proxy: `<IP-PC>:8088` (fechado por omissão). OpenNP: `/np/`. Payloads: `/api/payloads` (upload/listar/servir/remover); enviar p/ PS5: `POST /api/payloads/send` `{"name","ip"}` → TCP 9021 (PS5 tem de estar à escuta).
- Smoke (sem PS5): `.\scripts\smoke-local.ps1 -Exe .\dist\windows-amd64\ph5ve.exe`.

## 1. PS5 14.22 / 14.23 (Windows, consola real)

Pré-req: PS5 em 14.22 ou 14.23, mesma LAN do PC, firewall do PC permite 53/80/443/8080/8088.

| Passo | Ação | Passa | Falha |
|---|---|---|---|
| 1.1 | Corre `dist\windows-amd64\START-Ph5ve.bat` como admin (ou `ph5ve.exe`). | Painel mostra IP do PC; portas DNS/HTTP/HTTPS/Admin/Proxy em escuta. | Erro a abrir porta / sem painel. |
| 1.2 | PS5: Definições → Rede → configurar ligação → DNS primário = IP do PC, secundário vazio. | Guardado. | — |
| 1.3 | PS5: abrir Guia do Utilizador. | Página do jailbreak carrega; logs mostram `GET /` servido à PS5. | Página não carrega / DNS não desviado. |
| 1.4 | Ver resultado do JB na PS5. | HenKatio corre (resultado esperado em 14.22/14.23). | "Unsupported firmware" / aborta. |
| 1.5 | PS5: Rede Avançadas → Proxy = IP do PC, porta 8088. Painel → cartão Hive Proxy. | Fluxos aparecem; modo Fechado bloqueia hosts fora da allowlist. | Sem fluxos / proxy inacessível. |
| 1.6 | Alternar Fechado → Aberto no painel (`/api/proxy/mode`). | Modo muda; decisão de tráfego reflecte o modo. | Modo não muda / erro API. |
| 1.7 | Bloqueio de updates: confirmar que a PS5 não chega aos servidores de update (modo offline/firewall conforme configurado). | Update bloqueado / NXDOMAIN ou recusado. | Update descarrega. |

## 2. Payload Manager ponta-a-ponta

| Passo | Ação | Passa | Falha |
|---|---|---|---|
| 2.1 | Abrir painel, cartão Payload Manager visível. | Cartão mostra contagem/ficheiros. | Cartão escondido/ausente. |
| 2.2 | Fazer upload de um `.elf` (ou ficheiro permitido). | Ficheiro aparece na lista; `GET /api/payloads` mostra-o. | Erro / não listado. |
| 2.3 | "Abrir" / fetch `/api/payloads/<ficheiro>`. | Descarrega com bytes correctos. | 404 / conteúdo errado. |
| 2.4 | Definir IP da PS5, "Enviar p/ PS5" com listener em 9021 na PS5 (ex.: elfldr pronto). | UI mostra "Enviado: N bytes"; PS5 recebe. | Recusado/timeout (PS5 tem de estar à escuta). |
| 2.5 | Remover payload. | Sai da lista e de `files/` (ou `-jb-dir`). | Continua presente. |
| 2.6 | Path traversal: `GET /api/payloads/../app.go`. | 403/404, sem fuga de ficheiro. | Conteúdo devolvido. |

## 3. Autoloader (na consola) — PENDENTE DE INTEGRAÇÃO

Estado: scaffold apenas (`platform/autoloader/`). Não ligado à página HenKatio embutida; não validado em hardware.

| Passo | Ação | Passa | Falha |
|---|---|---|---|
| 3.1 | Integrar conforme `platform/autoloader/README.md` (copiar JS, `<script>` + `Ph5veAutoloader.init/start`). | Página carrega sem erro JS. | Erro de sintaxe/runtime. |
| 3.2 | Após JB com sucesso em 14.22/14.23, confirmar que faz fetch dos payloads configurados de `/api/payloads/<file>`. | Log mostra cada fetch; sem crash da chain. | Crash / sem fetch. |
| 3.3 | Confirmar execução real na consola. | Payload corre (requer handoff elfldr confirmado). | Só fetch, sem execução — registar TODO. |

## 4. Gateway Linux (root + nftables reais)

Pré-req: Linux/Raspberry Pi, root, nftables, Ph5ve a correr no host, PS5 a usar este host como gateway.

| Passo | Ação | Passa | Falha |
|---|---|---|---|
| 4.1 | `sudo ./platform/linux/gateway/ph5ve-gateway.sh setup --ps5 <IP_PS5> --wan <iface> --policy closed`. | Tabela `inet ph5ve` criada; regras listadas. | nft em falta / erro de regra. |
| 4.2 | `status`. | Mostra tabela, `ip_forward`, regra PS5, redirect 53/80/443. | Regras em falta. |
| 4.3 | Na PS5 navegar; confirmar DNS 53 e TCP 80/443 vão ao Hive Proxy; UDP 443 (QUIC) e TCP 853 (DoT) caem. | Fluxos no proxy; sem fuga QUIC/DoT. | Fuga observada. |
| 4.4 | `teardown`. | Tabela removida (ip_forward fica como estava, por desenho). | Regras ficam. |

## 5. 13.60 com host externo

| Passo | Ação | Passa | Falha |
|---|---|---|---|
| 5.1 | Pasta com `index.html` próprio. Correr `ph5ve.exe -jb-dir C:\caminho\host`. | Ph5ve arranca; log "external page". | Erro "index.html ... missing". |
| 5.2 | PS5 13.60: DNS para o PC, abrir Guia do Utilizador. | O teu index.html é servido. | Não serve / página errada. |
| 5.3 | Confirmar limite honesto. | Nenhuma chain HenKatio executa (13.60 não suportado); só o host é servido. | Afirmação de JB 13.60 embutido. |
| 5.4 | (Opcional) `-jb-url https://teu-host` reverse proxy. | Host externo servido via hive. | 502 / não faz proxy. |

## 6. Android / ESP32 / LG webOS

| Plataforma | Passo | Passa | Falha |
|---|---|---|---|
| Android | Compilar `platform/android/` no Android Studio (SDK), instalar APK, iniciar, apontar DNS da PS5 ao telemóvel. | DNS/HTTPS funcionam como no desktop. | Erro build/instalação/runtime. |
| Android (Termux) | Correr build arm64 Linux no dispositivo (portas/caps conforme possível). | Core arranca. | Limitação de portas/caps. |
| ESP32 | Flash do sketch `platform/esp32/` (hardware); usá-lo como DNS. | DNS hijack do manuals funciona. | Não testado / sem WiFi/DNS. |
| LG webOS | Exportar `lg-tv-hosts.txt` do painel; aplicar conforme `platform/lgtv/README.md` (root) ou DNS do router. | Domínios de update/telemetria LG bloqueados. | Domínios resolvem. |

## Registo de resultados (preencher à mão)

| Data | Firmware/dispositivo | Cenário | Passou/Falhou | Notas |
|---|---|---|---|---|
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |
|  |  |  |  |  |