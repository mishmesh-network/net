# Open mesh and LoRa projects: comparison and bridge candidates

*English · [Polski](../pl/research/open-mesh-projects.md)*

!!! note "Status"
    Research note, checked on **13 December 2026**. "Last release" and "last commit" come from each project's public release or commit feed on that day. Licences come from the project's repository. Projects change fast: check again before you build on one. Listing a project here does not mean it endorses MishMesh, or that MishMesh code works with it today (see the status column of each [bridge guide](../guides/bridges.md)).

## Our rule: open to every open protocol

MishMesh Network is **open to every communication protocol** that is:

1. **open source**: an OSI-approved licence for the software we talk to, or an open protocol with at least one open-source implementation we can use;
2. **still developed**: a release or a commit in the last 12 months;
3. **legal to bridge**: for example amateur-radio networks only through licensed operators and without encryption.

Anyone who wants a bridge to another network can build one. A gateway is a **block**: a separate program in any language, described by a manifest in [`spec/blocks/`](https://github.com/mishmesh-network/net/tree/main/spec/blocks) and started by the agent ([core model, blocks](../architecture/core-model.md#6-blocks)). The core never needs to change for a new network. The project lists, documents and ships blocks only for networks that meet the three conditions above; closed or abandoned networks are marked below and get no official block.

How to read the verdicts:

| Verdict | Meaning |
|---|---|
| **bridge** | recommended bridge target; a guide exists or is planned |
| **candidate** | meets the rule; a bridge or block is welcome, nobody is working on it yet |
| **building block** | useful inside MishMesh (library, firmware, hardware), not a separate network to bridge |
| **conditional** | usable only as an optional external dependency the user installs, because the licence is not OSI open source |
| **watch** | meets the rule but is young, slow or unproven; check again later |
| **not recommended** | closed, abandoned (more than 12 months without activity) or not a network |

## Recommended first

1. **Meshtastic® and MeshCore**: the two largest LoRa communities; guides already exist ([Meshtastic](../guides/meshtastic-bridge.md), [MeshCore](../guides/meshcore-bridge.md)).
2. **Reticulum through open implementations**: the reference Reticulum stack is not OSI open source, but **microReticulum** (C++, Apache-2.0) and **Reticulum-rs** (Rust, MIT) are, and **RNode** firmware is GPL-3.0. This gives store-and-forward, end-to-end encrypted messages over LoRa without shipping non-open code.
3. **LoRa APRS and MeshCom**: active amateur-radio LoRa networks, strong in Poland, Austria and Germany; a natural bridge for licensed operators next to the [DMR bridge](../guides/dmr-bridge.md).
4. **Multi-protocol LoRa hardware**: **Meshpoint** (Raspberry Pi + SX1302/SX1303 concentrator, hears Meshtastic and MeshCore at once) and **LunarCore** (one ESP32-S3 firmware for MeshCore, Meshtastic and RNode/KISS) fit a Gate on an Anchor.
5. **Beyond LoRa**: **Bitchat** (Bluetooth mesh + Nostr, public domain), **Briar**, **Delta Chat** (email-based chat, any mail server, including one on an island), **qaul** and **Berty** (phone-to-phone over Wi-Fi/Bluetooth); **AREDN** for licensed amateurs; **ChirpStack** for LoRaWAN sensors.

## A. LoRa mesh firmware and libraries for development boards

| Project | What it is | Boards | Licence | Last release / commit | Activity | Verdict |
|---|---|---|---|---|---|---|
| [Meshtastic®](https://meshtastic.org/) ([firmware](https://github.com/meshtastic/firmware)) | LoRa mesh messaging, every node relays by default | ESP32, ESP32-S3, nRF52840, RP2040 | GPL-3.0 (firmware and apps) | 2.8.3 alpha, 30 Nov 2026 | very active | **bridge** |
| [MeshCore](https://meshcore.io/) ([repo](https://github.com/meshcore-dev/MeshCore)) | LoRa mesh with dedicated repeaters and room servers | ESP32, nRF52, RP2040, STM32 | MIT (firmware). The source of the official phone app is not published. | 1.19.0, 3 Dec 2026 | very active | **bridge** |
| MeshCore community firmware (about 40 forks listed on [MeshCore Ninja](https://meshcore.ninja/firmwares/), e.g. ZephCore, LusoFW, MeshCoreTel, Wadamesh) | regional builds, touch UIs, MQTT repeaters, Zephyr port | many | mostly MIT forks; a few are source-available or proprietary | most updated in the last month | very active | same protocol as MeshCore: covered by the MeshCore bridge |
| [RNode firmware](https://github.com/markqvist/RNode_Firmware) | turns a LoRa board into a Reticulum radio interface | ESP32, nRF52, many LoRa boards | GPL-3.0 | 1.86, 24 Apr 2026 | active | **building block** (LoRa link for Reticulum) |
| [RNode firmware CE](https://github.com/liberatedsystems/RNode_Firmware_CE) | community edition of RNode with more boards | as above | GPL-3.0 | release 1.75, 20 Jul 2025; commit 17 Feb 2026 | slow | **watch** |
| [microReticulum](https://github.com/attermann/microReticulum) | C++ Reticulum stack for microcontrollers and Linux | ESP32, nRF52, native | Apache-2.0 | no releases; commit 11 Nov 2026 | active | **candidate** (open path to Reticulum) |
| [Reticulum-rs](https://github.com/BeechatNetworkSystemsLtd/Reticulum-rs) | Reticulum in Rust | Linux, embedded | MIT | no releases; commit 11 Nov 2026 | active | **candidate** (open path to Reticulum) |
| [LunarCore](https://github.com/STCisGOOD/LunarCore) | one firmware speaking MeshCore, Meshtastic and RNode/KISS | ESP32-S3 | MIT | no releases; commit 6 Feb 2026 | small, one author | **watch** (multi-protocol Gate radio) |
| [Meshpoint](https://github.com/KMX415/meshpoint) | LoRa base station: passive multi-channel capture, dashboard, transmit | Raspberry Pi + SX1302/SX1303 concentrator | AGPL-3.0 | 0.8.0; commit 24 Nov 2026 | active | **building block** (Anchor Gate hardware) |
| [LoRaMesher](https://github.com/LoRaMesher/LoRaMesher) | C++ library for building LoRa mesh applications | ESP32 (RadioLib radios) | MIT | commit 11 Dec 2026 | active | **building block** (own LoRa link block, research) |
| [LoRa APRS iGate / Tracker (CA2RXU)](https://github.com/richonguzman/LoRa_APRS_iGate) | APRS over LoRa 433 MHz, iGates and digipeaters | ESP32 LoRa boards (TTGO, Heltec, T-Beam) | GPL-3.0 | V4.0.4, 14 Oct 2026 | very active | **candidate** (licensed amateurs only) |
| [MeshCom 4](https://github.com/icssw-org/MeshCom-Firmware) | amateur-radio LoRa mesh for text, position and telemetry (OE/DL) | ESP32, nRF52 LoRa boards | MIT | v4.41a, 6 Dec 2026 | very active | **candidate** (licensed amateurs only) |
| [ClusterDuck Protocol](https://github.com/ClusterDuck-Protocol/ClusterDuck-Protocol) | LoRa mesh for disaster response (Project OWL) | ESP32 | Apache-2.0 | release v1.0 in 2020; commit 28 Apr 2026 | slow | **watch** |
| [ChirpStack](https://github.com/chirpstack/chirpstack) | LoRaWAN network server (star network, not mesh) | gateways + any LoRaWAN device | MIT | v4.20.2, 26 Nov 2026 | very active | **candidate** (sensor data, not chat) |
| [The Things Stack](https://github.com/TheThingsNetwork/lorawan-stack) | LoRaWAN network server behind The Things Network | as above | Apache-2.0 | v3.37.0, 4 Nov 2026 | very active | **candidate** (sensor data) |
| [Disaster.radio](https://github.com/sudomesh/disaster-radio) | early ESP32 LoRa mesh chat | ESP32 | GPL-3.0 | one maintenance commit May 2026, before that 2022 | dormant | **not recommended** |
| Ripple (by the later MeshCore author) | earlier LoRa firmware | ESP32 | not published as open source | legacy | ended | **not recommended** |
| Pycom Pymesh | IPv6-style LoRa mesh for Pycom boards | Pycom | archived | archived | ended | **not recommended** |
| goTenna, Beartooth | commercial LoRa-style radios and apps | own devices | proprietary | | | **not recommended** (closed) |
| [OSHI](https://oshi-messenger.com/) | phone mesh messenger with an optional LoRa node | iOS, Android | core MIT, app shell not published | | | **not recommended** until the app is open |

## B. Reticulum ecosystem (licence honesty)

Reticulum is a strong design (end-to-end encryption, store-and-forward, works over LoRa, serial, packet radio and IP), but the reference stack is **not OSI open source**. MishMesh does not include or reimplement Reticulum code; it may use an unmodified `rnsd` as an optional dependency the user installs (see [related projects](../related-projects.md)).

| Project | What it is | Licence | Last release | Verdict |
|---|---|---|---|---|
| [Reticulum (RNS)](https://reticulum.network/) | the reference stack | Reticulum License (MIT-style plus use restrictions; not OSI) | 1.6.2, 2 Dec 2026 (GitHub is a mirror) | **conditional** |
| [LXMF](https://github.com/markqvist/LXMF) | message format and transport on Reticulum | Reticulum License | Dec 2026 | **conditional** |
| [Nomad Network](https://github.com/markqvist/NomadNet) | terminal messenger and pages on Reticulum | GPL-3.0 | 1.5.2, 2 Dec 2026 | **candidate** (app side) |
| [Sideband](https://github.com/markqvist/Sideband) | LXMF app for Android, Linux, macOS | CC BY-NC-SA 4.0 (non-commercial, not OSI) | 2.3.2, 2 Dec 2026 | **conditional** (users may install it; we do not ship it) |
| [MeshChat](https://github.com/liamcottle/reticulum-meshchat) | web/desktop LXMF client | MIT | v2.4.0, 6 Jul 2026 | **candidate** |
| [Columba](https://github.com/torlando-tech/columba) | Android LXMF messages and LXST voice calls | MPL-2.0 | v2.4.12-beta, 11 Dec 2026 | **candidate** |

## C. Other media: Wi-Fi, IP, Bluetooth, phones

| Project | Medium | What it is | Licence | Last release / commit | Verdict |
|---|---|---|---|---|---|
| [B.A.T.M.A.N. advanced](https://www.open-mesh.org/) | Wi-Fi / Ethernet | layer-2 mesh routing in the Linux kernel | GPL-2.0 | in every Linux kernel release | **building block** (island core) |
| [Babel (babeld)](https://github.com/jech/babeld) | IP | distance-vector mesh routing (RFC 8966) | MIT | commit 11 Nov 2026 | **watch** (alternative routing) |
| [Freifunk Gluon](https://github.com/freifunk-gluon/gluon) | Wi-Fi | community router firmware (Freifunk) | BSD-2-Clause and others | v2026.1-rc1, 9 Nov 2026 | **candidate** (bridge between communities) |
| [LibreMesh](https://libremesh.org/) | Wi-Fi | OpenWrt firmware for community networks | AGPL-3.0 | commit 10 Dec 2026 | **candidate** |
| [AREDN](https://www.arednmesh.org/) | Wi-Fi on amateur bands | amateur-radio emergency data network | GPL (see repository licence files) | 4.26.10.0, 29 Oct 2026 | **candidate** (licensed amateurs only) |
| [Yggdrasil](https://yggdrasil-network.github.io/) | IP overlay | encrypted IPv6 mesh, address from a key | LGPL-3.0 with linking exception | 0.5.15, 24 Oct 2026 | **building block** (global core) |
| [CJDNS](https://github.com/cjdelisle/cjdns) | IP overlay | encrypted IPv6 mesh | GPL-3.0 | v22.4, 20 Nov 2026 | **candidate** (peering) |
| [Bitchat](https://github.com/permissionlesstech/bitchat) | Bluetooth LE mesh + Nostr | phone-to-phone chat without accounts | Unlicense (public domain) | 2.2.2, 13 Dec 2026 | **candidate** |
| [Briar](https://briarproject.org/) | Bluetooth, Wi-Fi, Tor | peer-to-peer messenger | GPL-3.0 | Android 1.5.17, Mar 2026 (app store data) | **candidate** |
| [Berty](https://github.com/berty/berty) | Bluetooth, local Wi-Fi, internet | peer-to-peer messenger on IPFS/Wesh | Apache-2.0 / MIT | v2.472.2, 16 Nov 2026 | **candidate** |
| [qaul](https://github.com/qaul/qaul.net) | Wi-Fi, Bluetooth, internet | offline peer-to-peer messenger | AGPL-3.0 | 2.0.0-rc.9, 25 Oct 2026 | **candidate** |
| [Delta Chat](https://delta.chat/) ([core](https://github.com/chatmail/core)) | email (IMAP/SMTP) | end-to-end encrypted chat over any mail server | MPL-2.0 (core) | v2.69.0, 10 Nov 2026 | **candidate** (a mail server on an island is enough) |
| [Cwtch](https://cwtch.im/) | Tor | metadata-resistant messenger | MIT | 1.17.2, Oct 2026 (third-party listing, not confirmed) | **watch** |
| [Veilid](https://veilid.com/) | IP | peer-to-peer application framework | MPL-2.0 | v0.5.8, 1 Nov 2026 | **watch** |
| [Nostr](https://github.com/nostr-protocol/nips) | internet relays | signed-event protocol, many clients and relays | protocol public; most software MIT | continuous | **candidate** (relay on an island) |
| [Matrix](https://matrix.org/) | internet, federated | decentralised chat standard with bridges | Apache-2.0 spec; servers AGPL/Apache | continuous | **candidate** |
| [I2P](https://geti2p.net/) | IP overlay | anonymous overlay network | mixed open licences | continuous | **watch** |
| Secure Scuttlebutt ([Manyverse](https://gitlab.com/staltz/manyverse)) | Wi-Fi, internet | offline-first social network | MPL-2.0 | last release Jul 2024 | **not recommended** (inactive) |
| [Serval](https://github.com/servalproject/serval-dna) | Wi-Fi | phone mesh calls and messages | GPL-2.0 | last commit Jun 2022 | **not recommended** (abandoned) |
| [Haven](https://github.com/guardianproject/haven) | phone sensors | intrusion-alarm app, not a network | GPL-3.0 | last commit Oct 2022 | **not recommended** |

## D. Amateur radio (licensed operators only, no encryption)

| Project | What it is | Licence | Last release / commit | Verdict |
|---|---|---|---|---|
| [Direwolf](https://github.com/wb2osz/direwolf) | software TNC: APRS, AX.25 packet, iGate | GPL-2.0 | commit 19 May 2026 | **bridge** (APRS gateway, see [DMR bridge](../guides/dmr-bridge.md)) |
| [Pat](https://github.com/la5nta/pat) | open Winlink email client | MIT | v1.1.0, 6 Dec 2026 | **candidate** (Winlink servers and the VARA modem are closed; use open modes such as ARDOP or AX.25) |
| [FreeDV](https://github.com/drowe67/freedv-gui) | open digital voice for HF | LGPL-2.1 | v2.4.1, 31 Oct 2026 | **watch** (voice, not messages) |
| [JS8Call](https://github.com/js8call/js8call) | keyboard-to-keyboard HF messaging | GPL-3.0 | release 2.3.1, 28 Jun 2025; commit 5 Dec 2025 | **watch** (no release for 17 months) |
| VARA | HF/VHF modem used by Winlink | proprietary | | **not recommended** (closed) |

## How to propose a new bridge

1. Check the rule above and add the project to this page in a pull request, with the date you checked it.
2. Open a discussion in [GitHub Discussions](https://github.com/mishmesh-network/net/discussions) with what the bridge carries (text, position, telemetry, voice) and where end-to-end encryption ends.
3. Write a block manifest next to [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json) and follow the pipeline in [Building a message gateway](../guides/gateway-implementation.md).

Names used on this page belong to their owners; see [related projects](../related-projects.md) for trademark notices. LoRa® is a trademark of Semtech Corporation. Meshtastic® is a registered trademark of Meshtastic LLC.
