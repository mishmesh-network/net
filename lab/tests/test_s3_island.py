# SPDX-License-Identifier: GPL-3.0-or-later
"""Scenario 3: an island of three Boxes meshing over 802.11s + batman-adv.

Each Box has a mesh radio and an AP radio. The test checks that the island
forms, that a phone on one Box reaches the far Box, and that the island heals
when a Box goes away.
"""

from mmnlab import lab, wait_until
from mmnlab.roles import ISLAND, Role

PSK = "mmn-test-key-3"


def _neighbours(box) -> int:  # type: ignore[no-untyped-def]
    out = box.sh("batctl meshif bat0 neighbors -H", check=False).stdout
    return len([line for line in out.splitlines() if line.strip()])


def test_island_mesh_forms_and_heals(lab_ready: None) -> None:
    with lab("s3", radios=7) as lb:
        boxes = []
        for i in (1, 2, 3):
            b = lb.node(f"box{i}", Role.AP, island="A")
            b.add_radio("wlan0")
            b.mesh("mesh0", f"mmn-{ISLAND}-a", freq=2412)
            b.batman("mesh0")
            b.sh(f"ip addr add 10.99.0.{i}/24 dev bat0")
            b.ap("wlan0", f"MMN-s3-{i}", PSK, channel=6)
            b.dhcp_server("wlan0", f"10.42.{i}.1/24")
            b.forward()
            boxes.append(b)
        # Static routes stand in for the agent until it distributes them.
        for i, b in enumerate(boxes, 1):
            for j in (1, 2, 3):
                if j != i:
                    b.sh(f"ip route add 10.42.{j}.0/24 via 10.99.0.{j}")

        for b in boxes:
            wait_until(f"{b.name} sees 2 mesh neighbours", lambda b=b: _neighbours(b) >= 2, timeout=40)

        phone = lb.node("phone", Role.CLIENT)
        phone.add_radio("wlan0")
        phone.station("wlan0", "MMN-s3-1", PSK)
        phone.dhcp_client("wlan0")
        assert phone.ping("10.99.0.3"), "phone on box1 -> box3 across the island"

        lb.remove(boxes[1])
        assert boxes[0].ping("10.99.0.3", timeout=40), "island heals without box2"
