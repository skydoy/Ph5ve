# Ph5ve for LG webOS TVs

**EN** · [PT](#pt) · [DE](#de)

## EN

Protects an LG TV from firmware updates, telemetry and ads using the same list as the panel export `lg-tv-hosts.txt` (source: `Repos/lg-blocklist/hosts-blocklist.txt`, based on `DreadPirateNear/lg-webos-blocklist`).

**Recommended — without root:** export `lg-tv-hosts.txt`, `dnsmasq.conf` or `adguard-home.txt` from the Ph5ve panel (`http://HIVE_IP:8080/`) and apply it on the router / Pi-hole / AdGuard Home. The TV just needs the router as DNS. Also turn off automatic updates in the TV settings for a second layer.

**Rooted webOS (Homebrew Channel + ssh):** `instalar-bloqueio-lg-tv.sh` writes a managed block into `/etc/hosts` of the TV, with a one-time backup in `/mnt/usr/openps5ive/hosts.backup`:

```sh
sh instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt   # apply
sh instalar-bloqueio-lg-tv.sh remover                    # remove
```

Do not block: `lgtvsdp.com`, `lgeapi.com`, `netflix.lge.com`, `eic.common.lgthinq.com` (NTP, login, boot). LG streaming apps (LG Channels, Pluto, Xumo) may stop working.

> "LG TV jailbreak": webOS has Homebrew Channel through Developer Mode (homebrew apps, not root). Real root depends on exploits per webOS version; there is no universal honest path.

## PT

Protege uma TV LG de atualizações de firmware, telemetria e anúncios com a mesma lista do export `lg-tv-hosts.txt` do painel (fonte: `Repos/lg-blocklist/hosts-blocklist.txt`, base `DreadPirateNear/lg-webos-blocklist`).

**Recomendado — sem root:** exporta `lg-tv-hosts.txt`, `dnsmasq.conf` ou `adguard-home.txt` do painel Ph5ve (`http://IP_DO_HIVE:8080/`) e aplica no router / Pi-hole / AdGuard Home. A TV só precisa de ter o router como DNS. Desliga também as atualizações automáticas nas definições da TV como segunda camada.

**webOS com root (Homebrew Channel + ssh):** o `instalar-bloqueio-lg-tv.sh` escreve um bloco gerido em `/etc/hosts` da TV, com backup único em `/mnt/usr/openps5ive/hosts.backup`:

```sh
sh instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt   # aplicar
sh instalar-bloqueio-lg-tv.sh remover                    # remover
```

Não bloquear: `lgtvsdp.com`, `lgeapi.com`, `netflix.lge.com`, `eic.common.lgthinq.com` (relógio NTP, login, arranque). Apps de streaming da LG (LG Channels, Pluto, Xumo) podem deixar de funcionar.

> "Jailbreak TV LG": o webOS tem Homebrew Channel via Developer Mode (apps homebrew, não root). O root real depende de exploits por versão do webOS; não há caminho universal honesto.

## DE

Schützt einen LG-TV vor Firmware-Updates, Telemetrie und Werbung mit derselben Liste wie der Panel-Export `lg-tv-hosts.txt` (Quelle: `Repos/lg-blocklist/hosts-blocklist.txt`, basierend auf `DreadPirateNear/lg-webos-blocklist`).

**Empfohlen — ohne Root:** `lg-tv-hosts.txt`, `dnsmasq.conf` oder `adguard-home.txt` aus dem Ph5ve-Panel (`http://HIVE_IP:8080/`) exportieren und am Router / Pi-hole / AdGuard Home anwenden. Der TV braucht nur den Router als DNS. Zusätzlich automatische Updates in den TV-Einstellungen ausschalten.

**Gerootetes webOS (Homebrew Channel + ssh):** `instalar-bloqueio-lg-tv.sh` schreibt einen verwalteten Block in `/etc/hosts` des TVs, mit einmaligem Backup in `/mnt/usr/openps5ive/hosts.backup`:

```sh
sh instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt   # anwenden
sh instalar-bloqueio-lg-tv.sh remover                    # entfernen
```

Nicht blockieren: `lgtvsdp.com`, `lgeapi.com`, `netflix.lge.com`, `eic.common.lgthinq.com` (NTP, Login, Start). LG-Streaming-Apps (LG Channels, Pluto, Xumo) können ausfallen.

> „LG-TV-Jailbreak": webOS hat den Homebrew Channel über Developer Mode (Homebrew-Apps, kein Root). Echtes Root hängt von Exploits pro webOS-Version ab; einen universellen ehrlichen Weg gibt es nicht.
