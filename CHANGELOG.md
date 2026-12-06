# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Entries are generated from [Conventional Commits](https://www.conventionalcommits.org) by release-please.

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
