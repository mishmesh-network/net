# SPDX-License-Identifier: GPL-3.0-or-later
"""The settings the MMN Box applies to a stock router."""

from __future__ import annotations

import secrets
from dataclasses import dataclass, field

_ALLOWED_24GHZ = (1, 6, 11)


@dataclass(frozen=True)
class RouterPlan:
    """Target configuration for a stock router used as an MMN access point.

    The plan never contains the user's current admin password; that stays in
    the Box's local credential store and is never logged.
    """

    ssid: str
    wifi_key: str
    channel_24ghz: int = 6
    channel_5ghz: int | None = 36
    access_point_mode: bool = True
    dhcp_enabled: bool = False
    wan_enabled: bool = False
    wps_enabled: bool = False
    remote_admin_enabled: bool = False
    new_admin_password: str = field(default_factory=lambda: secrets.token_urlsafe(18), repr=False)

    def __post_init__(self) -> None:
        if not self.ssid.startswith("MMN-"):
            raise ValueError("SSID must start with 'MMN-'")
        if not 8 <= len(self.wifi_key) <= 63:
            raise ValueError("WPA key must be 8 to 63 characters")
        if self.channel_24ghz not in _ALLOWED_24GHZ:
            raise ValueError("2.4 GHz channel must be 1, 6 or 11")
