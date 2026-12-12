# Glossary

Naming rules (decided 2026-12-10): **MishMesh** in text, **MM** (`mm`) in technology, "MMN" retired. Element names are English proper names in every language. See [brand](community/brand.md).

## Names

| Term | Kind | Meaning | Closest term elsewhere |
|---|---|---|---|
| MishMesh Network / MishMesh | brand | The project, its website, community and trademark (MishMesh™ until registered) | Meshtastic®, MeshCore, Freifunk |
| MM / `mm` | network label | Technical name of the network and protocol; DNS label in `*.mm.internal`; prefix in code (`mm-agent`) | RNS (Reticulum), LiMe (LibreMesh), Ygg (Yggdrasil) |
| MMN | retired | Former short name, only in history | |
| MM root | system | Ledger of names, addresses and island delegations | ICANN root, dn42 registry, ENS |
| MM Root CA | system | Offline root certificate, name-constrained to `.mm.internal` | dn42 CA |
| technical code | name | Key-derived node code (`009yka`); owner names under it (`alice.009yka.mm.internal`) | Meshname, MeshCore key prefix, Reticulum hash |

## Elements

| Term | Meaning | Closest term elsewhere |
|---|---|---|
| Client | Phone, laptop or other end device; function `client` | Meshtastic CLIENT, MeshCore Companion |
| Spot | The user's stock router, access point only, never manager | none directly; Freifunk flashes the router instead |
| Box | The device next to the router that runs MishMesh software, on any hardware (Raspberry Pi, x86 PC, any spare laptop, thin client, SBC, VM): Box Pro runs MM OS, Box Lite runs OpenWrt with the MishMesh feed; function `manager`. "Box" is the device, never the system | Freifunk Gluon node, LibreMesh node |
| Node | Spot + Box (or a native OpenWrt node) with an identity | node (Meshtastic, MeshCore, Freifunk, NYC Mesh) |
| Anchor | Well-placed node with extra radios, LoRa and links to other Islands; first neighbour, island CA, MM root validator | NYC Mesh hub/supernode, Meshtastic ROUTER, MeshCore repeater, Reticulum transport node |
| Gate | Node with gateways (Meshtastic, MeshCore, SMS, APRS) | Meshtastic MQTT gateway, APRS iGate |
| Bridge | Link between Islands: WireGuard, 5 GHz PtP, LoRa via Reticulum (not a Tor bridge) | Freifunk mesh VPN, NYC Mesh backbone link |
| Island | Area with one batman-adv mesh; works fully offline | Freifunk domain, LibreMesh cloud |
| Region | Islands joined over Yggdrasil (not the Meshtastic/MeshCore LoRa frequency region) | Freifunk community |
| Core | Registry, map and update signing (mishmesh.network + copies on Anchors); the network works without it | Freifunk supernodes, dn42 registry |
| Phone Gate / Spot / Box | An unused smartphone as a radio controller, a hotspot or a Box replacement | Meshtastic phone app |

Details: [node roles](architecture/node-roles.md).

## Model and software

| Term | Meaning |
|---|---|
| client, ap, manager, bridge, gateway | Functions an element performs (lower case), see [core model](architecture/core-model.md) |
| leaf | Attribute: a node that serves clients but does not forward mesh traffic |
| Capability | What a device's hardware can do (`wifi-ap`, `wifi-mesh`, `lora`...); functions are derived from capabilities |
| Block | A technology added to a Box through a manifest (`link`, `ap-driver`, `gateway`, `service`, `provisioner`) |
| Provisioner | A block that brings router data to the Box: setup hotspot, LAN panel, SD-card file, Improv, remote panel |
| MM OS | The MishMesh operating system image for a Box ("MishMesh OS" in running text); files `mm-os-<version>-<board>.img.xz`. The system, not the device (decided 2026-12-10). Not called "MM Box" |
| MishMesh Box | Reserved for a possible own hardware product (see [hardware](guides/hardware.md), "Target"); today any computer running MM OS is simply a Box |
| board | One MM OS build target (`image/boards/<board>.env`), e.g. `rpi-arm64`, `x86-amd64`, `orangepi-zero3`; see [platforms](guides/platforms.md) |
| tested / untested / experimental / unsupported | Status of a board: booted in CI / built but not boot-tested / built at the edge of what MM OS needs / no image possible |
| mm-agent | Go daemon on every Box |
| IP layer | batman-adv over 802.11s plus Yggdrasil (called "IP core" in older texts) |
| 802.11s | IEEE WiFi mesh standard |
| batman-adv | Layer-2 mesh routing protocol in the Linux kernel |
| Reticulum (RNS) | Cryptography-based networking stack for any medium |
| LXMF | Messaging format and router on top of Reticulum |
| Yggdrasil | End-to-end encrypted IPv6 overlay network |
| ADR / RFC | Architecture Decision Record / Request for Comments |
