#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Split a MishMesh Box image into parts and build personal images from them.

A MishMesh image has a 64 KiB provisioning slot at byte offset 1 MiB, in the gap
before the first partition. The release pipeline publishes the image as:

    <name>.head.img.gz   bytes [0, 1 MiB)
    <name>.tail.img.gz   bytes [1 MiB + 64 KiB, end)
    <name>.parts.json    sizes and SHA-256 of every part

gzip members can be concatenated, so a personal image is simply

    head.img.gz + gzip(slot) + tail.img.gz

which the browser (provisioning/web) or this tool can build without ever
decompressing the large parts. Standard tools (gunzip, Raspberry Pi Imager,
balenaEtcher) decompress all members in sequence.

Usage:
    mm_image.py split IMAGE.img OUTDIR [--name NAME]
    mm_image.py build PARTS.json PAYLOAD.json OUT.img.gz
    mm_image.py read IMAGE.img            # print the slot payload, if any
    mm_image.py slot PAYLOAD.json OUT.bin # write a raw 64 KiB slot
"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import struct
import sys
from pathlib import Path

SLOT_OFFSET = 1024 * 1024
SLOT_SIZE = 64 * 1024
MAGIC = b"MMNPROV1"
HEADER = struct.Struct("<8sI")  # magic, payload length
SECTOR = 512
CHUNK = 4 * 1024 * 1024


class ImageError(Exception):
    pass


def partitions(head: bytes) -> list[tuple[int, int]]:
    """Return (start_byte, end_byte) of every partition in the MBR or GPT."""
    if head[510:512] != b"\x55\xaa":
        raise ImageError("no MBR boot signature at offset 510")
    parts: list[tuple[int, int]] = []
    is_gpt = False
    for i in range(4):
        entry = head[446 + 16 * i : 446 + 16 * (i + 1)]
        ptype = entry[4]
        lba, count = struct.unpack("<II", entry[8:16])
        if ptype == 0xEE:
            is_gpt = True
        elif ptype and count:
            parts.append((lba * SECTOR, (lba + count) * SECTOR))
    if is_gpt:
        hdr = head[SECTOR : 2 * SECTOR]
        if hdr[:8] != b"EFI PART":
            raise ImageError("protective MBR but no GPT header")
        entries_lba, n_entries, entry_size = struct.unpack("<QII", hdr[72:88])
        table_end = entries_lba * SECTOR + n_entries * entry_size
        if table_end > SLOT_OFFSET:
            raise ImageError("GPT entry table reaches into the provisioning slot")
        for i in range(n_entries):
            off = entries_lba * SECTOR + i * entry_size
            e = head[off : off + entry_size]
            if e[:16] == b"\x00" * 16:
                continue
            first, last = struct.unpack("<QQ", e[32:48])
            parts.append((first * SECTOR, (last + 1) * SECTOR))
    return parts


def check_slot(head_and_slot: bytes) -> None:
    for start, end in partitions(head_and_slot):
        if start < SLOT_OFFSET + SLOT_SIZE and end > SLOT_OFFSET:
            raise ImageError(
                f"partition {start // SECTOR}..{end // SECTOR} (sectors) overlaps the "
                f"provisioning slot; first partition must start at or after "
                f"{(SLOT_OFFSET + SLOT_SIZE) // SECTOR} (4 MiB recommended)"
            )
    slot = head_and_slot[SLOT_OFFSET : SLOT_OFFSET + SLOT_SIZE]
    if len(slot) != SLOT_SIZE:
        raise ImageError("image is smaller than 1 MiB + 64 KiB")
    if slot.strip(b"\x00"):
        raise ImageError("provisioning slot is not empty in the generic image")


def encode_slot(payload: dict) -> bytes:
    body = json.dumps(payload, separators=(",", ":"), ensure_ascii=False).encode()
    if HEADER.size + len(body) > SLOT_SIZE:
        raise ImageError("payload does not fit in the 64 KiB slot")
    return (HEADER.pack(MAGIC, len(body)) + body).ljust(SLOT_SIZE, b"\x00")


