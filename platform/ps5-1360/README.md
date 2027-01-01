# Ph5ve · 13.60 host slot (`platform/ps5-1360`)

**English** · [Português](#pt) · [Deutsch](#de)

## EN

**Why 13.60 needs an external host.** The HenKatio chain embedded in Ph5ve supports PS5 **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 and 14.42**. On 13.60, `src/main.js` logs `Firmware X is not supported by HenKatio`, sets the status to `Unsupported firmware` and aborts the chain — offsets and calibration exist only for those versions (14.40/14.42 added and tested by the team). The rest of Ph5ve still works on 13.60: DNS hijack of the User's Guide address, the HTTPS host, the update firewall, Hive Proxy and OpenNP. For a 13.60 jailbreak you supply a 13.60 host page/chain you trust, and Ph5ve serves it through the same hijacked HTTPS name.

**This folder.** `index.html` is a static shell page (no external dependencies, relative links only, dark Ph5ve palette). It detects the firmware from the PS5 user-agent, checks `./files/index.html` with a `HEAD` request, lists `./payloads.json` (shape in the HTML comment and in `payloads.example.json`), writes a timestamped log and always ends in `FIM`.

### Three ways to use the slot

1. **(a) Your own host folder** — `ph5ve -jb-dir C:\caminho\para\o\teu\host-1360 -mode firewall -ip auto`. The folder must contain its own `index.html` plus its assets; it replaces the embedded HenKatio page.
2. **(b) This scaffold** — `ph5ve -jb-dir platform\ps5-1360 -mode offline`, then drop your 13.60 host in `platform\ps5-1360\files\` (with `files\index.html`). The page detects `./files/index.html` and its button **Abrir host 13.60** opens `/files/index.html`.
3. **(c) An existing 13.60 host URL** — `ph5ve -jb-url https://<host-1360-existente> -mode firewall`. The hive reverse-proxies that URL, so the PS5 only ever talks to the hive. This option is being wired into the core; if `-jb-url` is not available in your build, use `-jb-dir` instead.

### On the PS5

- **Settings > Network > Set Up Internet Connection**: set **Primary DNS** to the hive IP (secondary empty).
- Optional proxy: **hive IP:8088**. With `-proxy-mode closed` the hive itself is always allowed, so the PS5 can still load the page.
- Open **Settings > User's Guide** — Ph5ve answers for the User's Guide address and serves the 13.60 page (or your host, depending on the option above).

### Files

- `index.html` — shell page (firmware status, host check, payload list, log, disclaimer).
- `files/README.txt` — drop your 13.60 host files in `files/`; nothing there is an exploit.
- `payloads.example.json` — copy to `payloads.json` to list payloads (`name`, `file`, `note`).

> **Warning:** Ph5ve does **not** ship any 13.60 exploit. Only firmware 14.x is supported by the embedded HenKatio chain. Run only hosts/chains you trust, and only on your own console.

## PT

**Porque 13.60 precisa de um host externo.** A cadeia HenKatio embutida no Ph5ve suporta PS5 **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 e 14.42**. Em 13.60, `src/main.js` registra `Firmware X is not supported by HenKatio`, põe o estado em `Unsupported firmware` e aborta a cadeia — offsets e calibração só existem para essas versões (14.40/14.42 adicionadas e testadas pela equipa). O resto do Ph5ve continua a funcionar em 13.60: DNS hijack do endereço do Manual do utilizador, host HTTPS, firewall de updates, Hive Proxy e OpenNP. Para um jailbreak 13.60 forneces tu uma página/cadeia 13.60 em que confies, e o Ph5ve serve-a através do mesmo nome HTTPS sequestrado.

**Esta pasta.** `index.html` é uma página estática de entrada (sem dependências externas, só links relativos, paleta escura Ph5ve). Deteta o firmware pelo user-agent da PS5, verifica `./files/index.html` com um pedido `HEAD`, lista `./payloads.json` (formato no comentário do HTML e em `payloads.example.json`), escreve um registo com horas e termina sempre em `FIM`.

### Três formas de usar o slot

1. **(a) A tua pasta de host** — `ph5ve -jb-dir C:\caminho\para\o\teu\host-1360 -mode firewall -ip auto`. A pasta tem de conter o seu próprio `index.html` e os restantes ficheiros; substitui a página HenKatio embutida.
2. **(b) Este scaffold** — `ph5ve -jb-dir platform\ps5-1360 -mode offline` e coloca o teu host 13.60 em `platform\ps5-1360\files\` (com `files\index.html`). A página deteta `./files/index.html` e o botão **Abrir host 13.60** abre `/files/index.html`.
3. **(c) Um URL de host 13.60 já existente** — `ph5ve -jb-url https://<host-1360-existente> -mode firewall`. A hive faz reverse-proxy desse URL, por isso a PS5 só fala com a hive. Esta opção está a ser ligada ao core; se `-jb-url` não existir na tua build, usa `-jb-dir`.

### Na PS5

- **Definições > Rede > Configurar ligação à Internet**: **DNS primário** = IP da hive (secundário vazio).
- Proxy opcional: **IP da hive:8088**. Com `-proxy-mode closed` a própria hive é sempre permitida, por isso a PS5 continua a conseguir carregar a página.
- Abre **Definições > Guia do Utilizador** — o Ph5ve responde pelo endereço do Manual do utilizador e serve a página 13.60 (ou o teu host, conforme a opção acima).

### Ficheiros

- `index.html` — página de entrada (estado do firmware, verificação do host, lista de payloads, registo, aviso).
- `files/README.txt` — coloca os ficheiros do teu host 13.60 em `files/`; nada ali é um exploit.
- `payloads.example.json` — copia para `payloads.json` para listar payloads (`name`, `file`, `note`).

> **Aviso:** o Ph5ve **não** inclui qualquer exploit 13.60. Só o firmware 14.x é suportado pela cadeia HenKatio embutida. Usa apenas hosts/chains em que confies e só na tua consola.

## DE

**Warum 13.60 einen externen Host braucht.** Die in Ph5ve eingebettete HenKatio-Kette unterstützt PS5 **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 und 14.42**. Auf 13.60 protokolliert `src/main.js` `Firmware X is not supported by HenKatio`, setzt den Status auf `Unsupported firmware` und bricht die Kette ab — Offsets und Kalibrierung existieren nur für diese Versionen (14.40/14.42 vom Team hinzugefügt und getestet). Der Rest von Ph5ve funktioniert auf 13.60 weiter: DNS-Hijack von der Adresse des Benutzerhandbuchs, der HTTPS-Host, die Update-Firewall, Hive Proxy und OpenNP. Für einen 13.60-Jailbreak lieferst du selbst eine vertrauenswürdige 13.60-Hostseite/Kette; Ph5ve serviert sie über denselben gehijackten HTTPS-Namen.

**Dieser Ordner.** `index.html` ist eine statische Einstiegsseite (keine externen Abhängigkeiten, nur relative Links, dunkle Ph5ve-Palette). Sie erkennt die Firmware aus dem PS5-User-Agent, prüft `./files/index.html` per `HEAD`-Anfrage, listet `./payloads.json` (Format im HTML-Kommentar und in `payloads.example.json`), schreibt ein Zeitstempel-Log und endet immer mit `FIM`.

### Drei Wege zum Slot

1. **(a) Dein eigener Host-Ordner** — `ph5ve -jb-dir C:\caminho\para\o\teu\host-1360 -mode firewall -ip auto`. Der Ordner muss eine eigene `index.html` samt Dateien enthalten; er ersetzt die eingebettete HenKatio-Seite.
2. **(b) Dieses Gerüst** — `ph5ve -jb-dir platform\ps5-1360 -mode offline` und deinen 13.60-Host in `platform\ps5-1360\files\` legen (mit `files\index.html`). Die Seite erkennt `./files/index.html`, und der Button **Abrir host 13.60** öffnet `/files/index.html`.
3. **(c) Ein bestehender 13.60-Host-URL** — `ph5ve -jb-url https://<host-1360-existente> -mode firewall`. Die Hive wirkt als Reverse-Proxy für diese URL, sodass die PS5 nur mit der Hive spricht. Diese Option wird gerade in den Core eingebaut; falls `-jb-url` in deinem Build fehlt, nimm `-jb-dir`.

### Auf der PS5

- **Einstellungen > Netzwerk > Internetverbindung einrichten**: **Primärer DNS** = Hive-IP (sekundär leer).
- Optionaler Proxy: **Hive-IP:8088**. Bei `-proxy-mode closed` ist die Hive selbst immer erlaubt, damit die PS5 die Seite weiterhin laden kann.
- **Einstellungen > Benutzerhandbuch** öffnen — Ph5ve antwortet für die Adresse des Benutzerhandbuchs und liefert die 13.60-Seite aus (oder deinen Host, je nach Option oben).

### Dateien

- `index.html` — Einstiegsseite (Firmware-Status, Host-Prüfung, Payload-Liste, Log, Hinweis).
- `files/README.txt` — deine 13.60-Hostdateien in `files/` legen; nichts davon ist ein Exploit.
- `payloads.example.json` — nach `payloads.json` kopieren, um Payloads zu listen (`name`, `file`, `note`).

> **Warnung:** Ph5ve enthält **keinen** 13.60-Exploit. Nur Firmware 14.x wird von der eingebetteten HenKatio-Kette unterstützt. Nutze nur Hosts/Ketten, denen du vertraust, und nur auf deiner eigenen Konsole.
