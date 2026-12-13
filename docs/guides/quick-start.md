# Quick start for technical users

*English · [Polski](../pl/guides/quick-start.md)*

!!! note "Status"
    Pre-alpha, December 2026 (MM OS v0.0.5). Labels used below: **today** = works with released software; **partial** = works, but with manual steps or lab-tested only; **planned** = designed, not implemented. Nothing here is a promise that every device works: check [Hardware platforms for MM OS](platforms.md) and [Hardware](hardware.md) first.

MishMesh is private by design, controlled by no company, free to use and owned by the people who run it. A node is built from **any unused hardware** that meets the requirements: a router, a small computer, a laptop, a phone, a LoRa radio. This page is for readers comfortable with Linux, `iw`, `ip` and WireGuard. Terms: [glossary](../glossary.md); model: [core model](../architecture/core-model.md).

## 1. Hardware combinations

| Combination | Element / functions | What you get | Status |
|---|---|---|---|
| Any router (Spot) + Box (Pi 3/4/5/Zero 2 W, x86-64 PC or laptop, SBC) on a LAN port | **Node**; Spot: `ap`, Box: `manager` | Identity `mm-xxxx`, panel at `http://mm.local`, router login stored encrypted on the Box. Router reconfiguration needs a driver; until one exists the panel lists 5 manual steps | partial |
| Box with an AP-capable WiFi chip, no router | Box: `manager` + `ap` | Own `MM-xxxx` network (NetworkManager shared mode, 10.42.0.0/24, NAT to uplink) | today |
| Box with WiFi near another node | Box: `manager` + link (STA) | Joins a neighbour's `MM-xxxx` as a client uplink | today |
| 2+ Boxes, each with an 802.11s radio (mt76 MT7612U/MT7921AU, ath9k/ath10k/ath11k) | **Island**; `mesh` | One batman-adv L2 segment, self-healing, fully offline | partial (lab-tested, manual) |
| Two Boxes with internet, one per island | **Bridge**; `bridge` | WireGuard tunnel + Yggdrasil: islands reach each other over 200::/7 | partial (lab-tested, manual) |
| Box + pair of 5 GHz PtP CPEs (NanoStation, SXT, LiteBeam) in L2 bridge mode | **Bridge** over radio, 5 to 15 km | batman-adv across the PtP link | planned |
| Box + RNode LoRa board (Heltec V3/V4, T-Beam, RAK4631) over USB | **Anchor** (with good placement); `bridge` | Reticulum/LXMF over LoRa between islands, unmodified `rnsd` | partial (manual, not in image) |
| Box + Meshtastic or MeshCore radio (BLE/USB) | **Gate**; `gateway` | Messages between LoRa networks and MishMesh | planned |
| OpenWrt router or travel router (GL.iNet MT3000, BPI-R3/R4) | Box Lite / native node | One device: `manager` + `ap` + mesh | planned (feed empty) |
| Any unused Android phone | Phone Gate / Spot / Box | Radio controller, hotspot or Box replacement | planned (no app yet) |
| Any MM OS Box + private ZeroTier network | remote `manager` | Operator opens the panel from anywhere | today |

