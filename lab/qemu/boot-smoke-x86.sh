#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Boot an x86-amd64 MishMesh OS image in QEMU, under BIOS (SeaBIOS) and UEFI (OVMF), and check it.
# With --arch arm64: boot a generic-arm64 image on the QEMU "virt" machine with UEFI (AAVMF).
#
# Usage: boot-smoke-x86.sh IMAGE(.img|.img.xz) [--arch amd64|arm64] [--firmware bios|uefi|both]
#        [--slot PAYLOAD.json] [--timeout SECONDS] [--workdir DIR]
#   --slot   write PAYLOAD into the provisioning slot (provisioning/tools/mm_image.py), then check
#            that the agent consumed and erased it and that the disk still boots afterwards
#            (the slot at 1 MiB sits right before the moved BIOS boot partition)
# Each firmware: boot -> GET /healthz == ok and /api/status JSON -> power off -> boot again -> /healthz.
# Uses KVM when /dev/kvm is there. Needs qemu-system-x86_64, OVMF for uefi, curl, python3, xz.
set -euo pipefail
IMAGE=""; ARCH=amd64; FW=both; SLOT=""; TIMEOUT=600; WORKDIR=""; PORT="${HTTP_PORT:-8081}"
while [ $# -gt 0 ]; do
  case "$1" in
    --arch) ARCH="$2"; shift ;; --firmware) FW="$2"; shift ;; --slot) SLOT="$2"; shift ;; --timeout) TIMEOUT="$2"; shift ;;
    --workdir) WORKDIR="$2"; shift ;; -h|--help) sed -n '2,13p' "$0"; exit 0 ;; *) IMAGE="$1" ;;
  esac; shift
