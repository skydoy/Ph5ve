[English](JB-SLOT.md) · **Português** · [Deutsch](JB-SLOT.de.md)

# O slot de jailbreak (`-jb-dir` / `-jb-url`)

O Ph5ve serve normalmente a página **HenKatio** embutida através do nome HTTPS sequestrado do Manual do utilizador (o DNS aponta para a hive; o TLS usa o certificado embutido para esse nome). O slot de jailbreak substitui essa página por uma que forneces, ou faz reverse-proxy de um host externo já existente através da hive.

## O que faz cada flag

| Flag | O que faz |
|---|---|
| `-jb-dir <pasta>` | Serve essa pasta estática em `/` em vez da página HenKatio embutida. Tem de conter `index.html`; os restantes ficheiros vêm da mesma pasta. |
| `-jb-url <https://…>` | Faz reverse-proxy de um URL de host externo já existente através da hive, para a PS5 só falar com a hive. |

## Quando usar

- **PS5 13.60** — a cadeia embutida suporta **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 e 14.42**; em 13.60 regista `Firmware X is not supported by HenKatio`, põe `Unsupported firmware` e aborta.
- Qualquer outro firmware fora dessas cinco versões, ou um host personalizado que queiras servir através do nome sequestrado.
- Em 13.60 tudo o resto do Ph5ve continua a funcionar: DNS hijack, host HTTPS, firewall de updates, Hive Proxy e OpenNP.

## Preparar uma pasta de host

- `index.html` na raiz da pasta e os seus ficheiros, só com **links relativos** (`./…`).
- Um site estático autónomo: sem código de servidor, sem caminhos absolutos do sistema de ficheiros.
- Scaffold pronto: `platform/ps5-1360/` (coloca o teu host em `platform/ps5-1360/files/`).

## Exemplos

```powershell
ph5ve -mode firewall -jb-dir C:\caminho\para\o\teu\host-1360   # a tua pasta de host (index.html lá dentro)
ph5ve -mode offline  -jb-dir platform\ps5-1360                 # scaffold: host em platform\ps5-1360\files\, abre /files/index.html na página
ph5ve -mode firewall -jb-url https://<host-1360-existente>     # reverse-proxy de um URL de host 13.60 existente
```

O `-jb-url` está a ser ligado ao core; se não existir na tua build, usa `-jb-dir`. Com `-proxy-mode closed` (e `-proxy-port 8088` opcional) a própria hive é sempre permitida, por isso a PS5 consegue carregar a página através do proxy da hive.

## Notas de segurança

- O Ph5ve **não** inclui qualquer exploit 13.60; usa apenas hosts/chains em que confies, só na tua consola.
- O TLS continua a usar o certificado embutido do endereço do Manual do utilizador; `-jb-dir`/`-jb-url` não mudam isso.
- Vê `platform/ps5-1360/` para a página scaffold e `docs/COMPATIBILITY*.md` para o veredicto do 13.60.
