"""Roles used by the lab, with the names proposed on 2026-12-04.

Names are not final (see docs/architecture/node-roles.md). Tests refer to roles
only through this module, so a rename touches one file.
"""

from __future__ import annotations

from enum import Enum


class Role(str, Enum):
    CLIENT = "client"  # phone or laptop that joins an MMN WiFi network
    AP = "ap"  # emits the MMN WiFi network ("node", "Access Point")
    MANAGER = "manager"  # joins other APs or islands as a WiFi client (uplink)
    BRIDGE = "bridge"  # links islands over several media (WiFi, Ethernet, internet, radio)


ISLAND = "island"  # not a device role: two or more points that talk to each other


# What each kind of device can do. A stock router can only emit WiFi; a Box
# with a software-managed WiFi card can be AP and manager at once.
CAPABILITIES: dict[str, frozenset[Role]] = {
    "stock-router": frozenset({Role.AP}),
    "box-wired": frozenset({Role.BRIDGE}),  # microcomputer behind a router, Ethernet only
    "box-wifi": frozenset({Role.AP, Role.MANAGER}),
    "box-multi": frozenset({Role.AP, Role.MANAGER, Role.BRIDGE}),  # 2+ radios / eth / LoRa
    "phone": frozenset({Role.CLIENT, Role.MANAGER, Role.AP}),
    "laptop": frozenset({Role.CLIENT}),
}


def can(device: str, *roles: Role) -> bool:
    """True if ``device`` can take all ``roles`` at the same time."""
    return set(roles) <= CAPABILITIES[device]
