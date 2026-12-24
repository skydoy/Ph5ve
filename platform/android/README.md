# Ph5ve for Android

**EN** · [PT](#pt) · [DE](#de)

## EN

Android app wrapper for the Ph5ve core. The Go core is packaged as `libph5ve.so` per ABI in `app/src/main/jniLibs/` and started as a foreground service (`CoreService`); `MainActivity` shows the phone IP, a mode switch (offline / firewall), and buttons to start, stop and open the panel at `http://127.0.0.1:8080/`.

1. Build the core binaries (from the repo root): `./build/build.sh android-arm64,android-arm,android-amd64` (or `.\build\build.ps1 -Targets android-arm64,android-arm,android-amd64`). This writes `app/src/main/jniLibs/<abi>/libph5ve.so`.
2. Open `platform/android` in Android Studio (AGP 8.5, SDK 34, JDK 17) and run **Build → Build APK(s)**, or `./gradlew assembleDebug`.

Modes:

- **With root** (`su` available): the service runs the core with `-dns-port 53 -https-port 443 -http-port 80`. On the PS5 set **DNS = phone IP** (hotspot) and open **Settings → User's Guide**.
- **Without root**: the core runs on high ports (`-dns-port 5353 -https-port 8443 -http-port 0`). Open `https://PHONE_IP:8443/` in the PS5 browser (accept the certificate warning). For update blocking use the panel exports on the router.

Status: core builds for all Android ABIs; **the APK itself has not been built in this repository** (no Android SDK on the build machine). Logs go to the app's `files/core.log`.

## PT

App Android que embrulha o core Ph5ve. O core Go é empacotado como `libph5ve.so` por ABI em `app/src/main/jniLibs/` e arrancado como serviço em primeiro plano (`CoreService`); a `MainActivity` mostra o IP do telemóvel, o seletor de modo (offline / firewall) e botões para iniciar, parar e abrir o painel em `http://127.0.0.1:8080/`.

1. Compila o core (na raiz do repo): `./build/build.sh android-arm64,android-arm,android-amd64` (ou `.\build\build.ps1 -Targets android-arm64,android-arm,android-amd64`). Isto escreve `app/src/main/jniLibs/<abi>/libph5ve.so`.
2. Abre `platform/android` no Android Studio (AGP 8.5, SDK 34, JDK 17) e usa **Build → Build APK(s)**, ou `./gradlew assembleDebug`.

Modos:

- **Com root** (`su` disponível): o serviço corre o core com `-dns-port 53 -https-port 443 -http-port 80`. Na PS5 põe **DNS = IP do telemóvel** (hotspot) e abre **Definições → Guia do Utilizador**.
- **Sem root**: o core corre em portas altas (`-dns-port 5353 -https-port 8443 -http-port 0`). Abre `https://IP_DO_TELEMOVEL:8443/` no browser da PS5 (aceita o aviso de certificado). Para bloquear atualizações usa os exports do painel no router.

Estado: o core compila para todas as ABIs Android; **o APK ainda não foi compilado neste repositório** (sem Android SDK na máquina de build). Os logs ficam em `files/core.log` da app.

## DE

Android-App als Hülle für den Ph5ve-Core. Der Go-Core wird pro ABI als `libph5ve.so` in `app/src/main/jniLibs/` verpackt und als Foreground-Service (`CoreService`) gestartet; `MainActivity` zeigt die Handy-IP, den Modusschalter (offline / firewall) und Buttons zum Starten, Stoppen und Öffnen des Panels unter `http://127.0.0.1:8080/`.

1. Core-Binaries bauen (im Repo-Root): `./build/build.sh android-arm64,android-arm,android-amd64` (oder `.\build\build.ps1 -Targets android-arm64,android-arm,android-amd64`). Das schreibt `app/src/main/jniLibs/<abi>/libph5ve.so`.
2. `platform/android` in Android Studio öffnen (AGP 8.5, SDK 34, JDK 17) und **Build → Build APK(s)** ausführen, oder `./gradlew assembleDebug`.

Modi:

- **Mit Root** (`su` vorhanden): der Service startet den Core mit `-dns-port 53 -https-port 443 -http-port 80`. Auf der PS5 **DNS = Handy-IP** setzen (Hotspot) und **Einstellungen → Benutzerhandbuch** öffnen.
- **Ohne Root**: der Core läuft auf hohen Ports (`-dns-port 5353 -https-port 8443 -http-port 0`). Im PS5-Browser `https://HANDY_IP:8443/` öffnen (Zertifikatswarnung akzeptieren). Für Update-Blocking die Panel-Exporte am Router nutzen.

Status: der Core baut für alle Android-ABIs; **die APK selbst wurde in diesem Repository nicht gebaut** (kein Android SDK auf dem Build-Rechner). Logs liegen in `files/core.log` der App.
