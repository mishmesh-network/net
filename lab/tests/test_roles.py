"""Role model rules from the 2026-12-04 proposal (no root needed)."""

from mmnlab.roles import Role, can


def test_stock_router_is_ap_only() -> None:
    assert can("stock-router", Role.AP)
    assert not can("stock-router", Role.MANAGER)


def test_box_with_wifi_card_can_be_ap_and_manager_at_once() -> None:
    assert can("box-wifi", Role.AP, Role.MANAGER)


def test_bridge_needs_more_than_one_medium() -> None:
    assert not can("box-wifi", Role.BRIDGE)
    assert can("box-multi", Role.AP, Role.MANAGER, Role.BRIDGE)
