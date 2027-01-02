# Compatibilidade de firmware (veredicto para 13.60)

[English](COMPATIBILITY.md) · **Português** · [Deutsch](COMPATIBILITY.de.md)

## Cadeia de jailbreak incorporada (HenKatio)

| Firmware da PS5 | Cadeia incorporada | Notas |
|---|---|---|
| 14.00 | funciona | em `SUPPORTED_FIRMWARES`, ficheiros em `offsets/` e `calibration/` |
| 14.10 | funciona | igual |
| 14.20 | funciona | igual |
| 14.22 | funciona | igual |
| 14.23 | funciona | offsets derivados da geometria de 14.20/14.22 (`offsets/14.23.js`) |
| 14.40 | funciona | adicionada e testada pela equipa; offsets/calibração em `JB-Henkatio/V1.0` (não nos cabeçalhos kstuff-ng) |
| 14.42 | funciona | adicionada e testada pela equipa; offsets/calibração em `JB-Henkatio/V1.0` (não nos cabeçalhos kstuff-ng) |
| 13.60 | **não suportado pelo HenKatio** | a página abre, a cadeia aborta com "Unsupported firmware" |

### Provas

- `JB-Henkatio/src/firmware/supported.js` define `SUPPORTED_FIRMWARES = ['14.00', '14.10', '14.20', '14.22', '14.23', '14.40', '14.42']`.
- Só essas versões têm ficheiros em `src/firmware/offsets/` e `src/firmware/calibration/`; `offsets/14.23.js` mostra que a cadeia deriva da geometria de 14.20/14.22.
- `src/main.js` (~linhas 84-98) carrega `supported.js`; em qualquer outro firmware regista `Firmware <ver> is not supported by HenKatio.`, põe o estado em "Unsupported firmware" e para a cadeia antes de carregar offsets.
- Por isso, no 13.60 a página até abre, mas a cadeia aborta antes de carregar offsets. Não afirmar que o HenKatio funciona no 13.60.

## O que continua a funcionar no 13.60

| Capacidade | No 13.60 |
|---|---|
| Sequestro DNS (DND) do endereço do Manual do utilizador | funciona |
| Servidor HTTPS local (página de jailbreak) | funciona |
| Firewall de atualizações (DNS + exports para router) | funciona |
| Hive Proxy (`closed` / `open`) | funciona |
| OpenNP (`/np/`) | funciona |
| Export para LG TV | funciona |
| Cadeia HenKatio incorporada | **não** — abre, depois aborta |

## Como usar o Ph5ve com 13.60

Aponta o `-jb-dir` à tua própria página host 13.60 (qualquer pasta estática com um `index.html`) em vez do site incorporado:

```bash
ph5ve -jb-dir ./host-13.60 -mode firewall
```

Na PS5 define DNS = IP da colmeia e/ou o proxy = IP da colmeia:8088 (com o gateway, o Proxy Server pode ficar vazio). O `-jb-dir` só substitui a página servida; o sequestro DNS, a firewall de atualizações, o Hive Proxy e o OpenNP continuam a funcionar.

## Nota sobre a investigação Testkit

A investigação Testkit da equipa sobre 13.60 existe (`kstuff-ng` tem offsets de 13.60; campanha de kernel para 13.60 e 14.22), mas a cadeia de browser do HenKatio **não foi validada no 13.60** — não afirmes que funciona.
