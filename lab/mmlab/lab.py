# SPDX-License-Identifier: GPL-3.0-or-later
"""Network-namespace lab for MishMesh Network.

Every MishMesh device (client phone, stock router, Box, bridge) is a Linux network
namespace. Radios are virtual WiFi cards from the ``mac80211_hwsim`` kernel
module, cables are veth pairs, and the internet between islands is a shared
Linux bridge whose quality can be degraded with ``tc netem``.

The lab only needs root and standard Linux tools (iproute2, iw, hostapd,
wpa_supplicant, dnsmasq, udhcpc, batctl, wireguard-tools, yggdrasil). It runs
on a stock GitHub Actions Ubuntu runner.
"""

from __future__ import annotations

import contextlib
import itertools
import json
import os
import re
import shlex
import shutil
import signal
import subprocess
import tempfile
import time
from collections.abc import Iterator
from dataclasses import dataclass, field
from pathlib import Path

HWSIM = "mac80211_hwsim"
_counter = itertools.count(1)


class LabError(RuntimeError):
    """A lab command failed."""


def run(cmd: str, *, check: bool = True, timeout: float = 60) -> subprocess.CompletedProcess[str]:
    """Run a shell command in the root namespace."""
    proc = subprocess.run(cmd, shell=True, text=True, capture_output=True, timeout=timeout, check=False)
    if check and proc.returncode != 0:
        raise LabError(f"command failed ({proc.returncode}): {cmd}\n{proc.stdout}\n{proc.stderr}")
    return proc


def wait_until(what: str, probe, timeout: float = 30, interval: float = 0.5):  # type: ignore[no-untyped-def]
    """Call ``probe`` until it returns something truthy or ``timeout`` passes."""
    deadline = time.monotonic() + timeout
    last = None
    while time.monotonic() < deadline:
        last = probe()
        if last:
            return last
        time.sleep(interval)
    raise LabError(f"timeout after {timeout}s waiting for: {what} (last={last!r})")


def hwsim_available() -> bool:
    """True if the mac80211_hwsim module can be loaded on this kernel."""
    return run(f"modinfo {HWSIM}", check=False).returncode == 0


def _phys() -> set[str]:
    base = Path("/sys/class/ieee80211")
    return {p.name for p in base.iterdir()} if base.exists() else set()


