#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Turn a released MishMesh OS image into a disk for an arm64 `virt` VM on Proxmox.
#
# Usage: mmn-lab-disk.sh RELEASE.img.xz PAYLOAD.json OUTDIR
#   OUTDIR gets disk.raw, vmlinuz, initrd.img, cmdline and release.txt.
#
# The release image is not changed. Test-only adjustments on the copy:
#   - provisioning slot written at 1 MiB (same bytes the web flasher writes)
#   - root partition grown to $LAB_DISK_GB
#   - generic Debian arm64 kernel, initrd and modules added, because the
#     Raspberry Pi kernel has no virtio and no generic PCI host driver
#   - NetworkManager profile with a fixed address on the management NIC
#     (matched by MAC, never the default route)
#   - optional: SSH public keys for root and ssh.service enabled
#     (the agent parses remote.ssh_authorized_keys but does not apply it yet)
#   - rpi-eeprom-update masked (no EEPROM in a VM)
# Config: /etc/mmn-lab/lab.env (see lab.env.example). Needs root, python3, xz, sfdisk, e2fsprogs.
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
SRC="$1"; PAYLOAD="$2"; OUT="$3"
HERE="$(cd "$(dirname "$0")" && pwd)"
TOOL="${MM_IMAGE_TOOL:-$HERE/mm_image.py}"  # provisioning/tools/mm_image.py from the same release tag
log() { echo "[mmn-lab-disk] $*"; }
MNT=$(mktemp -d); DEB=$(mktemp -d); LOOP=""; DLOOP=""
cleanup() { umount -R "$MNT" 2>/dev/null || true; umount "$DEB" 2>/dev/null || true; [ -n "$LOOP" ] && losetup -d "$LOOP" 2>/dev/null; [ -n "$DLOOP" ] && losetup -d "$DLOOP" 2>/dev/null; rmdir "$MNT" "$DEB" 2>/dev/null || true; }
trap cleanup EXIT
mkdir -p "$OUT"; IMG="$OUT/disk.raw"
log "decompressing $(basename "$SRC")"; xz -T0 -dc "$SRC" > "$IMG"
python3 "$TOOL" slot "$PAYLOAD" "$OUT/slot.bin"  # validates the payload and adds the MMNPROV1 header
dd if="$OUT/slot.bin" of="$IMG" bs=64K seek=16 conv=notrunc status=none && rm -f "$OUT/slot.bin"  # 16 x 64 KiB = 1 MiB
truncate -s "${LAB_DISK_GB:-8}G" "$IMG"
echo ", +" | sfdisk -q -N 2 --no-reread "$IMG"  # grow partition 2 to the end
# Partition nodes appear asynchronously (udev); wait for them before e2fsck.
wait_parts() { udevadm settle 2>/dev/null || true; for _ in $(seq 50); do [ -b "$1" ] && return 0; sleep 0.1; done; echo "missing $1" >&2; return 1; }
LOOP=$(losetup -fP --show "$IMG")
wait_parts "${LOOP}p2"
e2fsck -fy "${LOOP}p2" >/dev/null || [ $? -le 1 ]
resize2fs -f "${LOOP}p2" >/dev/null
mount "${LOOP}p2" "$MNT"; mount "${LOOP}p1" "$MNT/boot/firmware"
ROOTDEV=$(grep -o 'root=[^ ]*' "$MNT/boot/firmware/cmdline.txt")  # e.g. root=PARTUUID=0e470a3d-02
DLOOP=$(losetup -fP --show -r "$LAB_DEBIAN_KERNEL_IMG"); wait_parts "${DLOOP}p1"; mount -o ro "${DLOOP}p1" "$DEB"
KVER=$(ls "$DEB/lib/modules" | sort -V | tail -1)
log "adding Debian kernel $KVER"
cp -a "$DEB/lib/modules/$KVER" "$MNT/lib/modules/"
cp "$DEB/boot/vmlinuz-$KVER" "$OUT/vmlinuz"; cp "$DEB/boot/initrd.img-$KVER" "$OUT/initrd.img"
cp "$DEB/boot/vmlinuz-$KVER" "$DEB/boot/initrd.img-$KVER" "$DEB/boot/config-$KVER" "$MNT/boot/"
NM=$MNT/etc/NetworkManager/system-connections/mmn-lab-mgmt.nmconnection
cat > "$NM" <<EOF
# MishMesh lab (test only): management NIC, never the default route
[connection]
id=mmn-lab-mgmt
type=ethernet
autoconnect-priority=200
[ethernet]
mac-address=$LAB_MGMT_MAC
[ipv4]
method=manual
address1=$LAB_MGMT_VM_IP/24
never-default=true
ignore-auto-dns=true
[ipv6]
method=disabled
EOF
chmod 600 "$NM"; chown 0:0 "$NM"
if [ -s "${LAB_SSH_KEYS_FILE:-/nonexistent}" ]; then  # test only: public keys, no passwords
  install -d -m 700 "$MNT/root/.ssh"; install -m 600 "$LAB_SSH_KEYS_FILE" "$MNT/root/.ssh/authorized_keys"
  ln -sf /usr/lib/systemd/system/ssh.service "$MNT/etc/systemd/system/multi-user.target.wants/ssh.service"
  log "SSH enabled for root with $(grep -c . "$LAB_SSH_KEYS_FILE") key(s)"
fi
if [ -n "${LAB_BOX_DHCP_CIDR:-}" ]; then  # test only: Box serves DHCP on the router LAN, like box.dhcp_server() in lab/tests/test_s1_router_box.py
  NM1=$MNT/etc/NetworkManager/system-connections/mmn-lab-s1.nmconnection
  printf '# MishMesh lab (test only): scenario S1, the Box is the DHCP server behind an AP-only router\n[connection]\nid=mmn-lab-s1\ntype=ethernet\nautoconnect-priority=200\n[ethernet]\nmac-address=%s\n[ipv4]\nmethod=shared\naddress1=%s\n[ipv6]\nmethod=disabled\n' "$LAB_TEST_MAC" "$LAB_BOX_DHCP_CIDR" > "$NM1"
  chmod 600 "$NM1"; chown 0:0 "$NM1"; log "S1: DHCP server $LAB_BOX_DHCP_CIDR on the test LAN"
fi
if [ -s "${LAB_ROUTER_DRIVER_FILE:-/nonexistent}" ]; then  # test only until drivers/ ships in the image
  install -D -m 755 "$LAB_ROUTER_DRIVER_FILE" "$MNT/usr/libexec/mm/router-apply"; log "router driver: $(basename "$LAB_ROUTER_DRIVER_FILE")"
fi
ln -sf /dev/null "$MNT/etc/systemd/system/rpi-eeprom-update.service"
VER=$(basename "$SRC" | sed -E 's/^mmn?-os-(.*)-rpi-arm64\.img\.xz$/\1/')
printf 'release=%s\nkernel=%s\nbuilt=%s\n' "$VER" "$KVER" "$(date -u +%FT%TZ)" | tee "$OUT/release.txt" > "$MNT/etc/mmn-lab-release"
echo "$ROOTDEV rootfstype=ext4 rootwait console=ttyAMA0,115200 fsck.repair=yes" > "$OUT/cmdline"
sync; log "OK: $OUT ($VER, $ROOTDEV)"
