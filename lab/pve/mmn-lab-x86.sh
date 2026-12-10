#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# x86 MishMesh Box VM on the Proxmox lab host (board x86-amd64), with two ways to reach other MishMesh nodes:
#   - without internet: a shared lab segment ($LAB_BR_MESH, no host IP). Yggdrasil finds the other
#     nodes on it by multicast (link-local IPv6), no router, DNS or internet needed. Optionally the
#     segment is stretched to another lab host over the local network (VXLAN, LAB_MESH_VXLAN_REMOTE).
#   - over the internet: the uplink NIC on $LAB_X86_UPLINK_BR (DHCP), filtered by the host to the
#     internet only, plus Yggdrasil static peers (LAB_YGG_PEERS) or ZeroTier from provisioning.
# The agent does not configure Yggdrasil yet, so these settings are TEST-ONLY files added to the
# disk copy (marked "MishMesh lab"). The released image stays unchanged.
# Usage: mmn-lab-x86.sh setup          bridge for the mesh segment, uplink filter (idempotent)
#        mmn-lab-x86.sh deploy IMAGE   (re)create the VM disk from an x86-amd64 image (.img or .img.xz)
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
HERE="$(cd "$(dirname "$0")" && pwd)"
VMID="${LAB_X86_VMID:?set LAB_X86_VMID in lab.env}"; NAME="${LAB_X86_NAME:-mm-x86-$(hostname -s | tr -dc 0-9)}"
BR_MESH="${LAB_BR_MESH:-vmbr12}"; UPLINK="${LAB_X86_UPLINK_BR:-vmbr0}"
GW="$(ip route show default | awk '{print $3; exit}')"; IF=/etc/network/interfaces
log() { echo "[mmn-lab-x86] $*"; }
case "${1:-}" in
setup)
  if ! grep -q "^auto $BR_MESH\$" $IF; then
    PORTS=none; [ -n "${LAB_MESH_VXLAN_REMOTE:-}" ] && PORTS=vxmmn
    cp $IF "$IF.mmn-lab.$(date +%Y%m%d%H%M%S)"
    cat >> $IF <<EOF

# MishMesh lab: shared mesh segment of the MishMesh VMs (no host IP, no internet). Nodes find each other here
# with Yggdrasil multicast. ${LAB_MESH_VXLAN_REMOTE:+Stretched to $LAB_MESH_VXLAN_REMOTE over VXLAN $LAB_MESH_VXLAN_ID.}
auto $BR_MESH
iface $BR_MESH inet manual
	bridge-ports $PORTS
	bridge-stp off
	bridge-fd 0
	mtu 1450
EOF
    if [ -n "${LAB_MESH_VXLAN_REMOTE:-}" ]; then
      cat >> $IF <<EOF

auto vxmmn
iface vxmmn inet manual
	vxlan-id ${LAB_MESH_VXLAN_ID:-4212}
	vxlan-remoteip $LAB_MESH_VXLAN_REMOTE
	vxlan-port 4789
	mtu 1450
EOF
    fi
    ifquery -a >/dev/null; ifreload -a; log "bridge $BR_MESH up"
  fi
  # The uplink of the x86 VM talks to the internet only: not to this host, the LAN or ZeroTier, either way.
  cat > /etc/mmn-lab/x86-uplink-$VMID.nft <<EOF
table bridge mm_lab_x86_$VMID
delete table bridge mm_lab_x86_$VMID
table bridge mm_lab_x86_$VMID {
  set private4 { type ipv4_addr; flags interval; elements = { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 100.64.0.0/10, 169.254.0.0/16 } }
  chain x86_forward {
    type filter hook forward priority 0; policy accept;
    iifname "tap${VMID}i0" ip daddr $GW udp dport { 53, 67 } accept
    iifname "tap${VMID}i0" ip daddr $GW tcp dport 53 accept
    iifname "tap${VMID}i0" ip daddr @private4 drop
    oifname "tap${VMID}i0" ip saddr $GW accept
    oifname "tap${VMID}i0" ip saddr @private4 drop
  }
  chain x86_input {
    type filter hook input priority 0; policy accept;
    iifname "tap${VMID}i0" ip daddr @private4 drop
  }
}
EOF
  cat > /etc/systemd/system/mmn-lab-x86-fw-$VMID.service <<EOF
