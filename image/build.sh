#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Build the MishMesh Network OS image for a board.
#
#   sudo image/build.sh --agent PATH/mm-agent [--board rpi-arm64] [--version 0.1.0] [--out image/out]
#
# Takes the official base image of the board (pinned by SHA256 in
# boards/<board>.env), adds mm-agent and the MishMesh packages in a chroot and
# writes <out>/mm-os-<version>-<board>.img.xz with checksums and a package
# manifest. Needs root, losetup, parted, sfdisk, e2fsprogs, mtools, xz and, for
# an arm64 board on a non-arm64 host, qemu-user-static with binfmt_misc.
# Board files may set BASE_FORMAT (img.xz or tar.xz), BOOT_PART, ROOT_PART,
# BIOS_BOOT_PART, EFI_MOVE_PART, BOARD_HOOK and BOARD_STATUS; defaults fit the
# Raspberry Pi image (MBR, p1 FAT, p2 root). BOOT_PART=none means the image has no
# FAT boot partition (Armbian): mm.conf and mm/ then live in /boot/firmware on the root
# file system, which the board hook bind-mounts onto itself so the agent finds the disk.
set -euo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
BOARD=rpi-arm64
OUT="$HERE/out"
CACHE="${MM_IMAGE_CACHE:-$HERE/out/cache}"
VERSION=""
AGENT=""
NO_XZ=0

while [ $# -gt 0 ]; do
	case "$1" in
	--board) BOARD="$2"; shift 2 ;;
	--out) OUT="$2"; shift 2 ;;
	--cache) CACHE="$2"; shift 2 ;;
	--version) VERSION="$2"; shift 2 ;;
	--agent) AGENT="$2"; shift 2 ;;
	--no-xz) NO_XZ=1; shift ;;
	*) echo "unknown option $1" >&2; exit 2 ;;
	esac
done

[ "$(id -u)" = 0 ] || { echo "run as root (sudo)" >&2; exit 1; }
[ -f "$HERE/boards/$BOARD.env" ] || { echo "unknown board $BOARD" >&2; exit 2; }
[ -x "$AGENT" ] || { echo "--agent must point to an mm-agent binary for the board" >&2; exit 2; }
# shellcheck source=/dev/null
. "$HERE/boards/$BOARD.env"
VERSION="${VERSION:-$(cat "$HERE/../VERSION")}"
NAME="mm-os-${VERSION}-${BOARD}"
export SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-$(git -C "$HERE" log -1 --format=%ct 2>/dev/null || date +%s)}"
mkdir -p "$OUT" "$CACHE"
OUT="$(cd "$OUT" && pwd)"

log() { printf '\n==> %s\n' "$*"; }

# 1. Base image, verified.
BASE_XZ="$CACHE/$(basename "$BASE_URL")"
if ! echo "$BASE_SHA256  $BASE_XZ" | sha256sum -c --status 2>/dev/null; then
	log "Downloading base image"
	curl -fL --retry 4 -o "$BASE_XZ.part" "$BASE_URL"
	mv "$BASE_XZ.part" "$BASE_XZ"
fi
echo "$BASE_SHA256  $BASE_XZ" | sha256sum -c

IMG="$OUT/$NAME.img"
log "Unpacking to $IMG"
BOOT_PART="${BOOT_PART:-1}"; ROOT_PART="${ROOT_PART:-2}"
BOARD_HOOK="${BOARD_HOOK:-$BOARD}"
case "${BASE_FORMAT:-img.xz}" in
	img.xz) xz -dc -T0 "$BASE_XZ" > "$IMG" ;;
	tar.xz) tar -xJOf "$BASE_XZ" disk.raw > "$IMG" ;;  # Debian cloud images: one disk.raw in the tarball
	*) echo "unknown BASE_FORMAT $BASE_FORMAT" >&2; exit 2 ;;
esac
GPT=0; [ "$(sfdisk -J "$IMG" | python3 -c 'import json,sys; print(json.load(sys.stdin)["partitiontable"]["label"])')" = gpt ] && GPT=1

# 2. Grow the image and the root partition.
if [ "${GROW_MB:-0}" -gt 0 ]; then
	truncate -s "+${GROW_MB}M" "$IMG"
	[ "$GPT" = 1 ] && sfdisk -q --relocate gpt-bak-std "$IMG"  # move the backup GPT header to the new end
	parted -s "$IMG" resizepart "$ROOT_PART" 100%
