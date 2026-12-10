# Hardware

Indicative prices, 2026.

| Role | Hardware | Price |
|---|---|---|
| Spot | the user's unused router (any with a web UI) | 0 |
| Box Lite | OpenWrt travel router with two radios (GL.iNet MT3000 / MT300N class) | 25 to 50 USD |
| Box Pro | Raspberry Pi 4/5 (or Orange Pi / Radxa) + USB WiFi on MediaTek MT7612U / MT7921AU (mt76 with mesh) + PSU + case | 90 to 150 USD |
| Identity | ATECC608B module (I²C) or TPM 2.0 | 3 to 10 USD |
| Anchor | Box Pro + outdoor 5 GHz (NanoStation, MikroTik SXT, TP-Link CPE) + RNode LoRa (LilyGO T-Beam, Heltec V3/V4) | 200 to 500 USD |
| 5 to 15 km bridge | pair of 5 GHz directional antennas (LiteBeam, MikroTik LHG, CPE610) | 100 to 300 USD per pair |
| Phone (Gate, Spot, Box leaf) | an unused Android smartphone, 2017 or newer; see [old phones](old-phones.md) | 0 |
| Target | own MishMesh Box on an OpenWrt SoC, two radios, secure element, BOM about 25 to 35 USD in volume | to be designed |

Power: router 5 to 12 W + Box 2 to 5 W, about 25 to 40 USD of electricity per year.

## Tested WiFi adapters

Realtek-based adapters usually do not support mesh mode. Add tested adapters with the [hardware report form](https://github.com/mishmesh-network/net/issues/new?template=hardware_report.yml).

| Adapter | Chipset | Driver | 802.11s | Tested by |
|---|---|---|---|---|
| _to be filled_ | MT7612U | mt76 | expected yes | |
| _to be filled_ | MT7921AU | mt76 | expected yes | |
