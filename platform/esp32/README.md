# Ph5ve DNS for ESP32

**EN** · [PT](#pt) · [DE](#de)

## EN

Always-on DNS box for the PS5 network (`Ph5veDns/Ph5veDns.ino`):

- redirects `manuals.playstation.net` to `HIJACK_IP` (the PC/phone running the Ph5ve core, which serves the jailbreak);
- blocks PS5/PS4 update download servers (`d*01.ps{4,5}.update.playstation.net` + update CDN) with NXDOMAIN;
- forwards everything else to `UPSTREAM_DNS`, so the PS5 keeps internet;
- falls back to an emergency SoftAP `Ph5ve` (`192.168.4.1`) when WiFi fails.

It does **not** serve HTTPS or the jailbreak page: the ESP32 is the DNS guard; the core on a PC/phone serves the page.

Build:

1. `cp Ph5veDns/config.example.h Ph5veDns/config.h` and edit `WIFI_SSID`, `WIFI_PASSWORD`, `HIJACK_IP`, `UPSTREAM_DNS`.
2. Arduino IDE (ESP32 board support) **or** PlatformIO: `pio run -d platform/esp32 -t upload`.

Then set the PS5 DNS to the ESP32 IP.

> **Honest status:** the sketch is included but **was not compiled or tested on hardware** in this repository.

## PT

Caixa DNS sempre ligada para a rede da PS5 (`Ph5veDns/Ph5veDns.ino`):

- desvia `manuals.playstation.net` para `HIJACK_IP` (o PC/telemóvel que corre o core Ph5ve, que serve o jailbreak);
- bloqueia os servidores de download de atualizações PS5/PS4 (`d*01.ps{4,5}.update.playstation.net` + CDN) com NXDOMAIN;
- reencaminha o resto para `UPSTREAM_DNS`, para a PS5 manter internet;
- fallback para SoftAP de emergência `Ph5ve` (`192.168.4.1`) se o WiFi falhar.

**Não** serve HTTPS nem a página do jailbreak: o ESP32 é o guarda de DNS; o core num PC/telemóvel serve a página.

Compilar:

1. `cp Ph5veDns/config.example.h Ph5veDns/config.h` e edita `WIFI_SSID`, `WIFI_PASSWORD`, `HIJACK_IP`, `UPSTREAM_DNS`.
2. Arduino IDE (placas ESP32) **ou** PlatformIO: `pio run -d platform/esp32 -t upload`.

Depois põe o DNS da PS5 = IP do ESP32.

> **Estado honesto:** o sketch está incluído mas **não foi compilado nem testado em hardware** neste repositório.

## DE

Immer aktive DNS-Box für das PS5-Netz (`Ph5veDns/Ph5veDns.ino`):

- leitet `manuals.playstation.net` auf `HIJACK_IP` um (PC/Handy mit dem Ph5ve-Core, der den Jailbreak ausliefert);
- blockiert PS5/PS4-Update-Downloadserver (`d*01.ps{4,5}.update.playstation.net` + Update-CDN) mit NXDOMAIN;
- leitet alles andere an `UPSTREAM_DNS` weiter, damit die PS5 Internet behält;
- fällt bei WiFi-Ausfall auf einen Notfall-SoftAP `Ph5ve` (`192.168.4.1`) zurück.

Sie liefert **kein** HTTPS und keine Jailbreak-Seite: der ESP32 ist der DNS-Wächter; den Core auf PC/Handy liefert die Seite.

Bauen:

1. `cp Ph5veDns/config.example.h Ph5veDns/config.h` und `WIFI_SSID`, `WIFI_PASSWORD`, `HIJACK_IP`, `UPSTREAM_DNS` anpassen.
2. Arduino IDE (ESP32-Boardpaket) **oder** PlatformIO: `pio run -d platform/esp32 -t upload`.

Danach auf der PS5 den DNS auf die ESP32-IP setzen.

> **Ehrlicher Stand:** der Sketch ist enthalten, wurde aber in diesem Repository **nicht kompiliert oder auf Hardware getestet**.
