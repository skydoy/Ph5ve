#!/usr/bin/env bash
# ph5ve-gateway.sh - force all PS5 traffic through the Ph5ve hive using Linux nftables.
# Only for consoles you own. Test in a lab before trusting it on your network.
set -euo pipefail

PROG="$(basename "$0")"
NFT_TABLE="inet ph5ve"

PROXY_PORT=8088
DNS_PORT=53
ADMIN_PORT=8080
POLICY="closed"
PS5=""
WAN=""

die() { printf 'error: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<EOF
Usage:
  sudo ./$PROG setup [--ps5 <IPv4>] [--wan <iface>] [--proxy-port 8088]
                     [--dns-port 53] [--admin-port 8080] [--policy closed|open]
  sudo ./$PROG teardown
  sudo ./$PROG status

setup     Create nftables table '$NFT_TABLE' and enable net.ipv4.ip_forward.
          --ps5 <IPv4>     match only traffic from this console IP
                           (omit = match ALL forwarded/input traffic on this machine)
          --wan <iface>    internet interface for masquerading (default: default-route iface)
          --proxy-port N   Hive Proxy port (default 8088)
          --dns-port N     Ph5ve DNS port (default 53)
          --admin-port N   panel / OpenNP port, used only in the printed hints (default 8080)
          --policy closed  closed hive: the PS5 cannot forward anywhere; only DNS, the Hive
                           Proxy and the panel on this machine stay reachable (default)
          --policy open    the PS5 keeps internet (filtered by the Ph5ve blocklists); forwarded
                           PS5 traffic is masqueraded on the WAN interface
teardown  Delete table '$NFT_TABLE'. net.ipv4.ip_forward is left as it is.
status    Show table '$NFT_TABLE' (if loaded), net.ipv4.ip_forward and hints.

Linux with nftables only (not Windows / macOS / Termux). Run with sudo.
EOF
}

valid_ipv4() {
  local ip="$1" octet
  [[ "$ip" =~ ^((25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])$ ]] || return 1
  IFS='.' read -r -a octet <<< "$ip"
  for octet in "${octet[@]}"; do
    (( 10#$octet <= 255 )) || return 1
  done
}

valid_port() {
  [[ "$1" =~ ^[0-9]{1,5}$ ]] && (( 10#$1 >= 1 && 10#$1 <= 65535 ))
}

valid_iface() {
  [[ "$1" =~ ^[A-Za-z0-9._:@-]{1,64}$ ]] && [ "$1" != "." ] && [ "$1" != ".." ]
}

# Default-route interface, e.g. "eth0". Empty when 'ip' is missing or no default route.
detect_iface() {
  ip -4 route show default 2>/dev/null | awk '{for (i = 1; i < NF; i++) if ($i == "dev") {print $(i + 1); exit}}'
}

hive_ip() {
  hostname -I 2>/dev/null | awk '{print $1}' || true
}

parse_setup() {
  while [ $# -gt 0 ]; do
    case "$1" in
      --ps5=*) PS5="${1#*=}"; shift ;;
      --wan=*) WAN="${1#*=}"; shift ;;
      --policy=*) POLICY="${1#*=}"; shift ;;
      --proxy-port=*) PROXY_PORT="${1#*=}"; shift ;;
      --dns-port=*) DNS_PORT="${1#*=}"; shift ;;
      --admin-port=*) ADMIN_PORT="${1#*=}"; shift ;;
      --ps5|--wan|--policy|--proxy-port|--dns-port|--admin-port)
        [ $# -ge 2 ] || die "$1 needs a value"
        case "$1" in
          --ps5) PS5="$2" ;;
          --wan) WAN="$2" ;;
          --policy) POLICY="$2" ;;
          --proxy-port) PROXY_PORT="$2" ;;
          --dns-port) DNS_PORT="$2" ;;
          --admin-port) ADMIN_PORT="$2" ;;
        esac
        shift 2 ;;
      -h|--help) usage; exit 0 ;;
      *) die "unknown option for setup: $1 (try: ./$PROG --help)" ;;
    esac
  done
}

