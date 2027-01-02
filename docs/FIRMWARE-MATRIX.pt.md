# Matriz de firmwares

[English](FIRMWARE-MATRIX.md) · **Português** · [Deutsch](FIRMWARE-MATRIX.de.md)
## A resposta honesta

**A cadeia embutida do HenKatio funciona em PS5 14.00, 14.10, 14.20, 14.22, 14.23, 14.40 e 14.42.**
Editar uma lista não faz com que corra noutro firmware: cada firmware da PS5 tem
offsets de kernel e WebKit diferentes e exploits próprios; acrescentar um nome a
`SUPPORTED_FIRMWARES` sem os ficheiros de offsets/calibração correspondentes e uma
cadeia real só muda a mensagem de erro. Em 13.60 e mais antigos a página abre, mas
`src/main.js` aborta com `Firmware <ver> is not supported by HenKatio` e o estado
`Unsupported firmware`. Essas versões precisam de uma cadeia/ferramenta pública
própria, alojada por ti. Nada foi testado em consola para elas aqui: "não verificado neste repo".
## Matriz de compatibilidade

As versões vêm de `compat/firmwares.json` (os nomes de firmware encontrados no repo:
os 72 cabeçalhos `Repos/kstuff-ng/src/core/offsets/*.h`, de 1.00 a 14.23).

| Firmware | HenKatio embutido | Como usar com o Ph5ve |
|---|---|---|
| 14.00, 14.10, 14.20, 14.22, 14.23, 14.40, 14.42 | **Sim** | Página embutida (por omissão). `-jb-dir <pasta-por-versão>` é opcional, só para substituir pela tua própria página. |
| 7.00–13.60 (ex.: 7.00, 9.00, 10.01, 11.00, 12.70, 13.60) | Não | `-jb-dir <pasta-por-versão>` (ex.: `jb/13.60/index.html`), ou `-jb-dir` numa única pasta, ou `-jb-url <url>` com a tua página. O Relapse é indicado para PS5 7.00–13.60 em `Research/repos-web-summary.md` (não incluído, não verificado neste repo). |
| 3.00–6.50 (ex.: 3.00, 4.03, 5.50, 6.50) | Não | `-jb-dir <pasta-por-versão>`, `-jb-dir <pasta única>` ou `-jb-url <url>`. Existem cabeçalhos do kstuff-ng; o wobkot é indicado para PS5 3.00–13.60 em `Research/repos-web-summary.md` (não incluído, não verificado neste repo). |
| 1.00–2.70 (ex.: 1.00, 2.00, 2.70) | Não | `-jb-dir <pasta-por-versão>`, `-jb-dir <pasta única>` ou `-jb-url <url>`. Só há cabeçalhos de offsets do kstuff-ng; nenhuma cadeia pública para estas versões é nomeada em `Research/repos-web-summary.md` (não verificado neste repo). |
| 14.24–14.39, 14.41, 14.43 e mais recentes | Não | Não enumeradas neste repo (`compat/firmwares.json` termina em 14.23; os cabeçalhos do kstuff-ng acabam em `14_23.h`); não verificado neste repo. Usa `-jb-dir` ou `-jb-url` quando tiveres uma cadeia. |
## Encaminhamento por firmware

O novo pacote `core/internal/fwrouter` serve uma pasta estática diferente por firmware
da PS5, lido do User-Agent HTTP, e recorre ao site HenKatio embutido como fallback.
Está ligado à raiz de `-jb-dir`; a disposição é:

```text
jb/
  14.22/index.html    # substituição opcional para 14.22
  13.60/index.html    # página do host para 13.60
ph5ve -jb-dir ./jb
```

- Coloca as pastas em `<raiz-jb>/<versão>/index.html` (ex.: `jb/13.60/index.html`).
  O Ph5ve lê `PlayStation 5/<versão>` (ou `PS5/<versão>`) do User-Agent e serve essa
  pasta com `web.NewSite(os.DirFS(dir), log).Handler()`.
- Firmware desconhecido, firmware sem pasta ou sem User-Agent → fallback (o site
  HenKatio embutido). Uma pasta única `-jb-dir` com `index.html` na raiz continua a funcionar.
- Override de debug: `?fw=<versão>` (ex.: `https://<hive>/?fw=13.60`) só é aceite **a partir
  de loopback** (127.0.0.1 / ::1). Clientes PS5 remotos não o podem usar.
- As versões têm de corresponder a `^\d+\.\d+$`; valores como `../../etc` são rejeitados.
## Fontes de evidência

- `JB-Henkatio/V1.0/src/firmware/supported.js`: `SUPPORTED_FIRMWARES = ['14.00', '14.10', '14.20', '14.22', '14.23', '14.40', '14.42']`.
- `JB-Henkatio/V1.0/src/firmware/offsets/` e `calibration/`: só existem ficheiros para essas cinco
  versões (espelhados em `core/internal/webroot/assets/jb/src/firmware/`).
- `JB-Henkatio/V1.0/src/main.js` (~linhas 84–98): carrega `supported.js` e aborta outros firmwares.
- `Repos/kstuff-ng/src/core/offsets/`: cabeçalhos de offsets 1.00–14.23; o `README.md` declara
  suporte de 1.00–13.60 (só FPKG; `FPKG_FW_14_PLUS=1` é experimental e não é jailbreak).
- `Research/repos-web-summary.md`: o teto público da PS5 é 13.60 (Relapse, wobkot, kstuff-ng,
  ps5debug-NG); payloads HEN como o etaHEN precisam de kernel R/W de um exploit externo.
- `compat/firmwares.json`: lista legível por máquina; os nomes de firmware são evidenciados, não testados por nós.
- Investigação de kernel do Testkit (`Research/kernel/`): campanhas para 13.60 e 14.22, não uma
  cadeia de browser HenKatio validada para 13.60.
## Notas de segurança

- `?fw=` só é aceite a partir de loopback; as versões são validadas antes de qualquer junção
  de caminhos, por isso o router não pode ser desviado para fora da raiz de jailbreak.
- As pastas são servidas por `web.Site` (só GET/HEAD, `no-store`, recusa dotfiles, `logs` e chaves TLS).
- `-jb-dir` e `-jb-url` só substituem a página servida; o sequestro de DNS, a firewall de updates,
  o Hive Proxy e o OpenNP continuam a funcionar. São mutuamente exclusivos.
- Aloja só código em que confias: uma página externa corre no browser da PS5 com a mesma origem.
