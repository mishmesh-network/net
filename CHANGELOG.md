# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Entries are generated from [Conventional Commits](https://www.conventionalcommits.org) by release-please.

## [0.0.8](https://github.com/mishmesh-network/net/compare/v0.0.7...v0.0.8) (2026-12-17)


### Features

* **agent:** ✨ apply provision.v1 on first boot and erase it ([4d1069c](https://github.com/mishmesh-network/net/commit/4d1069cbc72d066918a70b600d47baecbf1e9dba))
* **ci:** ✨ runner watchdog alarms on jobs stuck waiting for a runner and heals lab runners ([53d92a8](https://github.com/mishmesh-network/net/commit/53d92a8038fe49e5793740fe92d2f91d9af240c8))
* **image:** ✨ MM OS for more platforms (generic arm64, Orange Pi, Banana Pi, Luckfox) ([ffa0f12](https://github.com/mishmesh-network/net/commit/ffa0f1219bfd8890e39b08c5bd1dd54c72fdcd1a))
* **image:** ✨ Raspberry Pi OS image, mmn-agent boot and web panel, release workflow ([b7812db](https://github.com/mishmesh-network/net/commit/b7812db0c9f356732a74fe65d89ee0a74b2bed7e))
* **image:** ✨ x86-amd64 board from the Debian generic cloud image ([f366668](https://github.com/mishmesh-network/net/commit/f366668b6b69aef917ce8b0270ebaf4b4b80a22e))
* **lab:** ✨ always-on Proxmox test environments that follow MMN OS releases ([b67a25e](https://github.com/mishmesh-network/net/commit/b67a25e6e405fac2ec7250143915dcbd66b97ded))
* **lab:** ✨ GitHub runner starts lab deploys instead of the hourly timer ([8cba00e](https://github.com/mishmesh-network/net/commit/8cba00e7f45f81243a7b64df42ff7ccee6718e2a))
* **lab:** ✨ keep node identity across releases, release channel option ([10846bb](https://github.com/mishmesh-network/net/commit/10846bbdf56b94ad9bd899fb663532e2099a508f))
* **lab:** ✨ run T0 unit tests of the deployed tag in an LXC ([2e9ed70](https://github.com/mishmesh-network/net/commit/2e9ed70e71b4d797cca75fa1ea1c4e42ec1f525e))
* **lab:** ✨ x86 MMN VM with a shared mesh segment and an internet-only uplink ([93921eb](https://github.com/mishmesh-network/net/commit/93921ebb646e104848ea088e3691c56dbac87b23))
* **provisioning:** ✨ Netol Swarm deploy with GHCR image and release sync ([c27d083](https://github.com/mishmesh-network/net/commit/c27d08388dc1b5016347e7f07414fd88113d68f0))
* **provisioning:** ✨ personal image generator and web flasher prototype ([296a51c](https://github.com/mishmesh-network/net/commit/296a51cfe6b91b2c3eaaaa4052086050ea966cb1))


### Bug Fixes

* 🐛 open secret stores and image parts written by 0.0.2 ([ab25b0c](https://github.com/mishmesh-network/net/commit/ab25b0c35ab66c44a5acbf6ea693529829b4870f))
* **assets:** 🐛 restore mmn-mark.svg; docs(wiki): Polish pages and sync guide ([1304d91](https://github.com/mishmesh-network/net/commit/1304d915982a10d876296fc0f377c46f69479a46))
* **image:** 🐛 keep the BIOS boot partition number, GRUB core with GPT and ext4 ([4efaa09](https://github.com/mishmesh-network/net/commit/4efaa09e0bafcba9733a18a93a0cc72b34d5037f))
* **lab:** 🐛 arm64 boot smoke does not need the x86 OVMF firmware ([358b5a5](https://github.com/mishmesh-network/net/commit/358b5a50b3d409929914e81a3bbdb775c7aa090e))
* **lab:** 🐛 boot the arm64 VM without the iPXE option ROM ([90382ac](https://github.com/mishmesh-network/net/commit/90382ac12308745ecd5e41693ffff1d37a2c3dfa))
* **lab:** 🐛 enable SSH in the x86 VM when keys are given ([c95c46b](https://github.com/mishmesh-network/net/commit/c95c46bde496314d57e69430487bdc0f536be41d))
* **lab:** 🐛 Lab bench targets the runner label only ([a5eab6f](https://github.com/mishmesh-network/net/commit/a5eab6f4d7b0acaaf30acc938a050fa416e53af1))
* **lab:** 🐛 let the lab's unbound read its temporary config on Ubuntu runners ([28f0323](https://github.com/mishmesh-network/net/commit/28f032313ddd6d721bbac2571dbeb7682be67552))
* **lab:** 🐛 nesting for the runner container (systemd 257) ([8215c27](https://github.com/mishmesh-network/net/commit/8215c27dbfcb9e7cdd49500135d0ec0c52fd5733))
* **lab:** 🐛 nftables chain names for the runner isolation ([cb9cc91](https://github.com/mishmesh-network/net/commit/cb9cc91484dee87444abdb4e2372e5726a5488f8))
* **lab:** 🐛 runner reaches the gateway only for DNS and DHCP ([c0e3408](https://github.com/mishmesh-network/net/commit/c0e3408e3f767808d44bb0f48bb2c5fa6ad51390))
* **lab:** 🐛 skip unbound's control socket when keeping lab logs ([78e0708](https://github.com/mishmesh-network/net/commit/78e07084680b49b155e5638fb95903f26b43cce0))
* **lab:** 🐛 T0 under mmn-lab-ci.service had no HOME, so go test failed ([8f0db9e](https://github.com/mishmesh-network/net/commit/8f0db9e597709b1b73331e80545edb7d7658b827))
* **lab:** 🐛 wait for a non-tentative link-local address before starting Yggdrasil multicast ([8687150](https://github.com/mishmesh-network/net/commit/868715004abff9f2c79afe0ec1fc452d0e5f6e7e))
* **lab:** 🐛 x86 uplink filter both ways ([8e5673c](https://github.com/mishmesh-network/net/commit/8e5673cb4c9f470f2483b850ca9542eb0f8cc9dd))


### Reverts

* ⏪ Point Discord links to the new server channel ([d11fc38](https://github.com/mishmesh-network/net/commit/d11fc388f1f70b979786b6890a3216cc303b0ddb))

## [0.0.7](https://github.com/mishmesh-network/net/compare/v0.0.6...v0.0.7) (2026-12-13)


### Bug Fixes

* **lab:** Lab bench T0 on pve241 (no HOME) and S4 Yggdrasil flake ([ef8ca0b](https://github.com/mishmesh-network/net/commit/ef8ca0baa6a9fa54ae275c97c52abb88c0f7f655))
* **lab:** T0 under mmn-lab-ci.service had no HOME, so go test failed ([a59c7d4](https://github.com/mishmesh-network/net/commit/a59c7d49d3836e2efa5d811c59bd35198d9348bd))
* **lab:** wait for a non-tentative link-local address before starting Yggdrasil multicast ([39ff5e4](https://github.com/mishmesh-network/net/commit/39ff5e415761c7a38392ebb7157912deab97ee98))

## [0.0.6](https://github.com/mishmesh-network/net/compare/v0.0.5...v0.0.6) (2026-12-13)


### Bug Fixes

* **assets:** restore mmn-mark.svg; docs(wiki): Polish pages and sync guide ([a30ae75](https://github.com/mishmesh-network/net/commit/a30ae756f550f54e4ef94bbf45656b433f99ab70))

## [0.0.5](https://github.com/mishmesh-network/net/compare/v0.0.4...v0.0.5) (2026-12-10)


### Features

* **ci:** runner watchdog alarms on jobs stuck waiting for a runner and heals lab runners ([9b9a336](https://github.com/mishmesh-network/net/commit/9b9a33667369ee15e7d24c5e52f4bcadb48d60e9))
* **ci:** runner watchdog for jobs stuck waiting for a runner ([a0676cd](https://github.com/mishmesh-network/net/commit/a0676cd51caf1c56d95067cb61dbac1ceb8ca30a))
* **image:** MM OS for more platforms (generic arm64, Orange Pi, Banana Pi, Luckfox) ([de0c755](https://github.com/mishmesh-network/net/commit/de0c75579afc0b8b0453a19c6da800ce61e7b4c1))
* **image:** MM OS for more platforms (generic arm64, Orange Pi, Banana Pi, Luckfox) ([1dd6089](https://github.com/mishmesh-network/net/commit/1dd60894b9649b07dfb9916f588bcb7e7fd30af2))


### Bug Fixes

* **lab:** arm64 boot smoke does not need the x86 OVMF firmware ([a7b2ce2](https://github.com/mishmesh-network/net/commit/a7b2ce27cd778eff1112027b1a84c81f18c3c3e2))
* **lab:** boot the arm64 VM without the iPXE option ROM ([edeb610](https://github.com/mishmesh-network/net/commit/edeb61035d6bb54a96fd21a645e94c8536730961))

## [0.0.4](https://github.com/mishmesh-network/net/compare/v0.0.3...v0.0.4) (2026-12-10)


### Bug Fixes

* open secret stores and image parts written by 0.0.2 ([ac847e2](https://github.com/mishmesh-network/net/commit/ac847e2d36f77b9a0729085217dbcbb25b049826))
* open secret stores and image parts written by 0.0.2 ([af5043d](https://github.com/mishmesh-network/net/commit/af5043db3446e84641e1231c1d70517f489d4805))

## [0.0.3](https://github.com/mishmesh-network/net/compare/v0.0.2...v0.0.3) (2026-12-10)


### Features

* **image:** x86-64 board for PCs and VMs, x86 lab VMs with and without internet ([03b1ff2](https://github.com/mishmesh-network/net/commit/03b1ff2d371756fd22477de1bf7d2445f6932940))
* **image:** x86-amd64 board from the Debian generic cloud image ([fca6696](https://github.com/mishmesh-network/net/commit/fca669616333d483d9d6c74af6c43c2aa3eeacf2))
* **lab:** always-on Proxmox test environments that follow MMN OS releases ([c3b2fa4](https://github.com/mishmesh-network/net/commit/c3b2fa4fe8c922cd35377f35389d228db364eccc))
* **lab:** always-on Proxmox test environments that follow MMN OS releases ([c552a9b](https://github.com/mishmesh-network/net/commit/c552a9b727fb265ed072417b2f93c04c1930624a))
* **lab:** GitHub runner starts lab deploys instead of the hourly timer ([aaf4aed](https://github.com/mishmesh-network/net/commit/aaf4aed09a7c2b7606951d3d2eda70c9781a3667))
* **lab:** GitHub runner starts lab deploys instead of the hourly timer ([28bf977](https://github.com/mishmesh-network/net/commit/28bf9778049ff66eedf38ed5e2db172c6e71b822))
* **lab:** keep node identity across releases, release channel option ([20ed455](https://github.com/mishmesh-network/net/commit/20ed45585ef1ddefe3c70b37920288cb76b34b41))
* **lab:** run T0 unit tests of the deployed tag in an LXC ([2dec7f7](https://github.com/mishmesh-network/net/commit/2dec7f77db66deab78c188f9ba933828cbe08225))
* **lab:** x86 MMN VM with a shared mesh segment and an internet-only uplink ([32c6f81](https://github.com/mishmesh-network/net/commit/32c6f81eed72d000ca1d2cea53be1338cee96069))


### Bug Fixes

* **image:** keep the BIOS boot partition number, GRUB core with GPT and ext4 ([57d0517](https://github.com/mishmesh-network/net/commit/57d0517577c1a48ed507c73efe8d6b2712b038ea))
* **lab:** enable SSH in the x86 VM when keys are given ([ac5ead2](https://github.com/mishmesh-network/net/commit/ac5ead2b9a7f93a15c6c5e78477383e6ad9031f0))
* **lab:** Lab bench targets the runner label only ([cfdeb8b](https://github.com/mishmesh-network/net/commit/cfdeb8b8a0dd1936822e4963da58d3d523bf4fb0))
* **lab:** Lab bench targets the runner label only ([2ff2182](https://github.com/mishmesh-network/net/commit/2ff21828ed8f6e3a0d2956054f9659b6da3f237b))
* **lab:** let the lab's unbound read its temporary config on Ubuntu runners ([24ae16d](https://github.com/mishmesh-network/net/commit/24ae16d13ee0261aab9f0a829e7d2ccbbc4d29fe))
* **lab:** nesting for the runner container (systemd 257) ([4b11a4c](https://github.com/mishmesh-network/net/commit/4b11a4cd963de8d65beead164c683f1ec12c0b13))
* **lab:** nftables chain names for the runner isolation ([6da4bea](https://github.com/mishmesh-network/net/commit/6da4bea725a03d15b77042d2b3c5253136607b28))
* **lab:** runner reaches the gateway only for DNS and DHCP ([a0c2271](https://github.com/mishmesh-network/net/commit/a0c2271d0d2ba25f6ddeb005ad32573f76bc6fce))
* **lab:** skip unbound's control socket when keeping lab logs ([4e55cf3](https://github.com/mishmesh-network/net/commit/4e55cf304ebf2ac9779d0de64ac1b656cf51ee97))
* **lab:** x86 uplink filter both ways ([dddcfa1](https://github.com/mishmesh-network/net/commit/dddcfa12b942f81deb332618e141f983736b60ea))

## [0.0.2](https://github.com/mishmesh-network/net/compare/v0.0.1...v0.0.2) (2026-12-06)


### Features

* **agent:** apply provision.v1 on first boot and erase it ([5377751](https://github.com/mishmesh-network/net/commit/5377751c036de008546b2c83e6054c5088e29010))
* **image:** Raspberry Pi OS image, mmn-agent boot and web panel, release workflow ([fdd6eee](https://github.com/mishmesh-network/net/commit/fdd6eeefdfffe358216769c9c9166910ac3a519b))
* **image:** Raspberry Pi OS image, node web panel and automatic releases ([d5832cd](https://github.com/mishmesh-network/net/commit/d5832cd7522d28076dd55d280a7d8a6280ad32d7))
* **provisioning:** Netol Swarm deploy with GHCR image and release sync ([39b6066](https://github.com/mishmesh-network/net/commit/39b60665c78b3228e3805f5863ef612ad961f666))
* **provisioning:** Netol Swarm deploy with GHCR image and release sync ([01cafbd](https://github.com/mishmesh-network/net/commit/01cafbd4dc17fd07bdeab84f3bb61c2bdef75140))
* **provisioning:** personal image generator and web flasher prototype ([ffe4fd8](https://github.com/mishmesh-network/net/commit/ffe4fd86628973ce749a8d9fa30dc1633b3cdb74))
* **provisioning:** personal image generator and web flasher prototype ([ed65956](https://github.com/mishmesh-network/net/commit/ed659565ef9997aae3163295d1e7366c6a713c7c))

## [Unreleased]

### Changed

- 2026-12-02: the project was renamed from MishMash Mesh to MishMesh Network; main domain mishmesh.network. Repositories move to the GitHub organization `mishmesh-network` (Go module path `github.com/mishmesh-network/net/agent`), documentation to docs.mishmesh.network, contact addresses to `@mishmesh.network`, YouTube to `@mishmesh.network`.

## [0.0.1] - 2026-11-28

### Added

- Architecture aligned with the Reticulum deep analysis: IP core (802.11s + batman-adv, Yggdrasil) with Reticulum as optional resilience layer (ADR 0004), own repository without Reticulum code (ADR 0005).
- `AI_POLICY.md`; human review required for every pull request.
- `agent/` (Go) skeleton with role selection, `drivers/` (Python) package with `RouterPlan`.
- `openwrt-feed/`, `mesh/`, `rns/` (configuration only), `services/`, `lab/`; workstreams and milestones; diagrams.
- Repository skeleton: README, licences (GPL-3.0-or-later for code, CC BY-SA 4.0 for docs), community health files.
- Architecture overview, node roles, addressing and transport draft, gateway and hardware notes.
- First Architecture Decision Records (ADR 0001 to 0004).
- Issue forms (bug, feature, router report, hardware report), PR template, discussion forms.
- CI: lint, tests, link check, docs build; release-please; Dependabot.

[Unreleased]: https://github.com/mishmesh-network/net/commits/main
[0.0.1]: https://github.com/mishmesh-network/net/commit/5e8032e43c14a2d699174f231d94571b333810e9