cmd_setup() {
  parse_setup "$@"
  [ "$(id -u)" -eq 0 ] || die "setup needs root: sudo ./$PROG setup ..."
  [ -z "$PS5" ] || valid_ipv4 "$PS5" || die "--ps5 must be an IPv4 address, got: $PS5"
  valid_port "$DNS_PORT" || die "--dns-port must be a port number (1-65535), got: $DNS_PORT"
  valid_port "$PROXY_PORT" || die "--proxy-port must be a port number (1-65535), got: $PROXY_PORT"
  valid_port "$ADMIN_PORT" || die "--admin-port must be a port number (1-65535), got: $ADMIN_PORT"
  case "$POLICY" in closed|open) ;; *) die "--policy must be 'closed' or 'open', got: $POLICY" ;; esac

  if [ -z "$WAN" ]; then
    WAN="$(detect_iface || true)"
  else
    valid_iface "$WAN" || die "--wan is not a valid interface name: $WAN"
  fi
  if [ -n "$WAN" ] && [ ! -d "/sys/class/net/$WAN" ]; then
    printf 'warning: interface %s does not exist right now; masquerade will not match until it does.\n' "$WAN" >&2
  fi
  if [ -z "$WAN" ]; then
    if [ "$POLICY" = "open" ]; then
      die "--policy open needs masquerade: pass --wan <iface> (could not detect a default route)"
    fi
    printf 'warning: no WAN interface given or detected; masquerade is skipped (the Hive Proxy still works for local destinations).\n' >&2
  fi

  # Match only the PS5 when given, otherwise every packet that gets routed / hits this host.
  local src=""
  [ -z "$PS5" ] || src="ip saddr $PS5 "

  local pre_filter_rules="${src}udp dport 443 drop comment \"ph5ve drop QUIC\"
        ${src}tcp dport 853 drop comment \"ph5ve drop DoT\""

  local pre_nat_rules="${src}udp dport 53 redirect to :$DNS_PORT comment \"ph5ve DNS udp\"
        ${src}tcp dport 53 redirect to :$DNS_PORT comment \"ph5ve DNS tcp\"
        ${src}tcp dport { 80, 443 } redirect to :$PROXY_PORT comment \"ph5ve Hive Proxy\""

  local forward_rules post_chain=""
  if [ "$POLICY" = "open" ]; then
    if [ -n "$PS5" ]; then
      forward_rules="${src}accept comment \"ph5ve forward PS5\"
        ct state established,related accept comment \"ph5ve established\""
    else
      forward_rules="ct state established,related accept comment \"ph5ve established\""
    fi
  else
    if [ -n "$PS5" ]; then
      forward_rules="${src}drop comment \"ph5ve closed hive no forward for PS5\"
        ct state established,related accept comment \"ph5ve established\""
    else
      forward_rules="drop comment \"ph5ve closed hive no forwarding\"
        ct state established,related accept comment \"ph5ve established\""
    fi
  fi
  if [ -n "$WAN" ]; then
    post_chain="
    chain postrouting {
        type nat hook postrouting priority srcnat; policy accept;
        oifname \"$WAN\" masquerade comment \"ph5ve masquerade\"
    }"
  fi

  sysctl -w net.ipv4.ip_forward=1 >/dev/null || die "could not enable net.ipv4.ip_forward"
  if ! nft -f - <<EOF
table inet ph5ve
delete table inet ph5ve

table inet ph5ve {
    chain pre_filter {
        type filter hook prerouting priority raw; policy accept;
        $pre_filter_rules
    }
    chain pre_nat {
        type nat hook prerouting priority dstnat; policy accept;
        $pre_nat_rules
    }
    chain forward {
        type filter hook forward priority filter; policy accept;
        $forward_rules
    }$post_chain
}
EOF
  then
    die "nftables rejected the ruleset; nothing was applied by nft (net.ipv4.ip_forward may have been switched to 1)"
  fi

  local ip policy_text masq_text
  ip="$(hive_ip)"
  if [ "$POLICY" = "open" ]; then
    policy_text="OPEN - PS5 keeps internet (filtered by Ph5ve blocklists), forwarded traffic is masqueraded on $WAN"
  else
    policy_text="CLOSED - no forwarding for the matched traffic; only DNS / Hive Proxy / panel on this machine"
  fi
  if [ -n "$WAN" ]; then
    masq_text="hive-originated traffic leaving $WAN is masqueraded"
  else
    masq_text="skipped (no WAN interface)"
  fi

  cat <<EOF
