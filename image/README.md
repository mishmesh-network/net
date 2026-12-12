# MishMesh Network OS image

**MM OS** (MishMesh OS): the system image for a **Box** (see the [core model](../docs/architecture/core-model.md)). MM OS is the system; a Box is any computer that runs it next to a stock router, runs `mm-agent` and gives the user a simple web panel. Boards and their status (full table and role advice: [Hardware platforms for MM OS](../docs/guides/platforms.md)):

| Board | Hardware | Status |
|---|---|---|
| `rpi-arm64` | Raspberry Pi 3, 4, 5, Zero 2 W, CM3/4/5 (64-bit) | tested (QEMU raspi3b) |
| `x86-amd64` | x86-64 PCs, any spare laptops, thin clients, virtual machines (see [x86-64 and virtual machines](#x86-64-and-virtual-machines)) | tested (QEMU, BIOS and UEFI) |
| `generic-arm64` | 64-bit ARM with UEFI: QEMU virt, Proxmox/UTM on ARM, arm64 servers, EDK2 boards | tested (QEMU virt, UEFI) |
| `orangepi-zero3`, `orangepi-zero2w`, `bananapi-m4zero` | Allwinner H618 boards, Armbian base | untested (built, chroot checks only) |
| `luckfox-pico-max` | Rockchip RV1106, 256 MB, 32-bit ARM, Armbian base | experimental |

Other boards are added as board files (see [Adding a board](#adding-a-board)).

User guide: [Set up a node with the MishMesh OS image](../docs/guides/install-node.md).

## What is in the image

| Part | What it does |
|---|---|
| Raspberry Pi OS Lite (Debian 13 "trixie"), official image | kernel, firmware, NetworkManager, Avahi (mDNS), cloud-init (so Raspberry Pi Imager customisation still works) |
| `mm-agent boot` (systemd oneshot, every boot) | creates the node key and ID, names the host `mm-xxxx`, applies `mm.conf` and provisioning, sets the WiFi country, starts or stops ZeroTier |
| `mm-agent serve` (port 80) | the local web panel, English and Polish |
| `mm-mdns-alias` | publishes `mm.local` so a single node is always at <http://mm.local> |
| ZeroTier One (official repository, key pinned) | remote setup in ZeroTier mode only; disabled otherwise |
| Yggdrasil, batctl | installed, disabled; used by the mesh and overlay blocks |

No user account with a password, no SSH and no outside connections in the default (LAN) mode. The console shows the panel address.

## x86-64 and virtual machines

Board `x86-amd64` builds the same system from the official **Debian 13 generic cloud image**
(`debian-13-generic-amd64-<date>.tar.xz` from cloud.debian.org, pinned in
[`boards/x86-amd64.env`](boards/x86-amd64.env)). Asset: `mm-os-X.Y.Z-x86-amd64.img.xz`, a raw
disk that boots with **BIOS (SeaBIOS) and UEFI (OVMF)**; the EFI loader is the one Debian ships (signed shim), Secure Boot itself is not tested yet.

| Difference from the Raspberry Pi image | Why |
|---|---|
| GPT: p1 root (grows), p14 BIOS boot, p15 EFI | Debian cloud layout |
| p14 moved from 1 MiB to 2 MiB, GRUB for BIOS re-installed, 1 to 2 MiB zeroed | the provisioning slot sits at 1 MiB on every board, so personal images, `mm_image.py` and the agent work unchanged |
| The EFI partition is mounted at `/boot/efi` and bound to `/boot/firmware` | the agent finds the slot and `mm/provision.json` there, as on a Pi; `mm.conf` is on the EFI partition |
| NetworkManager, Avahi and qemu-guest-agent added; netplan renders to NetworkManager; cloud-init leaves network and hostname alone | the agent drives the network with `nmcli`, as on Raspberry Pi OS; a hypervisor's cloud-init drive can still add SSH keys |
| Serial console on `ttyS0` | headless VMs and the Proxmox console |

Run it:

```bash
xz -d mm-os-X.Y.Z-x86-amd64.img.xz
# Proxmox
qm create 9100 --name mm --machine q35 --memory 1024 --net0 virtio,bridge=vmbr0 --serial0 socket --ostype l26
qm importdisk 9100 mm-os-X.Y.Z-x86-amd64.img local-lvm && qm set 9100 --virtio0 local-lvm:vm-9100-disk-0 --boot order=virtio0
# QEMU/KVM
qemu-system-x86_64 -machine q35,accel=kvm -m 1024 -drive file=mm-os-X.Y.Z-x86-amd64.img,format=raw,if=virtio -nic user,hostfwd=tcp::8080-:80
# VirtualBox, VMware, Hyper-V: convert first
qemu-img convert -O vdi  mm-os-X.Y.Z-x86-amd64.img mm.vdi     # vmdk, vhdx likewise
```

A personal image works the same way: write the slot with `provisioning/tools/mm_image.py slot` (or the web
generator) before the first boot. [`lab/qemu/boot-smoke-x86.sh`](../lab/qemu/boot-smoke-x86.sh) checks
both firmwares, the slot and a second boot; CI runs it after every x86 build.

## Setup modes

| Mode | Set by | Needs internet | Who opens the panel | Router data entered |
|---|---|---|---|---|
| **LAN** (default) | nothing | no | the user, on the same network: <http://mm.local> | in the panel |
| **ZeroTier** | `mode = zerotier` + `zerotier_network = …` in `mm.conf`, or in the panel | yes | the network operator, from anywhere, at the node's ZeroTier address (after approving the node in ZeroTier) | in the panel, remotely |
| **Personal image** | the web image generator (`provisioning/`) writes the provisioning slot, or the user copies `mm/provision.json` to the boot partition | no | nobody needs to: router data, panel password and router binding are already in the image | before download |

`mm.conf` lives on the FAT boot partition, so it can be edited on any computer after flashing. See [`bootfs/mm.conf`](bootfs/mm.conf).

On first boot `mm-agent boot` reads provisioning (schema `provisioning/schema/provision.v1.json`, reader `agent/internal/provision`), moves the router login into the encrypted store, then zeroes the slot and deletes the file. Expired payloads are ignored and erased.

## Panel security

- **Claim window**: a new node accepts its first panel password only during the first 60 minutes after power-on. After that it needs a power cycle. A personal image or `panel_password_hash` in `mm.conf` skips the claim.
- Passwords are stored as PBKDF2-SHA256 hashes (600,000 iterations).
- Sessions: random tokens, HttpOnly SameSite=Strict cookies, CSRF token on every form, Origin check on every POST, 5 failed logins per minute per address.
- **Router credentials** are kept in an AES-256-GCM store (`/var/lib/mm/secrets.enc`) with a key generated on the device at first boot. This protects backups and copied state; it does not protect against someone with root or the SD card in hand, because the key is on the same card. A secure element (ATECC608B / TPM) is planned.
- The panel only probes **private** router addresses (RFC 1918, link-local, CGNAT), so it cannot be used to scan the internet.
- Plain HTTP on the local network. HTTPS with a self-signed certificate would show a browser warning to every user; a better scheme (e.g. certificates per node signed by the Core) is future work.

## Router setup today

The panel checks that the router answers, records its web interface (title, server, MAC) and, for routers with HTTP basic auth, checks the login. Changing the router's settings needs a **router driver** (`drivers/`, Python + Playwright). When a driver is installed at `/usr/libexec/mm/router-apply`, the agent runs it with the credentials in its environment. Until drivers exist for a model, the panel shows the exact manual steps (WiFi name `MM-xxxx`, WPA2 key, WPS off, remote admin off).

## Build it yourself

Requirements: Linux, root, `parted`, `fdisk` (sfdisk), `e2fsprogs`, `mtools`, `dosfstools`, `xz-utils`, `gpg`, `python3`, Go 1.24, and for arm64 boards on an x86 host, or any armhf board, also `qemu-user-static` with binfmt_misc.

```bash
cd agent && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../image/out/mm-agent ./cmd/mm-agent && cd ..
sudo image/build.sh --agent image/out/mm-agent            # writes image/out/mm-os-<version>-rpi-arm64.img.xz
sudo image/build.sh --agent image/out/mm-agent --no-xz    # faster, raw .img only
# x86-64: agent for amd64, then
sudo image/build.sh --board x86-amd64 --agent image/out/mm-agent-amd64
```

The script downloads the base image once (checked against the pinned SHA256), grows the root partition by 512 MB, installs the MishMesh packages in a chroot, enables the services, runs a smoke test (binary runs, services enabled, ZeroTier and userconfig disabled, no node state or ZeroTier identity baked in), writes `mm.conf` to the boot partition, checks that the 64 KiB provisioning slot at 1 MiB is still empty and writes checksums and a package list. A build takes about 3 minutes on a 4-core machine plus compression.

Run the agent on a laptop without a Pi:

```bash
cd agent && go run ./cmd/mm-agent serve -root /tmp/fake-root -listen 127.0.0.1:8080
```

With `-root` the agent never runs real system commands; it logs them instead.

## Releases

| Event | What happens |
|---|---|
| Pull request or push to `main` touching `image/` or `agent/` | [`image.yml`](../.github/workflows/image.yml) builds every board (arm64 boards on native arm64 runners, x86-64 and the 32-bit ARM board on x86-64 runners) and keeps them as the Actions artifacts `mm-os-<board>` for 7 days; the Raspberry Pi image boots in QEMU raspi3b, the x86 image under BIOS and UEFI, the generic arm64 image on QEMU virt with UEFI. Untested and experimental boards cannot block a release |
| release-please merges a release PR (tag `vX.Y.Z`) | [`release-please.yml`](../.github/workflows/release-please.yml) calls `image.yml`, which attaches the image to the GitHub Release |
| a maintainer pushes a `v*` tag, or runs the workflow by hand with a tag | same as above |

Release assets per board:

| File | Use |
|---|---|
| `mm-os-X.Y.Z-rpi-arm64.img.xz` | flash with Raspberry Pi Imager, balenaEtcher or `dd` |
| `….img.xz.sha256`, `….img.sha256`, `SHA256SUMS` | checksums of the compressed and the raw image |
| `….packages.tsv` | every Debian package and version in the image |
| `….board.json`, `mm-os-X.Y.Z-platforms.json` | board name, architecture, base image and status (tested / untested / experimental) |
| `….os-list.json` | Raspberry Pi Imager repository entry (App Options → Content Repository → custom URL) |
| `….head.img.gz`, `….tail.img.gz`, `….parts.json` | parts for the web image generator ([provisioning](../provisioning/)) |

Every asset gets a [GitHub artifact attestation](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations) (Sigstore-signed build provenance). Verify a download with:

```bash
sha256sum -c mm-os-X.Y.Z-rpi-arm64.img.xz.sha256
gh attestation verify mm-os-X.Y.Z-rpi-arm64.img.xz -R mishmesh-network/net
```

Reproducibility: the base image is pinned by SHA256 and the build time comes from the git commit (`SOURCE_DATE_EPOCH`). Debian packages are installed from the live archive, so two builds of the same commit can differ in package versions; `packages.tsv` records exactly what went in.

## Adding a board

Create `boards/<board>.env` with `BASE_URL`, `BASE_SHA256`, `BOARD_ARCH` (`arm64`, `amd64` or `armhf`), `DEBIAN_SUITE`, `GROW_MB`, `BOARD_NAME` and `BOARD_STATUS` (`tested`, `untested`, `experimental`; `BOARD_TEST` names the CI boot test), and add the board to the matrix in `image.yml` with the same status. Optional:

| Variable | Use |
|---|---|
| `BASE_FORMAT` | `img.xz` (default) or `tar.xz` (Debian cloud tarball with `disk.raw`) |
| `ROOT_PART`, `BOOT_PART` | partition numbers (defaults 2 and 1). `BOOT_PART=none`: no FAT boot partition (Armbian); `mm.conf` goes to `/boot/firmware` on the root file system |
| `BIOS_BOOT_PART` | BIOS boot partition moved off the slot to 2 MiB, GRUB re-installed (x86) |
| `EFI_MOVE_PART` | FAT EFI partition rebuilt at 2 MiB with the same serial and PARTUUID (Debian arm64 cloud image) |
| `BOARD_HOOK` | name of `boards/<hook>.customize.sh` run in the chroot (default: the board name). `armbian` fits every Armbian minimal image: NetworkManager, Avahi, SSH off, root locked, no first-login wizard, `/boot/firmware` bind mount |

The base must be a Debian-family image, and no partition or boot loader may use 1 MiB to 1 MiB + 64 KiB once the build is done (the provisioning slot); the build stops if it does. Allwinner images keep U-Boot below 1 MiB and start the root partition at 4 MiB; Rockchip images from Armbian start at 16 MiB. A board becomes **tested** only with a CI boot test or a recorded run on real hardware.

## Planned

- A/B updates with signed bundles and rollback (RAUC or SWUpdate).
- Router drivers shipped in the image.
- Mesh (802.11s + batman-adv) and Yggdrasil blocks switched on by the agent.
- More Armbian boards (Radxa, NanoPi, Orange Pi 5) once someone can test them, an installer for an existing Debian/Armbian system, and an OpenWrt package for Box Lite.
