# SPDX-License-Identifier: GPL-3.0-or-later
"""MM root simulation helpers (RFC 0003, simulation stage 2).

Stand-ins for the parts that will later come from the real ledger, so that the
DNS and certificate path can be tested today:

- ``export``: what the exporter on an Anchor does. It turns registry records
  (later: Besu/ENS events) into an ordinary DNS zone for ``mm.internal`` and
  wraps it in a payload ``mmroot-export/1`` with the ledger height. Each
  validator signs the payload with its Ed25519 key (later: QBFT seals).
- ``install``: what the ``mmroot`` block on a Box does. It accepts an export
  only if at least ``threshold`` known validators signed exactly these bytes and
  the height is newer than the one installed, then writes the zone file that
  Unbound serves. Anything else leaves the old zone in place.
- ``issue``: what an island issuing CA does. It signs a certificate only for
  names that are registered in the installed zone and inside its own sub-zone.

Only the standard library and the ``openssl`` command are used.
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
import tempfile
from pathlib import Path

MAGIC = "mmroot-export/1"
ORIGIN = "mm.internal"


class Rejected(Exception):
    """An export or a certificate request that the rules refuse."""


def _openssl(*args: str, data: bytes | None = None) -> subprocess.CompletedProcess[bytes]:
    return subprocess.run(["openssl", *args], input=data, capture_output=True, check=False)


# -- validators -------------------------------------------------------------
def make_validator(directory: Path, name: str) -> Path:
    """Create an Ed25519 validator key; returns the public key path."""
    directory.mkdir(parents=True, exist_ok=True)
    key, pub = directory / f"{name}.key", directory / f"{name}.pub"
    if _openssl("genpkey", "-algorithm", "ed25519", "-out", str(key)).returncode:
        raise RuntimeError("openssl genpkey failed")
    if _openssl("pkey", "-in", str(key), "-pubout", "-out", str(pub)).returncode:
        raise RuntimeError("openssl pkey failed")
    return pub


def sign(payload: Path, key: Path, out: Path) -> None:
    r = _openssl("pkeyutl", "-sign", "-rawin", "-inkey", str(key), "-in", str(payload), "-out", str(out))
    if r.returncode:
        raise RuntimeError(r.stderr.decode())


def _verify(payload: Path, pub: Path, sig: Path) -> bool:
    args = ["pkeyutl", "-verify", "-rawin", "-pubin", "-inkey", str(pub), "-in", str(payload)]
    r = _openssl(*args, "-sigfile", str(sig))
    return r.returncode == 0


# -- exporter (Anchor) ------------------------------------------------------
def render_zone(records: list[dict[str, str]], serial: int, ns_addr: str) -> str:
    lines = [
        f"$ORIGIN {ORIGIN}.",
        "$TTL 60",
        f"@ IN SOA ns.{ORIGIN}. hostmaster.{ORIGIN}. {serial} 60 60 86400 60",
        f"@ IN NS ns.{ORIGIN}.",
        f"ns IN AAAA {ns_addr}",
    ]
    for r in sorted(records, key=lambda r: (r["name"], r["type"], r["value"])):
        name = r["name"].removesuffix(f".{ORIGIN}")
        if not name or name == r["name"]:
            raise Rejected(f"{r['name']} is not under {ORIGIN}")
        lines.append(f"{name} IN {r['type']} {r['value']}")
    return "\n".join(lines) + "\n"


def export(registry: Path, out_dir: Path, validator_keys: list[Path]) -> Path:
    """Registry JSON ``{"height": N, "ns": addr, "records": [...]}`` -> signed export."""
    reg = json.loads(registry.read_text())
    zone = render_zone(reg["records"], reg["height"], reg["ns"])
    out_dir.mkdir(parents=True, exist_ok=True)
    payload = out_dir / "export.txt"
    payload.write_text(f"{MAGIC}\nheight={reg['height']}\n{zone}")
    for key in validator_keys:
        sign(payload, key, out_dir / f"export.txt.{key.stem}.sig")
    return payload


# -- follower (Box) ---------------------------------------------------------
def install(export_dir: Path, validators_dir: Path, threshold: int, zone_out: Path) -> int:
    """Verify an export and write the zone file; returns the new height or raises Rejected."""
    payload = export_dir / "export.txt"
    text = payload.read_text()
    head, _, rest = text.partition("\n")
    height_line, _, zone = rest.partition("\n")
    if head != MAGIC or not height_line.startswith("height="):
        raise Rejected("not an mmroot export")
    height = int(height_line.removeprefix("height="))

    good = set()
    for pub in sorted(validators_dir.glob("*.pub")):
        sig = export_dir / f"export.txt.{pub.stem}.sig"
        if sig.exists() and _verify(payload, pub, sig):
            good.add(pub.stem)
    if len(good) < threshold:
        raise Rejected(f"only {len(good)} valid validator signatures, need {threshold}")

    state = zone_out.with_suffix(".height")
    current = int(state.read_text()) if state.exists() else -1
    if height <= current:
        raise Rejected(f"height {height} is not newer than installed {current}")

    tmp = zone_out.with_suffix(".tmp")
    tmp.write_text(zone)
    tmp.replace(zone_out)
    state.write_text(str(height))
    return height


def registered_names(zone_file: Path) -> set[str]:
    names = set()
    for line in zone_file.read_text().splitlines():
        parts = line.split()
        if len(parts) >= 4 and parts[1] == "IN" and parts[2] in {"AAAA", "A", "CNAME"} and parts[0] != "ns":
            names.add(f"{parts[0]}.{ORIGIN}")
    return names


# -- island issuing CA ------------------------------------------------------
def issue(zone_file: Path, ca_crt: Path, ca_key: Path, scope: str, name: str, out_dir: Path) -> Path:
    """Issue a 30-day leaf for ``name`` if it is registered and inside ``scope`` (e.g. krk.mm.internal)."""
    if not name.endswith(f".{scope}"):
        raise Rejected(f"{name} is outside this CA's scope {scope}")
    if name not in registered_names(zone_file):
        raise Rejected(f"{name} is not registered on the ledger")
    out_dir.mkdir(parents=True, exist_ok=True)
    key, csr, crt = out_dir / f"{name}.key", out_dir / f"{name}.csr", out_dir / f"{name}.crt"
    with tempfile.NamedTemporaryFile("w", suffix=".cnf", delete=False) as ext:
        ext.write(
            "basicConstraints=critical,CA:false\nkeyUsage=critical,digitalSignature\n"
            f"extendedKeyUsage=serverAuth\nsubjectAltName=DNS:{name}\n"
        )
    steps = [
        ["genpkey", "-algorithm", "EC", "-pkeyopt", "ec_paramgen_curve:prime256v1", "-out", str(key)],
        ["req", "-new", "-key", str(key), "-subj", f"/CN={name}", "-out", str(csr)],
        ["x509", "-req", "-in", str(csr), "-CA", str(ca_crt), "-CAkey", str(ca_key), "-CAcreateserial",
         "-days", "30", "-sha256", "-extfile", ext.name, "-out", str(crt)],
    ]  # fmt: skip
    for args in steps:
        r = _openssl(*args)
        if r.returncode:
            raise RuntimeError(r.stderr.decode())
    Path(ext.name).unlink()
    return crt


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    e = sub.add_parser("export")
    e.add_argument("registry", type=Path)
    e.add_argument("out_dir", type=Path)
    e.add_argument("keys", type=Path, nargs="+")
    i = sub.add_parser("install")
    i.add_argument("export_dir", type=Path)
    i.add_argument("validators_dir", type=Path)
    i.add_argument("threshold", type=int)
    i.add_argument("zone_out", type=Path)
    a = ap.parse_args(argv)
    try:
        if a.cmd == "export":
            print(export(a.registry, a.out_dir, a.keys))
        else:
            print(install(a.export_dir, a.validators_dir, a.threshold, a.zone_out))
    except Rejected as exc:
        print(f"rejected: {exc}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
