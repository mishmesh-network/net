# Testing and emulators

!!! note "Status"
    First version, 2026-12-04. The lab tests the network model with reference
    configurations written in the test harness. When `mm-agent` can configure a
    node by itself, the same scenarios will check the agent instead of the harness.

Every commit and pull request is checked in emulated MishMesh networks on GitHub
Actions. No hardware is needed for that. This page says what is emulated, how,
what emulation cannot show, and how real hardware and test users fit in.

## Test tiers

| Tier | What | Where | When |
|---|---|---|---|
| T0 unit | Go agent (`agent/`), router drivers (`drivers/`), role rules (`lab/tests/test_roles.py`) | `ci.yml` | every push and PR |
| T1 scenarios | emulated devices, radios, islands and bridges in Linux network namespaces | `lab.yml`, job *scenarios* | every PR that changes code, weekly |
| T2 image boot | the Raspberry Pi image boots in QEMU, the agent panel answers | `lab-qemu.yml` | after every image build; stock Raspberry Pi OS weekly and on harness changes |
| T2½ always-on lab | newest release in an arm64 VM on Proxmox, stand-in router with real WiFi, smoke test, rollback | Netol Proxmox, [Test environments](test-environments.md) | every hour (new release) |
| T3 bench | 3 to 10 real Boxes and routers on a desk, automated | self-hosted runner (planned) | nightly and before a release |
| T4 field | test users with real routers in real buildings | test-user programme (planned) | each pre-release |

## How the emulation works (T1)

- **Device = network namespace.** Every phone, stock router, Box and bridge is a
  Linux network namespace with its own interfaces, routes and daemons.
- **Radio = `mac80211_hwsim`.** The Linux kernel module creates virtual WiFi
  cards that use the real Linux WiFi stack: real `hostapd` (AP), real
  `wpa_supplicant` (client and manager), real 802.11s mesh, WPA2 handshakes.
- **Island = 802.11s + batman-adv**, exactly as on a Box.
- **Cable = veth pair.** A stock router's LAN port to a Box, or "the internet"
  between two bridges.
- **Bad links = `tc netem`.** Latency, loss and bandwidth limits, for example
  40 ms and 2 % loss between islands.
- **Between islands = WireGuard + Yggdrasil**, the real binaries.

