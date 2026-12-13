# Related projects

MishMesh Network is an independent community project. It plans to work with, or build on, the open projects below. None of them is part of MishMesh, and none of them endorses MishMesh. Names and links are given only to describe compatibility.

MishMesh is open to every communication protocol that is open source and still developed; anyone can add a bridge as a gateway block ([gateways](architecture/gateways.md#open-to-every-open-network)). A wider comparison of LoRa and other mesh projects, with the date of each project's last release and a verdict (bridge, candidate, watch, not recommended), is in [open mesh and LoRa projects](research/open-mesh-projects.md) ([Polski](pl/research/open-mesh-projects.md)).

## Mesh networking and transport

| Project | What it is | Licence | Name / trademark |
|---|---|---|---|
| [Reticulum](https://reticulum.network/) | Cryptography-based networking stack for resilient networks over radio, serial links and IP | Public source code under the Reticulum License (MIT-style terms plus two use restrictions: no systems built to harm people, no AI training data). Not an OSI-approved licence. | Created by Mark Qvist and the Reticulum community. No registered trademark found. |
| [LXMF](https://github.com/markqvist/LXMF), [Nomad Network](https://github.com/markqvist/NomadNet), [Sideband](https://github.com/markqvist/Sideband) | Messaging protocol and apps on top of Reticulum | LXMF: Reticulum License. Nomad Network: GPL-3.0 (open source). Sideband: CC BY-NC-SA 4.0 (source available, non-commercial). | Reticulum community. No registered trademark found. |
| [RNode](https://unsigned.io/rnode/) | Open firmware that turns LoRa® boards into Reticulum radio interfaces | GPL-3.0 (open source) | Reticulum community. No registered trademark found. |
| [Meshtastic®](https://meshtastic.org/) | Open source LoRa® mesh messaging firmware and apps | GPL-3.0 (open source) | Meshtastic® is a registered trademark of Meshtastic LLC. |
| [MeshCore](https://meshcore.io/) | Open source LoRa® mesh firmware for messaging and repeaters | MIT (open source) firmware; the source of the official phone app is not published | The MeshCore community. Trademark applications for "MeshCore" are pending and disputed (2026). |
| [Yggdrasil Network](https://yggdrasil-network.github.io/) | Open source end-to-end encrypted IPv6 overlay mesh network | LGPL-3.0 with linking exception (open source) | The Yggdrasil Network community. No trademark for the network project found. |
| [microReticulum](https://github.com/attermann/microReticulum), [Reticulum-rs](https://github.com/BeechatNetworkSystemsLtd/Reticulum-rs) | Independent Reticulum implementations in C++ (microcontrollers) and Rust | microReticulum: Apache-2.0; Reticulum-rs: MIT (open source) | Their authors. No registered trademark found. |
| [CJDNS](https://github.com/cjdelisle/cjdns) | Encrypted IPv6 mesh network | GPL-3.0 (open source) | The cjdns community. |
| [Babel](https://www.irif.fr/~jch/software/babel/) | Distance-vector routing protocol for mesh networks (RFC 8966), `babeld` | MIT (open source) | Juliusz Chroboczek and contributors. |
| [I2P](https://geti2p.net/) | Open source anonymous overlay network | Mix of public domain, BSD, MIT and GPL parts (open source) | The I2P project community. No registered trademark found. |
| [B.A.T.M.A.N. advanced (batman-adv)](https://www.open-mesh.org/) | Layer-2 mesh routing in the Linux kernel | GPL-2.0 (open source) | The open-mesh.org community. |
| [WireGuard®](https://www.wireguard.com/) | Open source VPN tunnel | GPL-2.0 (kernel), various open licences (tools) | "WireGuard" and the "WireGuard" logo are registered trademarks of Jason A. Donenfeld. |
| [ZeroTier One](https://www.zerotier.com/) | Peer-to-peer virtual network client; used in the MishMesh OS image for remote setup (disabled by default) | Since v1.16 (2025): client and core MPL-2.0 (open source); network controller under a source-available licence that requires a paid licence for commercial and government use | The name belongs to ZeroTier, Inc. |

## Other LoRa® projects

| Project | What it is | Licence | Name / trademark |
|---|---|---|---|
| [LoRa APRS iGate and Tracker (CA2RXU)](https://github.com/richonguzman/LoRa_APRS_iGate) | APRS over LoRa® for licensed radio amateurs | GPL-3.0 (open source) | Its authors. |
| [MeshCom](https://github.com/icssw-org/MeshCom-Firmware) | Amateur-radio LoRa® mesh for text, position and telemetry | MIT (open source) | ICSSW / OE amateur-radio community. |
| [LoRaMesher](https://github.com/LoRaMesher/LoRaMesher) | C++ library for LoRa® mesh applications on ESP32 | MIT (open source) | Its authors. |
| [Meshpoint](https://github.com/KMX415/meshpoint) | Raspberry Pi + SX1302/SX1303 base station for Meshtastic® and MeshCore traffic | AGPL-3.0 (open source) | Its author. |
| [LunarCore](https://github.com/STCisGOOD/LunarCore) | One ESP32-S3 firmware for MeshCore, Meshtastic® and RNode/KISS | MIT (open source) | Its author. |
| [ClusterDuck Protocol](https://github.com/ClusterDuck-Protocol/ClusterDuck-Protocol) | LoRa® mesh for disaster response (Project OWL) | Apache-2.0 (open source) | Project OWL. |
| [ChirpStack](https://www.chirpstack.io/), [The Things Stack](https://github.com/TheThingsNetwork/lorawan-stack) | LoRaWAN® network servers (star networks for sensors, not mesh) | ChirpStack: MIT; The Things Stack: Apache-2.0 (open source) | LoRaWAN® is a trademark of the LoRa Alliance®. The Things Stack: The Things Industries. |

## Routers and devices

| Project | What it is | Licence | Name / trademark |
|---|---|---|---|
| [OpenWrt](https://openwrt.org/) | Open source Linux distribution for routers | GPL-2.0 and others (open source) | OpenWrt is a registered trademark of Software Freedom Conservancy. MishMesh is not part of, produced by or endorsed by OpenWrt. |
| [LibreMesh](https://libremesh.org/) | Open source firmware for community mesh networks, based on OpenWrt | AGPL-3.0 (open source) | The LibreMesh community. |
| [AREDN](https://www.arednmesh.org/) | Wi-Fi mesh on amateur bands for licensed operators | GPL, see the repository licence files (open source) | The AREDN project. |
| [Freifunk](https://freifunk.net/) | Community wireless networks in German-speaking countries, with open firmware | Open source firmware (Gluon, GPL/BSD) | The Freifunk community. The word "Freifunk" is registered as a German trademark; check use with the local community. |
| [Armbian](https://www.armbian.com/) | Open source Linux for single-board computers | GPL-2.0 and others (open source) | The Armbian community. |

## Communication

| Project | What it is | Licence | Name / trademark |
|---|---|---|---|
| [Matrix](https://matrix.org/) | Open standard and open source software for decentralised chat | Specification under Apache-2.0; many open source servers and clients | Matrix is a trademark of The Matrix.org Foundation. MishMesh is not associated with The Matrix.org Foundation. |
| [Briar](https://briarproject.org/) | Peer-to-peer messenger over Bluetooth, Wi-Fi and Tor | GPL-3.0 (open source) | The Briar Project. |
| [Bitchat](https://github.com/permissionlesstech/bitchat) | Bluetooth mesh chat with Nostr relays | Unlicense (public domain) | Its authors. |
| [qaul](https://qaul.net/), [Berty](https://berty.tech/) | Offline peer-to-peer messengers over Wi-Fi and Bluetooth | qaul: AGPL-3.0; Berty: Apache-2.0 / MIT (open source) | Their communities. |
| [Delta Chat](https://delta.chat/) | End-to-end encrypted chat over any email server | MPL-2.0 core, GPL-3.0 apps (open source) | The Delta Chat community. |
| [Nostr](https://github.com/nostr-protocol/nips) | Open protocol of signed events over relays | Public protocol; most software MIT (open source) | No owner. |
| [Stoat](https://stoat.chat/) (formerly Revolt) | Open source chat platform; runs chat.mishmesh.network | AGPL-3.0 (open source) | The Stoat community. |

## Hardware and radio technology (not open source)

- **LoRa®** is a radio modulation technology. LoRa® and the LoRa logo are trademarks of Semtech Corporation. LoRa® itself is proprietary; the projects above add open software on top of it.
- **Raspberry Pi** single-board computers. Raspberry Pi is a trademark of Raspberry Pi Ltd.

## Not open source or not maintained

These projects are mentioned in comparisons but do not meet the rule above, so MishMesh documents no gateway for them: goTenna and Beartooth (proprietary devices), the VARA modem (proprietary), Ripple (not published as open source), OSHI (app not published), Serval and Haven (no activity since 2022), Secure Scuttlebutt / Manyverse (no release since 2024), Disaster.radio and Pycom Pymesh (dormant or archived). Details: [open mesh and LoRa projects](research/open-mesh-projects.md).

## Notices

All other names are the property of their owners. MishMesh is compatible with these projects, it is not based on them and does not represent them.
