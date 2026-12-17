# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Entries are generated from [Conventional Commits](https://www.conventionalcommits.org) by release-please.

## [0.0.7](https://github.com/mishmesh-network/net/compare/v0.0.6...v0.0.7) (2026-12-13)


### Bug Fixes

* **lab:** Lab bench T0 on pve241 (no HOME) and S4 Yggdrasil flake ([9400040](https://github.com/mishmesh-network/net/commit/9400040a77e2a856cc902aa0191cd4dd7437d949))
* **lab:** T0 under mmn-lab-ci.service had no HOME, so go test failed ([8f0db9e](https://github.com/mishmesh-network/net/commit/8f0db9e597709b1b73331e80545edb7d7658b827))
* **lab:** wait for a non-tentative link-local address before starting Yggdrasil multicast ([8687150](https://github.com/mishmesh-network/net/commit/868715004abff9f2c79afe0ec1fc452d0e5f6e7e))

## [0.0.6](https://github.com/mishmesh-network/net/compare/v0.0.5...v0.0.6) (2026-12-13)


### Bug Fixes

* **assets:** restore mmn-mark.svg; docs(wiki): Polish pages and sync guide ([1304d91](https://github.com/mishmesh-network/net/commit/1304d915982a10d876296fc0f377c46f69479a46))

## [0.0.5](https://github.com/mishmesh-network/net/compare/v0.0.4...v0.0.5) (2026-12-10)


### Features

* **ci:** runner watchdog alarms on jobs stuck waiting for a runner and heals lab runners ([53d92a8](https://github.com/mishmesh-network/net/commit/53d92a8038fe49e5793740fe92d2f91d9af240c8))
* **ci:** runner watchdog for jobs stuck waiting for a runner ([0a64c39](https://github.com/mishmesh-network/net/commit/0a64c39ceda514ffd53f2f1aa70e276f9b5caf34))
* **image:** MM OS for more platforms (generic arm64, Orange Pi, Banana Pi, Luckfox) ([c66fbea](https://github.com/mishmesh-network/net/commit/c66fbea265c5bf8bab70622065e70acc374abd22))
* **image:** MM OS for more platforms (generic arm64, Orange Pi, Banana Pi, Luckfox) ([ffa0f12](https://github.com/mishmesh-network/net/commit/ffa0f1219bfd8890e39b08c5bd1dd54c72fdcd1a))


### Bug Fixes

* **lab:** arm64 boot smoke does not need the x86 OVMF firmware ([358b5a5](https://github.com/mishmesh-network/net/commit/358b5a50b3d409929914e81a3bbdb775c7aa090e))
* **lab:** boot the arm64 VM without the iPXE option ROM ([90382ac](https://github.com/mishmesh-network/net/commit/90382ac12308745ecd5e41693ffff1d37a2c3dfa))

## [0.0.4](https://github.com/mishmesh-network/net/compare/v0.0.3...v0.0.4) (2026-12-10)


### Bug Fixes

* open secret stores and image parts written by 0.0.2 ([fe66925](https://github.com/mishmesh-network/net/commit/fe66925861295447ca50965d8903d7aa6a7df3fd))
* open secret stores and image parts written by 0.0.2 ([ab25b0c](https://github.com/mishmesh-network/net/commit/ab25b0c35ab66c44a5acbf6ea693529829b4870f))

## [0.0.3](https://github.com/mishmesh-network/net/compare/v0.0.2...v0.0.3) (2026-12-10)


### Features

* **image:** x86-64 board for PCs and VMs, x86 lab VMs with and without internet ([2756df5](https://github.com/mishmesh-network/net/commit/2756df5d1a18042e40fe1a1059187bc6ad356dd5))
* **image:** x86-amd64 board from the Debian generic cloud image ([f366668](https://github.com/mishmesh-network/net/commit/f366668b6b69aef917ce8b0270ebaf4b4b80a22e))
* **lab:** always-on Proxmox test environments that follow MMN OS releases ([6068b00](https://github.com/mishmesh-network/net/commit/6068b0006257bc85ed256810797ba1e95d5a1427))
* **lab:** always-on Proxmox test environments that follow MMN OS releases ([b67a25e](https://github.com/mishmesh-network/net/commit/b67a25e6e405fac2ec7250143915dcbd66b97ded))
* **lab:** GitHub runner starts lab deploys instead of the hourly timer ([f28c1e8](https://github.com/mishmesh-network/net/commit/f28c1e81595442d3fa04a6b539022fe945244d19))
* **lab:** GitHub runner starts lab deploys instead of the hourly timer ([8cba00e](https://github.com/mishmesh-network/net/commit/8cba00e7f45f81243a7b64df42ff7ccee6718e2a))
* **lab:** keep node identity across releases, release channel option ([10846bb](https://github.com/mishmesh-network/net/commit/10846bbdf56b94ad9bd899fb663532e2099a508f))
* **lab:** run T0 unit tests of the deployed tag in an LXC ([2e9ed70](https://github.com/mishmesh-network/net/commit/2e9ed70e71b4d797cca75fa1ea1c4e42ec1f525e))
* **lab:** x86 MMN VM with a shared mesh segment and an internet-only uplink ([93921eb](https://github.com/mishmesh-network/net/commit/93921ebb646e104848ea088e3691c56dbac87b23))


### Bug Fixes

* **image:** keep the BIOS boot partition number, GRUB core with GPT and ext4 ([4efaa09](https://github.com/mishmesh-network/net/commit/4efaa09e0bafcba9733a18a93a0cc72b34d5037f))
* **lab:** enable SSH in the x86 VM when keys are given ([c95c46b](https://github.com/mishmesh-network/net/commit/c95c46bde496314d57e69430487bdc0f536be41d))
* **lab:** Lab bench targets the runner label only ([3f12552](https://github.com/mishmesh-network/net/commit/3f12552eb7456df64d406bf1cd22fa1818825a24))
* **lab:** Lab bench targets the runner label only ([a5eab6f](https://github.com/mishmesh-network/net/commit/a5eab6f4d7b0acaaf30acc938a050fa416e53af1))
* **lab:** let the lab's unbound read its temporary config on Ubuntu runners ([28f0323](https://github.com/mishmesh-network/net/commit/28f032313ddd6d721bbac2571dbeb7682be67552))
* **lab:** nesting for the runner container (systemd 257) ([8215c27](https://github.com/mishmesh-network/net/commit/8215c27dbfcb9e7cdd49500135d0ec0c52fd5733))
* **lab:** nftables chain names for the runner isolation ([cb9cc91](https://github.com/mishmesh-network/net/commit/cb9cc91484dee87444abdb4e2372e5726a5488f8))
* **lab:** runner reaches the gateway only for DNS and DHCP ([c0e3408](https://github.com/mishmesh-network/net/commit/c0e3408e3f767808d44bb0f48bb2c5fa6ad51390))
* **lab:** skip unbound's control socket when keeping lab logs ([78e0708](https://github.com/mishmesh-network/net/commit/78e07084680b49b155e5638fb95903f26b43cce0))
* **lab:** x86 uplink filter both ways ([8e5673c](https://github.com/mishmesh-network/net/commit/8e5673cb4c9f470f2483b850ca9542eb0f8cc9dd))

## [0.0.2](https://github.com/mishmesh-network/net/compare/v0.0.1...v0.0.2) (2026-12-06)


### Features

* **agent:** apply provision.v1 on first boot and erase it ([4d1069c](https://github.com/mishmesh-network/net/commit/4d1069cbc72d066918a70b600d47baecbf1e9dba))
* **image:** Raspberry Pi OS image, mmn-agent boot and web panel, release workflow ([b7812db](https://github.com/mishmesh-network/net/commit/b7812db0c9f356732a74fe65d89ee0a74b2bed7e))
* **image:** Raspberry Pi OS image, node web panel and automatic releases ([60f825f](https://github.com/mishmesh-network/net/commit/60f825f9e6cedcb0d6611d36ad245faa84b3139a))
* **provisioning:** Netol Swarm deploy with GHCR image and release sync ([98462fb](https://github.com/mishmesh-network/net/commit/98462fb3dc5638109d7c882b05da819909c8f9d0))
* **provisioning:** Netol Swarm deploy with GHCR image and release sync ([c27d083](https://github.com/mishmesh-network/net/commit/c27d08388dc1b5016347e7f07414fd88113d68f0))
* **provisioning:** personal image generator and web flasher prototype ([cfd2411](https://github.com/mishmesh-network/net/commit/cfd24118d1136ae10861002f82d0e4e75c8c522f))
* **provisioning:** personal image generator and web flasher prototype ([296a51c](https://github.com/mishmesh-network/net/commit/296a51cfe6b91b2c3eaaaa4052086050ea966cb1))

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
[0.0.1]: https://github.com/mishmesh-network/net/commit/492e0b0beef2180516e7e44d0c650401f8469087
