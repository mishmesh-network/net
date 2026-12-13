<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/mishmesh-logo-dark.svg">
  <img alt="MishMesh Network" src=".github/assets/mishmesh-logo-light.svg" width="460">
</picture>

### Every router can be a bridge

**MishMesh Network** turns any unused 2.4 GHz or 5 GHz WiFi router (millions of them sit in drawers) into an open mesh network that belongs to the people who run it: **private by design, with no company in control, no tracking and no subscription.** It also works without the internet.

<sub>Formerly MishMash Mesh (mishmashmesh.net); renamed to MishMesh Network on 2026-12-02.</sub>

[![Status: pre-alpha](https://img.shields.io/badge/status-pre--alpha-F59E0B?style=flat-square)](ROADMAP.md)
[![Version](https://img.shields.io/github/v/release/mishmesh-network/net?include_prereleases&sort=semver&style=flat-square&color=0FA3A3)](https://github.com/mishmesh-network/net/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/mishmesh-network/net/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/mishmesh-network/net/actions/workflows/ci.yml)
[![License: GPL-3.0-or-later](https://img.shields.io/badge/code-GPL--3.0--or--later-0B1F33?style=flat-square)](LICENSE)
[![Docs: CC BY-SA 4.0](https://img.shields.io/badge/docs-CC%20BY--SA%204.0-0B1F33?style=flat-square)](LICENSE-DOCS)
[![Conventional Commits](https://img.shields.io/badge/commits-conventional-64748B?style=flat-square)](https://www.conventionalcommits.org)
[![SemVer](https://img.shields.io/badge/versioning-SemVer%202.0-64748B?style=flat-square)](https://semver.org)
[![Contributor Covenant](https://img.shields.io/badge/Contributor%20Covenant-2.1-64748B?style=flat-square)](CODE_OF_CONDUCT.md)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-0FA3A3?style=flat-square)](CONTRIBUTING.md)
<br>
[![Chat](https://img.shields.io/badge/chat-chat.mishmesh.network-0FA3A3?style=flat-square)](https://chat.mishmesh.network)
[![Discord](https://img.shields.io/badge/Discord-join%20chat-5865F2?style=flat-square&logo=discord&logoColor=white)](https://discord.gg/HUt8JbKnfG)
[![GitHub Discussions](https://img.shields.io/badge/GitHub-Discussions-181717?style=flat-square&logo=github)](https://github.com/mishmesh-network/net/discussions)
[![Website](https://img.shields.io/badge/web-mishmesh.network-0FA3A3?style=flat-square)](https://mishmesh.network)
[![YouTube](https://img.shields.io/badge/YouTube-videos-FF0000?style=flat-square&logo=youtube&logoColor=white)](https://www.youtube.com/@mishmesh.network)

[Website](https://mishmesh.network) · [YouTube](https://www.youtube.com/@mishmesh.network) · [Documentation](docs/index.md) · [Roadmap](ROADMAP.md) · [Chat](https://chat.mishmesh.network) · [Discord](https://discord.gg/HUt8JbKnfG) · [Discussions](https://github.com/mishmesh-network/net/discussions) · [Wiki](https://github.com/mishmesh-network/net/tree/main/wiki)

</div>

---

> [!IMPORTANT]
> MishMesh is in the **design phase (pre-alpha)**. There is no installable release yet. This repository holds the architecture, decisions and the skeleton of the core. The best way to help today is to read the [architecture overview](docs/architecture/overview.md), join the [discussions](https://github.com/mishmesh-network/net/discussions) and tell us which router you have in your drawer.

## Why

The internet and mobile networks are reliable today, and MishMesh does not assume they will fail. The problem is who owns them: almost every message we send passes through companies that log it, analyse it and bill us for it. At the same time, hundreds of millions of perfectly working WiFi routers sit unused after every ISP upgrade.

MishMesh connects the two: **connectivity as a commons, built from hardware people already own.**

- **Private.** Traffic between nodes is encrypted, no central server stores messages or builds profiles, and no user content is logged.
- **No company in control.** No operator, no shareholders, no terms of service that change overnight.
- **Free to use.** No subscription, no SIM card, no bill for talking inside the network.
- **Owned together.** Neighbours build it and decide how it grows.
- **Also offline.** Islands work without the internet, so the same network helps in a blackout or a disaster. A useful extra, not the main reason.

MishMesh is not an anonymity network and not an internet provider; see [how we describe MishMesh](docs/community/messaging.md) for what we do and do not promise.

## What MishMesh is (and is not)

| MishMesh **is** | MishMesh **is not** |
|---|---|
| An **integration layer** over proven open protocols: an **IP core** ([batman-adv](https://www.open-mesh.org) over 802.11s, [Yggdrasil](https://yggdrasil-network.github.io), WireGuard) plus an optional [Reticulum](https://reticulum.network) resilience layer | Yet another network stack invented from scratch, or a fork of one |
| A **small MishMesh Box** (Box Lite on OpenWrt, or Box Pro on a Raspberry Pi class computer) that turns a stock, unflashable router into a mesh access point | A firmware you must flash onto every router |
| A network of **islands** (flat, building, village, town) that work fully **offline**, joined by bridges when possible | A promise of a global internet replacement at fibre speeds |
| **Gateways** to Meshtastic, MeshCore, Reticulum, amateur radio, CB, SMS, messengers and any other open, maintained network ([candidates](docs/research/open-mesh-projects.md)) | A way around radio regulations |
| **Open**: code, protocols, documentation and the node map | A token sale |

## How it works

<p align="center"><img src="docs/assets/diagrams/layers.svg" alt="MishMesh layers: IP as the core, Reticulum as the resilience layer" width="760"></p>

```mermaid
flowchart LR
  subgraph Home["One home: a MishMesh node"]
    R["Unused stock router<br/>(access point only)<br/>SSID: MM-xxxx"]
    B["MishMesh Box<br/>mm-agent, Yggdrasil<br/>+ 5 GHz mesh radio"]
    R <-- Ethernet --> B
  end
  P["Phone / laptop<br/>plain TCP/UDP"] -. WiFi .-> R
  B <== "802.11s + batman-adv<br/>(island mesh)" ==> N1["Neighbour Box"]
  B <== mesh ==> N2["Neighbour Box"]
  N1 <-- "Bridge: WireGuard / 5 GHz PtP" --> I2["Another island"]
  N2 -. "Reticulum LXMF over LoRa<br/>(when no IP link)" .- I3["Remote island"]
  B --- G["Gateways on Anchors:<br/>Meshtastic · MeshCore · SMS · APRS"]
  %% Invisible spacers: add empty space at the top right and bottom right so
  %% GitHub's mermaid controls do not cover the diagram.
  I2 ~~~ SPT["<br/><br/><br/><br/><br/><br/><br/><br/><br/><br/>"]
  G ~~~ SP["<br/><br/><br/><br/><br/><br/><br/><br/><br/><br/><br/><br/>"]
  classDef spacer fill:none,stroke:none,color:transparent
  class SPT,SP spacer
```

1. Take an unused, working router. It does **not** need internet and does **not** need to be flashed.
2. Plug in an **MishMesh Box** running the MishMesh OS image. It configures the router through its own web interface and keeps the router password **locally**.
3. The router broadcasts an `MM-xxxx` hotspot; the Box links to neighbouring Boxes with its own 5 GHz radio (802.11s + batman-adv). Phones get normal IPv4/IPv6, so every app with TCP or UDP works unchanged.
4. Anyone in range gets a local portal: chat, map, notice board, offline knowledge and gateways.
5. Islands join into a wider network over **Yggdrasil** (IPv6 address derived from the node key): internet tunnels first, then volunteer-run 5 GHz links. Where only LoRa or radio is available, the optional **Reticulum** layer still carries messages (LXMF), with delay.

Core model (elements, functions, links, blocks): [core model](docs/architecture/core-model.md) · [deployment scenarios](docs/architecture/deployment-scenarios.md) · [what this repository does today](docs/guides/repository.md).

Details: [architecture overview](docs/architecture/overview.md) · [node roles](docs/architecture/node-roles.md) · [addressing and transport](docs/architecture/addressing-and-transport.md) · [why IP core + Reticulum add-on](docs/architecture/reticulum.md).

## Repository layout

```text
net/
├── docs/           Documentation (MkDocs): whitepaper, architecture, ADRs, RFCs, guides
├── agent/          mm-agent in Go: role, channels, power, health, map, points
├── drivers/        Router web-UI drivers (Python + Playwright), tested against recorded UIs
├── image/          Box Pro system image (Debian/Armbian, A/B signed updates)
├── openwrt-feed/   Packages for Box Lite and native OpenWrt nodes
├── mesh/           Reference configs: 802.11s + batman-adv, Yggdrasil, MTU, QoS
├── rns/            Reticulum configuration only (no Reticulum code, see AI_POLICY.md)
├── services/       Local services: portal, chat, offline knowledge, gateways
├── lab/            Tests, simulations, measurements
├── wiki/           Source of the GitHub wiki
└── .github/        Issue, PR and discussion forms, CI, funding
```

## Videos

| | English | Polski |
|---|---|---|
| **Every router can be a bridge** (spot) | [▶ Watch](https://youtu.be/fgZjnfqsKMk) | [▶ Obejrzyj](https://youtu.be/UrSE0SDlOSY) |
| **#RouterFromTheDrawer** (Short) | [▶ Watch](https://youtube.com/shorts/hTBaNbS4_m8) | [▶ Obejrzyj](https://youtube.com/shorts/DnDk_um1J-k) |
| **How MishMesh Network works** (explainer) | [▶ Watch](https://youtu.be/a711pH_NZEE) | [▶ Obejrzyj](https://youtu.be/Vn0kQ9U-FuQ) |

All videos: [MishMesh Network on YouTube](https://www.youtube.com/@mishmesh.network).

## Get involved

- **Have an unused router?** Open a [router report](https://github.com/mishmesh-network/net/issues/new?template=router_report.yml). We are building the list of the 20 to 30 most common models per country.
- **Developer (Go, Python, networking, OpenWrt)?** Read [CONTRIBUTING.md](CONTRIBUTING.md) and [AI_POLICY.md](AI_POLICY.md), and pick an issue labelled [`good first issue`](https://github.com/mishmesh-network/net/labels/good%20first%20issue).
- **Radio amateur, or a user of Meshtastic, MeshCore, Reticulum, LoRa APRS, MeshCom or another open mesh?** Help design the [gateways](docs/architecture/gateways.md).
- **Translator?** See [docs/community/translations.md](docs/community/translations.md).
- **Municipality, fire brigade or NGO?** Write to [partners@mishmesh.network](mailto:partners@mishmesh.network).

Our allies and the projects we build on are listed in [ALLIES.md](ALLIES.md).

## Community

| Where | What for |
|---|---|
| [Chat](https://chat.mishmesh.network) | Our own open-source chat (Stoat), no Discord account needed |
| [Discord](https://discord.gg/HUt8JbKnfG) | Real-time chat, voice meet-ups, help |
| [GitHub Discussions](https://github.com/mishmesh-network/net/discussions) | Ideas, proposals, Q&A, show and tell |
| [Issues](https://github.com/mishmesh-network/net/issues) | Bugs, tasks, router and hardware reports |
| [Wiki](https://github.com/mishmesh-network/net/tree/main/wiki) | Community knowledge, field notes, local groups |
| [mishmesh.network](https://mishmesh.network) | Website, news |
| [map.mishmesh.network](https://map.mishmesh.network) | Node map |
| [YouTube](https://www.youtube.com/@mishmesh.network) | Spots, explainers, build videos |
| [info@mishmesh.network](mailto:info@mishmesh.network) | General contact |

## Related projects

MishMesh builds on and aims to be compatible with open projects such as Reticulum, Meshtastic®, MeshCore, Yggdrasil, OpenWrt, LibreMesh, B.A.T.M.A.N. advanced, WireGuard® and Matrix. MishMesh is an independent community project and is not affiliated with or endorsed by them. The full list with licences and trademark notices is in [docs/related-projects.md](docs/related-projects.md). MishMesh is open to every protocol that is open source and still developed; a comparison of LoRa and other mesh projects, with licences and activity, is in [docs/research/open-mesh-projects.md](docs/research/open-mesh-projects.md).

Meshtastic® is a registered trademark of Meshtastic LLC. OpenWrt is a registered trademark of Software Freedom Conservancy. "WireGuard" and the "WireGuard" logo are registered trademarks of Jason A. Donenfeld. Matrix is a trademark of The Matrix.org Foundation. LoRa® is a trademark of Semtech Corporation. Raspberry Pi is a trademark of Raspberry Pi Ltd.

## Support the project

MishMesh is community-funded and applies for public open-source grants (for example NLnet / NGI Zero). Donation channels (GitHub Sponsors and others) will be listed in [FUNDING.yml](.github/FUNDING.yml) and shown as the Sponsor button once the accounts are live; until then, write to [info@mishmesh.network](mailto:info@mishmesh.network). Money never buys influence over the protocol; see [GOVERNANCE.md](GOVERNANCE.md).

## Security

Please do **not** report vulnerabilities in public issues. See [SECURITY.md](SECURITY.md) and write to [security@mishmesh.network](mailto:security@mishmesh.network).

## License

- Node software (agent, drivers, OS image, lab): [GNU GPL v3.0 or later](LICENSE)
- Network services (`provisioning/worker/`, `services/`): [GNU AGPL v3.0 or later](services/LICENSE)
- Specifications and schemas (`spec/`, `provisioning/schema/`): [Apache-2.0](spec/LICENSE)
- Documentation, diagrams and website text: [CC BY-SA 4.0](LICENSE-DOCS)
- Details, third-party notices and the reasons: [LICENSING.md](LICENSING.md), [NOTICE](NOTICE), [ADR 0008](docs/adr/0008-licensing.md)
- The MishMesh Network name and logo are project trademarks; see [docs/community/brand.md](docs/community/brand.md).
- Third-party components keep their own licences. Reticulum is an optional external dependency under the Reticulum License and is **not** included in this repository.

<div align="center"><sub>Connectivity belongs to people. Let's build it together.</sub></div>
