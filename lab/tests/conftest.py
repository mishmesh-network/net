# SPDX-License-Identifier: GPL-3.0-or-later
"""Shared fixtures. Lab tests need root and mac80211_hwsim; they skip elsewhere
unless MMNLAB_REQUIRE=1 (set in CI), in which case a missing tool is a failure."""

from __future__ import annotations

import os
import shutil

import pytest

from mmnlab import hwsim_available

TOOLS = ("ip", "iw", "hostapd", "wpa_supplicant", "dnsmasq", "udhcpc", "batctl", "wg", "yggdrasil", "tc")


def _missing() -> list[str]:
    missing = [t for t in TOOLS if shutil.which(t) is None]
    if os.geteuid() != 0:
        missing.append("root")
    if not hwsim_available():
        missing.append("mac80211_hwsim")
    return missing


@pytest.fixture(scope="session")
def lab_ready() -> None:
    missing = _missing()
    if missing:
        msg = "lab needs: " + ", ".join(missing)
        if os.environ.get("MMNLAB_REQUIRE") == "1":
            pytest.fail(msg)
        pytest.skip(msg)
