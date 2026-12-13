# Any unused phone

Status: proposal (2026-12-01). Role names are working names, like the rest of the [node roles](../architecture/node-roles.md).

Any unused smartphone (a spare one, a replaced one, often an old one from a drawer) already has what a MishMesh Box needs: a battery that acts as a UPS, Wi-Fi, Bluetooth LE, GPS, a screen and a camera for QR setup, and an ARM CPU. GSMA estimates 5 to 10 billion dormant phones worldwide; our estimate is about **1.0 billion** (range 0.35 to 2.7 billion) unused smartphones, old ones included, still able to run current apps, about twice the pool of unused routers. Full analysis and sources: [radio repository, 2026-12-01](https://github.com/mishmesh-network/radio/tree/main/docs).

## Phone roles

| Role | What the phone does | Platform | Root needed |
|---|---|---|---|
| **Phone Gate** | Screen, brain and Wi-Fi uplink of a radio with a proper antenna: Meshtastic/MeshCore/RNode (or another open LoRa firmware) node over BLE or USB, APRS TNC, RTL-SDR (receive only) | Android; iOS for BLE LoRa only | No |
| **Phone Spot** | Local Wi-Fi access point (`LocalOnlyHotspot` or system hotspot) serving the captive page, chat, map and Kiwix | Android 8+ | No |
| **Phone Box (leaf)** | Replaces the Pi next to a stock router: runs the router driver over Wi-Fi or USB Ethernet, joins Yggdrasil (official Android app), reports to the map; no island mesh | Android | No |
| **Phone Box (full)** | Full Linux node: batman-adv, Yggdrasil, rnsd, mm-agent | postmarketOS or rooted Android | Yes |

iOS can be a client and a BLE controller of a LoRa radio, but not a Spot or Box: Personal Hotspot needs a carrier data plan and iOS does not keep local servers running in the background.

## External antennas

Phones have no antenna socket. Put the antenna on the radio (LoRa node on a window or mast, connected by BLE or USB), or use a USB Wi-Fi adapter with an external antenna on a Phone Box (full). Antenna gain counts towards the EIRP limit.

## Operating rules

- Factory reset, no personal accounts, only the MishMesh app; treat the phone as untrusted transport (all MishMesh traffic is end-to-end encrypted).
- Plugged in 24/7: use a charge limit (for example 80%) or a timer plug, keep it cool, replace swollen batteries at once.
- Foreground service and battery optimisation off, or Android will stop the node.
- Accept only phones the volunteer owns; activation and SIM locks removed by the owner.
- Amateur and CB/PMR gateways follow the same rules as in [gateways](../architecture/gateways.md).

## Phone driver database (to do)

Like [router drivers](router-drivers.md): a community list of models with bootloader unlock status, postmarketOS tier, hotspot without SIM, USB-OTG, BLE version and charge-limit support.