[Unit]
Description=MishMesh lab: x86 VM $VMID uplink reaches the internet only
Before=pve-guests.service
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/sbin/nft -f /etc/mmn-lab/x86-uplink-$VMID.nft
[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload; systemctl enable mmn-lab-x86-fw-$VMID.service >/dev/null 2>&1; systemctl restart mmn-lab-x86-fw-$VMID.service
  log "uplink filter on tap${VMID}i0 (gateway $GW for DNS/DHCP only)" ;;
deploy)
  SRC="${2:?image}"; D="$LAB_DIR/vm/$VMID"; mkdir -p "$D"; IMG="$D/disk.raw"
  case "$SRC" in *.xz) xz -dc "$SRC" > "$IMG" ;; *) cp --reflink=auto "$SRC" "$IMG" ;; esac
  truncate -s "${LAB_X86_DISK_GB:-8}G" "$IMG"; sfdisk -q --relocate gpt-bak-std "$IMG"
  echo ", +" | sfdisk -q -N 1 --no-reread "$IMG"  # root is p1 and last on x86-amd64
  set -a
  # shellcheck source=/dev/null
  [ -f "${LAB_ROUTER_ENV:-/nonexistent}" ] && [ "${LAB_X86_ROUTER:-0}" = 1 ] && . "$LAB_ROUTER_ENV"
  set +a
  export LAB_WIFI_COUNTRY LAB_PANEL_HASH_FILE; LAB_NODE_NAME="${LAB_X86_NODE_NAME:-$NAME}" python3 "$HERE/mmn-lab-payload.py" "$D/payload.json"
  curl -fsSL -m 60 -o "$D/mm_image.py" "https://raw.githubusercontent.com/$LAB_REPO/main/provisioning/tools/mm_image.py"
  python3 "$D/mm_image.py" slot "$D/payload.json" "$D/slot.bin" && rm -f "$D/payload.json"
  dd if="$D/slot.bin" of="$IMG" bs=64K seek=16 conv=notrunc status=none && rm -f "$D/slot.bin"
  L=$(losetup -fP --show "$IMG"); M=$(mktemp -d)
  e2fsck -fy "${L}p1" >/dev/null || [ $? -le 1 ]; resize2fs -f "${L}p1" >/dev/null; mount "${L}p1" "$M"
  NMD=$M/etc/NetworkManager/system-connections
  printf '# MishMesh lab (test only): management NIC, never the default route\n[connection]\nid=mmn-lab-mgmt\ntype=ethernet\nautoconnect-priority=200\n[ethernet]\nmac-address=%s\n[ipv4]\nmethod=manual\naddress1=%s/24\nnever-default=true\nignore-auto-dns=true\n[ipv6]\nmethod=disabled\n' \
    "$LAB_X86_MGMT_MAC" "$LAB_X86_MGMT_VM_IP" > "$NMD/mmn-lab-mgmt.nmconnection"
  printf '# MishMesh lab (test only): mesh segment, link-local IPv6 only (Yggdrasil multicast)\n[connection]\nid=mmn-lab-mesh\ntype=ethernet\nautoconnect-priority=200\n[ethernet]\nmac-address=%s\nmtu=1450\n[ipv4]\nmethod=disabled\n[ipv6]\nmethod=link-local\n' \
    "$LAB_X86_MESH_MAC" > "$NMD/mmn-lab-mesh.nmconnection"
  chmod 600 "$NMD"/mmn-lab-*.nmconnection
  install -d -m 755 "$M/etc/mmn-lab"; printf 'MESH_MAC=%s\nPEERS="%s"\n' "$LAB_X86_MESH_MAC" "${LAB_YGG_PEERS:-}" > "$M/etc/mmn-lab/yggdrasil.env"
  install -m 755 "$HERE/x86/mmn-lab-ygg" "$M/usr/libexec/mm/mmn-lab-ygg"
  install -m 644 "$HERE/x86/mmn-lab-ygg.service" "$M/etc/systemd/system/mmn-lab-ygg.service"
  ln -sf /etc/systemd/system/mmn-lab-ygg.service "$M/etc/systemd/system/multi-user.target.wants/mmn-lab-ygg.service"
  if [ -s "${LAB_SSH_KEYS_FILE:-/nonexistent}" ]; then  # public keys only
    install -d -m 700 "$M/root/.ssh"; install -m 600 "$LAB_SSH_KEYS_FILE" "$M/root/.ssh/authorized_keys"
    ln -sf /usr/lib/systemd/system/ssh.service "$M/etc/systemd/system/multi-user.target.wants/ssh.service"
  fi
  sed -n 's/^MM_VERSION=//p' "$M/etc/mm-release" > "$D/release.txt"; umount "$M"; losetup -d "$L"; rmdir "$M"
  qm shutdown "$VMID" --timeout 60 --forceStop 1 >/dev/null 2>&1 || true
  if ! qm status "$VMID" >/dev/null 2>&1; then
    qm create "$VMID" --name "$NAME" --machine q35 --bios "${LAB_X86_BIOS:-seabios}" --cpu host --cores 2 --memory "${LAB_X86_MEM:-1024}" \
      --onboot 1 --tags mmn-lab --ostype l26 --agent 1 --serial0 socket \
      --description "MishMesh OS x86 lab VM. Managed by lab/pve/mmn-lab-x86.sh in mishmesh-network/net; the disk is rewritten on deploy." \
      --net0 "virtio=$LAB_X86_UPLINK_MAC,bridge=$UPLINK" --net1 "virtio=$LAB_X86_MESH_MAC,bridge=$BR_MESH,mtu=1450" \
      --net2 "virtio=$LAB_X86_MGMT_MAC,bridge=$LAB_BR_MGMT"
  fi
  qm set "$VMID" --delete virtio0 >/dev/null 2>&1 || true
  for u in $(qm config "$VMID" | sed -n 's/^unused[0-9]*: //p'); do pvesm free "$u" >/dev/null 2>&1 || true; done
  qm importdisk "$VMID" "$IMG" "$LAB_STORAGE" --format raw >/dev/null && rm -f "$IMG"
  qm set "$VMID" --virtio0 "$LAB_STORAGE:vm-$VMID-disk-0" --boot order=virtio0 >/dev/null
  qm start "$VMID"; log "VM $VMID ($NAME) started with MishMesh OS $(cat "$D/release.txt"); panel http://$LAB_X86_MGMT_VM_IP/" ;;
*) sed -n '3,13p' "$0"; exit 2 ;;
esac
