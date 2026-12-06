#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""router-apply driver for OpenWrt routers (LuCI ubus JSON-RPC), lab version.

Installed in the lab VM as /usr/libexec/mmn/router-apply. mmn-agent runs it with
MMN_ROUTER_IP, MMN_ROUTER_USER, MMN_ROUTER_PASSWORD, MMN_SSID, MMN_WIFI_KEY in the
environment (agent/internal/node, runDriver). It applies the MMN plan
(drivers/src/mmn_drivers/plan.py): every radio on, AP mode bridged to LAN, SSID
MMN-xxxx with WPA2-PSK, 2.4 GHz channel 6, WPS off, DHCP off, WAN off. Remote
administration stays off (OpenWrt's WAN zone rejects input by default; checked).
Not done here yet: replacing the admin password (MMN_KEEP_PASSWORD=0 to enable later).
Standard library only; no secret is printed.
"""

import json
import os
import sys
import time
import urllib.request

IP, USER, PW = (
    os.environ["MMN_ROUTER_IP"],
    os.environ.get("MMN_ROUTER_USER") or "root",
    os.environ["MMN_ROUTER_PASSWORD"],
)
SSID, KEY = os.environ["MMN_SSID"], os.environ["MMN_WIFI_KEY"]
URL = f"http://{IP}/ubus"
NULL = "0" * 32
_id = 0


def call(sid, obj, method, args=None):
    global _id
    _id += 1
    body = json.dumps(
        {"jsonrpc": "2.0", "id": _id, "method": "call", "params": [sid, obj, method, args or {}]}
    ).encode()
    with urllib.request.urlopen(
        urllib.request.Request(URL, body, {"Content-Type": "application/json"}), timeout=20
    ) as r:
        res = json.load(r)
    if "error" in res:
        raise RuntimeError(f"{obj}.{method}: {res['error'].get('message')}")
    code, *data = res["result"]
    if code != 0:
        raise RuntimeError(f"{obj}.{method}: ubus status {code}")
    return data[0] if data else {}


def main() -> int:
    sid = call(NULL, "session", "login", {"username": USER, "password": PW})["ubus_rpc_session"]
    print(f"logged in to OpenWrt at {IP}")
    board = call(sid, "system", "board")
    print(f"router: {board.get('model')} / {board.get('release', {}).get('description')}")
    wl = call(sid, "uci", "get", {"config": "wireless"}).get("values", {})
    radios = [k for k, v in wl.items() if v[".type"] == "wifi-device"]
    if not radios:
        print("FAIL: no WiFi radio on this router")
        return 2
    for r in radios:
        band = wl[r].get("band", "2g")
        call(
            sid,
            "uci",
            "set",
            {
                "config": "wireless",
                "section": r,
                "values": {
                    "disabled": "0",
                    "country": os.environ.get("MMN_WIFI_COUNTRY", "PL"),
                    **({"channel": "6"} if band == "2g" else {}),
                },
            },
        )
        ifs = [k for k, v in wl.items() if v[".type"] == "wifi-iface" and v.get("device") == r]
        for i in ifs:
            call(
                sid,
                "uci",
                "set",
                {
                    "config": "wireless",
                    "section": i,
                    "values": {
                        "mode": "ap",
                        "network": "lan",
                        "ssid": SSID,
                        "encryption": "psk2+ccmp",
                        "key": KEY,
                        "wps_pushbutton": "0",
                        "disabled": "0",
                    },
                },
            )
        print(f"radio {r} ({band}): {len(ifs)} AP interface(s) -> {SSID}")
    call(sid, "uci", "set", {"config": "dhcp", "section": "lan", "values": {"ignore": "1"}})
    net = call(sid, "uci", "get", {"config": "network"}).get("values", {})
    for w in ("wan", "wan6"):
        if w in net:
            call(sid, "uci", "set", {"config": "network", "section": w, "values": {"disabled": "1"}})
    fw = call(sid, "uci", "get", {"config": "firewall"}).get("values", {})
    open_wan = [
        k
        for k, v in fw.items()
        if v[".type"] == "rule"
        and v.get("src") == "wan"
        and v.get("target") == "ACCEPT"
        and v.get("dest_port") in ("22", "80", "443")
    ]
    print(
        "remote admin: "
        + (
            "WARNING open on WAN: " + ", ".join(open_wan)
            if open_wan
            else "closed (no WAN accept rule for 22/80/443)"
        )
    )
    try:
        call(
            sid, "uci", "apply", {"rollback": False}
        )  # commits the session's changes and reloads the services
    except RuntimeError as e:
        if "status 5" not in str(e):
            raise  # 5 = nothing to change: the router already has the plan
    time.sleep(15)
    st = call(
        sid, "luci-rpc", "getWirelessDevices"
    )  # same data as network.wireless status, allowed for LuCI sessions
    up = {r: s.get("up") for r, s in st.items()}
    ssids = sorted({i.get("config", {}).get("ssid") for s in st.values() for i in s.get("interfaces", [])})
    print(f"verify: radios up {up}, SSIDs {ssids}")
    if not all(up.values()) or SSID not in ssids:
        print("FAIL: WiFi not up with the MMN SSID")
        return 3
    print("OK: router is an MMN Spot (AP only)")
    return 0


class _Tee:  # mmn-agent 0.0.2 keeps the driver output out of its status and logs, so keep a copy
    def __init__(self, path):
        self.f = open(path, "a")  # noqa: SIM115 - kept open for the whole run
        self.f.write(f"--- {time.strftime('%Y-%m-%dT%H:%M:%S')}\n")

    def write(self, s):
        sys.__stdout__.write(s)
        self.f.write(s)
        self.f.flush()

    def flush(self):
        sys.__stdout__.flush()


if __name__ == "__main__":
    try:  # noqa: SIM105
        sys.stdout = _Tee(os.environ.get("MMN_DRIVER_LOG", "/var/log/mmn-router-apply.log"))
    except OSError:
        pass
    try:
        sys.exit(main())
    except Exception as e:
        print(f"FAIL: {e}")
        sys.exit(1)
