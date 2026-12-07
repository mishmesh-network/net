# SPDX-License-Identifier: GPL-3.0-or-later
"""MM root, step 1 of the simulation model (RFC 0001): name-constrained PKI.

Builds a throw-away MM Root and a regional intermediate with lab/mmroot/mkpki.sh
(stock OpenSSL), then runs real TLS handshakes on 127.0.0.1 with Python's ssl
module (OpenSSL verifier, the same family of checks a browser does):

- a service in its own region (chat.krk.mm.internal) is trusted;
- a stolen regional key cannot impersonate another region;
- no MM key, even a wrongly issued intermediate without constraints, can
  impersonate a public internet name, because the root itself is constrained.

Needs only openssl; no root, no radios. Runs in the lint job.
"""

from __future__ import annotations

import shutil
import socket
import ssl
import subprocess
import threading
from pathlib import Path

import pytest

MKPKI = Path(__file__).resolve().parents[1] / "mmroot" / "mkpki.sh"


@pytest.fixture(scope="module")
def pki(tmp_path_factory: pytest.TempPathFactory) -> Path:
    if shutil.which("openssl") is None:
        pytest.skip("openssl not installed")
    out = tmp_path_factory.mktemp("mmroot")
    subprocess.run([str(MKPKI), str(out)], check=True, capture_output=True)
    return out


def _handshake(pki: Path, leaf: str, chain: str, hostname: str) -> None:
    """Serve leaf+chain on a free port and connect as a client that trusts only the MM root."""
    srv_ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    bundle = pki / f"serve-{leaf}.pem"
    bundle.write_text((pki / f"leaf-{leaf}.crt").read_text() + (pki / f"{chain}.crt").read_text())
    srv_ctx.load_cert_chain(bundle, pki / f"leaf-{leaf}.key")

    listener = socket.create_server(("127.0.0.1", 0))
    port = listener.getsockname()[1]

    def serve() -> None:
        conn, _ = listener.accept()
        try:
            with srv_ctx.wrap_socket(conn, server_side=True):
                pass
        except (ssl.SSLError, OSError):
            pass  # the client refused us; that is the point of the negative tests

    t = threading.Thread(target=serve, daemon=True)
    t.start()
    cli_ctx = ssl.create_default_context(cafile=str(pki / "root.crt"))
    try:
        with (
            socket.create_connection(("127.0.0.1", port), timeout=5) as raw,
            cli_ctx.wrap_socket(raw, server_hostname=hostname),
        ):
            pass
    finally:
        listener.close()
        t.join(timeout=5)


def test_service_in_own_region_is_trusted(pki: Path) -> None:
    _handshake(pki, "ok", "krk", "chat.krk.mm.internal")


@pytest.mark.parametrize(
    ("leaf", "chain", "hostname"),
    [
        ("other-region", "krk", "chat.waw.mm.internal"),  # stolen krk key, other region
        ("foreign-name", "krk", "www.google.com"),  # stolen krk key, public name
        ("rogue", "rogue", "www.google.com"),  # unconstrained intermediate: root constraint holds
    ],
)
def test_mm_keys_cannot_leave_their_scope(pki: Path, leaf: str, chain: str, hostname: str) -> None:
    with pytest.raises(ssl.SSLCertVerificationError, match="subtree"):
        _handshake(pki, leaf, chain, hostname)


def test_foreign_ip_is_refused(pki: Path) -> None:
    out = subprocess.run(
        ["openssl", "verify", "-CAfile", "root.crt", "-untrusted", "krk.crt", "leaf-foreign-ip.crt"],
        cwd=pki,
        capture_output=True,
        text=True,
    )
    assert out.returncode != 0
    assert "subtree" in out.stdout + out.stderr
