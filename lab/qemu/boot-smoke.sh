#!/usr/bin/env bash
# Boot a Raspberry Pi image in QEMU (raspi3b machine) and check that it comes up.
#
# Usage: boot-smoke.sh IMAGE(.img|.img.xz) [options]
#   --userconf          create user "mmn" (password "mmn") for stock Raspberry Pi OS,
#                       which otherwise stops at the first-boot user wizard
#   --http              require the MMN agent: GET /healthz == ok and /api/status JSON
#   --marker TEXT       require TEXT on the serial console (default: "login:")
#   --timeout SECONDS   boot timeout (default 900; QEMU emulates the CPU, so it is slow)
#   --workdir DIR       keep work files and console.log here (default: mktemp)
#
# Needs: qemu-system-aarch64 (>= 8.0), qemu-img, mtools, fdtput, sfdisk, xz, curl, python3.
# Exit code 0 = boot OK. The serial console is in $WORKDIR/console.log.
set -euo pipefail

IMAGE=""; USERCONF=0; HTTP=0; MARKER="login:"; TIMEOUT=900; WORKDIR=""
HTTP_PORT="${HTTP_PORT:-8080}"
while [ $# -gt 0 ]; do
  case "$1" in
    --userconf) USERCONF=1 ;;
    --http) HTTP=1 ;;
    --marker) MARKER="$2"; shift ;;
    --timeout) TIMEOUT="$2"; shift ;;
    --workdir) WORKDIR="$2"; shift ;;
    -h|--help) sed -n '2,15p' "$0"; exit 0 ;;
    *) IMAGE="$1" ;;
  esac
  shift
done
[ -n "$IMAGE" ] || { echo "usage: $0 IMAGE [--userconf] [--http]" >&2; exit 2; }
WORKDIR="${WORKDIR:-$(mktemp -d)}"
mkdir -p "$WORKDIR"
log() { echo "[boot-smoke] $*"; }

IMG="$WORKDIR/disk.img"
case "$IMAGE" in
  *.xz) log "decompressing $IMAGE"; xz -dc "$IMAGE" > "$IMG" ;;
  *) cp --reflink=auto "$IMAGE" "$IMG" ;;
esac

# Boot partition (FAT, partition 1): take kernel and device tree from the image itself.
START=$(sfdisk -J "$IMG" | python3 -c 'import json,sys; print(json.load(sys.stdin)["partitiontable"]["partitions"][0]["start"])')
FAT="$IMG@@$((START * 512))"
mcopy -o -i "$FAT" ::kernel8.img "$WORKDIR/kernel8.img"
mcopy -o -i "$FAT" ::bcm2710-rpi-3-b-plus.dtb "$WORKDIR/rpi3.dtb"
log "kernel: $(stat -c %s "$WORKDIR/kernel8.img") bytes"
# The PL011 UART is wired to Bluetooth in the Pi 3 B+ device tree, which hides
# it as a console. Remove the Bluetooth node so the UART is a normal ttyAMA*.
fdtput -r "$WORKDIR/rpi3.dtb" /soc/serial@7e201000/bluetooth 2>/dev/null || true

if [ "$USERCONF" = 1 ]; then
  printf 'mmn:%s\n' "$(openssl passwd -6 mmn)" > "$WORKDIR/userconf.txt"
  mcopy -o -i "$FAT" "$WORKDIR/userconf.txt" ::userconf.txt
fi

# The emulated SD card must be a power of two in size.
SIZE=$(stat -c %s "$IMG"); P=1; while [ $P -lt "$SIZE" ]; do P=$((P * 2)); done
qemu-img resize -q -f raw "$IMG" "$P"

# QEMU's BCM2835 power manager resets the board as soon as the watchdog is
# armed, so keep the watchdog off; real hardware is not affected.
CMDLINE="earlycon=pl011,0x3f201000 console=ttyAMA1,115200 console=ttyAMA0,115200"
CMDLINE="$CMDLINE root=/dev/mmcblk0p2 rootfstype=ext4 rootwait rw dwc_otg.lpm_enable=0 dwc_otg.fiq_fsm_enable=0"
CMDLINE="$CMDLINE initcall_blacklist=bcm2835_wdt_driver_init modprobe.blacklist=bcm2835_wdt systemd.watchdog_device=/dev/null"

CONSOLE="$WORKDIR/console.log"; : > "$CONSOLE"
log "booting (timeout ${TIMEOUT}s), console: $CONSOLE"
qemu-system-aarch64 -M raspi3b -cpu cortex-a53 -m 1G -smp 4 \
  -kernel "$WORKDIR/kernel8.img" -dtb "$WORKDIR/rpi3.dtb" \
  -drive "if=sd,format=raw,file=$IMG" \
  -append "$CMDLINE" \
  -netdev "user,id=net0,hostfwd=tcp:127.0.0.1:${HTTP_PORT}-:80,hostfwd=tcp:127.0.0.1:2222-:22" \
  -device usb-net,netdev=net0 \
  -display none -monitor none -serial "file:$CONSOLE" &
QEMU=$!
trap 'kill $QEMU 2>/dev/null || true' EXIT

fail() { log "FAIL: $*"; echo "----- last 80 console lines"; tail -n 80 "$CONSOLE" | tr -d '\r'; exit 1; }

START_T=$SECONDS
until grep -qF "$MARKER" "$CONSOLE"; do
  kill -0 $QEMU 2>/dev/null || fail "QEMU exited"
  grep -qE 'Kernel panic|end Kernel panic' "$CONSOLE" && fail "kernel panic"
  [ $((SECONDS - START_T)) -lt "$TIMEOUT" ] || fail "no '$MARKER' after ${TIMEOUT}s"
  sleep 5
done
log "console shows '$MARKER' after $((SECONDS - START_T))s"
grep -E 'MMN-BOOT-OK|Failed to start' "$CONSOLE" | tr -d '\r' || true

if [ "$HTTP" = 1 ]; then
  log "waiting for the MMN panel on :$HTTP_PORT"
  ok=""
  for _ in $(seq 1 60); do
    if [ "$(curl -fsS -m 5 "http://127.0.0.1:${HTTP_PORT}/healthz" 2>/dev/null | tr -d '[:space:]')" = ok ]; then ok=1; break; fi
    sleep 5
  done
  [ -n "$ok" ] || fail "/healthz did not answer ok"
  curl -fsS -m 10 "http://127.0.0.1:${HTTP_PORT}/api/status" | tee "$WORKDIR/status.json"
  echo
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d, "empty status"' "$WORKDIR/status.json" \
    || fail "/api/status is not valid JSON"
fi
log "OK"