The harness is the Python package [`lab/mmlab`](https://github.com/mishmesh-network/net/tree/main/lab).
Each scenario is one short pytest file in `lab/tests/`.

### Scenarios covered now

| No. | Scenario | Roles | Media | Checks |
|---|---|---|---|---|
| S1 | Any stock router + microcomputer on Ethernet | client, ap (Spot), manager (Box) | WiFi, Ethernet | phone gets an address from the Box through the router; router stays AP-only |
| S2 | Microcomputer with its own WiFi card: AP and manager at once | client, AP, manager | 2 WiFi radios | manager joins the upstream AP and serves its own network; phone reaches the upstream Box |
| S3 | Island of three Boxes | AP, island | 802.11s + batman-adv | island forms; phone on Box 1 reaches Box 3; island heals when Box 2 is switched off |
| S4 | Two islands joined by bridges | bridge, island | 802.11s, Ethernet "internet" with loss, WireGuard, Yggdrasil | a node in island A reaches a node in island B over Yggdrasil, both ways |
| Q1 | Raspberry Pi image boots | Box | QEMU raspi3b, USB network | serial console reaches login, guest network answers (SSH); with MishMesh OS also `/healthz` and `/api/status` |

### Scenarios planned

| No. | Scenario | How it will be emulated |
|---|---|---|
| S5 | Router driver end to end: user types `192.168.1.1`, `admin`, password; Box configures the router | fake router web UIs (recorded HTML of real models) in a namespace; the driver must turn the emulated router into an AP-only MishMesh Spot |
| S6 | Multi-hop island, dense building, channel and leaf-role choice | `wmediumd` (per-link signal and loss between hwsim radios) or mininet-wifi |
| S7 | Reticulum over a slow link (LoRa-like, 1 to 10 kbit/s) | unmodified `rnsd` from PyPI with config files only, link limited by `tc`; written and reviewed by a human because of the [Reticulum rules in AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md) |
| S8 | MeshCore gateway | community simulator [meshcore_simv2](https://github.com/stachuman/meshcore_simv2) runs unmodified MeshCore firmware code against a virtual radio; the gateway talks to a simulated companion node |
| S9 | Meshtastic gateway | official Linux-native `meshtasticd` with simulated radio ([Meshtasticator](https://meshtastic.org/docs/software/meshtasticator/)) |
| S10 | Phone as manager of a MeshCore device or as hotspot AP | Android emulator in CI is possible but slow; first on real phones (T3) |
| S11 | Universal image + ZeroTier remote panel | private ZeroTier network in CI with a test network ID, or a self-hosted controller (ztncui) in a namespace |
| S12 | Update and rollback (A/B) | QEMU: install update, break it on purpose, check rollback |

## Image boot in QEMU (T2)

`lab/qemu/boot-smoke.sh` takes an image (`.img` or `.img.xz`), takes
`kernel8.img` and the Raspberry Pi 3 B+ device tree from the image's own boot
partition, and boots it with `qemu-system-aarch64 -M raspi3b`. The emulated
Pi has a USB network card; port 80 of the Pi is forwarded to the runner.

Three test-only adjustments make the Pi 3 model usable; none of them changes
the image for real hardware:

- the Bluetooth node is removed from the device tree copy, so the UART becomes a console;
- the watchdog is kept off (QEMU resets the board as soon as it is armed);
- a NetworkManager profile with the fixed address `10.0.2.15` is written into
  the image copy, because QEMU's USB network card drops broadcast frames and
  DHCP never gets an answer.

The image workflow calls `lab-qemu.yml` after each build with its artifact
`mm-os-rpi-arm64`. The test passes when the console shows a login prompt,
`GET /healthz` returns `ok` and `GET /api/status` returns JSON. Stock Raspberry
Pi OS Lite (pinned, trixie 2026-12-01) boots in about 4 to 5 minutes on a
GitHub runner.

Run it on your own Linux machine:

```sh
sudo apt install qemu-system-arm qemu-utils mtools device-tree-compiler fdisk xz-utils
lab/qemu/boot-smoke.sh mm-os-0.1.0-rpi-arm64.img.xz --http
```

QEMU emulates every CPU instruction, so a boot takes several minutes.

## Run the scenarios yourself

On Ubuntu 24.04 (a VM is fine; containers usually cannot load kernel modules):

```sh
lab/scripts/ci-prepare.sh
cd lab && sudo python3 -m pytest -v
```

Set `MMLAB_KEEP_LOGS=/tmp/lab-logs` to keep the hostapd, wpa_supplicant,
dnsmasq and Yggdrasil logs. In CI they are attached to the run as the
`lab-logs` artifact.

## What emulation cannot show

Emulation checks the logic and the software. It does not replace radios and real
routers. These need real hardware:

| Not covered | Why | Covered by |
|---|---|---|
| Radio range, interference, walls, antennas | `hwsim` radios hear each other perfectly; `wmediumd` only models loss numbers | T3 bench, T4 field |
| Real WiFi chips and drivers (mt76, Realtek, Broadcom) | mesh-mode support and bugs differ per chip and firmware | T3 bench with the adapters from [Hardware](hardware.md) |
| Real router web UIs and firmware quirks | each model and firmware version differs | recorded UIs (S5), then router reports from test users |
| Raspberry Pi 4 and 5 hardware | QEMU has no network for the Pi 4 model and no Pi 5 model; T2 uses the Pi 3 model and the same arm64 image | T3 bench: one Pi 4 and one Pi 5 |
| Throughput and CPU limits | emulated CPU and radio speeds are not real | T3 bench (iperf3 per hop) |
| LoRa, RNode, MeshCore and Meshtastic radios | simulators model the protocol, not the RF | T3 bench with 2 to 3 radios |
| Power cuts, SD card wear, heat | – | T4 field |

## Real hardware bench (T3), plan

1. Three to five Raspberry Pi Boxes (Pi 3, Pi 4, Pi 5), two stock routers of
   popular models, two USB WiFi adapters with mesh support, one LoRa radio.
2. A small PC on the same desk is a **self-hosted GitHub runner** with the label
   `mmn-bench`. It flashes the release candidate over the network (network boot
   or USB SD muxer), power-cycles the Boxes through a USB relay or smart plugs,
   and runs the same pytest scenarios against real devices (`mmlab` gets a
   "real node" backend that talks SSH instead of `ip netns exec`).
3. Nightly and before every release. Results go to the wiki page *Field Tests*.

Self-hosted runners must never run workflows from forks (GitHub setting:
require approval for outside contributors), because the bench is in someone's home.

## Test users (T4), plan

- Pre-release images go to a **test channel** (GitHub pre-releases); test users
  sign up on the website and get the flasher link for the test channel.
- The Box reports, only with the user's consent, an anonymous health summary
  (boot OK, role chosen, number of neighbours, router model) to the registry.
- A short checklist after 24 hours: did the router work as AP, did phones see
  `MM-…`, was anything slow. Problems go into the *router report* issue form.
- A release goes from test to stable after N test users in different buildings
  report no blocker.