fi

part_start() { parted -sm "$IMG" unit B print | awk -F: -v n="$1" '$1==n {sub("B","",$2); print $2}'; }
part_size() { parted -sm "$IMG" unit B print | awk -F: -v n="$1" '$1==n {sub("B","",$4); print $4}'; }
# Debian cloud images put the BIOS boot partition (GRUB core.img) at 1 MiB, on the
# provisioning slot. Start it at 2 MiB instead (same end) and zero 1 to 2 MiB; GRUB is
# re-installed for BIOS below. UEFI boot is not touched.
if [ -n "${BIOS_BOOT_PART:-}" ]; then
	log "Moving the BIOS boot partition to 2 MiB"
	sfdisk -d "$IMG" > "$OUT/ptable.txt"
	python3 - "$OUT/ptable.txt" "$BIOS_BOOT_PART" <<'PY'
import re, sys
f, n = sys.argv[1], sys.argv[2]
lines = open(f).read().splitlines()
for i, l in enumerate(lines):
    m = re.match(r"^(\S*?)(\d+) : start=\s*(\d+), size=\s*(\d+)(.*)$", l)
    if m and m.group(2) == n:
        end = int(m.group(3)) + int(m.group(4))
        if end < 4096 + 2048: sys.exit("no room for a 1 MiB BIOS boot partition at 2 MiB")
        lines[i] = f"{m.group(1)}{n} : start=4096, size={end - 4096}{m.group(5)}"
        break
else:
    sys.exit("BIOS boot partition not found")
open(f, "w").write("\n".join(l for l in lines if not l.startswith("last-lba")) + "\n")
PY
	sfdisk -q --no-reread "$IMG" < "$OUT/ptable.txt" && rm -f "$OUT/ptable.txt"
	dd if=/dev/zero of="$IMG" bs=1M seek=1 count=1 conv=notrunc status=none
fi
# Debian's arm64 cloud image starts its EFI partition (FAT) at 1 MiB, on the slot.
# Rebuild that file system at 2 MiB (same end, same volume serial, same PARTUUID, so
# fstab and the loaders still find it) and zero 1 to 2 MiB.
if [ -n "${EFI_MOVE_PART:-}" ]; then
	log "Moving the EFI partition to 2 MiB"
	old_off=$(part_start "$EFI_MOVE_PART"); old_size=$(part_size "$EFI_MOVE_PART")
	if [ "$old_off" -lt 2097152 ]; then
		efi_tmp="$(mktemp -d)"
		serial=$(minfo -i "$IMG@@$old_off" :: | awk -F': ' '/serial number/ {print $2}')
		mkdir -p "$efi_tmp/files"
		mcopy -s -p -m -n -i "$IMG@@$old_off" '::/*' "$efi_tmp/files/"
		new_size=$((old_off + old_size - 2097152))
		truncate -s "$new_size" "$efi_tmp/efi.fat"
		mkfs.fat -F 16 -i "$serial" "$efi_tmp/efi.fat" >/dev/null
		mcopy -s -p -m -i "$efi_tmp/efi.fat" "$efi_tmp/files/"* ::/
		sfdisk -d "$IMG" > "$OUT/ptable.txt"
		python3 - "$OUT/ptable.txt" "$EFI_MOVE_PART" <<'PY'
import re, sys
f, n = sys.argv[1], sys.argv[2]
lines = open(f).read().splitlines()
for i, l in enumerate(lines):
    m = re.match(r"^(\S*?)(\d+) : start=\s*(\d+), size=\s*(\d+)(.*)$", l)
    if m and m.group(2) == n:
        end = int(m.group(3)) + int(m.group(4))
        lines[i] = f"{m.group(1)}{n} : start=4096, size={end - 4096}{m.group(5)}"
        break
else:
    sys.exit("EFI partition not found")
open(f, "w").write("\n".join(l for l in lines if not l.startswith("last-lba")) + "\n")
PY
		sfdisk -q --no-reread "$IMG" < "$OUT/ptable.txt" && rm -f "$OUT/ptable.txt"
		dd if=/dev/zero of="$IMG" bs=1M seek=1 count=1 conv=notrunc status=none
		dd if="$efi_tmp/efi.fat" of="$IMG" bs=1M seek=2 conv=notrunc status=none
		rm -rf "$efi_tmp"
		mdir -i "$IMG@@2097152" ::/EFI >/dev/null
	fi