done
[ -n "$IMAGE" ] || { echo "usage: $0 IMAGE [--firmware bios|uefi|both] [--slot PAYLOAD]" >&2; exit 2; }
HERE="$(cd "$(dirname "$0")" && pwd)"; WORKDIR="${WORKDIR:-$(mktemp -d)}"; mkdir -p "$WORKDIR"
log() { echo "[boot-smoke-x86] $*"; }
ACCEL=tcg; [ -w /dev/kvm ] && ACCEL=kvm
[ "$ARCH" = arm64 ] && [ "$(uname -m)" != aarch64 ] && ACCEL=tcg  # KVM only for the host's own architecture
[ "$ARCH" = arm64 ] && FW=uefi && TIMEOUT=$(( TIMEOUT < 900 ? 900 : TIMEOUT ))  # no BIOS on arm64; TCG is slow
AAVMF=""; for f in /usr/share/AAVMF/AAVMF_CODE.no-secboot.fd /usr/share/AAVMF/AAVMF_CODE.fd /usr/share/qemu-efi-aarch64/QEMU_EFI.fd; do [ -f "$f" ] && { AAVMF=$f; break; }; done
OVMF=""; for f in /usr/share/OVMF/OVMF_CODE_4M.fd /usr/share/OVMF/OVMF_CODE.fd /usr/share/pve-edk2-firmware/OVMF_CODE_4M.fd /usr/share/qemu/OVMF.fd; do [ -f "$f" ] && { OVMF=$f; break; }; done
slot_used() { [ "$(dd if="$1" bs=1024 skip=1024 count=64 status=none | tr -d '\0' | wc -c)" != 0 ]; }
run() {  # run FIRMWARE DISK TAG: one boot until /healthz answers, then a clean power-off
  local fw=$1 disk=$2 tag=$3 con="$WORKDIR/console-$3.log" args=()
  [ "$fw" = uefi ] && [ "$ARCH" = amd64 ] && { [ -n "$OVMF" ] || { log "no OVMF firmware"; return 1; }; args=(-drive "if=pflash,format=raw,readonly=on,file=$OVMF"); }
  : > "$con"
  local qemu=(qemu-system-x86_64 -machine "q35,accel=$ACCEL") nicopt=""
  if [ "$ARCH" = arm64 ]; then
    [ -n "$AAVMF" ] || { log "no AAVMF (qemu-efi-aarch64) firmware"; return 1; }
    [ -f "$WORKDIR/aavmf-code.fd" ] || { cp "$AAVMF" "$WORKDIR/aavmf-code.fd"; truncate -s 64M "$WORKDIR/aavmf-code.fd"; }
    [ -f "$WORKDIR/aavmf-vars-$tag.fd" ] || truncate -s 64M "$WORKDIR/aavmf-vars-$tag.fd"
    local cpu=max; [ "$ACCEL" = kvm ] && cpu=host
    qemu=(qemu-system-aarch64 -machine "virt,accel=$ACCEL" -cpu "$cpu")
    nicopt=",romfile="  # no iPXE option ROM needed (and ipxe-qemu may not be installed)
    args=(-drive "if=pflash,format=raw,readonly=on,file=$WORKDIR/aavmf-code.fd" -drive "if=pflash,format=raw,file=$WORKDIR/aavmf-vars-$tag.fd")
  fi
  "${qemu[@]}" -m 1024 -smp 2 "${args[@]}" \
    -drive "file=$disk,format=raw,if=virtio" \
    -netdev "user,id=n0,hostfwd=tcp:127.0.0.1:$PORT-:80" -device "virtio-net-pci,netdev=n0$nicopt" \
    -display none -monitor none -serial "file:$con" -qmp "unix:$WORKDIR/qmp.sock,server,nowait" &
  local q=$! t0=$SECONDS ok=""
  while [ $((SECONDS - t0)) -lt "$TIMEOUT" ]; do
    kill -0 $q 2>/dev/null || { log "$tag: QEMU exited"; break; }
    [ "$(curl -fsS -m 5 "http://127.0.0.1:$PORT/healthz" 2>/dev/null | tr -d '[:space:]')" = ok ] && { ok=1; break; }
    sleep 5
  done
  if [ -n "$ok" ]; then
    curl -fsS -m 10 "http://127.0.0.1:$PORT/api/status" > "$WORKDIR/status-$tag.json"
    python3 -c 'import json,sys; assert json.load(open(sys.argv[1]))' "$WORKDIR/status-$tag.json"
    log "$tag: panel OK after $((SECONDS - t0))s ($ACCEL): $(head -c 300 "$WORKDIR/status-$tag.json")"
  else
    log "$tag: FAIL, no /healthz after ${TIMEOUT}s"; tail -n 60 "$con" | tr -d '\r'
  fi
  python3 - "$WORKDIR/qmp.sock" <<'EOF' || true
import json, socket, sys, time
s = socket.socket(socket.AF_UNIX); s.connect(sys.argv[1]); f = s.makefile("rw")
f.readline(); f.write(json.dumps({"execute": "qmp_capabilities"}) + "\n"); f.flush(); f.readline()
f.write(json.dumps({"execute": "system_powerdown"}) + "\n"); f.flush()
EOF
  for _ in $(seq 1 60); do kill -0 $q 2>/dev/null || break; sleep 2; done
  kill $q 2>/dev/null || true; wait $q 2>/dev/null || true
  [ -n "$ok" ]
}
rc=0
for fw in bios uefi; do
  [ "$FW" = both ] || [ "$FW" = "$fw" ] || continue
  DISK="$WORKDIR/disk-$fw.img"
  case "$IMAGE" in *.xz) xz -dc "$IMAGE" > "$DISK" ;; *) cp --reflink=auto "$IMAGE" "$DISK" ;; esac
  if [ -n "$SLOT" ]; then
    python3 "$HERE/../../provisioning/tools/mm_image.py" slot "$SLOT" "$WORKDIR/slot.bin"
    dd if="$WORKDIR/slot.bin" of="$DISK" bs=64K seek=16 conv=notrunc status=none
    slot_used "$DISK" || { log "slot not written"; exit 1; }
  fi
  run "$fw" "$DISK" "$fw-1" || { rc=1; continue; }
  if [ -n "$SLOT" ]; then
    if slot_used "$DISK"; then log "$fw: FAIL, provisioning slot not erased"; rc=1; continue; fi
    log "$fw: provisioning slot consumed and erased"
  fi
  run "$fw" "$DISK" "$fw-2" || { log "$fw: FAIL, second boot"; rc=1; continue; }
  log "$fw: OK (two boots)"
done
exit $rc
