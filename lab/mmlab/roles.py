# SPDX-License-Identifier: GPL-3.0-or-later
"""Functions (roles) used by the lab, as in docs/architecture/core-model.md.

Tests refer to functions only through this module, so a rename touches one file.
Element names (Spot, Box, Anchor ...) are in docs/architecture/node-roles.md.
"""

from __future__ import annotations

from enum import Enum


class Role(str, Enum):
    CLIENT = "client"  # phone or laptop that joins a MishMesh WiFi network
    AP = "ap"  # emits the MishMesh WiFi network ("node", "Access Point")
    MANAGER = "manager"  # runs mm-agent: configures Spots, opens links to other nodes
    BRIDGE = "bridge"  # links islands or MishMesh transports (5 GHz PtP, WireGuard, LoRa)
    GATEWAY = "gateway"  # links MishMesh to a foreign network (MeshCore, Meshtastic, SMS ...)


ISLAND = "island"  # not a device role: two or more points that talk to each other


# What each kind of device can do. A stock router (Spot) can only emit WiFi;
# a Box is always a manager and adds AP, bridge or gateway when its hardware allows.
CAPABILITIES: dict[str, frozenset[Role]] = {
    "spot": frozenset({Role.AP}),  # stock router
    "box-wired": frozenset({Role.MANAGER}),  # microcomputer behind a Spot, Ethernet only
    "box-wifi": frozenset({Role.AP, Role.MANAGER}),
    "box-multi": frozenset({Role.AP, Role.MANAGER, Role.BRIDGE, Role.GATEWAY}),  # 2+ radios / eth / LoRa
    "phone": frozenset({Role.CLIENT, Role.MANAGER, Role.AP, Role.GATEWAY}),
    "laptop": frozenset({Role.CLIENT}),
}


def can(device: str, *roles: Role) -> bool:
    """True if ``device`` can take all ``roles`` at the same time."""
    return set(roles) <= CAPABILITIES[device]