fi
BOOT_OFF=""; [ "$BOOT_PART" != none ] && BOOT_OFF=$(part_start "$BOOT_PART")
ROOT_OFF=$(part_start "$ROOT_PART")
ROOT_SIZE=$(part_size "$ROOT_PART")
LOWEST=$(sfdisk -J "$IMG" | python3 -c 'import json,sys; print(min(p["start"] for p in json.load(sys.stdin)["partitiontable"]["partitions"]) * 512)')

# Personal images write provisioning data at 1 MiB (64 KiB slot) before the
# first partition (see provisioning/). Refuse a layout that breaks this.
SLOT_OFF=1048576
SLOT_LEN=65536
if [ "$LOWEST" -lt $((SLOT_OFF + SLOT_LEN)) ]; then
	echo "a partition starts at $LOWEST, overlaps the provisioning slot" >&2; exit 1
fi

MNT="$(mktemp -d)"
LOOP=""
cleanup() {
	set +e
	for m in dev/pts dev proc sys run; do mountpoint -q "$MNT/$m" && umount -l "$MNT/$m"; done
	mountpoint -q "$MNT" && umount -l "$MNT"
	[ -n "$LOOP" ] && losetup -d "$LOOP"
	[ -n "${DISKLOOP:-}" ] && losetup -d "$DISKLOOP"
	rmdir "$MNT" 2>/dev/null
}
trap cleanup EXIT

log "Mounting root partition"
LOOP=$(losetup -f --show -o "$ROOT_OFF" --sizelimit "$ROOT_SIZE" "$IMG")
e2fsck -pf "$LOOP" || [ $? -le 1 ]
resize2fs "$LOOP"
mount "$LOOP" "$MNT"
for m in proc sys dev dev/pts run; do mkdir -p "$MNT/$m"; done
mount -t proc proc "$MNT/proc"
mount -t sysfs sys "$MNT/sys"
mount --bind /dev "$MNT/dev"
mount --bind /dev/pts "$MNT/dev/pts"
mount -t tmpfs tmpfs "$MNT/run"

# The boot partition (FAT) is edited with mtools, so the build also works
# where the kernel has no vfat (containers).
MT="-i $IMG@@$BOOT_OFF"

log "Copying MishMesh files"
cp -a "$HERE/rootfs/." "$MNT/"
mkdir -p "$MNT/tmp/mm"
# ZeroTier repository key, pinned by fingerprint.
ZT_FPR=74A5E9C458E1A431F1DA57A71657198823E52A61
gpg --batch --dearmor < "$HERE/keys/zerotier.asc" > "$MNT/tmp/mm/zerotier.gpg"
got=$(gpg --batch --show-keys --with-colons "$MNT/tmp/mm/zerotier.gpg" 2>/dev/null | awk -F: '/^fpr/ {print $10; exit}')
[ "$got" = "$ZT_FPR" ] || { echo "ZeroTier key fingerprint mismatch: $got" >&2; exit 1; }
install -m 755 "$AGENT" "$MNT/tmp/mm/mm-agent"
install -m 755 "$HERE/scripts/customize.sh" "$MNT/tmp/mm/customize.sh"
[ -f "$HERE/boards/$BOARD_HOOK.customize.sh" ] && install -m 755 "$HERE/boards/$BOARD_HOOK.customize.sh" "$MNT/tmp/mm/board.sh"
RESOLV_BAK=""
if [ -e "$MNT/etc/resolv.conf" ] || [ -L "$MNT/etc/resolv.conf" ]; then
	RESOLV_BAK="$MNT/etc/resolv.conf.mm-orig"
	mv "$MNT/etc/resolv.conf" "$RESOLV_BAK"
fi
cp /etc/resolv.conf "$MNT/etc/resolv.conf"
# Do not start services inside the chroot.
printf '#!/bin/sh\nexit 101\n' > "$MNT/usr/sbin/policy-rc.d"
chmod 755 "$MNT/usr/sbin/policy-rc.d"
if [ "$(uname -m)" != "aarch64" ] && [ "$BOARD_ARCH" = arm64 ]; then
	[ -e /proc/sys/fs/binfmt_misc/qemu-aarch64 ] || { echo "binfmt_misc for aarch64 missing (install qemu-user-static)" >&2; exit 1; }
fi
# 32-bit ARM: emulated everywhere (arm64 servers such as GitHub's Cobalt runners have no AArch32).
if [ "$BOARD_ARCH" = armhf ]; then
	[ -e /proc/sys/fs/binfmt_misc/qemu-arm ] || { echo "binfmt_misc for arm missing (install qemu-user-static)" >&2; exit 1; }
