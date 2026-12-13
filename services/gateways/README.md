# Gateways

Bridges between MishMesh and other systems, usually on Anchors. Each gateway has its own enable switch, because legal rules differ per band and country.

| Gateway | Upstream | Status | Notes |
|---|---|---|---|
| Meshtastic | serial / TCP API (MQTT optional) | planned M3 | LoRa 868 MHz in the EU, see [Meshtastic bridge guide](../../docs/guides/meshtastic-bridge.md) |
| MeshCore | companion protocol (USB/BLE) | planned (manifest `spec/blocks/meshcore-companion.json`) | see [MeshCore bridge guide](../../docs/guides/meshcore-bridge.md) |
| LXMF / Reticulum | unmodified `rnsd` | optional layer | see [`rns/`](../../rns/README.md) |
| SMS | GSM/LTE modem (ModemManager) or Android phone (local HTTP API) | planned | operator terms, opt-in, no encryption; see [SMS bridge guide](../../docs/guides/sms-bridge.md) |
| APRS / packet | Direwolf, APRS-IS | planned | amateur licence, **no encryption** (ITU RR Art. 25.2A) |
| DMR SMS (via APRS-IS + BrandMeister, or MMDVM hotspot) | APRS-IS / HBlink3 | design | licensed senders only, see [DMR bridge guide](../../docs/guides/dmr-bridge.md) |
| Matrix | Synapse/Conduit + bridges | idea | internet-side messengers |
| Analogue radio (FM, CB, PMR) | audio interface | idea | check national rules |

Design of the gateway pipeline, address mapping, size limits and queues: [Building a message gateway](../../docs/guides/gateway-implementation.md).
