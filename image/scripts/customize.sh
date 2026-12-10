#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Runs INSIDE the image (chroot) during the build. Installs the MishMesh packages
# and enables the MishMesh services. Inputs are in /tmp/mm (copied by build.sh).
set -euxo pipefail
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
SUITE="${DEBIAN_SUITE:-trixie}"

# ZeroTier from its official repository (key checked by build.sh).
install -d -m 755 /etc/apt/keyrings
install -m 644 /tmp/mm/zerotier.gpg /etc/apt/keyrings/zerotier.gpg
echo "deb [signed-by=/etc/apt/keyrings/zerotier.gpg] http://download.zerotier.com/debian/${SUITE} ${SUITE} main" \
	> /etc/apt/sources.list.d/zerotier.list

apt-get update
apt-get install -y --no-install-recommends \
	zerotier-one yggdrasil batctl avahi-utils iw rfkill wireless-regdb

# mm-agent
install -m 755 /tmp/mm/mm-agent /usr/bin/mm-agent
mm-agent -version

# Services: MishMesh on; ZeroTier and Yggdrasil off until the node is set up
# (a LAN-mode node makes no outside connections). No console login wizard:
# the node is set up in the web panel; Raspberry Pi Imager's OS
# customisation (cloud-init) still works for users who want SSH.
systemctl enable mm-boot.service mm-panel.service mm-mdns-alias.service
systemctl disable zerotier-one.service yggdrasil.service || true
systemctl disable userconfig.service || true
# ZeroTier creates its identity on first start; make sure none is baked in.
rm -f /var/lib/zerotier-one/identity.public /var/lib/zerotier-one/identity.secret

# Default hostname until mm-agent boot renames it to mm-xxxx.
echo mm > /etc/hostname
sed -i 's/\braspberrypi\b/mm/g' /etc/hosts

# Board-specific steps (image/boards/<board>.customize.sh), e.g. NetworkManager on x86.
if [ -f /tmp/mm/board.sh ]; then bash /tmp/mm/board.sh; fi

apt-get clean
rm -rf /var/lib/apt/lists/* /var/cache/apt/*.bin
dpkg-query -W -f='${Package}\t${Version}\t${Architecture}\n' > /tmp/mm/packages.tsv