fi

log "Customising in chroot"
DISKLOOP=""
if [ -n "${BIOS_BOOT_PART:-}" ]; then  # board hook re-installs GRUB for BIOS on the whole disk
	DISKLOOP=$(losetup -f --show "$IMG")
fi
chroot "$MNT" /usr/bin/env -i PATH=/usr/sbin:/usr/bin:/sbin:/bin HOME=/root \
	DEBIAN_SUITE="$DEBIAN_SUITE" MM_DISK="$DISKLOOP" MM_BOARD="$BOARD" \
	/bin/bash /tmp/mm/customize.sh
[ -n "$DISKLOOP" ] && losetup -d "$DISKLOOP"; DISKLOOP=""

log "Recording release information"
cat > "$MNT/etc/mm-release" <<EOF
MM_VERSION=$VERSION
MM_BOARD=$BOARD
MM_BOARD_STATUS=${BOARD_STATUS:-untested}
MM_BASE=$(basename "$BASE_URL")
MM_BASE_SHA256=$BASE_SHA256
MM_GIT_COMMIT=$(git -C "$HERE" rev-parse HEAD 2>/dev/null || echo unknown)
MM_BUILD_EPOCH=$SOURCE_DATE_EPOCH
EOF
cp "$MNT/tmp/mm/packages.tsv" "$OUT/$NAME.packages.tsv"

log "Smoke test inside the image"
chroot "$MNT" /usr/bin/mm-agent -version
for u in mm-boot mm-panel mm-mdns-alias; do
	[ -L "$MNT/etc/systemd/system/multi-user.target.wants/$u.service" ] || { echo "$u not enabled" >&2; exit 1; }
done
for u in zerotier-one userconfig; do
	[ ! -L "$MNT/etc/systemd/system/multi-user.target.wants/$u.service" ] || { echo "$u must be disabled" >&2; exit 1; }
done
[ ! -e "$MNT/var/lib/mm" ] || { echo "node state must not be baked into the image" >&2; exit 1; }
[ ! -e "$MNT/var/lib/zerotier-one/identity.secret" ] || { echo "ZeroTier identity baked into the image" >&2; exit 1; }

rm -f "$MNT/etc/resolv.conf"
[ -n "$RESOLV_BAK" ] && mv "$RESOLV_BAK" "$MNT/etc/resolv.conf"
rm -f "$MNT/root/.bash_history"
find "$MNT/var/log" -type f -exec truncate -s 0 {} +

log "Writing boot partition files"
if [ "$BOOT_PART" = none ]; then
	install -d -m 755 "$MNT/boot/firmware/mm"
	install -m 644 "$HERE/bootfs/mm.conf" "$MNT/boot/firmware/mm.conf"
else
	mcopy $MT -o "$HERE/bootfs/mm.conf" ::/mm.conf
	mmd $MT ::/mm 2>/dev/null || true
fi

cleanup
trap - EXIT

log "Checking the provisioning slot"
if [ "$(dd if="$IMG" bs=1024 skip=$((SLOT_OFF / 1024)) count=$((SLOT_LEN / 1024)) status=none | tr -d '\0' | wc -c)" != 0 ]; then
	echo "provisioning slot is not empty" >&2; exit 1
fi

cd "$OUT"
# Machine-readable board description (status: tested, untested, experimental).
python3 - "$NAME.board.json" <<PY
import json, sys
json.dump({"format": "mm-board/1", "board": "$BOARD", "name": "${BOARD_NAME:-$BOARD}", "arch": "$BOARD_ARCH",
           "status": "${BOARD_STATUS:-untested}", "boot_test": "${BOARD_TEST:-none}",
           "base": "$(basename "$BASE_URL")", "base_sha256": "$BASE_SHA256", "version": "$VERSION"},
          open(sys.argv[1], "w"), indent=2)
PY
sha256sum "$NAME.img" > "$NAME.img.sha256"
if [ "$NO_XZ" = 0 ]; then
	log "Compressing"
	xz -T0 -6 -f -k "$NAME.img"
	sha256sum "$NAME.img.xz" > "$NAME.img.xz.sha256"
fi
log "Done: $OUT/$NAME.img$([ "$NO_XZ" = 0 ] && echo .xz)"
ls -la "$OUT"
