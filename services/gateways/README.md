# Gateways

Bridges between MishMesh and other systems, usually on Anchors. Each gateway has its own enable switch, because legal rules differ per band and country.

MishMesh is open to every protocol that is open source and still developed: anyone can add a gateway as a block, without changes in the core ([gateways](../../docs/architecture/gateways.md#open-to-every-open-network)).

| Gateway | Upstream | Status | Notes |
|---|---|---|---|
| Meshtastic | serial / TCP API (MQTT optional) | planned M3 | LoRa 868 MHz in the EU, see [Meshtastic bridge guide](../../docs/guides/meshtastic-bridge.md) |
| MeshCore | companion protocol (USB/BLE) | planned (manifest `spec/blocks/meshcore-companion.json`) | see [MeshCore bridge guide](../../docs/guides/meshcore-bridge.md) |
| LXMF / Reticulum | unmodified `rnsd` | optional layer | see [`rns/`](../../rns/README.md) |
| SMS | GSM/LTE modem (ModemManager) or Android phone (local HTTP API) | planned | operator terms, opt-in, no encryption; see [SMS bridge guide](../../docs/guides/sms-bridge.md) |
| APRS / packet | Direwolf, APRS-IS | planned | amateur licence, **no encryption** (ITU RR Art. 25.2A) |
| DMR SMS (via APRS-IS + BrandMeister, or MMDVM hotspot) | APRS-IS / HBlink3 | design | licensed senders only, see [DMR bridge guide](../../docs/guides/dmr-bridge.md) |
| LoRa APRS, MeshCom (amateur LoRa) | serial / Wi-Fi API of the ESP32 firmware, APRS-IS | idea | licensed senders only, no encryption |
| Reticulum through open stacks | microReticulum (Apache-2.0), Reticulum-rs (MIT), RNode firmware (GPL-3.0) | idea | alternative to the optional `rnsd` layer |
| LoRaWAN sensors | ChirpStack or The Things Stack (MQTT) | idea | telemetry, not chat |
| Phone mesh apps | Bitchat (Nostr), Delta Chat (mail server on the island), Briar | idea | see [open mesh and LoRa projects](../../docs/research/open-mesh-projects.md) |
| Matrix | Synapse/Conduit + bridges | idea | internet-side messengers |
| Analogue radio (FM, CB, PMR) | audio interface | idea | check national rules |

Design of the gateway pipeline, address mapping, size limits and queues: [Building a message gateway](../../docs/guides/gateway-implementation.md).
