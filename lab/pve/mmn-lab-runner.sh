#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Self-hosted GitHub runner for the lab, in its own unprivileged LXC (LAB_CI_CTID).
# GitHub starts the lab instead of an hourly timer: workflow .github/workflows/lab-bench.yml.
# The container has no Proxmox rights. It drops a request file in $LAB_DIR/ci/in; the host
# (mmn-lab-ci.path) validates it and runs mmn-lab-update.sh; results come back read-only via $LAB_DIR/ci/out.
# Network: the container reaches the internet only (host nftables drop private ranges; the gateway only for DNS and DHCP).
# Usage: mmn-lab-runner.sh setup                  container, isolation, host units (no GitHub yet)
#        RUNNER_TOKEN=... mmn-lab-runner.sh register   install + register the runner (token on stdin env, never logged)
#        mmn-lab-runner.sh timer-off|timer-on   switch the hourly update timer (off once the runner has done a run)
#        mmn-lab-runner.sh watchdog-install     install the 5-minute watchdog timer (setup does it too)
#        mmn-lab-runner.sh watchdog             one pass: restart what is down, exit 1 on what needs a human
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
HERE="$(cd "$(dirname "$0")" && pwd)"
CT="${LAB_CI_CTID:?set LAB_CI_CTID in lab.env}"; NAME="${LAB_CI_NAME:-mmn-bench-$(hostname -s | tr -dc 0-9)}"
GW="${LAB_CI_GATEWAY:-$(ip route show default | awk '{print $3; exit}')}"; U=/etc/systemd/system; RUID=101000  # runner uid 1000 in the container
log() { echo "[mmn-lab-runner] $*"; }
firewall() {  # host-side rules on the container's veth: the runner cannot reach Netol LANs, ZeroTier or this host
  cat > /etc/mmn-lab/runner.nft <<EOF
table bridge mm_lab_runner
delete table bridge mm_lab_runner
table bridge mm_lab_runner {
  set private4 { type ipv4_addr; flags interval; elements = { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 100.64.0.0/10, 169.254.0.0/16 } }
  chain runner_forward {
    type filter hook forward priority 0; policy accept;
    iifname "veth${CT}i0" ether type ip6 drop
    iifname "veth${CT}i0" ip daddr $GW udp dport { 53, 67 } accept
    iifname "veth${CT}i0" ip daddr $GW tcp dport 53 accept
    iifname "veth${CT}i0" ip daddr @private4 drop
  }
  chain runner_input {
    type filter hook input priority 0; policy accept;
    iifname "veth${CT}i0" ether type ip6 drop
    iifname "veth${CT}i0" ip daddr @private4 drop
  }
}
EOF
  cat > $U/mmn-lab-runner-fw.service <<EOF
[Unit]
Description=MishMesh lab: network isolation of the GitHub runner container $CT
Before=pve-guests.service
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/sbin/nft -f /etc/mmn-lab/runner.nft
[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload; systemctl enable mmn-lab-runner-fw.service; systemctl restart mmn-lab-runner-fw.service
}
watchdog_units() {  # every 5 min, heals the runner container; a failed pass shows in systemctl --failed and the journal
  cat > $U/mmn-lab-runner-watchdog.service <<EOF
[Unit]
Description=MishMesh lab: keep the GitHub runner in CT $CT running
After=pve-guests.service mmn-lab-runner-fw.service
[Service]
Type=oneshot
ExecStart=$HERE/mmn-lab-runner.sh watchdog
TimeoutStartSec=5min
EOF
  cat > $U/mmn-lab-runner-watchdog.timer <<EOF
[Unit]
Description=MishMesh lab: runner watchdog every 5 minutes
[Timer]
OnBootSec=5min
OnUnitActiveSec=5min
[Install]
WantedBy=timers.target
EOF
  systemctl daemon-reload; systemctl enable --now mmn-lab-runner-watchdog.timer
}
watchdog() {  # never starts the container without its network isolation; a removed registration needs a token (human)
  local rc=0 svc
  systemctl is-active -q mmn-lab-runner-fw.service || { log "firewall unit down: restarting"; systemctl restart mmn-lab-runner-fw.service || true; }
  systemctl is-active -q mmn-lab-runner-fw.service || { log "ALERT isolation firewall down: CT $CT left as it is"; return 1; }
  systemctl is-active -q mmn-lab-ci.path || { log "mmn-lab-ci.path down: starting"; systemctl enable --now mmn-lab-ci.path; }
  pct status "$CT" | grep -q running || { log "CT $CT stopped: starting"; pct start "$CT"; sleep 15; }
  svc=$(pct exec "$CT" -- bash -c 'cd /etc/systemd/system && ls actions.runner.*.service 2>/dev/null | head -1') || true
  [ -n "$svc" ] || { log "ALERT no runner service in CT $CT: RUNNER_TOKEN=... $0 register"; return 1; }
  pct exec "$CT" -- systemctl is-active -q "$svc" || { log "$svc inactive: restarting"; pct exec "$CT" -- systemctl restart "$svc"; sleep 10; }
  pct exec "$CT" -- systemctl is-active -q "$svc" || { log "ALERT $svc does not stay up: see journalctl in CT $CT"; rc=1; }
  if pct exec "$CT" -- bash -c 'f=$(ls -t /home/runner/actions-runner/_diag/Runner_*.log 2>/dev/null | head -1); [ -n "$f" ] && tail -n 300 "$f"' \
      | grep -q 'registration has been deleted'; then
    log "ALERT GitHub removed runner $NAME: re-register with RUNNER_TOKEN=... $0 register"; rc=1
  fi
  pct exec "$CT" -- curl -fsS -m 10 -o /dev/null https://api.github.com || { log "ALERT CT $CT cannot reach api.github.com"; rc=1; }
  [ "$rc" = 0 ] && log "OK: CT $CT running, $svc active"
  return "$rc"
}
case "${1:-}" in
setup)
  install -d -m 700 -o "$RUID" -g "$RUID" "$LAB_DIR/ci/in"; install -d -m 755 -o root -g root "$LAB_DIR/ci/out"
  firewall
  cat > $U/mmn-lab-ci.path <<EOF
