# Node roles

Element names confirmed by the founder on 2026-12-04. The words client, ap, manager, bridge and gateway name the **functions** these elements perform; see the [core model](core-model.md) for functions, capabilities and blocks, and [deployment scenarios](deployment-scenarios.md) for concrete setups.

| Role | Description |
|---|---|
| **Client** | Phone, laptop or other end device; function: client |
| **Spot** | The user's stock router, configured as an access point only; function: ap, never manager |
| **Box** | MishMesh microcomputer next to the router: Box Lite (OpenWrt) or Box Pro (Raspberry Pi class); function: manager, plus ap, bridge or gateway when its hardware allows |
| **Node** | Spot + Box (or a native OpenWrt node) with an identity; mesh or leaf role |
| **Anchor** | Well-placed node (rooftop, fire station, school) with extra radios, LoRa (RNode) and links to other islands; first neighbour for new nodes; signs node certificates offline |
| **Gate** | Node with gateways (Meshtastic, MeshCore, SMS, APRS) |
| **Bridge** | Link between islands: WireGuard over internet, 5 GHz PtP, LoRa via Reticulum |
| **Island** | Area with one batman-adv mesh (building, estate, village); works fully offline |
| **Region** | Islands joined over Yggdrasil |
| **Phone Gate / Spot / Box** | An unused smartphone as a radio controller, a local hotspot or a Box replacement; see [any unused phone](../guides/old-phones.md) |
| **Core** | MishMesh registry, map and update signing (mishmesh.network + copies on Anchors); the network works without it |

```mermaid
flowchart TB
  R[Region] --> I1[Island A] & I2[Island B]
  I1 --> A1[Anchor] --> N1[Node] & N2[Node] & N3[Node leaf]
  N1 --- S1[Spot]
  I1 --> G1[Gate: Meshtastic, SMS]
  I1 <-->|Bridge| I2
```
