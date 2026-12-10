#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Write a Raspberry Pi Imager repository file (os_list v3) for one image.

Users add the published file in Raspberry Pi Imager under
App Options > Content Repository > Use custom URL, then pick
"MishMesh Network OS" from the list. Imager's OS customisation (WiFi,
user, SSH key) keeps working because the image keeps cloud-init.
"""

from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import lzma
import os
import pathlib

DEVICES = {"rpi-arm64": ["pi5-64bit", "pi4-64bit", "pi3-64bit"]}


def sha256_of(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def extract_info(xz: pathlib.Path, raw: pathlib.Path) -> tuple[int, str]:
    if raw.exists():
        return raw.stat().st_size, sha256_of(raw)
    h, size = hashlib.sha256(), 0
    with lzma.open(xz, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
            size += len(chunk)
    return size, h.hexdigest()


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True, type=pathlib.Path)
    ap.add_argument("--name", required=True, help="e.g. mm-os-0.1.0-rpi-arm64")
    ap.add_argument("--version", required=True)
    ap.add_argument("--board", required=True)
    ap.add_argument("--url-base", required=True)
    a = ap.parse_args()

    xz = a.out / f"{a.name}.img.xz"
    raw = a.out / f"{a.name}.img"
    extract_size, extract_sha = extract_info(xz, raw)
    epoch = int(os.environ.get("SOURCE_DATE_EPOCH", "0")) or None
    date = dt.datetime.fromtimestamp(epoch, dt.timezone.utc) if epoch else dt.datetime.now(dt.timezone.utc)
    entry = {
        "name": f"MishMesh Network OS {a.version}",
        "description": "Community mesh node: plug next to any router, open http://mm.local and follow the steps.",
        "url": f"{a.url_base}/{xz.name}",
        "icon": "https://raw.githubusercontent.com/mishmesh-network/net/main/.github/assets/mishmesh-mark.svg",
        "website": "https://mishmesh.network",
        "release_date": date.strftime("%Y-%m-%d"),
        "extract_size": extract_size,
        "extract_sha256": extract_sha,
        "image_download_size": xz.stat().st_size,
        "image_download_sha256": sha256_of(xz),
        "devices": DEVICES.get(a.board, []),
        "init_format": "cloudinit-rpi",
    }
    out = a.out / f"{a.name}.os-list.json"
    out.write_text(json.dumps({"os_list": [entry]}, indent=2) + "\n")
    print(out)


if __name__ == "__main__":
    main()
