# Reticulum in MishMesh

Summary of the deep analysis of 2026-11-28 (full documents in the project workspace).

## Decision in short

- **Core = IP**: batman-adv over 802.11s inside islands, Yggdrasil between them. Ordinary apps work unchanged, the Linux kernel does the heavy lifting, MTU 1500, packages exist in OpenWrt and Debian.
- **Reticulum = resilience layer**, running from the first pilot: unmodified `rnsd` + LXMF on every Box (optional package), RNode LoRa on Anchors, compatibility with Sideband, MeshChatX, Columba and NomadNet. It runs **over** the IP core (`AutoInterface` on `bat0`, `BackboneInterface` to Anchors over Yggdrasil).
- **Own repository, no fork**: `mishmesh-network/net` integrates existing projects the way Freifunk Gluon integrates OpenWrt and batman-adv.

## Why not Reticulum as the only core

| Criterion | Reticulum as core | IP core + Reticulum add-on |
|---|---|---|
| Ordinary apps (web, messengers, video, games) | must be rewritten | work unchanged |
| WiFi throughput 20 to 300 Mbit/s | possible, but a Python stack with a 500-byte MTU is not built for mass traffic | kernel, MTU 1500, offload |
| Very slow links (LoRa, HF) | best available choice | this is where Reticulum is used |
| Millions of nodes | not measured at that scale; announces limited to 2% of bandwidth and by stamps | Yggdrasil designed for scale; batman-adv proven in segments of a few hundred nodes |
| Maintenance and licence | one maintainer, non-OSI licence, public mirror only | GPL/LGPL/MIT, large communities |

## Why not fork or join

- `markqvist/Reticulum` is a public mirror since 2026; it does not accept issues or changes.
- Since 2025-04-15 the Reticulum License adds use restrictions (including creating AI training datasets) and is not OSI-approved.
- The author opposes AI-generated implementations derived from Reticulum. MishMesh is developed with AI assistance, so MishMesh must not fork or re-implement it. See [AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md).
- The community is fragmented (Reticulum-Community, RetiNet, Rust and Go ports, microReticulum). MishMesh stays a neutral, well-organised user and can offer large-scale testing.
- Replaceability: if needed, Reticulum-Go, microReticulum or RetiNet are alternatives for the resilience layer.

## Sources

[Reticulum repository (mirror)](https://github.com/markqvist/Reticulum) · [Manual](https://reticulum.network/manual/) · [LXMF](https://github.com/markqvist/lxmf) · [Reticulum-Community](https://github.com/Reticulum-Community) · [FOSDEM 2026 community meetup](https://archive.fosdem.org/2026/schedule/event/9NCWUR-reticulum_community_meetup_implementations_migration_and_future/) · [awesome-reticulum](https://github.com/lorien/awesome-reticulum) · [Yggdrasil](https://yggdrasil-network.github.io/) · [batman-adv](https://www.open-mesh.org/) · [Freifunk Gluon](https://gluon.readthedocs.io/)
