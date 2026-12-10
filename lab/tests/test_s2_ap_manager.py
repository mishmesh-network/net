# SPDX-License-Identifier: GPL-3.0-or-later
"""Scenario 2: a microcomputer with a software-managed WiFi card.

    phone ))) Box B [AP + manager] ))) Box A [AP] -- MishMesh services

Box B joins Box A's network as a WiFi client (manager role) and emits its own
MishMesh network at the same time (AP role), with a second radio.
"""

from mmlab import lab
from mmlab.roles import Role

PSK = "mm-test-key-2"


def test_manager_extends_network_to_phone(lab_ready: None) -> None:
    with lab("s2", radios=4) as lb:
        box_a = lb.node("boxA", Role.AP)
        box_b = lb.node("boxB", Role.MANAGER)
        phone = lb.node("phone", Role.CLIENT)

        box_a.add_radio("wlan0")
        box_a.ap("wlan0", "MM-s2-a", PSK, channel=1)
        box_a.dhcp_server("wlan0", "10.42.1.1/24")

        box_b.add_radio("up0")
        box_b.station("up0", "MM-s2-a", PSK)
        assert box_b.dhcp_client("up0").startswith("10.42.1.")
        box_b.add_radio("wlan0")
        box_b.ap("wlan0", "MM-s2-b", PSK, channel=11)
        box_b.dhcp_server("wlan0", "10.42.2.1/24")
        box_b.forward(nat_out="up0")

        phone.add_radio("wlan0")
        phone.station("wlan0", "MM-s2-b", PSK)
        assert phone.dhcp_client("wlan0").startswith("10.42.2.")
        assert phone.ping("10.42.2.1"), "phone -> its own AP"
        assert phone.ping("10.42.1.1"), "phone -> upstream Box through the manager"
