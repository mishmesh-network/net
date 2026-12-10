#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Armbian boards (Orange Pi, Banana Pi, Luckfox...): run in the chroot by customize.sh.
# Makes an Armbian minimal image behave like the Raspberry Pi image: NetworkManager,
# mm.local over Avahi, no SSH and no default password, no console first-login wizard.
set -euxo pipefail
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
apt-get install -y --no-install-recommends network-manager wpasupplicant avahi-daemon libnss-mdns
dpkg -s avahi-daemon network-manager >/dev/null
# NetworkManager is the only network manager (Armbian minimal ships netplan -> systemd-networkd).
rm -f /etc/netplan/*.yaml
printf 'network:\n  version: 2\n  renderer: NetworkManager\n' > /etc/netplan/01-mm.yaml; chmod 600 /etc/netplan/01-mm.yaml
systemctl disable systemd-networkd.service systemd-networkd.socket systemd-networkd-wait-online.service 2>/dev/null || true
systemctl enable NetworkManager.service avahi-daemon.service
# Avahi answers mDNS (mm.local); keep systemd-resolved from binding port 5353 too.
install -d /etc/systemd/resolved.conf.d
printf '[Resolve]\nMulticastDNS=no\nLLMNR=no\n' > /etc/systemd/resolved.conf.d/mm.conf
# Armbian enables SSH with root password 1234 and asks for a new one on first login.
# MishMesh nodes are set up in the web panel only: SSH off, root locked, no wizard.
systemctl disable ssh.service 2>/dev/null || true
passwd -l root
rm -f /root/.not_logged_in_yet
# Hostname: Armbian puts the board name next to 127.0.1.1.
sed -i 's/^127\.0\.1\.1.*/127.0.1.1\tmm/' /etc/hosts
# No FAT boot partition: mm.conf and mm/provision.json live in /boot/firmware on the root
# file system. A bind mount onto itself makes /boot/firmware show up in /proc/mounts with
# the root partition as source, so the agent finds the disk that holds the provisioning slot.
install -d /boot/firmware
grep -q ' /boot/firmware ' /etc/fstab || echo '/boot/firmware /boot/firmware none bind 0 0' >> /etc/fstab
true
