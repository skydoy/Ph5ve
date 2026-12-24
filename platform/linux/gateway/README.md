# Ph5ve Gateway (Linux + nftables)

**EN** · [PT](#pt) · [DE](#de)

## EN

`ph5ve-gateway.sh` turns a Linux box (PC, mini-PC, Raspberry Pi) running Ph5ve into the **gateway of your PS5**: it redirects DNS, HTTP and HTTPS to the hive, drops QUIC and decides with a single policy whether the console may forward to the internet at all. Requires **Linux, root and `nftables`** (`command -v nft`); it does **not** work on Windows, macOS or Termux. Only for your own console — test in a lab first.

```bash
sudo ./ph5ve-gateway.sh setup --ps5 192.168.1.50 --policy closed            # closed hive: console can only reach Ph5ve
sudo ./ph5ve-gateway.sh setup --ps5 192.168.1.50 --wan eth0 --policy open   # open hive: PS5 keeps internet, blocked by Ph5ve rules
sudo ./ph5ve-gateway.sh status                                              # nft table + net.ipv4.ip_forward
sudo ./ph5ve-gateway.sh teardown                                            # delete table inet ph5ve (forwarding stays as left)
```

Options for `setup`: `--ps5 <IPv4>` (omit = all forwarded/input traffic), `--wan <iface>` (default: default-route interface), `--proxy-port 8088`, `--dns-port 53`, `--admin-port 8080`, `--policy closed|open`.

What the gateway forces (table `inet ph5ve`, rules commented `ph5ve`):

| Traffic | Action |
|---|---|
| UDP/TCP 53 | redirected to Ph5ve DNS on `--dns-port` |
| TCP 80 and 443 | redirected to the Hive Proxy on `--proxy-port` (plain HTTP, CONNECT and TLS routed by SNI, **no decryption**) |
| UDP 443 (QUIC) | dropped, so the console falls back to TCP/TLS through the Hive Proxy |
| TCP 853 (DoT) | dropped |
| Forward (`open`) | PS5 accepted and masqueraded on `--wan`; Ph5ve blocklists apply through DNS/proxy |
| Forward (`closed`) | PS5 dropped: only DNS, the Hive Proxy and the panel on the hive are reachable |

Limits: no HTTPS decryption (SNI/host based only); UDP game traffic is not proxied; in `closed` policy only DNS, HTTP and HTTPS leave the console. On the PS5 set a manual IP with **Gateway = hive IP** and **DNS = hive IP**; Proxy Server can stay empty. Default policy when omitted is `closed`.

## PT

`ph5ve-gateway.sh` transforma uma máquina Linux (PC, mini-PC, Raspberry Pi) com o Ph5ve no **gateway da tua PS5**: redireciona DNS, HTTP e HTTPS para a colmeia, descarta QUIC e decide com uma única política se a consola pode ou não encaminhar para a internet. Precisa de **Linux, root e `nftables`** (`command -v nft`); **não** funciona em Windows, macOS ou Termux. Só para a tua consola — testa primeiro em laboratório.

```bash
sudo ./ph5ve-gateway.sh setup --ps5 192.168.1.50 --policy closed            # colmeia fechada: a consola só chega ao Ph5ve
sudo ./ph5ve-gateway.sh setup --ps5 192.168.1.50 --wan eth0 --policy open   # colmeia aberta: a PS5 mantém internet, filtrada pelo Ph5ve
sudo ./ph5ve-gateway.sh status                                              # tabela nft + net.ipv4.ip_forward
sudo ./ph5ve-gateway.sh teardown                                            # apaga a tabela inet ph5ve (o forwarding fica como está)
```

Opções do `setup`: `--ps5 <IPv4>` (omite = todo o tráfego encaminhado/de entrada), `--wan <iface>` (por omissão: interface da rota predefinida), `--proxy-port 8088`, `--dns-port 53`, `--admin-port 8080`, `--policy closed|open`.

O que o gateway força (tabela `inet ph5ve`, regras comentadas com `ph5ve`):

| Tráfego | Ação |
|---|---|
| UDP/TCP 53 | redirecionado para o DNS do Ph5ve em `--dns-port` |
| TCP 80 e 443 | redirecionado para o Hive Proxy em `--proxy-port` (HTTP simples, CONNECT e TLS encaminhado por SNI, **sem desencriptar**) |
| UDP 443 (QUIC) | descartado, para a consola cair para TCP/TLS através do Hive Proxy |
| TCP 853 (DoT) | descartado |
| Encaminhamento (`open`) | PS5 aceite e tráfego mascarado em `--wan`; as blocklists do Ph5ve aplicam-se via DNS/proxy |
| Encaminhamento (`closed`) | tráfego da PS5 descartado: só DNS, Hive Proxy e painel na colmeia ficam acessíveis |

Limites: sem desencriptação HTTPS (só SNI/host); tráfego de jogo por UDP não é proxiado; na política `closed` só DNS, HTTP e HTTPS saem da consola. Na PS5 define IP manual com **Gateway = IP da colmeia** e **DNS = IP da colmeia**; o Proxy Server pode ficar vazio. A política por omissão é `closed`.

## DE

`ph5ve-gateway.sh` macht einen Linux-Rechner (PC, Mini-PC, Raspberry Pi) mit Ph5ve zum **Gateway deiner PS5**: DNS, HTTP und HTTPS werden zur Hive umgeleitet, QUIC wird verworfen, und eine einzige Richtlinie entscheidet, ob die Konsole überhaupt ins Internet weiterleiten darf. Braucht **Linux, root und `nftables`** (`command -v nft`); läuft **nicht** unter Windows, macOS oder Termux. Nur für die eigene Konsole — zuerst im Labor testen.

```bash
sudo ./ph5ve-gateway.sh setup --ps5 192.168.1.50 --policy closed            # geschlossene Hive: Konsole erreicht nur Ph5ve
sudo ./ph5ve-gateway.sh setup --ps5 192.168.1.50 --wan eth0 --policy open   # offene Hive: PS5 behält Internet, gefiltert durch Ph5ve
sudo ./ph5ve-gateway.sh status                                              # nft-Tabelle + net.ipv4.ip_forward
sudo ./ph5ve-gateway.sh teardown                                            # löscht Tabelle inet ph5ve (Forwarding bleibt wie es ist)
```

Optionen für `setup`: `--ps5 <IPv4>` (weglassen = aller weitergeleitete/ankommende Verkehr), `--wan <iface>` (Standard: Interface der Default-Route), `--proxy-port 8088`, `--dns-port 53`, `--admin-port 8080`, `--policy closed|open`.

Was das Gateway erzwingt (Tabelle `inet ph5ve`, Regeln mit Kommentar `ph5ve`):

| Verkehr | Aktion |
|---|---|
| UDP/TCP 53 | umgeleitet zum Ph5ve-DNS auf `--dns-port` |
| TCP 80 und 443 | umgeleitet zum Hive Proxy auf `--proxy-port` (einfaches HTTP, CONNECT und TLS nach SNI, **ohne Entschlüsselung**) |
| UDP 443 (QUIC) | verworfen, damit die Konsole auf TCP/TLS über den Hive Proxy zurückfällt |
| TCP 853 (DoT) | verworfen |
| Forwarding (`open`) | PS5-Verkehr wird akzeptiert und auf `--wan` maskiert; die Ph5ve-Blocklisten greifen über DNS/Proxy |
| Forwarding (`closed`) | PS5-Verkehr wird verworfen: nur DNS, Hive Proxy und Panel auf der Hive sind erreichbar |

Grenzen: keine HTTPS-Entschlüsselung (nur SNI/Host); UDP-Spielverkehr wird nicht geproxied; bei `closed` verlassen nur DNS, HTTP und HTTPS die Konsole. Auf der PS5 manuelle IP mit **Gateway = Hive-IP** und **DNS = Hive-IP** setzen; Proxy Server kann leer bleiben. Standardrichtlinie ohne Angabe ist `closed`.