[Unit]
Description=MishMesh lab: deploy request from the GitHub runner
[Path]
PathExists=$LAB_DIR/ci/in/request
[Install]
WantedBy=paths.target
EOF
  cat > $U/mmn-lab-ci.service <<EOF
[Unit]
Description=MishMesh lab: handle a deploy request from the GitHub runner
[Service]
Type=oneshot
ExecStart=$HERE/mmn-lab-ci-host.sh
TimeoutStartSec=3h
EOF
  systemctl daemon-reload; systemctl enable --now mmn-lab-ci.path
  if ! pct status "$CT" >/dev/null 2>&1; then
    T=$(pveam available --section system | awk '/debian-13-standard_.*_amd64/ {print $2}' | sort -V | tail -1)
    pveam list local | grep -q "$T" || pveam download local "$T"
    pct create "$CT" "local:vztmpl/$T" --hostname "$NAME" --unprivileged 1 --cores 1 --memory "${LAB_CI_MEM:-1024}" --swap 512 \
      --rootfs "$LAB_STORAGE:${LAB_CI_DISK_GB:-6}" --net0 "name=eth0,bridge=${LAB_CI_BRIDGE:-vmbr0},ip=dhcp,ip6=manual" \
      --onboot 1 --features nesting=1 --tags mmn-lab --description "MishMesh lab GitHub runner $NAME (internet only, no Proxmox rights)" \
      --mp0 "$LAB_DIR/ci/in,mp=/lab-ci/in" --mp1 "$LAB_DIR/ci/out,mp=/lab-ci/out,ro=1"
  fi
  pct status "$CT" | grep -q running || pct start "$CT"; sleep 8
  pct exec "$CT" -- bash -c 'apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq curl python3 ca-certificates >/dev/null
    id runner >/dev/null 2>&1 || useradd -m -u 1000 -s /bin/bash runner'
  pct exec "$CT" -- su runner -c 'test -w /lab-ci/in && ! test -w /lab-ci/out' && log "mounts OK (in: rw, out: ro)"
  pct exec "$CT" -- bash -c "curl -fsS -m 10 -o /dev/null https://api.github.com && echo 'internet: OK'; ping -c1 -W2 ${LAB_MGMT_HOST_IP:-10.241.11.1} >/dev/null 2>&1 && echo 'ISOLATION BROKEN' || echo 'private ranges: blocked'"
  watchdog_units
  log "CT $CT ready; next: RUNNER_TOKEN=... $0 register" ;;
register)
  : "${RUNNER_TOKEN:?RUNNER_TOKEN (registration token, valid 1 h) in the environment}"
  pct exec "$CT" -- su - runner -c 'set -e; mkdir -p ~/actions-runner; cd ~/actions-runner
    [ -x ./config.sh ] || { J=$(curl -fsSL -m 30 https://api.github.com/repos/actions/runner/releases/latest)
      read -r URL DIG <<<"$(echo "$J" | python3 -c "import json,sys; a=[x for x in json.load(sys.stdin)[\"assets\"] if x[\"name\"].startswith(\"actions-runner-linux-x64-\") and x[\"name\"].endswith(\".tar.gz\")][0]; print(a[\"browser_download_url\"], a.get(\"digest\",\"\"))")"
      curl -fsSL -m 600 -o r.tgz "$URL"; [ -n "$DIG" ] && echo "${DIG#sha256:}  r.tgz" | sha256sum -c -; tar xzf r.tgz; rm r.tgz; }'
  pct exec "$CT" -- bash -c 'cd /home/runner/actions-runner && ./bin/installdependencies.sh >/dev/null'
  printf '%s' "$RUNNER_TOKEN" | pct exec "$CT" -- su - runner -c "cd ~/actions-runner && ./config.sh --unattended --replace --url https://github.com/$LAB_REPO \
    --token \"\$(cat)\" --name $NAME --labels mmn-bench,$NAME --no-default-labels --work _work >/dev/null && echo registered"
  pct exec "$CT" -- bash -c 'cd /home/runner/actions-runner && { ./svc.sh install runner >/dev/null 2>&1 || true; ./svc.sh start >/dev/null; }'
  log "runner $NAME (labels mmn-bench,$NAME) installed; credential in CT $CT:/home/runner/actions-runner/.credentials*" ;;
watchdog-install) watchdog_units; log "watchdog on: mmn-lab-runner-watchdog.timer, every 5 min" ;;
watchdog) watchdog ;;
timer-off) systemctl disable --now mmn-lab-update.timer; log "hourly timer off: GitHub (lab-bench.yml) starts updates" ;;
timer-on) systemctl enable --now mmn-lab-update.timer; log "hourly timer on" ;;
*) sed -n '3,12p' "$0"; exit 2 ;;
esac
