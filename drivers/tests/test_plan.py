# SPDX-License-Identifier: GPL-3.0-or-later
import pytest

from mmn_drivers import RouterPlan


def test_defaults_are_safe() -> None:
    plan = RouterPlan(ssid="MMN-4f2a", wifi_key="correct horse battery")
    assert plan.access_point_mode
    assert not (plan.dhcp_enabled or plan.wan_enabled or plan.wps_enabled)
    assert not plan.remote_admin_enabled
    assert len(plan.new_admin_password) >= 20


def test_admin_password_not_in_repr() -> None:
    plan = RouterPlan(ssid="MMN-4f2a", wifi_key="correct horse battery")
    assert plan.new_admin_password not in repr(plan)


@pytest.mark.parametrize(
    ("kwargs", "message"),
    [
        ({"ssid": "HomeWiFi", "wifi_key": "12345678"}, "SSID"),
        ({"ssid": "MMN-1", "wifi_key": "short"}, "WPA key"),
        ({"ssid": "MMN-1", "wifi_key": "12345678", "channel_24ghz": 3}, "channel"),
    ],
)
def test_validation(kwargs: dict[str, object], message: str) -> None:
    with pytest.raises(ValueError, match=message):
        RouterPlan(**kwargs)  # type: ignore[arg-type]
