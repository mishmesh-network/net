# MishMesh Network whitepaper

Draft 0.1 · 2026-11-28 · Text licensed CC BY-SA 4.0

## 1. Problem

The internet and mobile networks are reliable and well built; MishMesh does not assume they will fail. The problem is ownership and privacy: almost all communication passes through a small number of companies that log it, analyse it, set the rules and charge for it. People have no share in the network they use every day. Existing community meshes prove that people-owned networks work, but they either need flashable hardware (Freifunk, LibreMesh), a licence (AREDN), or offer only a few bytes per second (LoRa meshes).

## 2. Opportunity

Every ISP upgrade leaves a working WiFi router in a drawer. Our market study estimates that about **87% of unused routers cannot be flashed**, but about **93% can still work as an offline access point** through their stock web interface. That is a huge, free, already distributed radio infrastructure on 2.4 GHz and 5 GHz.

## 3. Idea

Pair each unused stock router with a small **MishMesh Box** (a Linux microcomputer). The router does one simple thing it can always do: broadcast a hotspot. The Box does everything else: it configures the router, links to neighbouring Boxes with its own radio, routes traffic, runs local services and bridges to other networks.

## 4. Design principles

1. **Private and people-owned.** Traffic between nodes is encrypted, nothing is logged that is not needed, no company controls the network and talking inside it costs nothing.
2. **Offline first.** Every function works inside an island without the internet, which also makes the network useful in emergencies.
3. **Integrate, do not reinvent.** batman-adv, Yggdrasil, WireGuard, OpenWrt, Reticulum, Meshtastic and others are building blocks, used unmodified.
4. **Identity is a key.** Nodes and users are identified by public keys, not by accounts on a server.
5. **Credentials stay local.** Router passwords never leave the Box.
6. **Honesty about physics.** Fast locally, slower globally; we publish real measurements.
7. **Legal by design.** Each gateway respects the rules of its band and country.
8. **Community before token.** Recognition and useful services first; any financial incentive only after real traffic and legal review.

## 5. Architecture in one picture

![MishMesh layers](assets/diagrams/layers.svg)

- **Access**: stock router as access point, SSID `MM-xxxx`; phones use plain IPv4/IPv6, every app works.
- **Island mesh**: 802.11s + batman-adv between Boxes on a dedicated 5 GHz channel.
- **Global network**: Yggdrasil, IPv6 addresses derived from keys, no central address plan.
- **Resilience layer**: unmodified Reticulum + LXMF for store-and-forward messages over LoRa and radio when no IP link exists.
- **Services and gateways**: portal, chat, offline knowledge and maps; Meshtastic, MeshCore, Reticulum, SMS, APRS on Anchors, and gateway blocks for any other open, maintained network ([candidates](research/open-mesh-projects.md)).

See [ADR 0004](adr/0004-ip-core-reticulum-resilience-layer.md) and [Reticulum in MishMesh](architecture/reticulum.md).

## 6. Network shape

- **Spot**: a single node (router + Box) in a flat or house.
- **Island**: nodes that reach each other over WiFi or cable (building, estate, village). Works fully offline.
- **Bridge**: a link between islands (internet tunnel, 5 GHz point-to-point, LoRa, amateur radio).
- **Region**: islands joined by bridges.

See [node roles](architecture/node-roles.md) for the full hierarchy.

## 7. Motivation of node operators

People run Meshtastic nodes for independence, technical fun, local community and visible impact, not for money. MishMesh carries this over: a live map and stats ("your node relayed 1,240 messages this week"), badges and local leaderboards, a one-step installer, everyday private messaging with neighbours, usefulness in an emergency, and later **contribution points** from signed proofs of relay, redeemable for network services. See [ADR 0003](adr/0003-points-before-token.md).

## 8. Roadmap

M0 lab bench (3 Boxes), M1 first router drivers and Box Pro image, M2 pilot in one building (10 to 30 nodes), M3 two islands with a 5 GHz bridge and LoRa, M4 first city with an institutional partner. See [workstreams](workstreams.md). Details in [ROADMAP.md](https://github.com/mishmesh-network/net/blob/main/ROADMAP.md).

## 9. Open questions

The current list of open questions is tracked in [Discussions](https://github.com/mishmesh-network/net/discussions) and in the [TODO](https://github.com/mishmesh-network/net/blob/main/TODO.md).
