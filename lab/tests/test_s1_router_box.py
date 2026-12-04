# SPDX-License-Identifier: GPL-3.0-or-later
"""Scenario 1: any stock router + a microcomputer (Box) on Ethernet.

    phone ))) stock router (AP only, bridged) ==eth== Box (DHCP, MMN services)

The router keeps no IP services of its own: this is the target state that the
router drivers apply (see drivers/src/mmn_drivers/plan.py).
"""

from mmnlab import lab
from mmnlab.roles import Role

SSID, PSK = "MMN-s1", "mmn-test-key-1"


def test_phone_reaches_box_through_stock_router(lab_ready: None) -> None:
    with lab("s1", radios=2) as lb:
        router = lb.node("router", Role.AP)
        box = lb.node("box", Role.MANAGER)
        phone = lb.node("phone", Role.CLIENT)

        lb.cable(router, "lan1", box, "eth0")
        router.add_radio("wlan0")
        router.sh("ip link add br-lan type bridge && ip link set lan1 master br-lan && ip link set br-lan up")
        router.ap("wlan0", SSID, PSK, channel=6, bridge="br-lan")
        box.dhcp_server("eth0", "10.42.1.1/24")

        phone.add_radio("wlan0")
        phone.station("wlan0", SSID, PSK)
        ip = phone.dhcp_client("wlan0")

        assert ip.startswith("10.42.1."), ip
        assert phone.ping("10.42.1.1")
        # AP-only: the router itself has no address and serves no DHCP.
        assert "inet " not in router.out("ip -4 addr show dev br-lan")
