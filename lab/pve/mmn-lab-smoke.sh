#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Smoke test of the running lab VM, from the Proxmox host (management NIC).
# Usage: mmn-lab-smoke.sh [--expect VERSION] [--timeout SECONDS]
# Checks: console MMN-BOOT-OK, GET /healthz == ok, /api/status JSON (version),
# SSH banner (if keys were injected), router configured by the driver (if a router is configured).
# Writes $LAB_DIR/vm/$LAB_VMID/smoke.json. Exit 0 = all required checks passed.
set -uo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
EXPECT=""; TIMEOUT="${LAB_BOOT_TIMEOUT:-900}"
while [ $# -gt 0 ]; do case "$1" in --expect) EXPECT="$2"; shift ;; --timeout) TIMEOUT="$2"; shift ;; esac; shift; done
VMDIR="$LAB_DIR/vm/$LAB_VMID"; CON="$VMDIR/console.log"; URL="http://$LAB_MGMT_VM_IP"
log() { echo "[mmn-lab-smoke] $*"; }
declare -A R; FAIL=0
check() { R[$1]=$2; [ "$2" = ok ] && log "PASS $1" || { log "FAIL $1: $2"; [ "${3:-req}" = req ] && FAIL=1; }; }
T0=$SECONDS
until curl -fsS -m 5 "$URL/healthz" 2>/dev/null | grep -qx ok; do
  [ $((SECONDS - T0)) -lt "$TIMEOUT" ] || break; sleep 10
done
log "boot wait $((SECONDS - T0))s"
[ "$(curl -fsS -m 5 "$URL/healthz" 2>/dev/null | tr -d '[:space:]')" = ok ] && check healthz ok || check healthz "no answer after ${TIMEOUT}s"
ST=$(curl -fsS -m 10 "$URL/api/status" 2>/dev/null)
if V=$(printf '%s' "$ST" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d["version"])' 2>/dev/null); then
  check status_json ok
  if [ -n "$EXPECT" ]; then [ "$V" = "$EXPECT" ] || [ "$V" = "v$EXPECT" ] && check version ok || check version "got $V, want $EXPECT"; fi
else check status_json "not JSON"; fi
grep -q 'MMN-BOOT-OK' "$CON" 2>/dev/null && check boot_marker ok || check boot_marker "no MMN-BOOT-OK on console" opt
if [ -s "${LAB_SSH_KEYS_FILE:-/nonexistent}" ]; then
  python3 -c 'import socket,sys; s=socket.create_connection((sys.argv[1],22),5); s.settimeout(10); sys.exit(0 if s.recv(8).startswith(b"SSH-") else 1)' "$LAB_MGMT_VM_IP" 2>/dev/null \
    && check ssh ok || check ssh "no SSH banner" opt
fi
if [ -f "${LAB_ROUTER_ENV:-/nonexistent}" ]; then
  # mmn-agent 0.0.2 checks the router only when the panel asks: log in and press "check router", as a person would
  PH=$(LAB_MGMT_VM_IP="$LAB_MGMT_VM_IP" "$(dirname "$0")/mmn-lab-panel.py" recheck 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin).get("phase") or "")' 2>/dev/null)
  [ "$PH" = configured ] && check router ok || check router "phase=${PH:-unknown}" "${LAB_ROUTER_REQUIRED:-opt}"
fi
printf '%s' "$ST" > "$VMDIR/status.json" 2>/dev/null
{ echo "{\"time\":\"$(date -u +%FT%TZ)\",\"expect\":\"$EXPECT\",\"passed\":$([ $FAIL = 0 ] && echo true || echo false),\"checks\":{"
  first=1; for k in "${!R[@]}"; do [ $first = 1 ] || echo ","; first=0; printf '"%s":"%s"' "$k" "${R[$k]//\"/}"; done; echo "}}"; } > "$VMDIR/smoke.json"
exit $FAIL
