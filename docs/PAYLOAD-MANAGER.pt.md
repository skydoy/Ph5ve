[English](PAYLOAD-MANAGER.md) · **Português** · [Deutsch](PAYLOAD-MANAGER.de.md)

# Payload Manager

O Payload Manager guarda ficheiros ELF/binários no host do Ph5ve, serve-os através do painel de administração e (API final, ver abaixo) envia um ELF para uma PS5 à escuta na porta TCP **9021**. É apenas um armazém e emissor de ficheiros: não faz jailbreak à consola por si só.

## Para que serve

- Manter os ficheiros de payload num só sítio (`files/`, ver abaixo) em vez de os procurar por vários discos.
- Listar, carregar e remover a partir do cartão do painel ou da API abaixo.
- Descarregar/servir um ficheiro guardado em `GET /api/payloads/{file}`.
- Enviar um ELF guardado diretamente para uma PS5 com jailbreak em `<ip>:9021` com `POST /api/payloads/send`.

## Endpoints da API

Todas as rotas vivem no servidor do painel de administração (por omissão `http://<ip-da-hive>:8080/`). As respostas JSON usam `Content-Type: application/json; charset=utf-8` e `Cache-Control: no-store`.

| Método | Path | Body / query | Resposta |
|---|---|---|---|
| GET | `/api/payloads` | — | `{"total":N,"payloads":[{"name","file","size","created"},…]}` |
| POST | `/api/payloads` | multipart/form-data: `payload` (ficheiro), `name` opcional | `{"ok":true,"name":"…"}` · 400 `{"error":"…"}` |
| DELETE | `/api/payloads?name=<nome>` | query `name` (obrigatório) | `{"ok":true\|false}` · 400 se faltar `name` |
| GET | `/api/payloads/{file}` | só o nome do ficheiro, sem separadores de caminho | bytes do ficheiro (`application/octet-stream` para `.elf`/`.bin`/`.dat`) · 404 se não existir · 403 em traversal |
| POST | `/api/payloads/send` **(API final)** | JSON `{"name":"<payload>","ip":"<ip-da-ps5>"}` | `{"ok":true,"bytes":N}` · 400 nome/IP inválido ou payload não encontrado · 502 falha de ligação/envio · 405 não-POST |

> **`/api/payloads/send` faz parte da API final.** Abre uma ligação TCP para `<ip>:9021` e envia o ficheiro guardado inteiro indicado por `name`, devolvendo o número de bytes; a consola tem de já ter jailbreak e estar à escuta na 9021. Os erros devolvem `{"ok":false,"error":"…"}`.

Detalhes do upload: o campo do ficheiro chama-se `payload`; um campo `name` opcional substitui o nome base derivado do nome do ficheiro carregado (sanitizado: separadores de caminho, `..` e `:` removidos, só `[A-Za-z0-9._-]` mantidos). O formulário multipart é lido com um limite de 32 MB em memória (`ParseMultipartForm`). `created` é a hora de modificação do ficheiro, no formato `AAAA-MM-DD HH:MM:SS`.

## Exemplo

```powershell
curl.exe -F "payload=@exemplo.elf" -F "name=exemplo" http://<ip-da-hive>:8080/api/payloads
curl.exe http://<ip-da-hive>:8080/api/payloads
curl.exe -X DELETE "http://<ip-da-hive>:8080/api/payloads?name=exemplo"
```

## Como usar no painel

O cartão **Payload Manager** no painel (`http://<ip-da-hive>:8080/`) mostra cada payload guardado com o nome do ficheiro e o tamanho em KB, e disponibiliza um **selector de ficheiro** (aceita `.elf`, `.bin`, `.dat`, `.txt`, `.json`, imagens, `.css`, `.js`/`.mjs`), um **Nome** opcional (nome guardado; por omissão, o nome base do ficheiro carregado), um campo **Nota** opcional de texto livre (a API actual ainda não guarda nem devolve `note` — trata-o como um marcador da interface, ver limites), um botão **Upload** (envia o ficheiro; a lista actualiza em caso de sucesso) e um botão **Remover** por payload (pede confirmação e depois apaga a entrada e o ficheiro em disco). Se o cartão não estiver visível na tua build, usa a API diretamente — são as mesmas rotas que o cartão chama.

## Compatibilidade de firmware

- O Payload Manager corre **no host do Ph5ve** (o PC/hive), por isso serve ficheiros da mesma forma em qualquer firmware: não tem offsets próprios.
- **Executar** um payload é outra conversa: a PS5 tem de já ter jailbreak e estar à escuta na porta 9021. A cadeia **HenKatio** embutida no Ph5ve suporta **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 e 14.42**.
- Em **13.60** ou em qualquer firmware fora dessas cinco versões, fornece o teu próprio host/cadeia via `-jb-dir` (ver [O slot de jailbreak](JB-SLOT.pt.md)) — o Ph5ve serve o ficheiro, não traz exploit. Matriz completa: [Compatibilidade](COMPATIBILITY.pt.md).

## A pasta `files/` e o `-jb-dir`

- Pasta de payloads por omissão: **`files/`**, relativa ao directório de trabalho a partir do qual o Ph5ve é arrancado. É criada automaticamente se não existir e é varrida no arranque: cada ficheiro não oculto torna-se um payload com o nome base do ficheiro, por isso basta colocar um ficheiro lá à mão — não é preciso fazer upload. Subpastas são ignoradas; só são listados ficheiros de topo.
- Com **`-jb-dir <pasta>`**, essa pasta passa a ser a pasta de payloads em vez de `files/` (é também a pasta do slot de jailbreak). Tem em conta que, nesse modo, os ficheiros da página do host e os payloads vivem no mesmo sítio.

## Segurança e limites honestos

- **Só LAN.** O painel e a API destinam-se à tua rede local; não exponhas a porta 8080 (nem a 9021 na PS5) à internet. Estas rotas não têm autenticação.
- **Path traversal é recusado**: nomes com `..` ou `/` são rejeitados (403 no download) e os nomes de upload são sanitizados. A rota de download só lê dentro da pasta de payloads.
- **Nunca sirvas chaves ou segredos a partir de `files/`** — tudo o que lá estiver pode ser descarregado por qualquer pessoa na LAN via `GET /api/payloads/{file}`.
- Limites: `note` ainda não é guardado/devolvido; não há autenticação por ficheiro, verificação de malware, nem validação de conteúdo — o Ph5ve guarda e reencaminha os bytes tal como são dados. Usa apenas payloads em que confies, e só na tua consola.

## Ver também

- [O slot de jailbreak (`-jb-dir` / `-jb-url`)](JB-SLOT.pt.md)
- [Compatibilidade](COMPATIBILITY.pt.md)
