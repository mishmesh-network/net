#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# One-time (idempotent) setup of a MishMesh lab on a Proxmox VE host.
# Usage: mmn-lab-host-setup.sh            (reads /etc/mmn-lab/lab.env)
# Creates: two bridges (test LAN without host IP, host-only management), the arm64
# VM with an empty disk, console logger, panel/SSH forwards on LAB_PUBLISH_IP,
# and the update + health timers. Never touches vmbr0 or other VMs.
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
HERE="$(cd "$(dirname "$0")" && pwd)"
log() { echo "[mmn-lab-setup] $*"; }
for p in socat xz-utils python3 pve-edk2-firmware-aarch64; do dpkg -s "$p" >/dev/null 2>&1 || NEED="${NEED:-} $p"; done
[ -z "${NEED:-}" ] || { log "installing$NEED"; DEBIAN_FRONTEND=noninteractive apt-get install -y -qq $NEED; }
IF=/etc/network/interfaces
if ! grep -q "^auto $LAB_BR_TEST\$" $IF || ! grep -q "^auto $LAB_BR_MGMT\$" $IF; then
  cp $IF "$IF.mmn-lab.$(date +%Y%m%d%H%M%S)"
  grep -q "^auto $LAB_BR_TEST\$" $IF || cat >> $IF <<EOF

# MishMesh lab: test LAN (stock router LAN port + lab VM). No host IP on purpose:
# the router's DHCP and 192.168.x.1 must never reach the production LAN.
auto $LAB_BR_TEST
iface $LAB_BR_TEST inet manual
	bridge-ports ${LAB_TEST_NIC:-none}
	bridge-stp off
	bridge-fd 0
EOF
  grep -q "^auto $LAB_BR_MGMT\$" $IF || cat >> $IF <<EOF

# MishMesh lab: host-only management of the lab VM (panel, SSH, smoke tests)
auto $LAB_BR_MGMT
iface $LAB_BR_MGMT inet static
	address $LAB_MGMT_HOST_IP/24
	bridge-ports none
	bridge-stp off
	bridge-fd 0
EOF
  ifquery -a >/dev/null; ifreload -a; log "bridges $LAB_BR_TEST $LAB_BR_MGMT up"
fi
if ! qm status "$LAB_VMID" >/dev/null 2>&1; then
  log "creating VM $LAB_VMID ($LAB_VMNAME)"
  qm create "$LAB_VMID" --name "$LAB_VMNAME" --arch aarch64 --machine virt --bios ovmf --cpu max \
    --cores "${LAB_VM_CORES:-2}" --cpuunits "${LAB_VM_CPUUNITS:-50}" --memory "${LAB_VM_MEM:-1536}" --onboot 1 --tags mmn-lab \
    --description "MishMesh OS lab VM (virtual Raspberry Pi). Managed by lab/pve in mishmesh-network/net; disk is rewritten on every release." \
    --net0 "virtio=$LAB_TEST_MAC,bridge=$LAB_BR_TEST" --net1 "virtio=$LAB_MGMT_MAC,bridge=$LAB_BR_MGMT" \
    --serial0 socket --vga serial0 --virtio0 "$LAB_STORAGE:${LAB_DISK_GB:-8}" --boot order=virtio0
fi
U=/etc/systemd/system
cat > $U/mmn-lab-console.service <<EOF
[Unit]
Description=MishMesh lab: serial console of VM $LAB_VMID to $LAB_DIR/vm/$LAB_VMID/console.log
[Service]
ExecStart=/usr/bin/socat -u UNIX-CONNECT:/var/run/qemu-server/$LAB_VMID.serial0 OPEN:$LAB_DIR/vm/$LAB_VMID/console.log,creat,append
Restart=always
RestartSec=3
[Install]
WantedBy=multi-user.target
EOF
for f in "panel ${LAB_PANEL_PORT}:80" "ssh ${LAB_SSH_PORT}:22"; do set -- $f; lp=${2%%:*}; rp=${2##*:}
cat > $U/mmn-lab-fwd-$1.service <<EOF
[Unit]
Description=MishMesh lab: $LAB_PUBLISH_IP:$lp -> lab VM $LAB_MGMT_VM_IP:$rp ($1)
After=network-online.target
[Service]
ExecStart=/usr/bin/socat TCP-LISTEN:$lp,bind=$LAB_PUBLISH_IP,fork,reuseaddr TCP:$LAB_MGMT_VM_IP:$rp,connect-timeout=5
Restart=always
RestartSec=5
[Install]
WantedBy=multi-user.target
EOF
done
cat > $U/mmn-lab-update.service <<EOF
[Unit]
Description=MishMesh lab: deploy the newest MishMesh OS release to VM $LAB_VMID
After=network-online.target
[Service]
Type=oneshot
ExecStart=$HERE/mmn-lab-update.sh
TimeoutStartSec=3h
EOF
cat > $U/mmn-lab-update.timer <<EOF
[Unit]
Description=MishMesh lab: check for a new MishMesh OS release every hour
[Timer]
OnBootSec=10min
OnCalendar=hourly
RandomizedDelaySec=10min
Persistent=true
[Install]
WantedBy=timers.target
EOF
cat > $U/mmn-lab-health.service <<EOF
[Unit]
Description=MishMesh lab: keep VM $LAB_VMID running and record a smoke test (skipped during an update or before the first deploy)
[Service]
Type=oneshot
ExecStart=/bin/sh -c 'flock -n /run/mmn-lab-update.lock true || exit 0; [ -d $LAB_DIR/vm/$LAB_VMID/current ] || exit 0; qm status $LAB_VMID | grep -q running || qm start $LAB_VMID; $HERE/mmn-lab-smoke.sh --timeout 60'
EOF
cat > $U/mmn-lab-health.timer <<EOF
[Unit]
Description=MishMesh lab: health check every 15 minutes
[Timer]
OnBootSec=20min
OnUnitActiveSec=15min
[Install]
WantedBy=timers.target
EOF
mkdir -p "$LAB_DIR/vm/$LAB_VMID"; systemctl daemon-reload
TIMER=mmn-lab-update.timer; [ -n "${LAB_CI_CTID:-}" ] && TIMER=""  # with a GitHub runner (mmn-lab-runner.sh) GitHub starts updates
systemctl enable --now mmn-lab-console.service mmn-lab-fwd-panel.service mmn-lab-fwd-ssh.service $TIMER mmn-lab-health.timer
log "OK. First deploy: $HERE/mmn-lab-update.sh --force"
