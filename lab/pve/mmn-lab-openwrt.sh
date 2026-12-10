#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Create the lab's stand-in "stock router": an OpenWrt x86-64 VM with the host's
# WiFi card passed through, so it broadcasts a real MM-xxxx network.
# Usage: mmn-lab-openwrt.sh            (reads /etc/mmn-lab/lab.env and $LAB_ROUTER_ENV)
#   eth0 = LAN  -> $LAB_BR_TEST  (static $ROUTER_IP/24, no DHCP: the Box serves DHCP, scenario S1)
#   eth1 = WAN  -> $LAB_OWRT_WAN_BR (DHCP; only for package installs, the MishMesh plan turns it off)
#   eth2 = mgmt -> $LAB_BR_MGMT  ($LAB_OWRT_MGMT_IP, SSH and LuCI for the lab admin)
# Root password = ROUTER_PASSWORD (the Box gets the same value in its provisioning payload).
# SSH: public keys from $LAB_SSH_KEYS_FILE. WiFi: PCI device $LAB_WIFI_PCI (optional).
set -euo pipefail
# shellcheck source=lab/pve/lab.env.example
. "${MMN_LAB_ENV:-/etc/mmn-lab/lab.env}"
set -a
# shellcheck source=/dev/null
. "$LAB_ROUTER_ENV"
set +a
log() { echo "[mmn-lab-openwrt] $*"; }
V="${LAB_OWRT_VERSION:-25.12.6}"; ID="$LAB_OWRT_VMID"
D="$LAB_DIR/openwrt/$V"; F="openwrt-$V-x86-64-generic-ext4-combined.img"
qm status "$ID" >/dev/null 2>&1 && { log "VM $ID exists, nothing to do"; exit 0; }
mkdir -p "$D"; cd "$D"
B="https://downloads.openwrt.org/releases/$V/targets/x86/64"
[ -s "$F.gz" ] || curl -fsSLO "$B/$F.gz"
curl -fsSL "$B/sha256sums" | grep " \*$F.gz\$" | sed 's/ \*/  /' > "$F.gz.sha256"; sha256sum -c "$F.gz.sha256"
gzip -dc "$F.gz" > "$F" 2>/dev/null || [ $? -eq 2 ]  # OpenWrt images carry trailing metadata (gzip exit 2)
L=$(losetup -fP --show "$F"); M=$(mktemp -d); trap 'umount "$M" 2>/dev/null; losetup -d "$L"; rmdir "$M"' EXIT
mount "${L}p2" "$M"
HASH=$(python3 -c 'import crypt,os,sys; print(crypt.crypt(sys.argv[1], crypt.mksalt(crypt.METHOD_SHA512)))' "$ROUTER_PASSWORD" 2>/dev/null || openssl passwd -6 "$ROUTER_PASSWORD")
sed -i "s|^root:[^:]*:|root:$HASH:|" "$M/etc/shadow"
[ -s "${LAB_SSH_KEYS_FILE:-/nonexistent}" ] && install -m 600 "$LAB_SSH_KEYS_FILE" "$M/etc/dropbear/authorized_keys"
cat > "$M/etc/uci-defaults/90-mmn-lab" <<EOF
# MishMesh lab stand-in router (first boot only)
uci set network.lan.ipaddr='$ROUTER_IP'
uci set network.lan.netmask='255.255.255.0'
uci set network.wan.device='eth1'; uci set network.wan6.device='eth1'
uci set network.mgmt=interface; uci set network.mgmt.device='eth2'; uci set network.mgmt.proto='static'
uci set network.mgmt.ipaddr='$LAB_OWRT_MGMT_IP'; uci set network.mgmt.netmask='255.255.255.0'
uci set dhcp.lan.ignore='1'  # the Box is the DHCP server (scenario S1)
uci add firewall zone >/dev/null; uci set firewall.@zone[-1].name='mgmt'; uci set firewall.@zone[-1].network='mgmt'
uci set firewall.@zone[-1].input='ACCEPT'; uci set firewall.@zone[-1].output='ACCEPT'; uci set firewall.@zone[-1].forward='REJECT'
uci set system.@system[0].hostname='$LAB_OWRT_NAME'
uci commit
exit 0
EOF
[ -n "${LAB_WIFI_PCI:-}" ] && cat > "$M/etc/rc.local" <<'EOF'
# MishMesh lab: first boot with a WiFi card: install the driver, firmware and hostapd, then reboot once
if [ ! -e /etc/mmn-lab-wifi-done ]; then
  ( for i in $(seq 1 30); do apk update >/dev/null 2>&1 && break; sleep 10; done
    apk add kmod-iwlwifi iwlwifi-firmware-iwl7260 wpad-basic-mbedtls iw >/tmp/mmn-lab-apk.log 2>&1 || exit 0
    rm -f /etc/config/wireless; wifi config
    uci set wireless.radio0.band=2g; uci set wireless.radio0.channel=6; uci set wireless.radio0.htmode=HT20; uci set wireless.radio0.country=PL; uci commit wireless
    touch /etc/mmn-lab-wifi-done; reboot ) &
fi
exit 0
EOF
sync; umount "$M"
qm create "$ID" --name "$LAB_OWRT_NAME" --ostype l26 --cores 1 --memory 256 --onboot 1 --tags mmn-lab \
  --description "MishMesh lab stand-in stock router (OpenWrt $V). LAN on $LAB_BR_TEST, WAN on ${LAB_OWRT_WAN_BR}, mgmt $LAB_OWRT_MGMT_IP." \
  --net0 "virtio,bridge=$LAB_BR_TEST" --net1 "virtio,bridge=$LAB_OWRT_WAN_BR" --net2 "virtio,bridge=$LAB_BR_MGMT" \
  --serial0 socket --scsihw virtio-scsi-single
qm importdisk "$ID" "$D/$F" "$LAB_STORAGE" >/dev/null
qm set "$ID" --scsi0 "$LAB_STORAGE:vm-$ID-disk-0" --boot order=scsi0 >/dev/null
[ -n "${LAB_WIFI_PCI:-}" ] && qm set "$ID" --hostpci0 "$LAB_WIFI_PCI" >/dev/null && log "WiFi $LAB_WIFI_PCI passed through"
rm -f "$D/$F"; qm start "$ID"; log "OK: VM $ID started; next: mmn-lab-openwrt-setup (packages + radio)"
