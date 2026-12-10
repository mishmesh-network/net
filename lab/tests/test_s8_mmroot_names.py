# SPDX-License-Identifier: GPL-3.0-or-later
"""Scenario 8: MM root names and certificates in one island (RFC 0003, simulation stage 2).

    Anchor (exporter, 4 validator signatures) ==eth== Box (mmroot follower + Unbound)
                                                        |== phone (client)
                                                        |== server "shop" (user service)

What it shows:

1. The Box installs a registry export only if at least 3 of 4 validators signed
   it and its height is newer; tampered, under-signed and rolled-back exports
   are refused and the old data stays.
2. Unbound on the Box serves ``mm.internal`` from that export; the phone
   resolves ``shop.krk.mm.internal`` and opens it over HTTPS, trusting only the
   name-constrained MM root.
3. The island CA issues only for names that are registered and inside its own
   sub-zone.
4. The Firefox DoH canary gets NXDOMAIN, so browsers keep using the Box.
5. With the Anchor gone (island offline), names and HTTPS keep working.

The ledger itself (Besu QBFT) comes in stage 3; here the validator seals are
Ed25519 signatures made by mmlab.mmroot.
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
from pathlib import Path

import pytest

from mmlab import lab, mmroot, wait_until
from mmlab.roles import Role

LAB = Path(__file__).resolve().parents[1]
CURL = "curl --noproxy '*'"  # never through a proxy from the host environment
TOOLS = ("ip", "unbound", "unbound-control", "dig", "curl", "openssl")

ANCHOR, BOX_UP = "300:a::1", "300:a::2"
BOX_LAN, PHONE = "300:b::1", "300:b::100"
BOX_SRV, SHOP = "300:c::1", "300:c::5"

UNBOUND_CONF = """server:
  interface: {addr}
  port: 53
  do-ip4: no
  access-control: ::/0 allow
  username: ""
  chroot: ""
  directory: "{dir}"
  pidfile: "{dir}/unbound.pid"
  use-syslog: no
  logfile: ""
  do-daemonize: no
  module-config: "iterator"
  local-zone: "use-application-dns.net." always_nxdomain
  local-zone: "mm.internal." transparent
auth-zone:
  name: "mm.internal."
  zonefile: "{dir}/mm.internal.zone"
  for-downstream: yes
  for-upstream: yes
  fallback-enabled: no
remote-control:
  control-enable: yes
  control-interface: "{dir}/unbound.ctl"
