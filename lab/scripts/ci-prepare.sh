#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Prepare an Ubuntu 24.04 machine (GitHub runner or your laptop VM) for the lab.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
sudo apt-get update -qq
sudo apt-get install -y -qq --no-install-recommends \
  iproute2 iw hostapd wpasupplicant dnsmasq-base udhcpc batctl \
  wireguard-tools yggdrasil iptables iputils-ping python3-pip \
  unbound bind9-dnsutils curl openssl
# The yggdrasil package starts a system-wide service; the lab runs its own.
sudo systemctl disable --now yggdrasil 2>/dev/null || true
# Same for unbound: scenario 8 (MM root names) starts its own per node.
sudo systemctl disable --now unbound 2>/dev/null || true
# Ubuntu confines unbound with AppArmor to /etc/unbound; the lab keeps its
# config and zone in a temporary directory, so unload that profile here.
if [ -f /etc/apparmor.d/usr.sbin.unbound ]; then
  sudo apparmor_parser -R /etc/apparmor.d/usr.sbin.unbound 2>/dev/null || true
fi
# mac80211_hwsim and batman-adv live in linux-modules-extra on Ubuntu kernels.
if ! modinfo mac80211_hwsim >/dev/null 2>&1 || ! modinfo batman-adv >/dev/null 2>&1; then
  sudo apt-get install -y -qq "linux-modules-extra-$(uname -r)"
fi
sudo modprobe batman-adv
sudo modprobe mac80211_hwsim radios=0 && sudo modprobe -r mac80211_hwsim
echo "lab ready on kernel $(uname -r)"