ph5ve gateway is UP (nftables table inet ph5ve).

  Console match  : ${PS5:-ALL forwarded/input traffic (no --ps5 given)}
  Policy         : $policy_text
  DNS            : UDP/TCP 53 -> this machine :$DNS_PORT
  HTTP / HTTPS   : TCP 80,443 -> Hive Proxy on this machine :$PROXY_PORT
  QUIC (UDP 443) : dropped, so the console falls back to TCP/TLS through the Hive Proxy (SNI only, no decryption)
  DoT (TCP 853)  : dropped
  Masquerade     : $masq_text
  IPv4 forwarding: net.ipv4.ip_forward = $(cat /proc/sys/net/ipv4/ip_forward)
  Panel / OpenNP : http://${ip:-<hive-ip>}:$ADMIN_PORT/  and  http://${ip:-<hive-ip>}:$ADMIN_PORT/np/

On the PS5:
  1. Settings > Network > Set Up Internet Connection > your network > Advanced Settings:
     IP Address = Manual, an address in the same LAN, Default Gateway = ${ip:-<hive-ip>},
     Primary DNS = ${ip:-<hive-ip>}, Secondary DNS = empty.
     (The gateway also DNATs DNS, so Primary DNS = hive IP is enough on its own; the
      Default Gateway = hive IP is what forces the rest of the traffic through this machine.)
  2. Settings > Network > Advanced Settings > Proxy Server can stay EMPTY: the gateway
     redirects TCP 80/443 from the console to the Hive Proxy anyway.
  3. Start Ph5ve on this machine, e.g. ph5ve -mode firewall -proxy-mode closed (closed
     hive) or -proxy-mode open (internet filtered by Ph5ve), and open the panel above on
     another device to watch the logs.
EOF
  if [ -z "$PS5" ]; then
    cat <<EOF

  WARNING: no --ps5 was given, so the rules match ALL forwarded and input traffic on this
  machine, not only your console. Re-run with --ps5 <IPv4> to limit them to the PS5.
EOF
  fi
  cat <<EOF

  SAFETY: only for your own console. Test in a lab / on an isolated network first.
  Undo with: sudo ./$PROG teardown     Inspect with: sudo ./$PROG status
EOF
}

cmd_teardown() {
  [ "$(id -u)" -eq 0 ] || die "teardown needs root: sudo ./$PROG teardown"
  if nft list table inet ph5ve >/dev/null 2>&1; then
    nft delete table inet ph5ve || die "could not delete table inet ph5ve"
    echo "Removed nftables table inet ph5ve."
  else
    echo "Table inet ph5ve is not loaded; nothing to delete."
  fi
  local fwd
  fwd="$(cat /proc/sys/net/ipv4/ip_forward 2>/dev/null || echo '?')"
  echo "net.ipv4.ip_forward is still $fwd (left as it is)."
  echo "If nothing else on this machine needs routing, turn it off yourself: sudo sysctl -w net.ipv4.ip_forward=0"
}

cmd_status() {
  if nft list table inet ph5ve 2>/dev/null; then
    echo "table inet ph5ve: loaded"
  elif [ "$(id -u)" -ne 0 ]; then
    echo "Cannot read table inet ph5ve without root (run: sudo ./$PROG status)."
  else
    echo "Table inet ph5ve is NOT loaded. Apply it with: sudo ./$PROG setup ..."
  fi
  local fwd wan ip
  fwd="$(cat /proc/sys/net/ipv4/ip_forward 2>/dev/null || echo '?')"
  wan="$(detect_iface || true)"
  ip="$(hive_ip)"
  echo
  echo "net.ipv4.ip_forward      = $fwd"
  echo "default-route interface  = ${wan:-unknown}"
  echo "this machine's IPv4      = ${ip:-unknown}"
  echo
  echo "Hints: the gateway only forces traffic that is routed through / sent to this machine."
  echo "       On the PS5 set Default Gateway = ${ip:-<hive-ip>} and DNS = ${ip:-<hive-ip>}."
  echo "       Panel: http://${ip:-<hive-ip>}:8080/   OpenNP: http://${ip:-<hive-ip>}:8080/np/"
  echo "       Teardown: sudo ./$PROG teardown"
}

[ $# -ge 1 ] || { usage; exit 2; }
CMD="$1"
shift
case "$CMD" in
  -h|--help|help) usage; exit 0 ;;
esac
command -v nft >/dev/null 2>&1 || die "'nft' not found. This script needs Linux with nftables (not Windows, macOS or Termux). Install it, e.g.: sudo apt install nftables (Debian/Ubuntu) or sudo dnf install nftables (Fedora)."
case "$CMD" in
  setup) cmd_setup "$@" ;;
  teardown) cmd_teardown ;;
  status) cmd_status ;;
  *) usage >&2; die "unknown command: $CMD" ;;
esac
