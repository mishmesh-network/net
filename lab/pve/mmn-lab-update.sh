#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Keep the lab VM on the newest MishMesh OS release (run by mmn-lab-update.timer).
#
# Usage: mmn-lab-update.sh [--force] [--fresh] [--tag vX.Y.Z]
#   --fresh  first-install path: do not carry the node state (identity, SSID, WiFi key, panel state) over
# LAB_CHANNEL=stable (default, GitHub "latest") or test (newest release including pre-releases).
# Steps: newest GitHub release -> download + SHA-256 -> fresh provisioning payload
# -> VM disk (mmn-lab-disk.sh) -> ZFS snapshot -> write disk -> boot -> smoke test.
# A failed smoke test rolls the VM back to the snapshot and the previous kernel.
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
HERE="$(cd "$(dirname "$0")" && pwd)"
FORCE=0; FRESH="${LAB_FRESH:-0}"; TAG=""
while [ $# -gt 0 ]; do case "$1" in --force) FORCE=1 ;; --fresh) FRESH=1 ;; --tag) TAG="$2"; shift ;; *) echo "unknown: $1" >&2; exit 2 ;; esac; shift; done
log() { echo "[mmn-lab-update] $*"; }
exec 9>/run/mmn-lab-update.lock; flock -n 9 || { log "already running"; exit 0; }
VMDIR="$LAB_DIR/vm/$LAB_VMID"; mkdir -p "$VMDIR" "$LAB_DIR/releases"
API="https://api.github.com/repos/$LAB_REPO/releases"
if [ -z "$TAG" ] && [ "${LAB_CHANNEL:-stable}" = test ]; then
  TAG=$(curl -fsSL -m 30 "$API?per_page=30" | python3 -c 'import json,re,sys; v=[r["tag_name"] for r in json.load(sys.stdin) if not r["draft"]]; print(max(v, key=lambda t: [int(x) for x in re.findall(r"\d+", t)][:3]))')
elif [ -z "$TAG" ]; then TAG=$(curl -fsSL -m 30 "$API/latest" | python3 -c 'import json,sys; print(json.load(sys.stdin)["tag_name"])'); fi
VER="${TAG#v}"; NAME="mm-os-$VER-$LAB_BOARD"; TOOLPY=mm_image.py
# releases before the MMN -> MM rename (2026-12-10) use mmn-os-* and mmn_image.py
if ! curl -fsIL -m 30 -o /dev/null "https://github.com/$LAB_REPO/releases/download/$TAG/$NAME.img.xz.sha256"; then NAME="mmn-os-$VER-$LAB_BOARD"; TOOLPY=mmn_image.py; fi
CUR=$(sed -n 's/^release=//p' "$VMDIR/current/release.txt" 2>/dev/null || true)
run_t0() {  # unit tests of the same tag; a failure is recorded, the VM stays on the release
  [ -n "${LAB_T0_CTID:-}" ] || return 0
  local T0; if "$HERE/mmn-lab-t0.sh" run "$TAG" 9>&-; then T0=PASS; else T0=FAIL; fi
  echo "$(date -u +%FT%TZ) $VER T0 $T0" >> "$LAB_DIR/history.log"; echo "$T0" > "$VMDIR/t0.txt"
}
if [ "$CUR" = "$VER" ] && [ "$FORCE" = 0 ]; then
  log "up to date ($VER)"
  # retry T0 that did not pass for this release (e.g. a lab fix merged after the deploy)
  if [ -n "${LAB_T0_CTID:-}" ] && [ "$(cat "$VMDIR/t0.txt" 2>/dev/null)" != PASS ]; then log "T0 not passed for $VER, re-running"; run_t0; fi
  exit 0
fi
log "deploying $VER (current: ${CUR:-none})"
REL="$LAB_DIR/releases/$TAG"; mkdir -p "$REL"; cd "$REL"
DL="https://github.com/$LAB_REPO/releases/download/$TAG"
if [ ! -s "$NAME.img.xz" ]; then curl -fsSL -m 3600 -o "$NAME.img.xz.part" "$DL/$NAME.img.xz"; mv "$NAME.img.xz.part" "$NAME.img.xz"; fi
curl -fsSL -m 60 -o "$NAME.img.xz.sha256" "$DL/$NAME.img.xz.sha256"
sha256sum -c "$NAME.img.xz.sha256" || { rm -f "$NAME.img.xz"; log "checksum FAILED"; exit 1; }
curl -fsSL -m 60 -o mm_image.py "https://raw.githubusercontent.com/$LAB_REPO/$TAG/provisioning/tools/$TOOLPY"  # tool from the same tag
set -a
# shellcheck source=/dev/null
[ -f "${LAB_ROUTER_ENV:-/nonexistent}" ] && . "$LAB_ROUTER_ENV"
set +a
export LAB_NODE_NAME LAB_WIFI_COUNTRY LAB_PANEL_HASH_FILE LAB_BOX_DHCP_CIDR LAB_ROUTER_DRIVER_FILE
rm -rf "$VMDIR/new"; mkdir -p "$VMDIR/new"
python3 "$HERE/mmn-lab-payload.py" "$VMDIR/new/payload.json"
MM_IMAGE_TOOL="$REL/mm_image.py" "$HERE/mmn-lab-disk.sh" "$REL/$NAME.img.xz" "$VMDIR/new/payload.json" "$VMDIR/new"
rm -f "$VMDIR/new/payload.json"  # router password lives only in the disk's one-shot slot
ZVOL=$(pvesm path "$LAB_STORAGE:vm-$LAB_VMID-disk-0"); DS="${ZVOL#/dev/zvol/}"
set_kernel() { qm set "$LAB_VMID" --args "-kernel $1/vmlinuz -initrd $1/initrd.img -append '$(cat "$1/cmdline")'" >/dev/null; }
log "stopping VM $LAB_VMID"; qm shutdown "$LAB_VMID" --timeout 90 --forceStop 1 >/dev/null 2>&1 || true
SNAP="pre-$VER-$(date +%Y%m%d%H%M)"; zfs snapshot "$DS@$SNAP"
# Carry the node state over (identity, secrets incl. the WiFi key, panel and router state, SSH host keys),
# so the SSID MM-xxxx and its key stay the same across releases. A new provisioning payload is still applied.
carry() {  # carry save|load DEVICE
  local L M; L=$(losetup -fP --show "$2"); M=$(mktemp -d)
  if [ "$1" = save ]; then mount -o ro "${L}p2" "$M" && { [ -d "$M/var/lib/mm/identity" ] || [ -d "$M/var/lib/mmn/identity" ]; } && (umask 077; tar -C "$M" --ignore-failed-read -cf "$VMDIR/state.tar" var/lib/mm var/lib/mmn etc/ssh 2>/dev/null)  # mm-agent moves var/lib/mmn to var/lib/mm
  else mount "${L}p2" "$M" && tar -C "$M" -xpf "$VMDIR/state.tar"; fi
  local rc=$?; umount "$M" 2>/dev/null; losetup -d "$L"; rmdir "$M"; return $rc
}
rm -f "$VMDIR/state.tar"
if [ "$FRESH" = 0 ] && [ -n "$CUR" ] && carry save "$ZVOL" && carry load "$VMDIR/new/disk.raw"; then log "node state carried over"; else log "fresh node state"; fi
rm -f "$VMDIR/state.tar"
qemu-img convert -n -f raw -O raw "$VMDIR/new/disk.raw" "$ZVOL" && rm -f "$VMDIR/new/disk.raw"
rm -rf "$VMDIR/prev"; [ -d "$VMDIR/current" ] && mv "$VMDIR/current" "$VMDIR/prev"; mv "$VMDIR/new" "$VMDIR/current"
set_kernel "$VMDIR/current"
: > "$VMDIR/console.log"; qm start "$LAB_VMID" 9>&-  # the VM must not inherit the lock
if "$HERE/mmn-lab-smoke.sh" --expect "$VER"; then
  log "OK: $VER running"; echo "$(date -u +%FT%TZ) $VER OK" >> "$LAB_DIR/history.log"
  run_t0
else
  log "smoke test FAILED, rolling back to ${CUR:-snapshot}"; echo "$(date -u +%FT%TZ) $VER FAILED" >> "$LAB_DIR/history.log"
  cp "$VMDIR/console.log" "$LAB_DIR/failed-$VER-$(date +%Y%m%d%H%M).console.log"
  qm stop "$LAB_VMID" >/dev/null 2>&1 || true
  if [ -d "$VMDIR/prev" ]; then zfs rollback -r "$DS@$SNAP"; rm -rf "$VMDIR/current"; mv "$VMDIR/prev" "$VMDIR/current"; set_kernel "$VMDIR/current"; qm start "$LAB_VMID" 9>&-; fi
  exit 1
fi
for s in $(zfs list -H -t snapshot -o name -s creation "$DS" | grep '@pre-' | head -n -"${LAB_KEEP_SNAPSHOTS:-2}"); do zfs destroy "$s"; done
ls -1d "$LAB_DIR"/releases/v* | sort -V | head -n -"${LAB_KEEP_RELEASES:-2}" | xargs -r rm -rf
