#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Runs INSIDE the image (chroot) during the build. Installs the MMN packages
# and enables the MMN services. Inputs are in /tmp/mmn (copied by build.sh).
set -euxo pipefail
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
SUITE="${DEBIAN_SUITE:-trixie}"

# ZeroTier from its official repository (key checked by build.sh).
install -d -m 755 /etc/apt/keyrings
install -m 644 /tmp/mmn/zerotier.gpg /etc/apt/keyrings/zerotier.gpg
echo "deb [signed-by=/etc/apt/keyrings/zerotier.gpg] http://download.zerotier.com/debian/${SUITE} ${SUITE} main" \
	> /etc/apt/sources.list.d/zerotier.list

apt-get update
apt-get install -y --no-install-recommends \
	zerotier-one yggdrasil batctl avahi-utils iw rfkill wireless-regdb

# mmn-agent
install -m 755 /tmp/mmn/mmn-agent /usr/bin/mmn-agent
mmn-agent -version

# Services: MMN on; ZeroTier and Yggdrasil off until the node is set up
# (a LAN-mode node makes no outside connections). No console login wizard:
# the node is set up in the web panel; Raspberry Pi Imager's OS
# customisation (cloud-init) still works for users who want SSH.
systemctl enable mmn-boot.service mmn-panel.service mmn-mdns-alias.service
systemctl disable zerotier-one.service yggdrasil.service || true
systemctl disable userconfig.service || true
# ZeroTier creates its identity on first start; make sure none is baked in.
rm -f /var/lib/zerotier-one/identity.public /var/lib/zerotier-one/identity.secret

# Default hostname until mmn-agent boot renames it to mmn-xxxx.
echo mmn > /etc/hostname
sed -i 's/\braspberrypi\b/mmn/g' /etc/hosts

# Board-specific steps (image/boards/<board>.customize.sh), e.g. NetworkManager on x86.
if [ -f /tmp/mmn/board.sh ]; then bash /tmp/mmn/board.sh; fi

apt-get clean
rm -rf /var/lib/apt/lists/* /var/cache/apt/*.bin
dpkg-query -W -f='${Package}\t${Version}\t${Architecture}\n' > /tmp/mmn/packages.tsv
