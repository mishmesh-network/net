# SPDX-License-Identifier: GPL-3.0-or-later
"""Scenario 4: two islands joined by bridges over the internet.

    island A: a1 ~mesh~ bridgeA ==WireGuard over "internet"== bridgeB ~mesh~ b1 :island B

Inside each island: 802.11s + batman-adv. Between islands: WireGuard. On top of
everything: Yggdrasil, which finds a1 -> b1 across both islands by itself
(multicast peering on bat0, static peering over the tunnel). The internet link
gets 40 ms latency and 2 % loss.
"""

from mmnlab import lab
from mmnlab.roles import Role


def test_islands_talk_through_bridges(lab_ready: None) -> None:
    with lab("s4", radios=4) as lb:
        a1 = lb.node("a1", Role.AP, island="A")
        ba = lb.node("bridgeA", Role.BRIDGE, island="A")
        bb = lb.node("bridgeB", Role.BRIDGE, island="B")
        b1 = lb.node("b1", Role.AP, island="B")

        islands = ((a1, "mmn-a", 2412), (ba, "mmn-a", 2412), (bb, "mmn-b", 2462), (b1, "mmn-b", 2462))
        for n, mesh_id, freq in islands:
            n.mesh("mesh0", mesh_id, freq=freq)
            n.batman("mesh0")

        lb.cable(ba, "wan", bb, "wan")
        ba.sh("ip addr add 192.0.2.1/24 dev wan")
        bb.sh("ip addr add 192.0.2.2/24 dev wan")
        lb.impair(ba, "wan", delay_ms=20, loss_pct=1)
        lb.impair(bb, "wan", delay_ms=20, loss_pct=1)

        ka = ba.wireguard("wg0", "10.200.0.1/30", port=51820)
        kb = bb.wireguard("wg0", "10.200.0.2/30", port=51820)
        ba.wg_peer("wg0", kb, "10.200.0.2/32", endpoint="192.0.2.2:51820")  # bridge A dials
        bb.wg_peer("wg0", ka, "10.200.0.1/32")  # bridge B waits
        assert ba.ping("10.200.0.2"), "WireGuard tunnel between bridges"

        ygg_a1 = a1.yggdrasil(multicast="^bat0$")
        ba.yggdrasil(multicast="^bat0$", listen=("tcp://10.200.0.1:12345",))
        bb.yggdrasil(multicast="^bat0$", peers=("tcp://10.200.0.1:12345",))
        ygg_b1 = b1.yggdrasil(multicast="^bat0$")

        assert ygg_a1.startswith("2") and ygg_b1.startswith("2")
        assert a1.ping(ygg_b1, timeout=90), "a1 (island A) -> b1 (island B) over Yggdrasil"
        assert b1.ping(ygg_a1, timeout=30), "and back"