@dataclass
class Node:
    """One emulated device: a network namespace with its interfaces and daemons."""

    lab: Lab
    name: str
    role: str
    island: str | None = None
    radios: list[str] = field(default_factory=list)

    @property
    def ns(self) -> str:
        return f"{self.lab.prefix}{self.name}"

    @property
    def dir(self) -> Path:
        d = self.lab.tmp / self.name
        d.mkdir(exist_ok=True)
        return d

    # -- commands ---------------------------------------------------------
    def sh(self, cmd: str, *, check: bool = True, timeout: float = 60) -> subprocess.CompletedProcess[str]:
        """Run a shell command inside this node."""
        return run(f"ip netns exec {self.ns} sh -c {shlex.quote(cmd)}", check=check, timeout=timeout)

    def out(self, cmd: str) -> str:
        return self.sh(cmd).stdout.strip()

    def spawn(self, cmd: str, log: str) -> None:
        """Start a long-running daemon inside this node; it is stopped on lab teardown."""
        logf = open(self.dir / log, "w")  # noqa: SIM115 - closed on teardown
        p = subprocess.Popen(
            ["ip", "netns", "exec", self.ns, "sh", "-c", f"exec {cmd}"],
            stdout=logf,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )
        self.lab.procs.append((self.name, p, logf))

    def ping(self, addr: str, *, count: int = 3, timeout: float = 30) -> bool:
        flag = "-6" if ":" in addr else "-4"
        try:
            wait_until(
                f"{self.name} ping {addr}",
                lambda: self.sh(f"ping {flag} -c1 -W1 {addr}", check=False).returncode == 0,
                timeout=timeout,
            )
        except LabError:
            return False
        return self.sh(f"ping {flag} -c{count} -i0.2 -W2 {addr}", check=False).returncode == 0

    def addr(self, ifname: str, family: str = "inet") -> str:
        data = json.loads(self.out(f"ip -j addr show dev {ifname}"))
        for a in data[0].get("addr_info", []):
            if a["family"] == family and a.get("scope") == "global":
                return str(a["local"])
        raise LabError(f"{self.name}: no {family} address on {ifname}")

    # -- radios -----------------------------------------------------------
    def add_radio(self, ifname: str) -> str:
        """Move one free virtual radio into this node and name its interface ``ifname``."""
        phy, dev = self.lab.take_radio()
        # Give the interface a unique name first: if a "wlan0" already exists in
        # this node, the kernel would silently rename the incoming one on the move.
        tmp = f"mmradio{phy[3:]}"
        run(f"ip link set {dev} name {tmp}")
        run(f"iw phy {phy} set netns name {self.ns}")
        self.sh(f"ip link set {tmp} name {ifname}")
        self.radios.append(phy)
        return phy

    def ap(self, ifname: str, ssid: str, psk: str, *, channel: int = 6, bridge: str | None = None) -> None:
        """Run hostapd: this node emits a MishMesh WiFi network (role: AP)."""
        conf = self.dir / f"hostapd-{ifname}.conf"
        lines = [
            f"interface={ifname}",
            "driver=nl80211",
            f"ssid={ssid}",
            "hw_mode=g",
            f"channel={channel}",
            "wpa=2",
            "wpa_key_mgmt=WPA-PSK",
            "rsn_pairwise=CCMP",
            f"wpa_passphrase={psk}",
            f"ctrl_interface={self.dir}/hostapd",
        ]
        if bridge:
            lines.append(f"bridge={bridge}")
        conf.write_text("\n".join(lines) + "\n")
        self.spawn(f"hostapd {conf}", f"hostapd-{ifname}.log")
        wait_until(
            f"{self.name} AP {ssid} up",
            lambda: "AP-ENABLED" in (self.dir / f"hostapd-{ifname}.log").read_text(),
            timeout=20,
        )

    def station(self, ifname: str, ssid: str, psk: str) -> None:
        """Run wpa_supplicant: join a MishMesh WiFi network (role: client or manager uplink)."""
        conf = self.dir / f"wpa-{ifname}.conf"
        conf.write_text(f'ctrl_interface={self.dir}/wpa\nnetwork={{\n  ssid="{ssid}"\n  psk="{psk}"\n}}\n')
        self.spawn(f"wpa_supplicant -i {ifname} -c {conf}", f"wpa-{ifname}.log")
        wait_until(
            f"{self.name} associated to {ssid}",
            lambda: "CTRL-EVENT-CONNECTED" in (self.dir / f"wpa-{ifname}.log").read_text(),
            timeout=30,
        )

    def mesh(self, ifname: str, mesh_id: str, *, freq: int = 2462) -> str:
        """Take a radio and join an open 802.11s mesh (the radio layer of an island)."""
        phy = self.add_radio(f"{ifname}tmp")
        self.sh(f"iw dev {ifname}tmp del")
        self.sh(f"iw phy {phy} interface add {ifname} type mp")
        self.sh(f"ip link set {ifname} mtu 1532 up")
        self.sh(f"iw dev {ifname} mesh join {mesh_id} freq {freq}")
        return phy

    def batman(self, *ifnames: str, bat: str = "bat0") -> None:
        """Attach interfaces to batman-adv (layer-2 routing inside an island)."""
        for i in ifnames:
            self.sh(f"batctl meshif {bat} interface add {i}")
        self.sh(f"ip link set {bat} up")

    # -- IP services ------------------------------------------------------
    def dhcp_server(self, ifname: str, cidr: str) -> None:
        """Give addresses to clients on ``ifname``; ``cidr`` like 10.42.1.1/24."""
        ip = cidr.split("/")[0]
        base = ip.rsplit(".", 1)[0]
        self.sh(f"ip addr add {cidr} dev {ifname}")
        self.sh(f"ip link set {ifname} up")
        self.spawn(
            f"dnsmasq --no-daemon --conf-file=/dev/null --no-resolv --bind-interfaces "
            f"--interface={ifname} --except-interface=lo "
            f"--dhcp-range={base}.100,{base}.200,255.255.255.0,1h "
            f"--dhcp-leasefile={self.dir}/leases-{ifname} --pid-file={self.dir}/dnsmasq-{ifname}.pid",
            f"dnsmasq-{ifname}.log",
        )

    def dhcp_client(self, ifname: str, timeout: float = 30) -> str:
        """Get an IPv4 address by DHCP, as a phone would."""
        self.sh(f"ip link set {ifname} up")
        self.sh(f"udhcpc -i {ifname} -n -q -t 10 -T 2", timeout=timeout)
        return self.addr(ifname)

    def wireguard(self, ifname: str, cidr: str, *, port: int = 51820) -> str:
        """Create a WireGuard interface; returns its public key."""
        key = self.dir / f"{ifname}.key"
        key.write_text(run("wg genkey").stdout)
        key.chmod(0o600)
        self.sh(f"ip link add {ifname} type wireguard")
        self.sh(f"wg set {ifname} listen-port {port} private-key {key}")
        self.sh(f"ip addr add {cidr} dev {ifname} && ip link set {ifname} up")
        return run(f"wg pubkey < {key}").stdout.strip()

    def wg_peer(self, ifname: str, pubkey: str, allowed: str, endpoint: str | None = None) -> None:
        """Add a WireGuard peer. Leave ``endpoint`` empty on the side that waits to be
        called (as a bridge behind NAT would); having both sides dial at once can make
        the handshake race."""
        dial = f"endpoint {endpoint} persistent-keepalive 5 " if endpoint else ""
        self.sh(f"wg set {ifname} peer {pubkey} {dial}allowed-ips {allowed}")

    def yggdrasil(
        self, *, peers: tuple[str, ...] = (), listen: tuple[str, ...] = (), multicast: str | None = None
    ) -> str:
        """Run Yggdrasil (the IPv6 overlay between islands); returns the node's 200::/7 address."""
        conf = json.loads(run("yggdrasil -genconf -json").stdout)
        conf.update(
            Peers=list(peers),
            Listen=list(listen),
            AdminListen="none",
            IfName="ygg0",
            MulticastInterfaces=(
                [{"Regex": multicast, "Beacon": True, "Listen": True, "Port": 0, "Priority": 0}]
                if multicast
                else []
            ),
        )
        if multicast:
            # Yggdrasil binds its multicast listener to the link-local address once, at start-up;
            # while that address is still tentative (IPv6 DAD) the bind fails with "cannot assign
            # requested address" and multicast peering never comes up (S4 flaked on that).
            links = json.loads(self.out("ip -j link show"))
            for ifname in [link["ifname"] for link in links if re.search(multicast, link["ifname"])]:
                wait_until(
                    f"{self.name} {ifname} link-local address",
                    lambda i=ifname: self.sh(
                        f"ip -6 addr show dev {i} scope link -tentative", check=False
                    ).stdout.strip(),
                    timeout=20,
                )
        path = self.dir / "yggdrasil.conf"
        path.write_text(json.dumps(conf))
        path.chmod(0o600)
        self.spawn(f"yggdrasil -useconffile {path}", "yggdrasil.log")
        return str(
            wait_until(
                f"{self.name} yggdrasil address",
                lambda: self._try_addr("ygg0", "inet6"),
                timeout=20,
            )
        )

    def _try_addr(self, ifname: str, family: str) -> str | None:
        try:
            return self.addr(ifname, family)
        except (LabError, json.JSONDecodeError, IndexError):
            return None

    def forward(self, *, nat_out: str | None = None) -> None:
        self.sh("sysctl -qw net.ipv4.ip_forward=1 net.ipv6.conf.all.forwarding=1")
        if nat_out:
            self.sh(f"iptables -t nat -A POSTROUTING -o {nat_out} -j MASQUERADE")


