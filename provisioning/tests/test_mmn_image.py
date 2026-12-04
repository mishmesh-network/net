# SPDX-License-Identifier: GPL-3.0-or-later
"""Tests for tools/mmn_image.py. Run: python3 -m pytest provisioning/tests"""

import gzip
import json
import os
import shutil
import struct
import subprocess
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import mmn_image as mi

FIX = Path(__file__).parent / "fixtures"
MiB = 1024 * 1024


def fake_image(path: Path, first_lba: int = 8192, gpt: bool = False) -> bytes:
    img = bytearray(12 * MiB)
    if gpt:
        img[446:462] = bytes([0, 0, 0, 0, 0xEE, 0, 0, 0]) + struct.pack("<II", 1, 0xFFFFFFFF)
        hdr = bytearray(512)
        hdr[:8] = b"EFI PART"
        hdr[72:88] = struct.pack("<QII", 2, 128, 128)
        img[512:1024] = hdr
        entry = bytearray(128)
        entry[:16] = b"\x01" * 16
        entry[32:48] = struct.pack("<QQ", first_lba, first_lba + 4096)
        img[1024:1152] = entry
    else:
        img[446:462] = bytes([0, 0, 0, 0, 0x0C, 0, 0, 0]) + struct.pack("<II", first_lba, 8192)
    img[510:512] = b"\x55\xaa"
    img[-4096:] = os.urandom(4096)
    path.write_bytes(img)
    return bytes(img)


@pytest.mark.parametrize("gpt", [False, True])
def test_split_build_roundtrip(tmp_path, gpt):
    original = fake_image(tmp_path / "t.img", gpt=gpt)
    m = mi.split(tmp_path / "t.img", tmp_path / "out", "t")
    assert m["slot"] == {"offset": MiB, "size": 64 * 1024, "magic": "MMNPROV1"}
    payload = json.loads((FIX / "router.json").read_text())
    mi.build(tmp_path / "out" / "t.parts.json", payload, tmp_path / "p.img.gz")
    personal = gzip.decompress((tmp_path / "p.img.gz").read_bytes())
    assert len(personal) == len(original)
    assert personal[: mi.SLOT_OFFSET] == original[: mi.SLOT_OFFSET]
    assert personal[mi.SLOT_OFFSET + mi.SLOT_SIZE :] == original[mi.SLOT_OFFSET + mi.SLOT_SIZE :]
    assert mi.decode_slot(personal[mi.SLOT_OFFSET : mi.SLOT_OFFSET + mi.SLOT_SIZE]) == payload


@pytest.mark.parametrize("gpt", [False, True])
def test_rejects_overlapping_partition(tmp_path, gpt):
    fake_image(tmp_path / "bad.img", first_lba=2048, gpt=gpt)
    with pytest.raises(mi.ImageError, match="overlaps"):
        mi.split(tmp_path / "bad.img", tmp_path / "out", "bad")


def test_rejects_dirty_slot(tmp_path):
    fake_image(tmp_path / "t.img")
    with (tmp_path / "t.img").open("r+b") as f:
        f.seek(mi.SLOT_OFFSET + 10)
        f.write(b"x")
    with pytest.raises(mi.ImageError, match="not empty"):
        mi.split(tmp_path / "t.img", tmp_path / "out", "t")


def test_detects_tampered_part(tmp_path):
    fake_image(tmp_path / "t.img")
    mi.split(tmp_path / "t.img", tmp_path / "out", "t")
    tail = tmp_path / "out" / "t.tail.img.gz"
    tail.write_bytes(tail.read_bytes() + b"\x00")
    with pytest.raises(mi.ImageError, match="SHA-256"):
        mi.build(tmp_path / "out" / "t.parts.json", {"v": 1}, tmp_path / "p.img.gz")


def test_payload_too_large():
    with pytest.raises(mi.ImageError):
        mi.encode_slot({"x": "a" * 70000})


@pytest.mark.skipif(not shutil.which("bsdcat"), reason="libarchive (bsdcat) not installed")
def test_libarchive_reads_concatenated_members(tmp_path):
    """Raspberry Pi Imager decompresses with libarchive; check it reads all members."""
    original = fake_image(tmp_path / "t.img")
    mi.split(tmp_path / "t.img", tmp_path / "out", "t")
    mi.build(tmp_path / "out" / "t.parts.json", {"v": 1}, tmp_path / "p.img.gz")
    out = subprocess.run(["bsdcat", str(tmp_path / "p.img.gz")], capture_output=True, check=True).stdout
    assert len(out) == len(original)
