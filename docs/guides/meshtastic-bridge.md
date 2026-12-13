# Meshtastic bridge

*English · [Polski](../pl/guides/meshtastic-bridge.md) · part of [Bridges](bridges.md)*

!!! note "Status"
    Research and design note, December 2026. **Today**: Meshtastic radios, apps and the `meshtastic` Python library. **Partial**: a bridge script on a Box, by hand, not tested end to end by the project. **Planned**: the MishMesh `meshtastic` gateway block. Prices are indicative; the legal notes are not legal advice.

## For everyone

**What it gives you.** People with small Meshtastic radios (pocket LoRa devices paired with a phone app) can write to MishMesh users and get answers, and MishMesh users can reach them, without internet, without accounts and without any company in between.

**How it looks to the user.**

- A MishMesh user picks a Meshtastic contact in the address book (or types its node ID, for example `!a1b2c3d4`) and writes a short message.
- A Meshtastic user sends a direct message to the Gate's radio, starting with the MishMesh name of the recipient, for example `@alice.9yka see you at 6`. The reply comes back as a direct message from the Gate, with the sender's name in front: `alice.9yka: OK`.

**What you need.**

| Who | Hardware | Indicative price |
|---|---|---|
| The Gate | a Box (Raspberry Pi or any Linux computer) + one ESP32 LoRa board on USB, for example Seeed XIAO ESP32S3 + Wio-SX1262 kit or Heltec WiFi LoRa 32 V3/V4 | board 10.50 GBP to 25 EUR |
| A Meshtastic user | any Meshtastic radio + the free Meshtastic app | from the same price |

**Keep in mind.**

- About **200 bytes** of text per message (Polish letters take 2 bytes each). Longer MishMesh messages are cut or split.
- The Gate reads the text. Inside Meshtastic, direct messages are encrypted with the recipient's key (firmware 2.5 and newer), but the default public channel `LongFast` uses a key everybody knows, so treat it as public.
- LoRa in the EU: 869.4 to 869.65 MHz, 500 mW e.r.p., at most 10% airtime per hour. Meshtastic's `EU_868` region enforces this.

## For technical users: step by step

### 1. Flash and set up the Gate radio

1. Open the official web flasher [flasher.meshtastic.org](https://flasher.meshtastic.org) in Chrome or Edge, connect the board over USB, pick the board and the latest stable firmware, flash.
2. Set the region **before** the radio transmits: in the app or with the CLI.

    ```bash
    pip install meshtastic
    meshtastic --port /dev/ttyUSB0 --set lora.region EU_868
    meshtastic --port /dev/ttyUSB0 --set-owner "MishMesh Gate Wro" --set-owner-short "MMG1"
    ```

3. Role: keep `CLIENT` for a Gate that should relay (it is usually a well-placed node); use `CLIENT_MUTE` if a local mesh already has enough routers. Do not use `ROUTER` unless the local community agrees.
4. Channels: keep the primary channel the local community uses. For private Gate traffic add a secondary channel with your own key; only people who received the channel URL or QR code can read it.
5. Attach the board to the Box by USB. An ESP32 board can instead join WiFi and expose the API on TCP port 4403 (`meshtastic --host 192.168.x.y`).

### 2. Check the radio from the Box

```bash
meshtastic --port /dev/ttyUSB0 --info          # own node number, e.g. !a1b2c3d4
meshtastic --port /dev/ttyUSB0 --nodes         # nodes heard on the mesh
meshtastic --port /dev/ttyUSB0 --sendtext "test" --dest '!e5f6a7b8'
```

The MishMesh agent already lists such ports as `serial_radios` and offers the `gateway` function, but it does not drive them yet.

### 3. Run a bridge script (partial, by hand)

Until the gateway block exists, the Gate is a small program that connects the radio to the MishMesh side. The [technical guide](gateway-implementation.md) has the pipeline, the address mapping and a sketch built on the `meshtastic` Python library:

- receive: subscribe to `meshtastic.receive.text`; the packet has `fromId` (`!a1b2c3d4`), `toId` and `decoded.text`;
- send: `iface.sendText(text, destinationId="!a1b2c3d4", wantAck=True)`, or `channelIndex=1` for the private channel;
- answer only **direct messages** to the Gate and one chosen channel; never forward a whole public channel into MishMesh or back.

Today there is no MishMesh message plane to plug into, so such a script is a test bench (for example Meshtastic ↔ MeshCore, or Meshtastic ↔ SMS on one Box), not a product.

### 4. Address mapping

| Meshtastic | MishMesh (proposal, see technical guide) |
|---|---|
| node number `!a1b2c3d4` (4 bytes) | foreign contact `mt:!a1b2c3d4` reached via the named Gate |
| long name / short name (free text, not unique) | shown only as a label, never trusted as identity |
| public key (Curve25519, firmware 2.5+) | pinned by the Gate on first contact; a changed key is shown as a warning |
| text starting with `@alice.9yka` | MishMesh recipient name |

### 5. Alternative: MQTT

Meshtastic can also publish a channel to an MQTT broker (uplink) and accept messages from it (downlink), with optional JSON output (not on nRF52 boards). A Gate could run its own broker on the Box. We prefer the direct serial/TCP API: no broker, no internet, and no risk of sending a channel to the public Meshtastic MQTT server by mistake.

### 6. Legal and good practice (Poland, EU)

- The 868 MHz LoRa sub-band is licence-exempt (short range devices): Polish rules in the regulation on radio devices usable without a radio permit (Dz.U. 2022 poz. 567, amended Dz.U. 2023 poz. 2567; a new regulation under the 2024 Electronic Communications Law was in draft in 2026), harmonised with ERC Recommendation 70-03. 869.4 to 869.65 MHz: 500 mW e.r.p., 10% duty cycle. Higher-gain antennas reduce the allowed transmitter power.
- Use only CE-marked boards or keep the transmitter power within the limit for the antenna you use.
- Not amateur radio: no call sign, encryption allowed, open to everyone.
- The Gate operator should publish what the Gate logs (ideally nothing but counters) and remove messages from the queue after delivery.

## Sources

- Meshtastic: [LoRa configuration and regions](https://meshtastic.org/docs/configuration/radio/lora), [radio settings](https://meshtastic.org/docs/overview/radio-settings/), [Python library](https://meshtastic.org/docs/development/python/library/), [MQTT](https://meshtastic.org/docs/software/integrations/mqtt/)
- Text limit discussion: [Meshtastic forum](https://meshtastic.discourse.group/t/whats-the-text-limit/11440)
- Seeed: [XIAO ESP32S3 & Wio-SX1262 kit](https://wiki.seeedstudio.com/xiao_esp32s3_&_wio_SX1262_kit_for_meshtastic/); prices from The Pi Hut, RobotShop, OpenELAB, TinyTronics, Hexaspot (December 2026)
- [Dz.U. 2022 poz. 567](https://eli.gov.pl/eli/DU/2022/567/ogl), [Dz.U. 2023 poz. 2567](https://eli.gov.pl/eli/DU/2023/2567/ogl)
