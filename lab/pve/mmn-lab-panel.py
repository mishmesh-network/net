#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Drive the lab Box's panel like a person would: log in, press "check router".

mmn-agent 0.0.2 stores the router from provisioning (phase 'saved') but checks it
and runs the driver only when the panel asks (POST /router/recheck).
Usage: mmn-lab-panel.py recheck   -> prints the router phase and driver output as JSON
Env: LAB_MGMT_VM_IP, LAB_PANEL_PASSWORD_FILE (default /etc/mmn-lab/panel.password).
"""

import http.cookiejar
import json
import os
import re
import sys
import urllib.parse
import urllib.request

BASE = f"http://{os.environ['LAB_MGMT_VM_IP']}"
with open(os.environ.get("LAB_PANEL_PASSWORD_FILE", "/etc/mmn-lab/panel.password")) as f:
    pw = f.read().strip()
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))


def post(path, data, timeout=30):
    req = urllib.request.Request(BASE + path, urllib.parse.urlencode(data).encode(), {"Origin": BASE})
    return op.open(req, timeout=timeout).read().decode()


post("/login", {"password": pw})
page = op.open(BASE + "/", timeout=30).read().decode()
m = re.search(r'name="csrf" value="([^"]+)"', page)
if not m:
    print(json.dumps({"error": "login failed (no CSRF token on the page)"}))
    sys.exit(1)
if sys.argv[1:] == ["recheck"]:
    post("/router/recheck", {"csrf": m.group(1)}, timeout=360)
st = json.loads(op.open(BASE + "/api/status", timeout=30).read().decode())
r = st.get("router") or {}
print(
    json.dumps(
        {
            "phase": r.get("phase"),
            "message": r.get("message"),
            "login": r.get("login"),
            "fingerprint": r.get("fingerprint"),
            "driver_output": r.get("driver_output"),
        },
        indent=1,
    )
)
sys.exit(0 if r.get("phase") == "configured" else 2)
