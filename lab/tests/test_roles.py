# SPDX-License-Identifier: GPL-3.0-or-later
"""Function rules from docs/architecture/core-model.md (no root needed)."""

from mmnlab.roles import Role, can


def test_spot_is_ap_only() -> None:
    assert can("spot", Role.AP)
    assert not can("spot", Role.MANAGER)


def test_box_with_wifi_card_can_be_ap_and_manager_at_once() -> None:
    assert can("box-wifi", Role.AP, Role.MANAGER)


def test_every_box_is_a_manager() -> None:
    assert can("box-wired", Role.MANAGER)


def test_bridge_needs_more_than_one_medium() -> None:
    assert not can("box-wifi", Role.BRIDGE)
    assert can("box-multi", Role.AP, Role.MANAGER, Role.BRIDGE)