"""

HTTPS_SERVER = """import http.server, socket, ssl
class S(http.server.HTTPServer):
    address_family = socket.AF_INET6
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"MishMesh shop")
s = S(("{addr}", 443), H)
c = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
c.load_cert_chain("{chain}", "{key}")
s.socket = c.wrap_socket(s.socket, server_side=True)
s.serve_forever()
"""


@pytest.fixture(scope="module")
def names_lab_ready() -> None:
    missing = [t for t in TOOLS if shutil.which(t) is None]
    if os.geteuid() != 0:
        missing.append("root")
    if not Path("/proc/sys/net/ipv6").exists():
        missing.append("IPv6 in the kernel")
    if missing:
        msg = "scenario 8 needs: " + ", ".join(missing)
        if os.environ.get("MMLAB_REQUIRE") == "1":
            pytest.fail(msg)
        pytest.skip(msg)


def _registry(path: Path, height: int, records: list[tuple[str, str]]) -> Path:
    path.write_text(
        json.dumps(
            {
                "height": height,
                "ns": ANCHOR,
                "records": [{"name": n, "type": "AAAA", "value": v} for n, v in records],
            }
        )
    )
    return path


def test_names_and_certificates_in_an_island(names_lab_ready: None, tmp_path: Path) -> None:
    # -- trust material: MM root + krk island CA, 4 validators ---------------
    pki = tmp_path / "pki"
    subprocess.run([str(LAB / "mmroot" / "mkpki.sh"), str(pki)], check=True, capture_output=True)
    vdir = tmp_path / "validators"
    for i in range(1, 5):
        mmroot.make_validator(vdir, f"v{i}")
    keys = sorted(vdir.glob("*.key"))
    pubs = tmp_path / "trusted-validators"  # what a Box ships with: public keys only
    pubs.mkdir()
    for p in vdir.glob("*.pub"):
        shutil.copy(p, pubs / p.name)

    with lab("s8", radios=0) as lb:
        anchor = lb.node("anchor", Role.MANAGER, island="krk")
        box = lb.node("box", Role.MANAGER, island="krk")
        phone = lb.node("phone", Role.CLIENT, island="krk")
        server = lb.node("shop", Role.CLIENT, island="krk")
        lb.cable(anchor, "eth0", box, "up0")
        lb.cable(box, "lan0", phone, "eth0")
        lb.cable(box, "lan1", server, "eth0")
        anchor.sh(f"ip -6 addr add {ANCHOR}/64 dev eth0 nodad && ip -6 route add default via {BOX_UP}")
        box.sh(
            f"ip -6 addr add {BOX_UP}/64 dev up0 nodad && ip -6 addr add {BOX_LAN}/64 dev lan0 nodad"
            f" && ip -6 addr add {BOX_SRV}/64 dev lan1 nodad"
        )
        box.forward()
        phone.sh(f"ip -6 addr add {PHONE}/64 dev eth0 nodad && ip -6 route add default via {BOX_LAN}")
        server.sh(f"ip -6 addr add {SHOP}/64 dev eth0 nodad && ip -6 route add default via {BOX_SRV}")

        # -- Anchor publishes export #10 -----------------------------------------
        pub = anchor.dir / "pub"
        mmroot.export(
            _registry(
                tmp_path / "r10.json", 10, [("shop.krk.mm.internal", SHOP), ("chat.mm.internal", ANCHOR)]
            ),
            pub,
            keys,
        )
        anchor.spawn(f"python3 -m http.server -b {ANCHOR} -d {pub} 8080", "http.log")

        def pull() -> Path:
            dest = box.dir / "incoming"
            shutil.rmtree(dest, ignore_errors=True)
            dest.mkdir()
            names = ["export.txt"] + [f"export.txt.{k.stem}.sig" for k in keys]
            for n in names:
                box.sh(f"{CURL} -sf -o {dest / n} http://[{ANCHOR}]:8080/{n} || true", timeout=20)
            return dest

        export_url = f"http://[{ANCHOR}]:8080/export.txt"
        wait_until(
            "anchor http", lambda: box.sh(f"{CURL} -sf {export_url}", check=False).returncode == 0, timeout=20
        )
        zone = box.dir / "mm.internal.zone"
        assert mmroot.install(pull(), pubs, 3, zone) == 10

        # -- Box resolver ------------------------------------------------------
        conf = box.dir / "unbound.conf"
        conf.write_text(UNBOUND_CONF.format(addr=BOX_LAN, dir=box.dir))
        box.spawn(f"unbound -d -c {conf}", "unbound.log")

        def dig(name: str, rtype: str = "AAAA") -> str:
            r = phone.sh(f"dig +time=2 +tries=1 +short {rtype} {name} @{BOX_LAN}", check=False)
            return r.stdout.strip()

        wait_until("unbound answers", lambda: dig("shop.krk.mm.internal") == SHOP, timeout=20)
        canary = phone.out(f"dig +time=2 +tries=1 use-application-dns.net @{BOX_LAN}")
        assert "NXDOMAIN" in canary

        # -- island CA issues only registered names in its scope --------------------
        ca = dict(zone_file=zone, ca_crt=pki / "krk.crt", ca_key=pki / "krk.key", scope="krk.mm.internal")
        certs = tmp_path / "issued"
        crt = mmroot.issue(**ca, name="shop.krk.mm.internal", out_dir=certs)
        with pytest.raises(mmroot.Rejected, match="not registered"):
            mmroot.issue(**ca, name="evil.krk.mm.internal", out_dir=certs)
        with pytest.raises(mmroot.Rejected, match="outside"):
            mmroot.issue(**ca, name="chat.mm.internal", out_dir=certs)

        chain = server.dir / "chain.pem"
        chain.write_text(crt.read_text() + (pki / "krk.crt").read_text())
        script = server.dir / "https.py"
        script.write_text(HTTPS_SERVER.format(addr=SHOP, chain=chain, key=certs / "shop.krk.mm.internal.key"))
        server.spawn(f"python3 {script}", "https.log")

        def fetch() -> str:
            ip = dig("shop.krk.mm.internal")
            r = phone.sh(
                f"{CURL} -sS --max-time 5 --cacert {pki / 'root.crt'} "
                f"--resolve shop.krk.mm.internal:443:[{ip}] https://shop.krk.mm.internal/",
                check=False,
            )
            return r.stdout + r.stderr

        wait_until("https shop", lambda: "MishMesh shop" in fetch(), timeout=20)

        # -- bad exports are refused, old data stays -------------------------------
        bad = tmp_path / "bad"
        moved = [("shop.krk.mm.internal", "300:c::66")]
        mmroot.export(_registry(tmp_path / "r11.json", 11, moved), bad, keys[:2])
        with pytest.raises(mmroot.Rejected, match="only 2 valid"):
            mmroot.install(bad, pubs, 3, zone)
        mmroot.export(_registry(tmp_path / "r11.json", 11, moved), bad, keys)
        payload = bad / "export.txt"
        payload.write_text(payload.read_text().replace("300:c::66", "300:c::67"))  # changed after signing
        with pytest.raises(mmroot.Rejected, match="only 0 valid"):
            mmroot.install(bad, pubs, 3, zone)
        old = tmp_path / "old"
        mmroot.export(_registry(tmp_path / "r9.json", 9, moved), old, keys)
        with pytest.raises(mmroot.Rejected, match="not newer"):
            mmroot.install(old, pubs, 3, zone)
        assert dig("shop.krk.mm.internal") == SHOP

        # -- a valid update reaches the Box ------------------------------------------
        mmroot.export(
            _registry(
                tmp_path / "r12.json",
                12,
                [("shop.krk.mm.internal", SHOP), ("chat.mm.internal", ANCHOR), ("map.krk.mm.internal", SHOP)],
            ),
            pub,
            keys,
        )
        assert mmroot.install(pull(), pubs, 3, zone) == 12
        box.sh(f"unbound-control -c {conf} auth_zone_reload mm.internal")
        wait_until("new name", lambda: dig("map.krk.mm.internal") == SHOP, timeout=20)

        # -- island offline: Anchor gone, everything local still works ---------------
        lb.remove(anchor)
        assert box.sh(f"{CURL} -sf --max-time 3 {export_url}", check=False).returncode != 0
        assert dig("shop.krk.mm.internal") == SHOP
        assert "MishMesh shop" in fetch()
