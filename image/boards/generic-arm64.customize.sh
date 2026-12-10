#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# generic-arm64 board steps (Debian cloud image, UEFI), run in the chroot by customize.sh.
set -euxo pipefail
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
# The agent drives the network with NetworkManager, as on Raspberry Pi OS; Avahi for mm.local.
apt-get install -y --no-install-recommends network-manager wpasupplicant avahi-daemon libnss-mdns qemu-guest-agent
dpkg -s avahi-daemon network-manager >/dev/null
rm -f /etc/netplan/*.yaml
printf 'network:\n  version: 2\n  renderer: NetworkManager\n' > /etc/netplan/01-mm.yaml; chmod 600 /etc/netplan/01-mm.yaml
install -d /etc/cloud/cloud.cfg.d
printf 'network: {config: disabled}\npreserve_hostname: true\n' > /etc/cloud/cloud.cfg.d/99-mm.cfg
systemctl disable systemd-networkd.service systemd-networkd.socket systemd-networkd-wait-online.service 2>/dev/null || true
systemctl enable NetworkManager.service avahi-daemon.service
# Provisioning slot and mm.conf: the EFI partition, mounted at /boot/efi and bound to /boot/firmware.
install -d /boot/firmware
grep -q ' /boot/firmware ' /etc/fstab || echo '/boot/efi /boot/firmware none bind,x-systemd.requires-mounts-for=/boot/efi 0 0' >> /etc/fstab
# Serial console of QEMU "virt" and most arm64 servers.
systemctl enable serial-getty@ttyAMA0.service
true
