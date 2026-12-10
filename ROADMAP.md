# Roadmap

Status legend: ✅ done · 🚧 in progress · 🗓️ planned · 💭 idea

Dates are targets, not promises. Workstreams W1 to W11 are described in [docs/workstreams.md](docs/workstreams.md). Discuss the roadmap in [Discussions](https://github.com/mishmesh-network/net/discussions).

## Phase 0: Foundations (Q4 2026) 🚧

- ✅ Manifesto, analysis of similar projects, token and legal study
- ✅ Architecture: stock router as access point plus MishMesh Box ([ADR 0002](docs/adr/0002-stock-router-as-access-point.md))
- ✅ Deep analysis of Reticulum: IP core with Reticulum as resilience layer ([ADR 0004](docs/adr/0004-ip-core-reticulum-resilience-layer.md))
- ✅ Brand draft (logo, pictograms, palette)
- 🚧 Repository, documentation, community channels, website
- 🗓️ Founder decisions: licence, first Box variant, pilot site, legal form

## M0: Lab bench (+2 weeks) 🗓️

- 3 Boxes on a desk: 802.11s + batman-adv, Yggdrasil, LXMF over `rnsd`
- First throughput-per-hop and MTU/MSS measurements (`lab/`)
- `mm-agent` skeleton with role selection

## M1: First image and drivers, v0.1 (+6 weeks) 🗓️

- Box Pro image 0.1 with A/B signed updates
- Router driver framework + 5 drivers, tests against recorded web UIs
- Local portal prototype

## M2: Pilot in one building, v0.2 (+3 months) 🗓️

- 10 to 30 nodes in one building or estate
- 20 router drivers for models popular in Poland
- Offline services: chat, Kiwix, map tiles, notice board
- Box Lite (OpenWrt feed) preview

## M3: Two islands, v0.3 (+6 months) 🗓️

- Two islands joined by a 5 GHz bridge and by LoRa (RNode, LXMF)
- Meshtastic bridge, SMS gateway on an Anchor
- Contribution points from neighbour-confirmed coverage and relay (no token)
- Grant application (NLnet / NGI Zero) submitted

## M4: First city, v0.5 (+12 months) 💭

- City-wide network with an institutional partner (municipality, fire brigade, school)
- Own MishMesh Box hardware design (OpenWrt SoC, two radios, secure element)
- Non-profit legal entity

## v1.0 💭

- Stable control protocol, security audit, operator handbook
- Any on-chain incentives only with real traffic and MiCA legal review