class Lab:
    """A set of nodes that is torn down completely when the ``with`` block ends."""

    def __init__(self, name: str, *, radios: int = 0) -> None:
        self.prefix = f"mm{next(_counter)}-"
        self.name = name
        self.nodes: dict[str, Node] = {}
        self.procs: list[tuple[str, subprocess.Popen[bytes], object]] = []
        self.tmp = Path(tempfile.mkdtemp(prefix=f"mmlab-{name}-"))
        self._free_radios: list[tuple[str, str]] = []
        self._links = 0
        self._hwsim = False
        if radios:
            self._load_hwsim(radios)

    # -- lifecycle --------------------------------------------------------
    def __enter__(self) -> Lab:
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()

    def _stop(self, only: str | None = None) -> None:
        for entry in reversed(list(self.procs)):
            owner, p, logf = entry
            if only is not None and owner != only:
                continue
            with contextlib.suppress(ProcessLookupError):
                os.killpg(p.pid, signal.SIGTERM)
            with contextlib.suppress(subprocess.TimeoutExpired):
                p.wait(timeout=5)
            logf.close()  # type: ignore[attr-defined]
            self.procs.remove(entry)

    def remove(self, node: Node) -> None:
        """Switch a node off: stop its daemons and delete it (radios go back to the pool host)."""
        self._stop(node.name)
        run(f"ip netns del {node.ns}", check=False)
        del self.nodes[node.name]

    def close(self) -> None:
        self._stop()
        keep = os.environ.get("MMLAB_KEEP_LOGS")
        if keep:
            dest = Path(keep) / self.name
            secret = shutil.ignore_patterns("*.key", "*.conf", "*.ctl")  # .ctl: unix sockets
            shutil.copytree(self.tmp, dest, dirs_exist_ok=True, ignore=secret)
        for n in self.nodes.values():
            run(f"ip netns del {n.ns}", check=False)
        if self._hwsim:
            run(f"modprobe -r {HWSIM}", check=False)
        shutil.rmtree(self.tmp, ignore_errors=True)

    def snapshot(self) -> str:
        """Interfaces, routes and tunnel state of every node, for failure reports."""
        parts = []
        for n in self.nodes.values():
            state = n.sh(
                "ip -br addr; ip route; ip -6 route | head -20; wg show 2>/dev/null; "
                "batctl meshif bat0 neighbors 2>/dev/null; tc qdisc show",
                check=False,
            )
            parts.append(f"===== {n.name} ({n.role})\n{state.stdout}{state.stderr}")
        return "\n".join(parts)

    def logs(self) -> str:
        """All daemon logs of this lab, for failure reports."""
        parts = [self.snapshot()]
        for f in sorted(self.tmp.rglob("*.log")):
            parts.append(f"===== {f.relative_to(self.tmp)}\n{f.read_text(errors='replace')[-4000:]}")
        return "\n".join(parts)

    # -- building blocks --------------------------------------------------
    def _load_hwsim(self, n: int) -> None:
        run(f"modprobe -r {HWSIM}", check=False)
        before = _phys()
        run(f"modprobe {HWSIM} radios={n}")
        self._hwsim = True
        new = wait_until(
            "hwsim radios", lambda: sorted(_phys() - before) if len(_phys() - before) >= n else None
        )
        for phy in new:
            devs = list((Path("/sys/class/ieee80211") / phy / "device" / "net").iterdir())
            self._free_radios.append((phy, devs[0].name))

    def take_radio(self) -> tuple[str, str]:
        if not self._free_radios:
            raise LabError("no free virtual radios left; raise Lab(radios=...)")
        return self._free_radios.pop(0)

    def node(self, name: str, role: str, *, island: str | None = None) -> Node:
        n = Node(self, name, role, island)
        run(f"ip netns add {n.ns}")
        n.sh("ip link set lo up")
        self.nodes[name] = n
        return n

    def cable(self, a: Node, a_if: str, b: Node, b_if: str) -> None:
        """An Ethernet cable between two nodes."""
        self._links += 1
        ta, tb = f"{self.prefix}a{self._links}", f"{self.prefix}b{self._links}"
        run(f"ip link add {ta} type veth peer name {tb}")
        run(f"ip link set {ta} netns {a.ns}")
        run(f"ip link set {tb} netns {b.ns}")
        a.sh(f"ip link set {ta} name {a_if} && ip link set {a_if} up")
        b.sh(f"ip link set {tb} name {b_if} && ip link set {b_if} up")

    def impair(
        self, node: Node, ifname: str, *, delay_ms: int = 0, loss_pct: float = 0, rate: str | None = None
    ) -> None:
        """Make a link worse (latency, loss, bandwidth), like a long radio hop."""
        opts = []
        if delay_ms:
            opts.append(f"delay {delay_ms}ms")
        if loss_pct:
            opts.append(f"loss {loss_pct}%")
        if rate:
            opts.append(f"rate {rate}")
        node.sh(f"tc qdisc replace dev {ifname} root netem {' '.join(opts)}")


@contextlib.contextmanager
def lab(name: str, *, radios: int = 0) -> Iterator[Lab]:
    with Lab(name, radios=radios) as lb:
        try:
            yield lb
        except BaseException:
            print(lb.logs())
            raise
