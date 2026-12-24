#!/usr/bin/env bash
# Instala/remove o bloqueio de atualizacoes, telemetria e anuncios da LG na TV.
#
# Duas formas de usar:
#   A) NA PROPRIA TV (webOS com Homebrew Channel + root/ssh, ex.: via ares/putty):
#        sh instalar-bloqueio-lg-tv.sh instalar lg-tv-hosts.txt
#        sh instalar-bloqueio-lg-tv.sh remover
#      (faz backup de /etc/hosts em /mnt/usr/ph5ve/hosts.backup uma vez)
#   B) NO ROUTER / PI-HOLE / ADGUARD: usa antes o ficheiro exportado pelo painel
#      Ph5ve (dnsmasq.conf / adguard-home.txt / lg-tv-hosts.txt), que nao
#      precisa de root na TV. E o metodo recomendado; o modo A e para quem
#      tem root na TV.
set -euo pipefail

HOSTS="${HOSTS_FILE:-/etc/hosts}"
BACKUP_DIR="${BACKUP_DIR:-/mnt/usr/ph5ve}"
BEGIN="# >>> ph5ve lg-tv block >>>"
END="# <<< ph5ve lg-tv block <<<"

usage() {
  echo "Uso: $0 instalar <lg-tv-hosts.txt> | remover" >&2
  exit 2
}

CMD="${1:-}"
case "$CMD" in
  instalar)
    LIST="${2:-}"
    [ -f "$LIST" ] || { echo "Erro: lista não encontrada: $LIST (exporta lg-tv-hosts.txt no painel do Ph5ve)" >&2; exit 1; }
    if ! touch "$HOSTS" 2>/dev/null; then
      echo "Erro: sem permissão para escrever $HOSTS (corre como root na TV)." >&2
      exit 1
    fi
    mkdir -p "$BACKUP_DIR" 2>/dev/null || true
    if [ ! -f "$BACKUP_DIR/hosts.backup" ]; then
      cp "$HOSTS" "$BACKUP_DIR/hosts.backup" || true
      echo "[*] Backup original em $BACKUP_DIR/hosts.backup"
    fi
    TMP="$(mktemp)"
    # Remove bloco anterior, se existir.
    awk -v b="$BEGIN" -v e="$END" '$0==b{skip=1;next} $0==e{skip=0;next} !skip{print}' "$HOSTS" > "$TMP"
    {
      echo ""
      echo "$BEGIN"
      grep -v '^#' "$LIST" | grep -v '^[[:space:]]*$'
      echo "$END"
    } >> "$TMP"
    cat "$TMP" > "$HOSTS"
    rm -f "$TMP"
    # Limpa cache DNS do webOS, se existir.
    if command -v luna-send >/dev/null 2>&1; then
      luna-send -n 1 -f luna://com.webos.service.connectionmanager/flushDNSCache '{}' 2>/dev/null || true
    fi
    echo "[+] Bloqueio LG aplicado em $HOSTS ($(grep -c '^0.0.0.0 ' "$HOSTS" || true) domínios)."
    ;;
  remover)
    [ -f "$HOSTS" ] || { echo "Erro: $HOSTS não existe" >&2; exit 1; }
    TMP="$(mktemp)"
    awk -v b="$BEGIN" -v e="$END" '$0==b{skip=1;next} $0==e{skip=0;next} !skip{print}' "$HOSTS" > "$TMP"
    cat "$TMP" > "$HOSTS"
    rm -f "$TMP"
    echo "[+] Bloco Ph5ve removido de $HOSTS."
    ;;
  *) usage ;;
esac