Hard requirements for a Box: 64-bit or ARMv7 CPU, 512 MB RAM (1 GB recommended), 4 GB storage, Ethernet or a WiFi chip with AP mode. 802.11s needs mt76 or ath9k/10k/11k; most Realtek and Broadcom chips (including the Pi's built-in WiFi) cannot mesh.

## 2. Node (Spot + Box) — 10 minutes

**You need:** a router with a free LAN port, a Pi (or any x86-64 machine), microSD/USB ≥ 8 GB, Ethernet cable.

```bash
# Image: https://flash.mishmesh.network or GitHub Releases
wget https://github.com/mishmesh-network/net/releases/latest/download/SHA256SUMS
# download mm-os-<ver>-rpi-arm64.img.xz (or -x86-amd64) from the release, then:
sha256sum -c --ignore-missing SHA256SUMS
xzcat mm-os-*-rpi-arm64.img.xz | sudo dd of=/dev/sdX bs=4M conv=fsync status=progress
```

1. Optional, before first boot: set `wifi_country = PL` (your code) in `mm.conf` on the `bootfs` partition. For shell access on the Pi, enable SSH in Raspberry Pi Imager's OS customisation instead of `dd`; SSH is off and root is locked by default.
2. Cable the Box to the router, power on, wait ~2 min, open `http://mm.local` (or the `mm-xxxx` IP from the router's DHCP list).
3. Set the panel password within 60 minutes of power-on, then enter the router address, user and password.

**Verify:** `curl -s http://mm.local/api/status` returns JSON with the node ID; the panel shows *Router configured* or the manual checklist. On the console, `mm-agent status`.

## 3. Island (2+ Boxes) — manual, runtime only

**You need:** two or more Nodes from step 2 with the WiFi country set, each with an 802.11s-capable USB adapter (`iw list | grep -A10 "Supported interface modes" | grep "mesh point"`), shell access. For a bench test, batman-adv also runs over a spare Ethernet port instead of radio.

On every Box (`wlan1` = mesh adapter, `N` = 1, 2, 3…):

```bash
sudo nmcli device set wlan1 managed no
sudo iw dev wlan1 del; sudo iw phy phy1 interface add mesh0 type mp   # phy from `iw dev`
sudo ip link set mesh0 mtu 1532 up
sudo iw dev mesh0 mesh join mm-island-a freq 5180                      # same ID and channel on all Boxes
sudo modprobe batman-adv
sudo batctl meshif bat0 interface add mesh0      # or: ... add eth1  (cable test)
sudo nmcli device set bat0 managed no; sudo ip link set bat0 up
sudo ip addr add 10.99.0.N/24 dev bat0
```

**Verify:** `sudo batctl meshif bat0 neighbors` lists the other Boxes; `sudo batctl meshif bat0 originators` shows all of them; `ping 10.99.0.2` works; unplug one Box and traffic reroutes within ~40 s.

Limits today: the 802.11s link is open (no SAE); the commands do not survive a reboot; client subnets need static routes. Encryption, persistence and route distribution by `mm-agent` (`mm-mesh` profile) are planned. Reference values: [`mesh/README.md`](https://github.com/mishmesh-network/net/blob/main/mesh/README.md).

## 4. Bridge between islands — manual

**You need:** one Box in each island (from step 3), internet on both, one side reachable on UDP 51820 (the other may be behind NAT).

```bash
sudo apt install wireguard-tools
wg genkey | sudo tee /etc/wireguard/wg0.key | wg pubkey          # exchange public keys
sudo ip link add wg0 type wireguard
sudo wg set wg0 listen-port 51820 private-key /etc/wireguard/wg0.key
sudo ip addr add 10.200.0.1/30 dev wg0 && sudo ip link set wg0 up  # .2 on the other side
# reachable side (A):  sudo wg set wg0 peer <B_PUB> allowed-ips 10.200.0.2/32
# dialling side  (B):  sudo wg set wg0 peer <A_PUB> endpoint <A_IP>:51820 persistent-keepalive 25 allowed-ips 10.200.0.1/32
```

Then Yggdrasil (preinstalled, disabled) on every Box of both islands: `sudo yggdrasil -genconf | sudo tee /etc/yggdrasil/yggdrasil.conf`, set `MulticastInterfaces` regex to `^bat0$`; on bridge A add `Listen: ["tcp://10.200.0.1:12345"]`, on bridge B `Peers: ["tcp://10.200.0.1:12345"]`; `sudo systemctl enable --now yggdrasil`.

**Verify:** `sudo wg show` shows a recent handshake; `ping 10.200.0.2`; `sudo yggdrasilctl getPeers`; `sudo yggdrasilctl getSelf` (the node's 200::/7 address); from a Box in island A, `ping <200:… of a Box in island B>`.

Yggdrasil traffic is end-to-end encrypted. Persistence and automatic peering are planned.

## 5. LoRa link (Reticulum, optional)

```bash
pipx install rns                 # official, unmodified distribution; MishMesh ships no Reticulum code
rnodeconf --autoinstall          # flash RNode firmware onto the LoRa board
```

Add to `~/.reticulum/config` (frequency and power must be legal in your country; the example is the EU 869.4 to 869.65 MHz sub-band):

```ini
[interfaces]
  [[Island]]
    type = AutoInterface
    devices = bat0
  [[RNode LoRa]]
    type = RNodeInterface
    port = /dev/ttyACM0
    frequency = 869525000
    bandwidth = 125000
    txpower = 14
    spreadingfactor = 8
    codingrate = 5
```

Run `rnsd`; **verify** with `rnstatus` on both ends (interface up, peer announces seen). Licence note: [Reticulum in MishMesh](../architecture/reticulum.md).

## Next

Report your router or adapter ([router report](https://github.com/mishmesh-network/net/issues/new?template=router_report.yml), [hardware report](https://github.com/mishmesh-network/net/issues/new?template=hardware_report.yml)); full panel guide: [Set up a node](install-node.md); scenarios S1 to S15: [deployment scenarios](../architecture/deployment-scenarios.md); lab reproductions of steps 3 and 4: [`lab/tests`](https://github.com/mishmesh-network/net/tree/main/lab/tests) (`test_s3_island.py`, `test_s4_bridge.py`).
