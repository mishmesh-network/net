# Core model: elements, functions, links and blocks

!!! note "Status"
    Draft v0.1 (2026-12-04), see [ADR 0006](../adr/0006-capability-based-functions-and-blocks.md). The element names (Spot, Box, Node, Anchor, Gate, Bridge, Island, Region) were confirmed by the founder on 2026-12-04; client, AP, manager, bridge and gateway name the **functions** these elements perform. This page is the reference for the Raspberry Pi image, the image generator and flasher, and the test lab.

MishMesh Network is not one radio technology. It is the **medium that ties other technologies together**: WiFi, Ethernet, 5 GHz point-to-point links, internet tunnels, Bluetooth, LoRa (MeshCore, Meshtastic, Reticulum, LoRa APRS, MeshCom and other open LoRa projects), amateur and PMR radio, SMS. The core defines four things, and nothing else:

1. a small **vocabulary of elements and functions** that every device, document and line of code uses;
2. a **connection model**: which links may exist between which elements;
3. two **planes** that carry traffic over any mix of links: an IP plane and a message plane;
4. a **block model** so that a new technology is added as a block with a manifest, not as a change to the core.

## 1. Vocabulary

Decided by the founder on 2026-12-04: the **element names stay** (Spot, Box, Node, Anchor, Gate, Bridge, Island, Region, Core). The words *client, AP, manager, bridge, gateway* describe **functions** that these elements perform. A function is not a device: one device can perform several functions at once, depending on what its hardware can do.

### Functions

| Function | What it means |
|---|---|
| **client** | An end device (phone, laptop, sensor) joins an AP over WiFi or Ethernet and gets ordinary IPv4/IPv6. Needs no MishMesh app. |
| **ap** | Broadcasts the `MM-xxxx` network and serves clients. |
| **manager** | Runs `mm-agent`: configures Spots (keeps their admin passwords locally), opens links to other nodes (as a WiFi client, mesh peer, over Ethernet or a tunnel), chooses functions, runs services. |
| **bridge** | Joins two or more islands, or two MishMesh transports (5 GHz PtP, WireGuard over the internet, LoRa). MishMesh to MishMesh. |
| **gateway** | Joins MishMesh to a **foreign** network: MeshCore, Meshtastic, APRS, SMS, PMR/CB voice, internet services. |

### Elements

| Element | What it is | Functions it can perform | Runs MishMesh software |
|---|---|---|---|
| **Client** | any end device of a user | client | no |
| **Spot** | a stock router used as an access point only; it only obeys | ap | no |
| **Box** | a microcomputer or OpenWrt device with `mm-agent` | manager always; ap if its WiFi card supports AP mode; bridge with two or more links; gateway with a foreign radio | yes |
| **Node** | one site with one identity: one Box plus its Spots and attached radios; what appears on the map | sum of its Box and Spots | yes (its Box) |
| **Anchor** | a well-placed, always-on node (rooftop, school, fire station) with extra radios; first neighbour for new nodes | usually bridge and gateway | yes |
| **Gate** | a node that performs the gateway function | gateway | yes |
| **Bridge** | a node (or the link it runs) that performs the bridge function | bridge | yes |
| **Island** | two or more nodes in one IP link domain (one batman-adv mesh or one LAN); works fully offline | – | – |
| **Region** | islands joined by bridges over the global overlay | – | – |
| **Core** | registry, map and update signing at mishmesh.network, copied on Anchors; the network works without it | service | – |

Rules (kept as invariants in code):

- A Spot never performs the manager function: a stock router cannot run MishMesh software.
- A Box may also perform the ap function if its WiFi card supports AP mode (then a node can exist without any Spot).
- A Box with two or more link-capable interfaces may perform the bridge function.
- Every node has exactly one Box. A Box may control several Spots.

Attributes that are not elements: *leaf* (a node that serves clients but does not forward mesh traffic, used in dense areas), *portable* (phone or battery node). Unused phones appear as Phone Gate, Phone Spot and Phone Box ([any unused phone](../guides/old-phones.md)).

