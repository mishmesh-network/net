# Gateways

Bridges between MishMesh and other systems, usually on Anchors. Each gateway has its own enable switch, because legal rules differ per band and country.

| Gateway | Upstream | Status | Notes |
|---|---|---|---|
| Meshtastic | MQTT / serial | planned M3 | LoRa 868 MHz in the EU |
| MeshCore | companion protocol | planned | |
| LXMF / Reticulum | unmodified `rnsd` | optional layer | see [`rns/`](../../rns/README.md) |
| SMS | GSM modem | planned | operator costs |
| APRS / packet | Direwolf, APRS-IS | planned | amateur licence, **no encryption** (ITU RR Art. 25.2A) |
| DMR SMS (via APRS-IS + BrandMeister, or MMDVM hotspot) | APRS-IS / HBlink3 | design | licensed senders only, see [DMR bridge guide](../../docs/guides/dmr-bridge.md) |
| Matrix | Synapse/Conduit + bridges | idea | internet-side messengers |
| Analogue radio (FM, CB, PMR) | audio interface | idea | check national rules |
