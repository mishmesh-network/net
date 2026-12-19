# Test environments on Proxmox (always-on lab)

!!! note "Status"
    First version, 2026-12-06. Two environments run on the Netol Proxmox
    cluster: **env 1** on host `pve241` (Box + stand-in router with a real WiFi
    radio) and **env 2** on host `pve240` (Box only, until it gets a router).
    Scripts: [`lab/pve/`](https://github.com/mishmesh-network/net/tree/main/lab/pve).

The CI lab ([Testing and emulators](testing.md)) starts from zero on every run.
This lab is the opposite: it **stays on**, always runs the newest MishMesh OS
release, and can be opened by a person (panel, SSH, a phone on the WiFi).
It sits between tier T2 (image boot in QEMU) and tier T3 (real bench).

## What runs where

```mermaid
flowchart LR
  GH[GitHub release<br/>mm-os-X.Y.Z-rpi-arm64.img.xz] -->|Lab bench workflow<br/>on a self-hosted runner| U[mmn-lab-update<br/>on the Proxmox host]
  U -->|disk + provisioning slot| PI[VM mm-pi-*<br/>arm64 virt, MishMesh OS]
  PI ---|test LAN bridge<br/>no host IP| R[stand-in router<br/>OpenWrt VM or real router]
  R -.->|WiFi MM-xxxx| P[phone / laptop]
  H[host-only mgmt bridge] --- PI
  H --- R
  O[lab admin over ZeroTier] -->|panel :82xx, SSH :22xx| H
```

| Part | Env 1 (`pve241`) | Env 2 (`pve240`) |
|---|---|---|
| Box VM | `mm-pi-241` (VMID 24110), 2 vCPU, 1.5 GB, low CPU priority | `mm-pi-240` (VMID 24010), 2 vCPU, 1 GB, low CPU priority |
| Test LAN bridge | `vmbr10` (no host address) | `vmbr10` (no host address) |
| Management bridge | `vmbr11` (host-only) | `vmbr11` (host-only) |
| Stock router | `mmn-router-241` (VMID 24111): OpenWrt 25.12 VM with the host's Intel 7260 WiFi card passed through; later the physical router on a dedicated NIC in the same bridge | none yet (planned: physical router + USB NIC) |
| WiFi for people | `MM-xxxx`, 2.4 GHz channel 6, broadcast by the router | none yet |
| Panel / SSH | forwarded from the host's ZeroTier address, ports 8241 / 2241 | ports 8240 / 2240 |

The test LAN bridge has **no host address on purpose**: a stock router brings
its own `192.168.x.1` and DHCP server, which must never reach the production LAN.

## The "virtual Raspberry Pi"

The Box VM runs the **released image unchanged**, with a short list of
test-only adjustments applied to a copy (`lab/pve/mmn-lab-disk.sh`):

| Adjustment | Why |
|---|---|
| QEMU machine `virt` (arm64, emulated CPU) instead of `raspi3b` | `raspi3b` only has a USB network card that drops broadcast frames, so DHCP behind a router never works; `virt` has virtio network cards that can sit in a Proxmox bridge |
| Generic Debian arm64 kernel, initrd and modules added (from the official `debian-13-generic-arm64` cloud image, SHA-512 checked) | the Raspberry Pi kernel has no virtio and no generic PCI host driver. The Pi kernel and firmware stay in the image; QEMU boots the Debian kernel directly |
| Provisioning slot written at 1 MiB with a fresh `provision.v1` payload (router address and login, panel password hash, WiFi country) | the same bytes the web flasher writes; the payload is one-shot and valid for 24 h |
| NetworkManager profile with a fixed address on the management NIC, matched by MAC, never the default route | admin and smoke-test access without touching the test topology |
| Scenario S1 profile: the Box serves DHCP (`10.42.1.0/24`) on the test LAN | the agent does not do this yet; same reference configuration as `box.dhcp_server()` in `lab/tests/test_s1_router_box.py` |
| Router driver at `/usr/libexec/mm/router-apply` (`lab/pve/drivers/openwrt-ubus.py`) | no driver ships in the image yet |
| SSH for root with the lab admins' **public** keys | the agent parses `remote.ssh_authorized_keys` but does not apply it yet |
| `rpi-eeprom-update` masked | there is no EEPROM in a VM |

The faithful `raspi3b` boot check stays in CI (`lab/qemu/boot-smoke.sh`, T2).
What the `virt` VM cannot show: Pi hardware, the Pi kernel, real WiFi chips
in the Box (until a USB WiFi adapter is passed through, see below).

## Update loop

GitHub starts the update: the **Lab bench** workflow (`.github/workflows/lab-bench.yml`)
runs after every successful Release workflow on `main`, or by hand
(Actions → Lab bench → Run workflow, with a tag and "force"). It runs on a self-hosted
runner on each lab host (see [GitHub runner](#github-runner)) and shows the smoke test
and T0 result on the workflow run. On most merges there is no new release and the
run ends "up to date" within seconds. `mmn-lab-update.sh` then does:

1. Ask GitHub for the newest release of `mishmesh-network/net`.
2. Download `mm-os-X.Y.Z-rpi-arm64.img.xz`, check `….img.xz.sha256`.
3. Write a fresh provisioning payload (`mmn-lab-payload.py`) and build the VM disk
   with `provisioning/tools/mm_image.py` **from the same tag**.
4. Shut the VM down, take a ZFS snapshot of its disk, copy the node state
   (`/var/lib/mm`: identity, encrypted secrets with the WiFi key, panel and router
   state; SSH host keys) onto the new disk, write it, boot. The Box keeps its node ID,
   so the SSID `MM-xxxx` and its key stay the same across releases and phones stay
   connected. `--fresh` skips the copy (first-install path).
5. Run the smoke test (`mmn-lab-smoke.sh`). If it fails, roll back to the snapshot
   and the previous kernel, and keep the console log as `failed-<ver>-<time>.console.log`.
6. Run the **T0 unit tests of the same tag** (`mmn-lab-t0.sh`: `go test ./...` in
   `agent/`, pytest in `drivers/` and `provisioning/`) in an unprivileged Debian LXC
   (env 1, CT 24112). The result goes to `history.log`, `vm/<vmid>/t0.txt` and
   `t0/<tag>.log`; a failure is recorded but does not roll the VM back.
   When the lab is already up to date but T0 has not passed for that release, the
   next run re-runs T0 only, so a fix to the lab scripts clears a stale failure.
7. Keep 2 releases and 2 snapshots.

`LAB_CHANNEL=stable` (default) follows GitHub's "latest" release; `test` takes the
newest release including pre-releases (the test channel in [Testing](testing.md)).
The T1 scenarios (hwsim) still run only in CI; they need a VM with kernel modules.

The hourly `mmn-lab-update.timer` is only a fallback for a host without a runner
(`mmn-lab-runner.sh timer-on|timer-off`).

`mmn-lab-health.timer` (every 15 min) starts the VM if it is down and records a
smoke test in `vm/<vmid>/smoke.json`. Both VMs have `onboot: 1`.

### Smoke test

| Check | Required |
|---|---|
| `GET /healthz` answers `ok` (boot takes about 3 minutes on an i7-4790) | yes |
| `GET /api/status` is JSON and `version` is the deployed release | yes |
| `MM-BOOT-OK <node-id> <version>` on the serial console | no (recorded) |
| SSH banner on the management address | no (recorded) |
| the router is configured: the test logs in to the panel and presses "check router" (`mmn-lab-panel.py recheck`); passes when the phase is `configured` | no (recorded; `LAB_ROUTER_REQUIRED=req` makes it required) |

## Stand-in router (env 1)

`lab/pve/mmn-lab-openwrt.sh` creates an OpenWrt x86-64 VM that behaves like a
stock router you can configure over its web interface:

- `eth0` LAN in the test bridge, static address `10.42.1.2`, its DHCP server off
  (the Box serves DHCP, scenario S1);
- `eth1` WAN in the production bridge (DHCP client, only for package installs;
  the MishMesh plan turns it off);
- `eth2` in the management bridge for the lab admin (SSH, LuCI);
- the host's Intel Wireless 7260 (PCIe) passed through. On first boot an
  `rc.local` step installs `kmod-iwlwifi`, `iwlwifi-firmware-iwl7260` and
  `wpad-basic-mbedtls`, sets the radio to 2.4 GHz channel 6 and reboots once
  (netifd loads its WiFi handler only at start).

On boot the Box finds the router from its provisioning payload and runs the
driver `openwrt-ubus`. The driver logs in through LuCI's ubus JSON-RPC (the
same web interface a person would use) and applies the MishMesh plan
(`drivers/src/mm_drivers/plan.py`): WiFi on in AP mode bridged to LAN, SSID
`MM-xxxx` and the Box's WPA2 key, channel 6, WPS off, DHCP off, WAN off,
no remote administration. Then it checks that the radio is up with the MishMesh SSID.
Not done yet: replacing the router's admin password.

The Intel 7260 can be an access point on 2.4 GHz only (5 GHz is "no initiate
radiation" for AP mode) and **has no mesh point mode**, so it cannot take part
in 802.11s. Use it for the stand-in router, for monitor-mode captures and as a
WiFi client in other scenarios.

Two kinds of router in this guide, not to be confused:

| | Virtual stand-in router | Physical stock router |
|---|---|---|
| What | OpenWrt VM `mmn-router-241` | a spare stock router, e.g. a cable, ADSL or fibre router from its original home use; what it was made for does not matter to MishMesh |
| WAN | a virtual port on `vmbr0`, used once at first boot to install the WiFi packages; the MishMesh driver then disables it | not connected |
| LAN | test bridge `vmbr10` | dedicated NIC in `vmbr10` |
| WiFi | host Intel 7260 passed through | the router's own radio |

### Replacing it with a physical router

1. Plug a dedicated NIC into the host (USB 3 GbE adapter or PCIe card).
2. Set `LAB_TEST_NIC=<interface>` in `/etc/mmn-lab/lab.env`, put the NIC into
   `bridge-ports` of the test bridge, `ifreload -a`. Never put it into `vmbr0`.
3. Cable: router **LAN** port to the new NIC. The router's **WAN port stays
   unplugged**. MishMesh uses the stock router only as an access point; its WAN and
   whatever it was originally made for play no part, and the Box serves
   addresses on its LAN.
4. Write `/etc/mmn-lab/router.env` (`ROUTER_IP`, `ROUTER_USER`, `ROUTER_PASSWORD`,
   optional `ROUTER_MAC`, mode 600) and stop the stand-in router VM.
5. A router without a driver ends in phase `need_driver`, with the manual steps in
   the panel. Writing a driver for the model is scenario S5.

## x86 MishMesh VMs and the mesh segment

Board `x86-amd64` ([image README](https://github.com/mishmesh-network/net/blob/main/image/README.md#x86-64-and-virtual-machines))
runs natively under KVM, so an x86 MishMesh node boots in about 15 seconds instead of minutes.
`lab/pve/mmn-lab-x86.sh` puts one on a lab host with three NICs:

| NIC | Bridge | What for |
|---|---|---|
| `net0` uplink | `vmbr0`, DHCP | **with internet**. Host nftables (`/etc/mmn-lab/x86-uplink-<vmid>.nft`) let it talk to the internet only, not to the host, the LAN or ZeroTier, in either direction; the gateway only for DNS and DHCP |
| `net1` mesh | `vmbr12`, no host address, MTU 1450 | **without internet**: the shared segment of all MishMesh VMs on the host |
| `net2` management | `vmbr11` | panel and smoke tests, as for the Pi VM |

How nodes reach each other:

- **Without internet**: Yggdrasil finds the other nodes on the mesh segment by link-local multicast
  and gives every node a stable IPv6 address in `200::/7` derived from its key. No router, DHCP, DNS
  or internet is involved. Between lab hosts the segment can be stretched over the local network with
  VXLAN (`LAB_MESH_VXLAN_REMOTE`; 50 bytes of overhead, hence MTU 1450); a radio link or a cable
  between sites does the same job in the field.
- **Over the internet**: Yggdrasil static peers (`LAB_YGG_PEERS`, e.g. a public peer of the test
  infrastructure) on the uplink, or ZeroTier from provisioning (`mode: zerotier`), which the agent
  already supports. The lab hosts are behind NAT, so the internet path needs either a port forward to
  a lab Yggdrasil peer or a ZeroTier test network; not set up yet.

The agent does not configure Yggdrasil (or batman-adv) yet. Until it does, the lab adds a
**test-only** unit to the disk copy: `mmn-lab-ygg` generates the node's Yggdrasil key on its first
boot (the key never leaves the VM), enables multicast on the mesh NIC (found by MAC) and adds the
static peers. The released image is unchanged.

Checked on pve241 (2026-12-07), two VMs (24120 `mm-x86-241`, 24121 `mm-x86b-241`) with a
development build:

| Check | Result |
|---|---|
| Boot under SeaBIOS and OVMF, provisioning slot consumed and erased, second boot | OK (also in CI) |
| Yggdrasil peering over the mesh segment | both nodes peered by multicast within seconds |
| Uplink down, `ping` over Yggdrasil to the other node | 3/3, about 1 ms |
| Uplink down, the other node's panel over Yggdrasil (`http://[202:…]/healthz`) | `ok` |
| Uplink up: `https://github.com` / Proxmox host on the LAN | 200 / blocked |

Deploy or redeploy (dev build or release asset):

```sh
/opt/mmn-lab/net/lab/pve/mmn-lab-x86.sh setup                       # vmbr12 and the uplink filter, once
/opt/mmn-lab/net/lab/pve/mmn-lab-x86.sh deploy mm-os-X.Y.Z-x86-amd64.img.xz
MMN_LAB_ENV=/etc/mmn-lab/lab-x86b.env /opt/mmn-lab/net/lab/pve/mmn-lab-x86.sh deploy …   # second VM
```

The x86 VMs do not follow releases automatically yet: the first release with an x86 asset is needed
first, then `mmn-lab-update.sh` gets a board switch.

## What the lab found in MishMesh OS 0.0.2

First run, 2026-12-06. These are gaps in the agent, not lab problems; each has a
test-only workaround above until the agent covers it.

| Finding | Effect | Lab workaround |
|---|---|---|
| A router from the provisioning payload is stored (phase `saved`) but not checked or configured until someone presses "check router" in the panel | a personal image does not configure the router by itself | the smoke test presses the button through the panel |
| The router driver's output is not kept (`DriverOutput` is `json:"-"` and not logged) | a failed driver shows only "exit status 1" | the lab driver also writes `/var/log/mmn-router-apply.log` |
| `remote.ssh_authorized_keys` is parsed but not applied | no SSH for admins in personal images | keys written into the disk copy |
| The Box does not serve DHCP on Ethernet yet (scenario S1 target) | behind an AP-only router, phones get no address | NetworkManager `shared` profile on the test NIC |

With the workarounds, the full S1 path works end to end: personal image →
first boot → panel → driver logs in to the router's web interface → router
becomes an AP-only Spot broadcasting `MM-xxxx` on channel 6. A phone that
joins should get `10.42.1.x` from the Box; that last step still needs a check
with a real phone.

## GitHub runner

Each lab host has one unprivileged LXC running the GitHub Actions runner, as user `runner`:

| Host | Container | Runner name and labels |
|---|---|---|
| pve241 | CT 24113 | `mmn-bench-241` (`mmn-bench`, `mmn-bench-241`) |
| pve240 | CT 24013 | `mmn-bench-240` (`mmn-bench`, `mmn-bench-240`) |

The repository is public, so the runner is treated as untrusted:

- **No rights on the host.** The container cannot run Proxmox commands. A job only
  writes one line, `TAG RUNID FORCE`, to `$LAB_DIR/ci/in/request` (the only writable
  mount). `mmn-lab-ci.path` on the host notices it and `mmn-lab-ci-host.sh` checks it
  (regular small file, strict patterns, nothing sourced or executed) and calls
  `mmn-lab-update.sh`. The log and a JSON result come back through `$LAB_DIR/ci/out`,
  mounted read-only.
- **Internet only.** Host nftables rules on the container's interface
  (`/etc/mmn-lab/runner.nft`, `mmn-lab-runner-fw.service`) drop IPv6 and every private
  IPv4 range, including this host, the Netol LAN and ZeroTier; the gateway is allowed
  only for DNS and DHCP.
- **Triggers that a fork cannot start.** `workflow_run` and `workflow_dispatch` always
  use the workflow file from `main`. The runners have no default `self-hosted` label.
- **Secrets.** The only secret in the container is the runner's own credential
  (`/home/runner/actions-runner/.credentials*`). Re-register with a fresh token:
  `RUNNER_TOKEN=<registration token> mmn-lab-runner.sh register`, the token from
  `gh api -X POST repos/mishmesh-network/net/actions/runners/registration-token`
  (valid one hour, never written to a file).

Set up on a host: `LAB_CI_CTID=<ctid>` in `lab.env`, then `mmn-lab-runner.sh setup`,
`mmn-lab-runner.sh register`, and after the first successful Lab bench run
`mmn-lab-runner.sh timer-off`. The T1 scenarios (hwsim) stay in GitHub-hosted CI: an
unprivileged container cannot load kernel modules.

## Runner watchdog

A job that waits for a runner never fails on its own: GitHub keeps it queued for up to
24 hours and shows nothing. Two watchdogs make sure that never goes unnoticed.

| Where | What | Catches | Fixes by itself |
|---|---|---|---|
| GitHub, `.github/workflows/ci-watchdog.yml`, every hour (run by hand from the Actions tab for an immediate check) | `.github/scripts/ci_watchdog.py` lists jobs queued or pending longer than 30 min and says why | missing or wrong label, concurrency group held by a stuck run, runner offline or removed, host down | only with `CI_WATCHDOG_AUTO_CANCEL=true`: cancels stuck Lab bench runs that can never start or have a newer run |
| Each lab host, `mmn-lab-runner-watchdog.timer`, every 5 min | `mmn-lab-runner.sh watchdog` | runner container stopped, runner service down, `mmn-lab-ci.path` down, registration deleted by GitHub, no internet in the container | starts the container (only while the isolation firewall is up) and restarts the services |

**Alarm.** The GitHub watchdog opens one issue labelled `ci-watchdog`, assigned to the
default owner in `CODEOWNERS`, turns its own run red, comments again only when the set
of stuck jobs changes, and closes the issue when the queue is clear. The host watchdog
logs to the journal (`journalctl -u mmn-lab-runner-watchdog`) and leaves the unit failed
(`systemctl --failed`) on anything that needs a person; a stuck job then also reaches the
GitHub alarm within 30 minutes.

**Settings** (repository variables and secrets, all optional):
`CI_WATCHDOG_STALL_MINUTES` (default 30), `CI_WATCHDOG_AUTO_CANCEL` (`true` to cancel),
secret `CI_WATCHDOG_RUNNERS_TOKEN` (fine-grained token, repository Administration: read) to
show runner online/offline in the report; without it `GITHUB_TOKEN` cannot list runners
and the report says so. GitHub turns off scheduled workflows after 60 days without
activity in the repository: re-enable *CI watchdog* in the Actions tab if that happens.

**Install on an existing host** (new hosts get it from `setup`):

```sh
cd /opt/mmn-lab/net && git pull --ff-only origin main
/opt/mmn-lab/net/lab/pve/mmn-lab-runner.sh watchdog-install
/opt/mmn-lab/net/lab/pve/mmn-lab-runner.sh watchdog    # one pass by hand: prints OK or ALERT
```

**When the alarm fires**, read the *why* column of the issue:

| Why | Do |
|---|---|
| asks for label `self-hosted` … can never start | the run uses an old workflow file; cancel it (`gh run cancel <id>`). `lab.yml` fails CI on any `runs-on` that asks a lab runner for `self-hosted` |
| waiting for its concurrency group | an older run of the same workflow holds the group: find it in the same issue and cancel it |
| matching runner offline | `mmn-lab-runner.sh watchdog` on that host; if it says ALERT, follow it |
| no registered runner has all labels / registration deleted | re-register: `RUNNER_TOKEN=<token> mmn-lab-runner.sh register` (see above) |

Always check after a change to the runners or to `lab-bench.yml`:
`gh api repos/mishmesh-network/net/actions/runners` shows both runners `online`, and
`gh run list -w "Lab bench" -L 3` shows no run older than 30 minutes still queued.

Incident 2026-12-10: Lab bench run 48519852559 started at 09:57 UTC from the workflow file
of that moment, which still asked for `self-hosted`, six minutes before the fix (#39) was
merged. It could never start, held the `lab-bench-<host>` concurrency groups, and every
later run waited behind it and was replaced by the next one. Runners and hosts were fine.
Nothing raised an alarm for ten hours: that is why the watchdogs exist.

## Operating

```sh
/opt/mmn-lab/net/lab/pve/mmn-lab-update.sh --force     # redeploy now (or --tag vX.Y.Z)
/opt/mmn-lab/net/lab/pve/mmn-lab-smoke.sh               # smoke test only
journalctl -u mmn-lab-update -u mmn-lab-ci -u mmn-lab-health   # history; also $LAB_DIR/history.log
tail -f $LAB_DIR/vm/<vmid>/console.log                  # serial console (read-only copy)
cd /opt/mmn-lab/net && git pull                         # update the lab scripts (hosts follow main)
```

Configuration and secrets live only on the host, in `/etc/mmn-lab/` (mode 600):
`lab.env` (see `lab.env.example`), `panel.password` and `panel.hash` (panel login),
`router.env` (router login), `authorized_keys` (public keys only).
Nothing in this repository contains a password.

## New host

```sh
apt install git
git clone https://github.com/mishmesh-network/net.git /opt/mmn-lab/net
install -d -m 700 /etc/mmn-lab && cp /opt/mmn-lab/net/lab/pve/lab.env.example /etc/mmn-lab/lab.env
# edit lab.env: VMID unique in the cluster, MACs, management subnet, ports
# download the Debian arm64 kernel source image to $LAB_DEBIAN_KERNEL_IMG (cloud.debian.org, check SHA512SUMS)
/opt/mmn-lab/net/lab/pve/mmn-lab-host-setup.sh
/opt/mmn-lab/net/lab/pve/mmn-lab-update.sh --force
```

## Next scenarios

| Scenario | How the lab will run it | Needs |
|---|---|---|
| Box with its own WiFi (S2: AP + manager) | USB WiFi adapter passed through to the Box VM (`usb-host` works with the emulated arm64 CPU); MediaTek mt7612u or mt7921au, both have drivers in the image and support AP and mesh point | 1 adapter per host |
| Island (S3) and bridged islands (S4) on real radios | 2 to 3 Box VMs per host, each with a USB WiFi adapter, 802.11s + batman-adv; env 1 and env 2 joined over the network as two islands | adapters; one test LAN bridge per island |
| Radio links between islands | point-to-point WiFi bridge hardware on a dedicated bridge, or `wmediumd` between VMs for loss and range | hardware or `wmediumd` |
| LoRa repeaters, RNode, MeshCore, Meshtastic | USB radios passed through to a Box VM; simulators (`meshtasticd`, `meshcore_simv2`) for the protocol side | 2 to 3 LoRa boards |
| Real router drivers (S5) | physical routers on dedicated NICs, one test LAN bridge per router | router models, NICs |
| Update and rollback (S12) | already exercised: every release is a fresh install with snapshot rollback | – |
| WiFi monitor / captures | Intel 7260 in monitor mode in an x86 VM | – |
| T1 on the lab | the runners exist (see [GitHub runner](#github-runner)); T1 (hwsim) needs an x86 VM with kernel modules | – |
