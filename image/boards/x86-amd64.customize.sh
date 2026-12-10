#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# x86-amd64 board steps, run in the chroot by customize.sh. MM_DISK is the whole
# image as a loop device (build.sh), for the BIOS GRUB re-install.
set -euxo pipefail
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
# The agent drives the network with NetworkManager, as on Raspberry Pi OS; Avahi for mm.local.
apt-get install -y --no-install-recommends network-manager wpasupplicant avahi-daemon libnss-mdns qemu-guest-agent
dpkg -s avahi-daemon network-manager >/dev/null
# NetworkManager is the only network manager: netplan renders to it, cloud-init
# leaves the network and the hostname (mm-xxxx) alone.
rm -f /etc/netplan/*.yaml
printf 'network:\n  version: 2\n  renderer: NetworkManager\n' > /etc/netplan/01-mm.yaml; chmod 600 /etc/netplan/01-mm.yaml
printf 'network: {config: disabled}\npreserve_hostname: true\n' > /etc/cloud/cloud.cfg.d/99-mm.cfg
systemctl disable systemd-networkd.service systemd-networkd.socket systemd-networkd-wait-online.service 2>/dev/null || true
systemctl enable NetworkManager.service avahi-daemon.service
# The agent reads provisioning from the disk that holds /boot/firmware and the file
# /boot/firmware/mm/provision.json; on x86 that is the EFI partition (also at /boot/efi).
install -d /boot/firmware
grep -q ' /boot/firmware ' /etc/fstab || echo '/boot/efi /boot/firmware none bind,x-systemd.requires-mounts-for=/boot/efi 0 0' >> /etc/fstab
# Serial console for Proxmox and headless VMs (already on the kernel command line of the Debian image).
systemctl enable serial-getty@ttyS0.service
# Re-install GRUB for BIOS into the moved BIOS boot partition. The EFI loader (signed shim) stays as shipped.
[ -n "${MM_DISK:-}" ] && grub-install --target=i386-pc --boot-directory=/boot --modules="part_gpt ext2" "$MM_DISK"  # the chroot cannot probe the partition map
true
