#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Host side of the GitHub runner trigger (run by mmn-lab-ci.path -> mmn-lab-ci.service).
# The runner container can only drop one small file, $LAB_DIR/ci/in/request: "TAG RUNID FORCE",
# e.g. "latest 123456781 0" or "v0.0.3 123456781 1". Nothing in it is executed or sourced:
# it is size-checked, matched against strict patterns and turned into mmn-lab-update.sh arguments.
# Results go to $LAB_DIR/ci/out (host-owned, read-only in the container): RUNID.log and RUNID.json.
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
HERE="$(cd "$(dirname "$0")" && pwd)"
IN="$LAB_DIR/ci/in"; OUT="$LAB_DIR/ci/out"; REQ="$IN/request"
log() { echo "[mmn-lab-ci] $*"; }
[ -e "$REQ" ] || [ -L "$REQ" ] || exit 0
if [ -L "$REQ" ] || [ ! -f "$REQ" ] || [ "$(stat -c %s "$REQ")" -gt 64 ]; then rm -f "$REQ"; log "rejected: not a small regular file"; exit 0; fi
LINE=$(timeout 5 head -c 64 -- "$REQ" | head -n 1 || true); rm -f "$REQ"
read -r TAG RUNID FORCE _ <<<"$LINE" || true
if ! [[ "${TAG:-}" =~ ^(latest|v[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}(-[0-9A-Za-z.]{1,20})?)$ && "${RUNID:-}" =~ ^[0-9]{1,24}$ && "${FORCE:-0}" =~ ^[01]$ ]]; then
  log "rejected: malformed request"; exit 0  # the content is not echoed
fi
ARGS=(); [ "$TAG" != latest ] && ARGS+=(--tag "$TAG"); [ "${FORCE:-0}" = 1 ] && ARGS+=(--force)
log "run $RUNID: mmn-lab-update.sh ${ARGS[*]:-}"
rc=0; "$HERE/mmn-lab-update.sh" "${ARGS[@]}" > "$OUT/$RUNID.log.part" 2>&1 || rc=$?
mv "$OUT/$RUNID.log.part" "$OUT/$RUNID.log"
VMDIR="$LAB_DIR/vm/$LAB_VMID"
REL=$(sed -n 's/^release=//p' "$VMDIR/current/release.txt" 2>/dev/null || true)
T0=$(cat "$VMDIR/t0.txt" 2>/dev/null || echo none)
STATE=deployed; grep -q 'up to date' "$OUT/$RUNID.log" && STATE=up_to_date; grep -q 'already running' "$OUT/$RUNID.log" && STATE=busy
[ "$rc" = 0 ] || STATE=failed
printf '{"run":"%s","tag":"%s","rc":%d,"state":"%s","release":"%s","t0":"%s","host":"%s","time":"%s"}\n' \
  "$RUNID" "$TAG" "$rc" "$STATE" "$REL" "$T0" "$(hostname)" "$(date -u +%FT%TZ)" > "$OUT/$RUNID.json.part"
mv "$OUT/$RUNID.json.part" "$OUT/$RUNID.json"
find "$OUT" -maxdepth 1 -type f -mtime +14 -delete  # keep two weeks of results
log "run $RUNID: $STATE (rc=$rc, release=$REL, T0=$T0)"
