# Deployment scenarios

!!! note "Status"
    Draft v0.1 (2026-12-04). Uses the vocabulary of the [core model](core-model.md): elements (Spot, Box, Node, Anchor, Gate, Bridge, Island) and the functions they perform (client, ap, manager, bridge, gateway).

The goal for every scenario: the user's steps are **extremely simple**. Flash or plug in, give the router address and password once, done.

## Scenario table

| No. | Scenario | Hardware | Functions performed | Setup path | Internet needed | Priority |
|---|---|---|---|---|---|---|
| S1 | **Any router + microcomputer over Ethernet** | stock router (Spot) + Raspberry Pi or similar (Box Pro) on a LAN port | Spot: ap. Box: manager (+ ap/bridge if it has a WiFi card with those modes) | setup hotspot or LAN panel; enter `192.168.1.1`, `admin`, password | no | **first** |
| S2a | **Microcomputer with a managed WiFi card, ap only** | Pi + card with AP mode | Box: manager + ap; no Spot needed | setup hotspot | no | first |
| S2b | **Microcomputer as uplink only** | Pi + card with STA or mesh mode | Box: manager; joins a neighbour's `MMN-xxxx` as a WiFi client or the 802.11s mesh | setup hotspot | no | first |
| S2c | **Microcomputer as ap and uplink at once** | Pi with a card that allows AP + STA/mesh concurrently, or two cards | Box: manager + ap + link | setup hotspot | no | second |
| S2d | **Microcomputer as bridge** | Pi with 2+ radios, or radio + Ethernet, or radio + LoRa | Box: manager + bridge (an Anchor when well placed) | panel | no | second |
| S3 | **Microcomputer + Bluetooth + MeshCore companion** | Pi + MeshCore radio over BLE or USB | Box: manager + gateway (Gate) | panel; pair radio | no | second |
| S4a | **Phone as controller of a MeshCore radio** | Android phone + MeshCore radio over BLE | Phone Gate: gateway | MMN app | no | third |
| S4b | **Phone as AP** | Android phone with local hotspot | Phone Spot: ap (+ manager in the app) | MMN app | no | third |
| S5 | **Universal image, online, remote panel** | Pi on any network with internet | Box: manager; joins the overlay (Yggdrasil by default, ZeroTier optional), shows a claim code | claim code on mishmesh.network, then router data entered remotely | yes | second |
| S6 | **Universal image, offline, same LAN** | Pi on Ethernet in the router's LAN | Box: manager; Spot: ap | `http://mishmesh.local` from any computer in the LAN | no | **first** |
| S7 | **Personalised image** | Pi + router known in advance | as S1 | router data entered on mishmesh.network; short-lived link to an image bound to that router | yes (to download) | fourth |
| S8 | **Native node on an OpenWrt-capable router** | flashable router (about 13% of the pool) | one device: manager + ap (+ mesh) | OpenWrt package feed or sysupgrade image | no | second |
| S9 | **Travel router as Box Lite** | OpenWrt travel router with two radios (GL.iNet class) | Box Lite: manager + ap + mesh; can still drive a Spot | sysupgrade image + phone wizard | no | second |
| S10 | **Laptop or PC as a temporary Box** | any x86/ARM computer, live USB or container | Box: manager + ap (if card allows) | live USB image or `docker run` | no | lab / emergency |
| S11 | **Rooftop Anchor** | Pi + 5 GHz PtP radio (bridge mode) + LoRa RNode | Anchor: bridge + gateway | panel | no | third |
| S12 | **Internet bridge** | VPS or home server | Bridge: joins islands over WireGuard / Yggdrasil | `docker run` or package | yes | second |
| S13 | **Headless setup over Bluetooth** | any Box with BLE | provisioner only | Improv over BLE from a phone or browser | no | third |
| S14 | **Setup file on the SD card** | any Box Pro | provisioner only | `mmn-setup.json` generated in the browser on mishmesh.network, copied to the boot partition | no | **first** |
| S15 | **Low-cost radio node** | ESP32 / nRF52 with LoRa (MeshCore, Meshtastic firmware), flashed from the browser over Web Serial | none in MMN itself; reached through a Gate | web flasher | no | third |

## Scenario S1 step by step (first target)

1. Download the universal Box Pro image and write it with Raspberry Pi Imager or Etcher.
2. Connect the Pi to a LAN port of the router with a cable and power both.
3. On a phone, join `MMN-Setup-xxxx` (or open `http://mishmesh.local` from a computer in the same LAN).
4. Enter the router address, user and password (for example `192.168.1.1`, `admin`, `changeme123`).
5. The Box detects the router model, picks a driver, sets AP mode, the `MMN-xxxx` SSID, channel and a new random admin password that it keeps encrypted, and verifies the result by scanning the air.
6. The Box waits for links: other Boxes over the mesh, a neighbour's `MMN-xxxx` as a WiFi client, or an Ethernet cable.

If the router model has no driver yet, the Box shows a short manual checklist and checks the result over the air.

## Credentials: where router data lives

| Path | Who sees the router password | Binding to the router |
|---|---|---|
| Setup hotspot, LAN panel, Improv, SD-card file | only the Box | the Box records the router fingerprint at first use |
| Remote panel over the overlay | only the Box (end-to-end) | as above |
| Personalised image (S7) | our image builder, briefly; deleted after download or 24 hours | gateway MAC and model in the image; on mismatch the Box falls back to the setup hotspot |

## Not supported on purpose

- Flashing a Raspberry Pi SD card directly from a web page: browsers block raw access to USB mass storage. Browser flashing is offered for serial devices only (ESP32/nRF radios).
- Disabling DHCP on a router that is still the user's working home router: the Box uses a guest network if available, otherwise asks for a spare router.
- Internet exit for clients in phase 1 ([addressing](addressing-and-transport.md)).
