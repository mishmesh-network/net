# 0006. Element names stay; functions from capabilities; technologies as blocks

- Status: Proposed (element names confirmed by the founder on 2026-12-04; model awaiting review)
- Date: 2026-12-04

## Context

MishMesh has to tie together many technologies (WiFi, Ethernet, PtP links, internet tunnels, Bluetooth, LoRa, radio, SMS) on very different devices: stock routers, Raspberry Pi class computers, OpenWrt routers, phones. The founder proposed the words client, AP, manager, island and bridge, and decided on 2026-12-04 to keep the existing element names (Spot, Box, Node, Anchor, Gate, Bridge, Island, Region) and use the new words for functions.

## Decision

- **Elements** keep their names. **Functions** (client, ap, manager, bridge, gateway) describe what an element does; one device may perform several.
- A Box derives its functions from probed **capabilities** (`eth`, `wifi-ap`, `wifi-sta`, `wifi-mesh`, `wifi-concurrent`, `ble`, `lora`, `serial-radio`, `cellular`, `internet`), never from a hard-coded device model.
- Every technology is a **block** (kinds: `link`, `ap-driver`, `gateway`, `service`, `provisioner`) with a manifest that declares requirements, provided capabilities, resource claims and conflicts. Blocks run as separate processes supervised by `mm-agent`; a resource arbiter enforces exclusive claims.
- One **universal Box Pro image**; router data arrives through provisioner blocks. A personalised image is optional and the least preferred path.

## Consequences

- New technologies are added without changing the core.
- The test matrix is defined by elements, functions and link types.
- Blocks may be written in any language; the block protocol (JSON-RPC over a Unix socket) becomes a versioned interface (`mm-block/1`).
- See [core model](../architecture/core-model.md) and [deployment scenarios](../architecture/deployment-scenarios.md).
