# Lab

Emulated MishMesh Network for CI and for your own machine. Full description:
[docs/guides/testing.md](../docs/guides/testing.md).

| Path | What |
|---|---|
| `mmnlab/` | Python harness: nodes are network namespaces, radios are `mac80211_hwsim` WiFi cards, cables are veth pairs |
| `mmnlab/roles.py` | role names (client, AP, manager, bridge, island) and what each device can do |
| `tests/test_s*.py` | scenarios S1 to S4 (router + Box, AP + manager, island, bridged islands) |
| `mmroot/mkpki.sh`, `tests/test_mmroot_pki.py` | MM root simulation, stage 1: name-constrained PKI checked with real TLS handshakes, no root needed ([RFC 0003](../docs/rfcs/0003-mm-root.md)) |
| `mmnlab/mmroot.py`, `tests/test_s8_mmroot_names.py` | MM root simulation, stage 2a: signed registry export, Unbound on the Box, HTTPS to `shop.krk.mm.internal`, island offline |
| `qemu/boot-smoke.sh` | boots a Raspberry Pi image in QEMU and checks the agent panel |
| `scripts/ci-prepare.sh` | installs tools and kernel modules on Ubuntu 24.04 |
| `pve/` | always-on lab on Proxmox: arm64 VM that follows every release, stand-in router with a real WiFi card, smoke tests ([guide](../docs/guides/test-environments.md)) |

```sh
lab/scripts/ci-prepare.sh
cd lab && sudo python3 -m pytest -v
```

Still planned here (see the testing guide): real-hardware bench (3 to 10 Boxes,
self-hosted runner), recorded router web UIs for driver tests, wmediumd
multi-hop and dense-building simulation, field-test measurements (iperf3 per
hop, latency, voice quality, MTU/MSS). Results go to the wiki page *Field Tests*.