## 2. Capabilities decide functions

A Box probes its hardware at boot and on every hot-plug, and reports **capabilities**. Functions are derived from capabilities and from the user's choices, never hard-coded per device model.

| Capability | Detected from | Enables |
|---|---|---|
| `eth` | wired interface with carrier | Spot control, wired link, wired uplink |
| `wifi-ap` | `iw phy` interface modes include AP | ap function |
| `wifi-sta` | `iw phy` interface modes include managed | link to an AP (WiFi client uplink) |
| `wifi-mesh` | `iw phy` interface modes include mesh point | 802.11s island mesh |
| `wifi-concurrent` | `iw phy` valid interface combinations allow AP + STA/mesh | AP and link on one radio |
| `ble` | Bluetooth LE adapter | phone and MeshCore companion control, provisioning |
| `lora` | known USB/serial radio (RNode, MeshCore, Meshtastic companion) | message links, gateway |
| `serial-radio` | USB serial to a ham/PMR radio or TNC | gateway (APRS, packet, voice control) |
| `cellular` | modem with SMS | SMS gateway |
| `internet` | default route that reaches the internet | WireGuard/overlay bridge, remote panel, updates |

Derivation (implemented in [`agent/internal/model`](https://github.com/mishmesh-network/net/tree/main/agent/internal/model)):

- **ap** if `wifi-ap`, or if a Spot is attached over `eth`.
- **manager** always on a device that runs the agent (a Box).
- **bridge** if the device has two or more independent links (two radios, radio + Ethernet, radio + internet, any + LoRa) and the user or the island allows bridging.
- **gateway** if a block for a foreign network is active (`lora` with MeshCore, `cellular`, `serial-radio`).

## 3. Connection model

Only these link types exist between elements. Each is provided by a link block (section 6).

| From → to | Link | Medium | Plane |
|---|---|---|---|
| Client → Spot or Box (ap) | WiFi association or Ethernet | 2.4/5 GHz, cable | IP (plain) |
| Box → Spot | Ethernet + router web UI control | cable | management |
| Box → Spot or Box (ap) of another node | **WiFi client link** (STA) | 2.4/5 GHz | IP (batman-adv inside a WireGuard + VXLAN tunnel over the link) |
| Box ↔ Box | mesh link | 802.11s on a dedicated 5 GHz channel | IP |
| Box ↔ Box | wired link | Ethernet, PLC, fibre | IP |
| Bridge ↔ Bridge | long link | 5/60 GHz PtP, WireGuard or Yggdrasil over the internet, ZeroTier (optional) | IP |
| Bridge ↔ Bridge | narrow link | LoRa (RNode / Reticulum), packet radio | message |
| Gate ↔ foreign network | adapter | MeshCore, Meshtastic, APRS, SMS, PMR | message (translated) |
| Phone ↔ Box or radio | control link | BLE, USB | management / message |

The **WiFi client link** is what lets a Box use a neighbour's stock router: the neighbour's Spot broadcasts `MM-xxxx`, and a nearby Box joins it as a client, gets an IP address from it and opens a WireGuard + VXLAN tunnel to the neighbour's Box; batman-adv runs inside that tunnel. (batman-adv cannot run directly over a plain client association to a stock router: three-address mode does not carry other MAC addresses and stock firmware rarely offers four-address/WDS mode. Freifunk Gluon uses the same WireGuard + VXLAN approach.) That is how islands form even where nobody has a mesh-capable radio. One radio can be a client of several Spots only if they share its channel; see [authority and naming](authority-and-naming.md#one-radio-several-routers).

## 4. Hierarchy

```mermaid
flowchart TB
  RG[Region] --> IA[Island A] & IB[Island B]
  IA --> N1[Node 1] & N2[Node 2] & N3[Node 3]
  N1 --> M1[Box: manager + ap] --> A1[Spot]
  A1 -.-> C1[Clients]
  N2 --> M2[Box: manager + gateway = Gate] --> L[MeshCore companion over BLE]
  IA <-->|Bridge on Anchors: 5 GHz PtP or WireGuard| IB
  IB <-->|Bridge: LoRa, messages only| IC[Island C]
```

Client → Spot / Box → Node → Island → Region. Anchor, Gate and Bridge are nodes with extra functions on top. There is no central node: an island is useful alone, and a region is only a set of islands that happen to be connected.

## 5. Planes

| Layer | Content | Owned by |
|---|---|---|
| Media | WiFi, Ethernet, PtP, internet, BLE, LoRa, radio, cellular | hardware |
| Links | one **link block** per technology, each declaring `plane: ip` or `plane: message` | blocks |
| IP plane | batman-adv (`bat0`) inside an island over all IP links; Yggdrasil between islands; addresses from keys ([addressing](addressing-and-transport.md)) | core |
| Message plane | signed store-and-forward envelopes (`mm-msg/1`): text, small files, telemetry, position; carried over IP when possible and over message links otherwise; LXMF/Reticulum as the first implementation ([ADR 0004](../adr/0004-ip-core-reticulum-resilience-layer.md)) | core |
| Control | `mm-agent`: capability probe, function engine, resource arbiter, block supervisor, local API and web panel | core |
| Services | portal, chat, map, notice board, gateways' user side | blocks |

A message from a phone in island A to a MeshCore user travels: phone → Spot → Box (IP plane) → island → Gate (message plane) → MeshCore companion (gateway block) → LoRa. The phone app never knows LoRa exists.

## 6. Blocks

Every technology is a **block** with a manifest. The core never imports technology-specific code; it reads manifests, checks resources, starts blocks and watches their health.

| Kind | Examples |
|---|---|
| `link` | wifi-mesh-80211s, wifi-sta, eth, wireguard, yggdrasil-peer, zerotier, rnode-lora |
| `ap-driver` | stock router drivers (Playwright), OpenWrt UCI, hostapd on the Box |
| `gateway` | meshcore-companion, meshtastic, aprs-igate, sms, pmr-voice |
| `service` | portal, chat, map, kiwix |
| `provisioner` | setup hotspot, LAN panel, boot-partition file, Improv BLE/serial, remote panel |

A block is a separate process (any language) that the agent supervises as a systemd unit and talks to over JSON-RPC on a Unix socket. The manifest format is [`spec/block-manifest.schema.json`](https://github.com/mishmesh-network/net/blob/main/spec/block-manifest.schema.json), with examples in [`spec/blocks/`](https://github.com/mishmesh-network/net/tree/main/spec/blocks). It declares:

- `requires`: capabilities and hardware matchers (USB IDs, `iw` modes, kernel modules);
- `provides`: capabilities and functions it adds;
- `claims`: resources it needs, each `exclusive` or `shared` (a radio, a band and channel, a serial port, an IP range, a TCP/UDP port);
- `conflicts`: blocks it cannot run beside;
- `plane`, `mtu`, `cost` for links; a config schema; a health command.

The **resource arbiter** in the agent refuses to start a block whose exclusive claim is already held, and explains why in the panel. Adding a new technology later means writing one block and one manifest; the core, the elements and the other blocks do not change.

## 7. Conflicts and how the core resolves them

| Conflict | Why it matters | Rule |
|---|---|---|
| One WiFi radio as ap and as client/mesh | Possible only if the driver allows the combination, and then both must sit on the **same channel**; airtime is shared, throughput roughly halves | arbiter checks `wifi-concurrent`; prefer a second radio (USB mt76) for links; never run AP + mesh + STA on one radio |
| Spot and mesh on the same band/channel | Transit traffic eats client airtime | Spots on 2.4 GHz 1/6/11 or 5 GHz 149+, mesh on 5 GHz 36 to 48 |
| User's home router still in use | Turning off its DHCP breaks the home network | use a guest network/second SSID if the router has it; else the router must be a spare one; the driver never disables DHCP on a router that has a working WAN without explicit consent |
| IP range clash with the home LAN | e.g. both on `192.168.1.0/24` | MishMesh uses `10.x.y.0/24` derived from the node key and checks the upstream LAN before choosing |
| Double NAT and captive portals | Broken remote access | IP plane is IPv6 (Yggdrasil); IPv4 only local |
| Raspberry Pi built-in WiFi and Bluetooth share one chip and antenna | BLE scans disturb 2.4 GHz WiFi | BLE on the built-in chip, WiFi links on USB adapters or 5 GHz |
| Serial port owned by one program | A MeshCore companion accepts one client at a time | `serial:` claims are exclusive; the gateway block is the only owner and shares data through the message plane |
| LoRa duty cycle (EU 868 MHz: 1% / 10%) | Legal limit on airtime | message-plane rate limits per link block; no IP over LoRa |
| DFS channels on 5 GHz | Radar detection drops links for minutes | default mesh on non-DFS 36 to 48 |
| Several bridges between the same islands | Loops | batman-adv inside islands, Yggdrasil between them; bridges never L2-bridge two islands |
| ZeroTier | Node is MPL-2.0, but since 1.16 (Aug 2025) the self-hosted controller is source-available, non-commercial; needs the internet and a controller | optional `link`/management block only, never part of the IP plane; Yggdrasil gives the default remote panel without a central service |
| Reticulum licence | Non-OSI licence since 2025 | unmodified `rnsd`/LXMF as an optional package, never vendored ([ADR 0005](../adr/0005-own-repository-no-fork.md)) |
| Router admin passwords | Leak means control of someone's router | stored only on the Box, encrypted at rest, never logged, never sent to the Core |

## 8. Provisioning: how a user gives the Box the router data

The image is **universal by default**. Router data reaches it through one of the provisioner blocks; all of them end in the same local state file.

| Provisioner | Needs internet | Router data passes through our server | Notes |
|---|---|---|---|
| **Setup hotspot** (`MM-Setup-xxxx`, captive portal) | no | no | default; works with no keyboard and no LAN; phone joins, form opens |
| **LAN panel** (`http://mm.local`) | no | no | Box on Ethernet in the user's LAN; any computer in the LAN |
| **Boot-partition file** (`mm-setup.json`) | no | no | generated **in the browser** on mishmesh.network and copied to the SD card's boot partition (FAT, visible on macOS and Windows) |
| **Improv over BLE or serial** | no | no | open standard, browser or phone can send setup data |
| **Remote panel** over the overlay | yes | no (end to end) | Box joins the overlay (Yggdrasil by default, ZeroTier optional) and shows a claim code |
| **Personalised image** | yes | **yes**, briefly | image generated with the data inside, short-lived link, bound to the router fingerprint (gateway MAC, model); if the fingerprint does not match, the Box falls back to the setup hotspot instead of failing |

The personalised image is the only path where the router password leaves the user's home, so it is offered last and deletes the data and the image after download or 24 hours.

## 9. What this means for the other workstreams

- **Raspberry Pi image** (Box Pro): one universal image; ships `mm-agent`, capability probe, setup hotspot, LAN panel and the boot-file reader first.
- **Image generator and flasher**: browser flashing works over Web Serial for ESP32/nRF radios (MeshCore, Meshtastic, RNode); browsers cannot write SD cards (mass storage is blocked in WebUSB), so the Box Pro path is download + Raspberry Pi Imager (custom repository) or Etcher, plus the browser-generated `mm-setup.json`.
- **Test lab**: elements, functions and links above are the test matrix; `mac80211_hwsim` gives virtual AP, STA and mesh radios in CI.

See [deployment scenarios](deployment-scenarios.md) for concrete setups.
