# Allies and upstream projects

MishMesh does not reinvent what already works. These are the projects we build on, bridge to or learn from. Being listed does not imply endorsement by those projects.

## Network core and resilience layer

| Project | Role for MishMesh | Links |
|---|---|---|
| Reticulum (RNS) | Optional resilience layer (LXMF, LoRa), used **unmodified** as an external dependency; Reticulum License, not OSI; mirror only | [site](https://reticulum.network) · [repo](https://github.com/markqvist/Reticulum) · [manual](https://reticulum.network/manual/) |
| LXMF | Store-and-forward messaging over Reticulum | [repo](https://github.com/markqvist/LXMF) |
| Sideband, NomadNet, MeshChatX, Columba | Reticulum clients compatible with MishMesh Boxes | [Sideband](https://github.com/markqvist/Sideband) · [NomadNet](https://github.com/markqvist/NomadNet) |
| Reticulum community | Community implementations and coordination | [Reticulum-Community](https://github.com/Reticulum-Community) · [microReticulum](https://github.com/attermann/microReticulum) · [awesome-reticulum](https://github.com/lorien/awesome-reticulum) |
| Yggdrasil | **Global IP core**: encrypted IPv6 overlay, address derived from key | [site](https://yggdrasil-network.github.io) · [repo](https://github.com/yggdrasil-network/yggdrasil-go) |
| B.A.T.M.A.N. advanced | **Island core**: layer-2 mesh routing over 802.11s | [site](https://www.open-mesh.org) |
| Babel | Distance-vector routing for IP meshes | [site](https://www.irif.fr/~jch/software/babel/) |
| WireGuard | Tunnels between islands over the internet | [site](https://www.wireguard.com) |

## Community networks

| Project | Why it matters | Links |
|---|---|---|
| Freifunk | Volunteer router mesh in Germany, Gluon firmware | [freifunk.net](https://freifunk.net) · [Gluon](https://github.com/freifunk-gluon/gluon) |
| Guifi.net | Largest community network, commons licence | [guifi.net](https://guifi.net) |
| NYC Mesh | City network funded by members | [nycmesh.net](https://www.nycmesh.net) |
| LibreMesh | OpenWrt firmware for community networks | [libremesh.org](https://libremesh.org) |
| AREDN | Amateur radio emergency data network | [arednmesh.org](https://www.arednmesh.org) |
| OpenWrt | Router operating system for the flashable minority | [openwrt.org](https://openwrt.org) |

## LoRa and radio

| Project | Role | Links |
|---|---|---|
| Meshtastic | LoRa mesh messaging, gateway target | [meshtastic.org](https://meshtastic.org) |
| MeshCore | LoRa mesh with repeaters, gateway target | [repo](https://github.com/meshcore-dev/MeshCore) |
| RNode, microReticulum, Reticulum-rs | LoRa firmware for Reticulum; open (Apache-2.0, MIT) Reticulum stacks | [RNode](https://unsigned.io/rnode/) · [microReticulum](https://github.com/attermann/microReticulum) · [Reticulum-rs](https://github.com/BeechatNetworkSystemsLtd/Reticulum-rs) |
| LoRa APRS (CA2RXU), MeshCom | Amateur-radio LoRa networks, gateway candidates (licensed operators) | [LoRa APRS iGate](https://github.com/richonguzman/LoRa_APRS_iGate) · [MeshCom](https://github.com/icssw-org/MeshCom-Firmware) |
| LoRaMesher, Meshpoint, LunarCore | LoRa mesh library; Pi concentrator base station; multi-protocol ESP32 firmware | [LoRaMesher](https://github.com/LoRaMesher/LoRaMesher) · [Meshpoint](https://github.com/KMX415/meshpoint) · [LunarCore](https://github.com/STCisGOOD/LunarCore) |
| ChirpStack, The Things Stack | LoRaWAN servers for sensors | [ChirpStack](https://www.chirpstack.io) · [The Things Stack](https://github.com/TheThingsNetwork/lorawan-stack) |
| Direwolf | Software TNC, APRS and packet radio | [repo](https://github.com/wb2osz/direwolf) |
| DVSwitch, AllStarLink | Digital voice and radio-over-IP | [DVSwitch](https://dvswitch.org) · [AllStarLink](https://www.allstarlink.org) |
| Winlink (open client Pat), JS8Call | HF messaging without internet | [Pat](https://getpat.io) · [JS8Call](http://js8call.com) |

Full comparison with licences and activity: [docs/research/open-mesh-projects.md](docs/research/open-mesh-projects.md).

## Services and apps

| Project | Role | Links |
|---|---|---|
| Matrix and bridges | Federated chat, bridges to messengers | [matrix.org](https://matrix.org) · [mautrix](https://github.com/mautrix) |
| Kiwix | Offline Wikipedia and knowledge | [kiwix.org](https://kiwix.org) |
| Briar | Offline messenger over WiFi and Bluetooth | [briarproject.org](https://briarproject.org) |
| Bitchat, qaul, Berty | Phone-to-phone messengers over Bluetooth and Wi-Fi | [Bitchat](https://github.com/permissionlesstech/bitchat) · [qaul](https://qaul.net) · [Berty](https://berty.tech) |
| Delta Chat | Encrypted chat over any mail server | [delta.chat](https://delta.chat) |
| Gammu | SMS gateway with GSM modems | [wammu.eu](https://wammu.eu/gammu/) |

## Funding and support organisations

| Organisation | Links |
|---|---|
| NLnet Foundation / NGI Zero | [nlnet.nl](https://nlnet.nl) |
| Prototype Fund (DE) | [prototypefund.de](https://prototypefund.de) |
| Open Technology Fund | [opentech.fund](https://www.opentech.fund) |

Want your project listed? Open a pull request.
