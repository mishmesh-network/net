# Bridges

How a MishMesh user can exchange messages with people on **Meshtastic**, **MeshCore** and plain **SMS**, using the cheapest hardware.

- **One Gate, many networks:** a Box (Raspberry Pi or any Linux computer) with a gateway block per network. It can also pass messages between Meshtastic and MeshCore, which cannot talk to each other on air.
- **Cheapest hardware:** an ESP32 + SX1262 LoRa board (Seeed XIAO ESP32S3 + Wio-SX1262 kit from about 10.50 GBP, Heltec V3/V4 about 20 to 25 EUR) for Meshtastic or MeshCore; any unused Android phone with a SIM, or a SIMCom A7670E modem, for SMS.
- **Limits:** Meshtastic about 200 bytes, MeshCore 160 bytes, SMS 160 characters or 70 with Polish letters. EU 869.4 to 869.65 MHz: 500 mW e.r.p., 10% airtime.
- **Privacy:** MishMesh end-to-end encryption ends at the Gate. SMS always passes an operator and is never private.
- **Status:** radios, apps and libraries work today; a bridge script on a Box is a manual test bench; MishMesh gateway blocks are planned (only the MeshCore block manifest exists).

Guides (each has a part for everyone and a step-by-step part for technical users):

- [Bridges overview](https://docs.mishmesh.network/guides/bridges/)
- [Meshtastic bridge](https://docs.mishmesh.network/guides/meshtastic-bridge/)
- [MeshCore bridge](https://docs.mishmesh.network/guides/meshcore-bridge/)
- [SMS bridge](https://docs.mishmesh.network/guides/sms-bridge/)
- [Building a message gateway (technical)](https://docs.mishmesh.network/guides/gateway-implementation/)

**Open to every open network:** MishMesh accepts a bridge to any protocol that is open source and still developed; a gateway is a pluggable block. Candidates (Reticulum through microReticulum/Reticulum-rs, LoRa APRS, MeshCom, LoRaWAN, Bitchat, Briar, Delta Chat, Freifunk and more), with licences and last releases: [Open mesh and LoRa projects](https://docs.mishmesh.network/research/open-mesh-projects/).

Licensed radio amateurs: see [[DMR Bridge]]. Tested a bridge? Add your result to [[Field Tests]].

Po polsku: [[Mosty|PL-Mosty]].
