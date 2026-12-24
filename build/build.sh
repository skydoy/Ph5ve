#!/usr/bin/env bash
# Ph5ve - script de build (Linux / macOS)
# -----------------------------------------------------------------------------
# 1. Copia o site HenKatio (../JB-Henkatio/V1.0) e o certificado TLS para
#    core/internal/webroot/assets (embutido no binário com go:embed).
# 2. Compila o core (Go) para os alvos pedidos.
#
# Uso:
#   ./build/build.sh                         # linux-amd64
#   ./build/build.sh all                     # todas as plataformas
#   VERSION=0.1.0 ./build/build.sh linux-amd64,linux-arm64,android-arm64
set -euo pipefail

VERSION="${VERSION:-0.1.0}"
TARGETS="${1:-linux-amd64}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TESTKIT="$(dirname "$ROOT")"
CORE="$ROOT/core"
JB_SRC="$TESTKIT/JB-Henkatio/V1.0"
ASSETS="$CORE/internal/webroot/assets"
JB_DEST="$ASSETS/jb"
TLS_DEST="$ASSETS/tls"
DIST="$ROOT/dist"

GO_BIN="${GO:-$(command -v go || true)}"
if [ -z "$GO_BIN" ] || [ ! -x "$GO_BIN" ]; then
  echo "Erro: Go não encontrado. Instala o Go (https://go.dev/dl/) ou define GO=/caminho/para/go" >&2
  exit 1
fi
echo "[*] Go: $GO_BIN"

# --- 1. Assets -------------------------------------------------------------
for f in index.html elfldr.elf cert.pem key.pem; do
  if [ ! -f "$JB_SRC/$f" ]; then
    echo "Erro: falta $JB_SRC/$f" >&2
    exit 1
  fi
done

rm -rf "$JB_DEST" "$TLS_DEST"
mkdir -p "$JB_DEST" "$TLS_DEST"

# Copia tudo excepto *.pem, *.zip, logs/ e ficheiros de desenvolvimento.
(cd "$JB_SRC" && tar -cf - \
    --exclude='*.pem' --exclude='*.zip' --exclude='logs' \
    --exclude='README.md' --exclude='serve.py' --exclude='install-service.ps1' \
    --exclude='run-forever.ps1' --exclude='start.ps1' \
    .) | (cd "$JB_DEST" && tar -xf -)
cp "$JB_SRC/cert.pem" "$TLS_DEST/cert.pem"
cp "$JB_SRC/key.pem" "$TLS_DEST/key.pem"

for f in index.html styles.css elfldr.elf src/main.js; do
  if [ ! -f "$JB_DEST/$f" ]; then
    echo "Erro: asset obrigatório em falta depois da cópia: $f" >&2
    exit 1
  fi
done
echo "[*] Assets copiados para $JB_DEST"

# --- 2. Build --------------------------------------------------------------
if [ "$TARGETS" = "all" ]; then
  TARGETS="windows-amd64,linux-amd64,linux-arm64,linux-arm,darwin-amd64,darwin-arm64,android-arm64,android-arm,android-amd64"
fi

build_one() {
  local name="$1" goos="$2" goarch="$3" out="$4"
  mkdir -p "$(dirname "$out")"
  echo "[*] A compilar $name -> $out"
  (cd "$CORE" && CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
    "$GO_BIN" build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$out" .)
}

mkdir -p "$DIST"
IFS=',' read -ra LIST <<< "$TARGETS"
for name in "${LIST[@]}"; do
  case "$name" in
    windows-amd64) build_one "$name" windows amd64 "$DIST/windows-amd64/ph5ve.exe" ;;
    linux-amd64)   build_one "$name" linux   amd64 "$DIST/linux-amd64/ph5ve" ;;
    linux-arm64)   build_one "$name" linux   arm64 "$DIST/linux-arm64/ph5ve" ;;
    linux-arm)     build_one "$name" linux   arm   "$DIST/linux-arm/ph5ve" ;;
    darwin-amd64)  build_one "$name" darwin  amd64 "$DIST/darwin-amd64/ph5ve" ;;
    darwin-arm64)  build_one "$name" darwin  arm64 "$DIST/darwin-arm64/ph5ve" ;;
    android-arm64) build_one "$name" linux   arm64 "$ROOT/platform/android/app/src/main/jniLibs/arm64-v8a/libph5ve.so" ;;
    android-arm)   build_one "$name" linux   arm   "$ROOT/platform/android/app/src/main/jniLibs/armeabi-v7a/libph5ve.so" ;;
    android-amd64) build_one "$name" linux   amd64 "$ROOT/platform/android/app/src/main/jniLibs/x86_64/libph5ve.so" ;;
    *) echo "Erro: alvo desconhecido: $name" >&2; exit 1 ;;
  esac
done

if [ -d "$ROOT/platform/linux" ]; then
  mkdir -p "$DIST/linux-amd64"
  cp -r "$ROOT/platform/linux/." "$DIST/linux-amd64/" 2>/dev/null || true
fi
if [ -d "$DIST/windows-amd64" ] && [ -d "$ROOT/platform/windows" ]; then
  cp -r "$ROOT/platform/windows/." "$DIST/windows-amd64/" 2>/dev/null || true
fi

echo "[+] Build concluído (versão $VERSION)."
