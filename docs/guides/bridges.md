# Bridges: messages between MishMesh, Meshtastic, MeshCore and SMS

*English · [Polski](../pl/guides/bridges.md)*

!!! note "Status"
    Research and design note, December 2026. Labels: **today** = works now with existing third-party tools, outside MishMesh code; **partial** = possible with manual steps, not tested end to end by the project; **planned** = designed, not implemented in [mishmesh-network/net](https://github.com/mishmesh-network/net). Prices are indicative retail prices found in December 2026, without shipping; check before you buy. The legal notes are an engineering summary, not legal advice.

MishMesh is the network people own together: no company in the middle, no tracking, free to use. Many people already run other community networks, mostly small LoRa radios with **Meshtastic** or **MeshCore**, and almost everyone has a phone that receives **SMS**. A **bridge** (in MishMesh terms a **Gate**, a node with the `gateway` function) lets a message cross from one network to another, so people do not have to pick one.

This page is the map. Each direction has its own guide with a plain part for everyone and a step-by-step part for technical users:

| Guide | Who it helps | Cheapest hardware at the Gate | Status |
|---|---|---|---|
| [Meshtastic bridge](meshtastic-bridge.md) | MishMesh users ↔ people with Meshtastic radios | one ESP32 + SX1262 LoRa board, from about 11 GBP / 15 EUR | Meshtastic side today, MishMesh Gate planned |
| [MeshCore bridge](meshcore-bridge.md) | MishMesh users ↔ people with MeshCore radios | the same kind of board with MeshCore companion firmware | MeshCore side today, MishMesh Gate planned (block manifest drafted) |
| [SMS bridge](sms-bridge.md) | MishMesh users ↔ any mobile phone | any unused Android phone with a SIM, or a SIMCom A7670E modem | phone and modem tools today, MishMesh Gate planned |
| [Building a gateway (technical)](gateway-implementation.md) | developers and node operators | | design for the planned gateway blocks |
| [DMR bridge](dmr-bridge.md) | licensed radio amateurs | none (APRS-IS) or an MMDVM hotspot | partial |
| [Other open networks](../research/open-mesh-projects.md) | users of Reticulum, LoRa APRS, MeshCom, LoRaWAN, Bitchat, Briar, Delta Chat and others | depends on the network | candidates, a bridge block is welcome |

Meshtastic and MeshCore are only the start. MishMesh is **open to every communication protocol that is open source and still developed**: a gateway is a pluggable block, so anyone can add a bridge to another network without changing the core. See the [comparison of open mesh and LoRa projects](../research/open-mesh-projects.md) for candidates, their licences and activity.

## How a bridged message travels

```text
MishMesh user ──► Box / island ──► Gate (Box with a gateway block)
                                    ├─ Meshtastic board (USB/WiFi) ──► LoRa 868 MHz ──► Meshtastic users
                                    ├─ MeshCore companion (USB/BLE) ──► LoRa 868 MHz ──► MeshCore users
                                    └─ phone or GSM modem (SIM) ──────► operator ──────► any phone (SMS)
```

The same Gate can hold several blocks, so it can also pass messages **between** Meshtastic and MeshCore, which cannot talk to each other on air (different protocols).

## What you need to know first

- **Privacy ends at the Gate.** MishMesh encrypts messages end to end inside MishMesh. The Gate must read the text to translate it, then encrypts it again with the other network's method (Meshtastic and MeshCore) or sends it in plain text (SMS). Use a Gate you trust, ideally your own, and never send secrets over SMS.
- **Messages get short.** Meshtastic carries about 200 bytes of text, MeshCore 160 bytes, one SMS 160 plain Latin characters or only 70 when the text has Polish letters such as ą, ę, ł.
- **LoRa is slow and shared.** In the EU the 869.4 to 869.65 MHz sub-band allows 500 mW e.r.p. and at most 10% of airtime per device. A Gate must not flood a LoRa mesh with traffic from a busy network.
- **SMS is not free of companies.** It always passes a mobile operator, which sees the content and both numbers, and in Poland every SIM is registered to a person. SMS is a bridge to people outside MishMesh, not part of the private network.

## Cheapest hardware at a glance

| Device | Use | Indicative price (Dec 2026) |
|---|---|---|
| Seeed XIAO ESP32S3 + Wio-SX1262 kit (no screen) | Meshtastic or MeshCore radio for a Gate or a person | 10.50 GBP (The Pi Hut), 12.60 USD (RobotShop) |
| Heltec WiFi LoRa 32 V3 (ESP32-S3, SX1262, OLED) | same, with a screen | about 25 EUR (OpenELAB) |
| Heltec WiFi LoRa 32 V4 | same, newer, solar input, higher power | 19.50 to 25 EUR (TinyTronics, Hexaspot) |
| Any unused Android phone + SIM | SMS Gate with an open-source app | your own phone: 0 |
| SIMCom A7670E (LTE Cat-1 with 2G fallback) | SMS modem for a Box | module about 5.50 USD (LCSC, bare chip module), Raspberry Pi HAT about 149 PLN |
| Raspberry Pi or any Linux computer | the Box that runs the Gate | whatever you already have |

Use an antenna made for 868 MHz and never power a LoRa board without its antenna. "Any hardware" is the rule: an existing ESP32 LoRa board, phone or Pi works as well as a new one.

## What works today, what is partial, what is planned

| Piece | Status | Where |
|---|---|---|
| Meshtastic and MeshCore radios, phone apps, web flashers | today | upstream projects |
| Python libraries for both radios (`meshtastic`, `meshcore`) | today | upstream projects |
| Third-party bridges Meshtastic ↔ MeshCore (MTMC Bridge, MESH-API) | today, not tested by the project | third-party |
| SMS from Linux (ModemManager, Gammu) or from an Android phone (SMS Gateway for Android) | today | third-party |
| Bridge on a Box with a hand-written script | partial | [technical guide](gateway-implementation.md) |
| MishMesh agent detects USB serial radios and offers the `gateway` function | partial (detection only) | `agent/internal/caps` |
| `meshcore-companion` gateway block | planned (manifest only, no `mm-block-meshcore` program) | [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json) |
| Meshtastic and SMS gateway blocks, MishMesh message plane, address book of foreign contacts | planned | [gateways table](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md), [ROADMAP](https://github.com/mishmesh-network/net/blob/main/ROADMAP.md) |
| Web flasher entries for Meshtastic and MeshCore boards | planned (entries present, disabled until tested on hardware) | `provisioning/web/firmware/manifest.json` |

Tried something from these guides? Report it on the [Field Tests](https://github.com/mishmesh-network/net/wiki/Field-Tests) wiki page or on Discord, so rows can move from partial to today.
