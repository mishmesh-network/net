# Hardware platforms for MM OS

**MM OS** (MishMesh OS in running text, files `mm-os-*`) is the system. A **Box** is the device that runs it next to a router, whatever the hardware: a Raspberry Pi, any spare laptop, a thin client, a cheap single-board computer (SBC) or a virtual machine. This page says which hardware can be a Box, which roles it can take, and how far each MM OS image is tested.

## Status of the images

| Status | Meaning |
|---|---|
| **tested** | Built on every change and booted in CI (QEMU); the panel answers, the provisioning slot is read and erased, the disk boots a second time |
| **untested** | Built on every change and checked inside the image (binary runs, services enabled, no secrets baked in), but QEMU cannot boot this SoC and nobody has reported a run on real hardware yet. Please send a [hardware report](https://github.com/mishmesh-network/net/issues/new?template=hardware_report.yml) |
| **experimental** | Built, but the board is at the edge of what MM OS needs (memory, vendor kernel, community base image). Expect problems; a failed build does not block a release |
| **unsupported** | No MM OS image is possible; the hardware can take another role (see [Microcontrollers](#microcontrollers)) |

A board moves from untested to tested after a successful run on real hardware is recorded in this table and in the lab.

## MM OS images

| Board file | Hardware | Arch | Base | Status | Boot test |
|---|---|---|---|---|---|
| `rpi-arm64` | Raspberry Pi 3, 4, 5, Zero 2 W, CM3/4/5 | arm64 | Raspberry Pi OS Lite (trixie) | tested | QEMU raspi3b |
| `x86-amd64` | any 64-bit PC: desktop, any spare laptop, thin client, mini PC; Proxmox, QEMU/KVM, VirtualBox, VMware, Hyper-V | amd64 | Debian 13 generic cloud | tested | QEMU q35, BIOS and UEFI |
| `generic-arm64` | 64-bit ARM with UEFI: QEMU virt, Proxmox/UTM/Parallels on ARM, arm64 servers, boards with EDK2 or U-Boot EFI | arm64 | Debian 13 generic cloud (arm64) | tested | QEMU virt, UEFI (AAVMF) |
| `orangepi-zero3` | Orange Pi Zero 3 (Allwinner H618, 1 to 4 GB) | arm64 | Armbian community build, trixie | untested | none (chroot checks) |
| `orangepi-zero2w` | Orange Pi Zero 2W (H618, 1 to 4 GB, no Ethernet on the board) | arm64 | Armbian community build, trixie | untested | none (chroot checks) |
| `bananapi-m4zero` | Banana Pi BPI-M4 Zero (H618, 2 to 4 GB) | arm64 | Armbian 26.11 stable, trixie | untested | none (chroot checks) |
| `luckfox-pico-max` | Luckfox Pico Max (Rockchip RV1106, Cortex-A7, 256 MB) | armhf | Armbian community build, vendor kernel 6.1 | experimental | none (chroot checks) |
| none | Raspberry Pi Pico / Pico 2, ESP32, nRF52 and other microcontrollers | | | unsupported | |

Every release lists these in `mm-os-X.Y.Z-platforms.json`; each image also carries `mm-os-X.Y.Z-<board>.board.json` and `/etc/mm-release` (`MM_BOARD_STATUS`).

Notes on the Armbian images:

- Armbian minimal images have one ext4 partition and no FAT boot partition. `mm.conf` and `mm/provision.json` are in `/boot/firmware` on that partition, so they cannot be edited from Windows or macOS after flashing. Use the panel, or a personal image from the web generator (the provisioning slot at 1 MiB works as on the Pi).
- SSH is off, the root password is locked and Armbian's first-login wizard is removed, as on the Raspberry Pi image. Setup happens in the panel at <http://mm.local>.
- Orange Pi Zero 3/2W and Luckfox are only published as Armbian **community** builds: unsigned and sometimes removed. The image pins the file by SHA256; when it disappears, the board file has to move to a newer build.

## Which hardware for which role

Roles are described in [node roles](../architecture/node-roles.md); functions (`manager`, `ap`, `bridge`, `gateway`) in the [core model](../architecture/core-model.md).

| Hardware | Typical price (2026, used or new) | Box (manager next to a Spot) | Own WiFi AP / mesh (ap, 802.11s) | Anchor / Gate (several radios, LoRa, many clients) | Notes |
|---|---|---|---|---|---|
| Old PC or mini PC (x86-64, 2 GB+) | 0 to 60 USD | yes | with a USB adapter on mt76 (MT7612U, MT7921AU) | yes, best value for an Anchor | 10 to 30 W; pick fanless or low-power models |
| Any spare laptop (x86-64, 2010 or newer) | 0 | yes | built-in Intel WiFi rarely does 802.11s; Atheros ath9k/ath10k does; or a USB adapter | yes | the battery works as a UPS; close the lid and set "lid switch ignore" |
| Thin client: Dell Wyse 3040 (Atom x5-Z8350, 2 GB, 8/16 GB eMMC) | 15 to 30 USD | yes | USB adapter only | light Gate | about 3 W, UEFI 64-bit; write the image to a USB stick or the eMMC |
| Thin client: Dell Wyse 5070, HP t620/t630/t640, Fujitsu Futro S740 | 20 to 60 USD | yes | USB or M.2/mini-PCIe card (ath10k, mt7921) | yes | M.2 SATA, 4 to 8 GB RAM; the best low-power Anchor |
| 32-bit only PCs (Wyse Cx0, Atom N2xx, Pentium 4) | 0 | no | | | Debian 13 has no 32-bit PC installer or kernel; not supported |
| Raspberry Pi 4 / 5 | 45 to 80 USD | yes | built-in WiFi: AP yes, 802.11s no; USB mt76 for mesh | yes | reference board |
| Raspberry Pi Zero 2 W / Pi 3 | 15 to 35 USD | yes (512 MB / 1 GB) | AP on the built-in WiFi | no | needs a USB Ethernet adapter for a wired Spot on the Zero 2 W |
| Orange Pi Zero 3 | 20 to 35 USD | yes | built-in UWE5622: AP on 5 GHz works, AP + client at once reported to hang; USB mt76 for mesh | light | 1 GbE; cheapest full Box with Ethernet |
| Orange Pi Zero 2W | 15 to 30 USD | yes, with USB Ethernet | as Zero 3 | no | no RJ45 on the board |
| Banana Pi BPI-M4 Zero | 25 to 40 USD | yes | USB mt76 recommended | light | Pi Zero form factor; Armbian stable images |
| Luckfox Pico Max / Pro | 12 to 20 USD | experimental: manager over Ethernet only, Box leaf | no radio on the board | no | 256 MB RAM and 100 Mbit Ethernet; good as a wired Box or a serial bridge to a LoRa radio |
| Luckfox Pico / Pico Mini (64 MB) | 7 to 10 USD | no | | | too little memory for Debian; could only run a future MM agent on Buildroot |
| Other SBCs with Armbian or DietPi (Radxa, NanoPi, Rock, Orange Pi 3/5, Banana Pi M5) | 20 to 120 USD | yes, as a new board file | depends on the WiFi chip | yes (RK3566/RK3588) | add `image/boards/<board>.env` with `BOARD_HOOK=armbian` |
| OpenWrt router or travel router (GL.iNet MT3000, BPI-R3/R4) | 25 to 120 USD | Box Lite / native node (OpenWrt feed, not MM OS) | yes | yes (BPI-R4) | see [openwrt-feed](https://github.com/mishmesh-network/net/tree/main/openwrt-feed) |
| Any unused Android phone | 0 | Phone Box leaf | Phone Spot | Phone Gate | see [any unused phone](old-phones.md) |

Rule of thumb: a Box needs a 64-bit (or ARMv7) CPU, **512 MB RAM** (1 GB recommended), 4 GB of storage, and Ethernet or a WiFi chip that the kernel supports in AP mode. Mesh (802.11s) needs an mt76, ath9k, ath10k or ath11k chip; most Realtek and Broadcom chips cannot do it.

## Microcontrollers

Microcontrollers (Raspberry Pi Pico and Pico 2 with RP2040/RP2350, ESP32, nRF52) cannot run Linux, so they never run MM OS. They are useful as **radio nodes** next to a Box:

| Board | Role in MishMesh | Firmware |
|---|---|---|
| Raspberry Pi Pico / Pico W / Pico 2 + SX1262 LoRa module (Waveshare Pico-LoRa-SX1262, RAK11310) | LoRa node, connected to a Box over USB serial (capability `serial-radio`), or a standalone repeater | Meshtastic (supported on RP2040 with the Waveshare module), MeshCore |
| ESP32-S3 / nRF52840 LoRa boards (Heltec V3/V4, LilyGO T-Beam, RAK4631) | LoRa node or RNode for Reticulum on an Anchor | Meshtastic, MeshCore, RNode, LoRa APRS, MeshCom, microReticulum; see [open mesh and LoRa projects](../research/open-mesh-projects.md) |
| ESP32 (plain) | Improv setup helper, sensor, small serial bridge | own firmware later |

The Box finds such a radio by its USB ID and runs the matching gateway block. Flashing works from the browser over Web Serial (see [provisioning](../architecture/provisioning.md)). A separate MM firmware for microcontrollers is not planned now: the existing LoRa firmwares already cover the radio part.

## Not yet

- Images for Radxa, NanoPi and Orange Pi 5 boards: same pattern, add a board file when someone can test.
- A minimal MM agent build for 64 MB boards (Buildroot) and an installer for an existing Debian, Armbian or DietPi system.
- Real-hardware results for every untested board.
