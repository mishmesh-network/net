#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Write a provision.v1 payload for the lab VM from environment variables.

Fresh id and a 24 h validity on every call, because the Box consumes a payload
once. Mode is 'router' when ROUTER_IP is set, else 'lan'.
Env: LAB_NODE_NAME, LAB_WIFI_COUNTRY, LAB_PANEL_HASH_FILE, ROUTER_IP, ROUTER_USER,
ROUTER_PASSWORD, ROUTER_MAC, ROUTER_DRIVER. Usage: mmn-lab-payload.py OUT.json
"""

import base64
import datetime as dt
import json
import os
import secrets
import sys


def env(k: str) -> str:
    return os.environ.get(k, "").strip()


now = dt.datetime.now(dt.timezone.utc).replace(microsecond=0)
p = {
    "v": 1,
    "id": base64.b32encode(secrets.token_bytes(15)).decode().lower(),  # 24 chars a-z2-7
    "created": now.isoformat().replace("+00:00", "Z"),
    "not_after": (now + dt.timedelta(hours=24)).isoformat().replace("+00:00", "Z"),
    "mode": "router" if env("ROUTER_IP") else "lan",
    "node": {"name": env("LAB_NODE_NAME") or "mmn-lab", "lang": "en"},
}
if env("LAB_WIFI_COUNTRY"):
    p["wifi"] = {"country": env("LAB_WIFI_COUNTRY")}
hf = env("LAB_PANEL_HASH_FILE")
if hf and os.path.exists(hf):
    with open(hf) as f:
        p["panel"] = {"password_hash": f.read().strip()}
if env("ROUTER_IP"):
    p["router"] = {"ip": env("ROUTER_IP"), "user": env("ROUTER_USER"), "password": env("ROUTER_PASSWORD")}
    if env("ROUTER_DRIVER"):
        p["router"]["driver"] = env("ROUTER_DRIVER")
    if env("ROUTER_MAC"):
        p["bind"] = {"gateway_mac": env("ROUTER_MAC")}
fd = os.open(sys.argv[1], os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)  # holds the router password
with os.fdopen(fd, "w") as f:
    json.dump(p, f, indent=1)
print(f"payload {p['id']} mode={p['mode']}", file=sys.stderr)
