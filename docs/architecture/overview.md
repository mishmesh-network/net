# Architecture overview

!!! note "Status"
    Proposal for discussion (2026-11-28). Key decision: [ADR 0004, IP core with Reticulum as resilience layer](../adr/0004-ip-core-reticulum-resilience-layer.md).

![MishMesh layers](../assets/diagrams/layers.svg)

## Components

| Component | Runs on | Responsibility |
|---|---|---|
| Stock router (Spot) | the user's unused router | AP mode, DHCP and WAN off, SSID `MM-xxxx`, WPA2/WPA3, WPS and remote admin off, random admin password kept only on the Box |
| MishMesh Box | Box Lite (OpenWrt) or Box Pro (Raspberry Pi class) | layer-3 router for its cell and mesh node |
| `mm-agent` (Go) | every Box | role selection, channels, transmit power, health, map reports, points |
| Router drivers (Python + Playwright) | Box Pro | configure the stock router through its web UI; Box Lite uses a phone wizard instead |
| Island mesh | Boxes | 802.11s (forwarding off) + batman-adv on a dedicated 5 GHz channel |
| Global network | Boxes | Yggdrasil 0.5.x, address from key |
| Bridges | Anchors | WireGuard over internet (MishMesh traffic only), then 5 GHz PtP |
| Resilience layer (optional) | Boxes, Anchors | unmodified `rnsd` + LXMF, RNode LoRa on Anchors |
| Local services | Boxes | portal, chat, Kiwix, OSM tiles, notice board |
| Registry and map | mishmesh.network + copies on Anchors | public keys, hexagon map, update signatures; the network works without it |

![MishMesh node](../assets/diagrams/node.svg)

## Box variants

| Variant | Hardware | Price (2026, indicative) | Router setup |
|---|---|---|---|
| **Box Lite** | OpenWrt travel router with two radios (MT7981 / MT7628 class) | 25 to 50 USD | phone wizard, result verified by scanning the air |
| **Box Pro** | Raspberry Pi 4/5 or similar + USB WiFi (MT7612U / MT7921AU, mt76) | 90 to 150 USD | automatic, router drivers with a headless browser |
| **Native node** | an OpenWrt-capable router (about 13% of the pool) | 0 | none, runs MishMesh itself |

## Islands, Anchors and Bridges

![Islands](../assets/diagrams/islands.svg)

## How a dense set of routers cooperates

1. **Separate radios** for people (stock router: 2.4 GHz channels 1/6/11 or 5 GHz) and for mesh (Box: separate 5 GHz channel, non-DFS 36 to 48). Transit traffic does not eat user airtime.
2. **Not every Box meshes.** A Box that hears 6 to 8 strong neighbours becomes a **leaf** (serves people, one uplink). See `agent/internal/role`.
3. **Power and channel control.** The agent lowers transmit power at high density and spreads neighbours' AP channels (graph colouring) from scan data.
4. **Bounded segments.** One batman-adv domain covers at most a few hundred Boxes; larger areas are split and joined over Yggdrasil.
5. **Hierarchy without a centre**: Spot → Node → Anchor → Island → Region.
6. **Cables wherever possible**: Ethernet or PLC in stairwells gives 10 to 100 times more than radio.
7. **Self-healing**: detect ISP resets (TR-069), disappearing SSIDs and overloaded links; redundant links take over within seconds.

## Throughput expectations

Old 802.11n router at 2.4 GHz: 20 to 60 Mbit/s near the router. Each wireless hop on one radio roughly halves throughput, which is why the mesh uses a separate 5 GHz radio and cables where possible. Voice works up to about 4 to 5 radio hops. LoRa bridges carry text only.