def decode_slot(slot: bytes) -> dict | None:
    magic, length = HEADER.unpack_from(slot)
    if magic != MAGIC:
        return None
    if length > SLOT_SIZE - HEADER.size:
        raise ImageError("slot length field out of range")
    return json.loads(slot[HEADER.size : HEADER.size + length])


def gz(data: bytes) -> bytes:
    return gzip.compress(data, compresslevel=9, mtime=0)


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        while chunk := f.read(CHUNK):
            h.update(chunk)
    return h.hexdigest()


def split(image: Path, outdir: Path, name: str) -> dict:
    outdir.mkdir(parents=True, exist_ok=True)
    size = image.stat().st_size
    with image.open("rb") as f:
        first = f.read(SLOT_OFFSET + SLOT_SIZE)
        check_slot(first)
        head_path = outdir / f"{name}.head.img.gz"
        head_path.write_bytes(gz(first[:SLOT_OFFSET]))
        tail_path = outdir / f"{name}.tail.img.gz"
        img_hash = hashlib.sha256(first)
        with gzip.GzipFile(tail_path, "wb", compresslevel=9, mtime=0) as out:
            while chunk := f.read(CHUNK):
                out.write(chunk)
                img_hash.update(chunk)
    manifest = {
        "format": "mm-image-parts/1",
        "name": name,
        "image_size": size,
        "image_sha256_generic": img_hash.hexdigest(),
        "slot": {"offset": SLOT_OFFSET, "size": SLOT_SIZE, "magic": MAGIC.decode()},
        "parts": {
            "head": {"file": head_path.name, "size": head_path.stat().st_size, "sha256": sha256_file(head_path)},
            "tail": {"file": tail_path.name, "size": tail_path.stat().st_size, "sha256": sha256_file(tail_path)},
        },
    }
    (outdir / f"{name}.parts.json").write_text(json.dumps(manifest, indent=2) + "\n")
    return manifest


def build(parts_json: Path, payload: dict, out: Path) -> None:
    manifest = json.loads(parts_json.read_text())
    base = parts_json.parent
    with out.open("wb") as o:
        for key in ("head", None, "tail"):
            if key is None:
                o.write(gz(encode_slot(payload)))
                continue
            part = manifest["parts"][key]
            p = base / part["file"]
            if sha256_file(p) != part["sha256"]:
                raise ImageError(f"{p.name}: SHA-256 mismatch")
            with p.open("rb") as f:
                while chunk := f.read(CHUNK):
                    o.write(chunk)


def read(image: Path) -> dict | None:
    with image.open("rb") as f:
        f.seek(SLOT_OFFSET)
        return decode_slot(f.read(SLOT_SIZE))


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    s = sub.add_parser("split")
    s.add_argument("image", type=Path)
    s.add_argument("outdir", type=Path)
    s.add_argument("--name")
    b = sub.add_parser("build")
    b.add_argument("parts", type=Path)
    b.add_argument("payload", type=Path)
    b.add_argument("out", type=Path)
    r = sub.add_parser("read")
    r.add_argument("image", type=Path)
    sl = sub.add_parser("slot")
    sl.add_argument("payload", type=Path)
    sl.add_argument("out", type=Path)
    args = ap.parse_args(argv)
    try:
        if args.cmd == "split":
            name = args.name or args.image.name.removesuffix(".img")
            print(json.dumps(split(args.image, args.outdir, name), indent=2))
        elif args.cmd == "build":
            build(args.parts, json.loads(args.payload.read_text()), args.out)
        elif args.cmd == "read":
            payload = read(args.image)
            if payload is None:
                print("slot is empty", file=sys.stderr)
                return 1
            print(json.dumps(payload, indent=2, ensure_ascii=False))
        elif args.cmd == "slot":
            args.out.write_bytes(encode_slot(json.loads(args.payload.read_text())))
    except ImageError as e:
        print(f"error: {e}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
