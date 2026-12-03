# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Entries are generated from [Conventional Commits](https://www.conventionalcommits.org) by release-please.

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
