#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# T0 unit tests (agent Go tests, drivers and provisioning pytest) for the deployed tag,
# in an unprivileged Debian LXC on the Proxmox host. No kernel modules, no tokens.
# Usage: mmn-lab-t0.sh setup        create the container (once)
#        mmn-lab-t0.sh run vX.Y.Z   run the tests; exit 0 = all passed; log in $LAB_DIR/t0/<tag>.log
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
CT="${LAB_T0_CTID:?set LAB_T0_CTID in lab.env}"; log() { echo "[mmn-lab-t0] $*"; }
case "${1:-}" in
setup)
  pct status "$CT" >/dev/null 2>&1 && { log "CT $CT exists"; exit 0; }
  T=$(pveam available --section system | awk '/debian-13-standard_.*_amd64/ {print $2}' | sort -V | tail -1)
  pveam list local | grep -q "$T" || pveam download local "$T"
  pct create "$CT" "local:vztmpl/$T" --hostname "${LAB_T0_NAME:-mmn-lab-t0}" --unprivileged 1 --cores 2 --memory 1024 --swap 512 \
    --rootfs "$LAB_STORAGE:8" --net0 "name=eth0,bridge=${LAB_T0_BRIDGE:-vmbr0},ip=dhcp" --onboot 0 --tags mmn-lab --features nesting=1
  pct start "$CT"; sleep 10
  pct exec "$CT" -- bash -c 'apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq git golang-go python3-venv python3-pip >/dev/null && python3 -m venv /opt/venv'
  pct stop "$CT"; log "CT $CT ready" ;;
run)
  TAG="${2:?tag}"; mkdir -p "$LAB_DIR/t0"; OUT="$LAB_DIR/t0/$TAG.log"
  pct status "$CT" | grep -q running || pct start "$CT"
  rc=0
  # pct exec passes no HOME when run from a systemd unit (mmn-lab-ci.service); go test then has no build cache
  pct exec "$CT" -- env HOME=/root bash -c "set -e; rm -rf /root/net; git clone -q --depth 1 -b '$TAG' https://github.com/${LAB_REPO}.git /root/net; cd /root/net
    echo '== agent: go test'; (cd agent && go test ./...)
    echo '== drivers: pytest'; /opt/venv/bin/pip install -q -e 'drivers[dev]' && (cd drivers && /opt/venv/bin/pytest -q)
    echo '== provisioning: pytest'; /opt/venv/bin/pip install -q pytest && /opt/venv/bin/python -m pytest -q provisioning/tests" > "$OUT" 2>&1 || rc=$?
  pct stop "$CT" >/dev/null 2>&1 || true
  tail -n 5 "$OUT"; log "$TAG: $([ $rc = 0 ] && echo PASS || echo "FAIL (rc=$rc), see $OUT")"; exit $rc ;;
*) sed -n '3,6p' "$0"; exit 2 ;;
esac
