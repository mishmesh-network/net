# MeshCore bridge

*English · [Polski](../pl/guides/meshcore-bridge.md) · part of [Bridges](bridges.md)*

!!! note "Status"
    Research and design note, December 2026. **Today**: MeshCore radios, apps and the `meshcore` Python library. **Partial**: a bridge script on a Box, by hand, not tested end to end by the project. **Planned**: the MishMesh `meshcore-companion` gateway block; its manifest exists in [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json), the program `mm-block-meshcore` does not. Prices are indicative; the legal notes are not legal advice.

## For everyone

**What it gives you.** MeshCore is another LoRa mesh, popular for its fixed repeaters and low airtime. With a MeshCore bridge, people in a MeshCore mesh and MishMesh users can write to each other, without internet and without any company in between.

**How it looks to the user.**

- In the MeshCore app the Gate appears as a normal contact, for example `MishMesh Gate Wro`. A MeshCore user writes to it `@alice.9yka see you at 6`.
- The MishMesh user sees a message from the MeshCore contact and answers it; the MeshCore user receives `alice.9yka: OK` from the Gate.

**What you need.**

| Who | Hardware | Indicative price |
|---|---|---|
| The Gate | a Box (Raspberry Pi or any Linux computer) + one LoRa board with MeshCore **companion** firmware on USB (or Bluetooth): Seeed XIAO ESP32S3 + Wio-SX1262 kit, Heltec V3/V4, RAK4631 | board 10.50 GBP to 25 EUR |
| A MeshCore user | any MeshCore companion radio + the MeshCore app | from the same price |
| Optional | one MeshCore **repeater** in a high place, to extend the local mesh | another board + outdoor antenna |

**Keep in mind.**

- **160 bytes** of text per message (MeshCore source: `MAX_TEXT_LEN = 10 × 16`). Polish letters take 2 bytes.
- The Gate reads the text. MeshCore encrypts direct messages between two keys; channel messages are readable by everyone who has the channel key, and the public channel key is well known.
- A companion radio accepts **one** client at a time: while the Gate uses it, nobody can connect the phone app to the same board.
- MeshCore and Meshtastic do not understand each other on air. A Gate with both blocks can pass messages between them.

## For technical users: step by step

### 1. Flash the companion radio

1. Open the official MeshCore web flasher (linked from [meshcore.io](https://meshcore.io) and the [MeshCore README](https://github.com/meshcore-dev/MeshCore)), choose the board and **Companion** firmware: **USB** for a Gate on a cable (recommended), **BLE** if the board must stay away from the Box. Repeater and Room Server builds are for other jobs.
2. On ESP32-S3 boards: hold BOOT, press RESET to enter flashing mode if the flasher does not see the board.
3. With the MeshCore app (or the Python library) set the node name and the **radio preset used by your local mesh**. EU communities use the 869.4 to 869.65 MHz sub-band, for example 869.525 MHz, or the "EU/UK narrow" preset 869.618 MHz, 62.5 kHz, SF8. All nodes in one mesh must use the same parameters, so ask the local group first.
4. Set a BLE PIN if you use Bluetooth. If you also flash a repeater or room server, change the default admin password (`password`).

### 2. Check the radio from the Box

```bash
python3 -m venv ~/mm-gate && . ~/mm-gate/bin/activate
pip install meshcore
python3 - <<'EOF'
import asyncio
from meshcore import MeshCore, EventType
async def main():
    mc = await MeshCore.create_serial("/dev/ttyUSB0", 115200)
    info = await mc.commands.send_device_query()
    print(info.type, info.payload)
    contacts = await mc.commands.get_contacts()
    print(len(contacts.payload), "contacts")
    await mc.disconnect()
asyncio.run(main())
EOF
```

The port can be `/dev/ttyACM0` on nRF52 boards. The MishMesh agent lists the port as a serial radio but does not use it yet.

### 3. Run a bridge script (partial, by hand)

The [technical guide](gateway-implementation.md) has the full pipeline and a sketch. The MeshCore part:

- `await mc.start_auto_message_fetching()`, then subscribe to `EventType.CONTACT_MSG_RECV` (direct messages: `text`, `pubkey_prefix`) and, if wanted, `EventType.CHANNEL_MSG_RECV` for one channel;
- send with `await mc.commands.send_msg(contact, text)`; the contact comes from `get_contacts()` or `mc.get_contact_by_key_prefix("a1b2c3")`; wait for `EventType.ACK` to mark delivery;
- MeshCore learns contacts from **adverts**: the Gate should send its advert after start, and new MeshCore users must send theirs (or be added from their key) before the Gate can answer them.

### 4. Address mapping

| MeshCore | MishMesh (proposal, see technical guide) |
|---|---|
| Ed25519 public key, 32 bytes (path uses 1 to 3 byte prefixes) | foreign contact `mc:` + first 12 hex digits of the key, reached via the named Gate; full key stored by the Gate |
| advert name (up to 32 bytes, signed, not unique) | label only |
| text starting with `@alice.9yka` | MishMesh recipient name |

### 5. Bluetooth or USB

The core model already plans both: scenario S3 (Pi + MeshCore companion over BLE or USB) and S4a (Android phone as controller of a MeshCore radio). For a Gate, **USB** is simpler and safer: no pairing, power from the Box, no radio link between Box and board. The block manifest claims the serial port exclusively (`serial:auto`) and shares the 868 MHz band with other blocks (`band:868`, `max_duty_cycle: 0.1`).

### 6. Legal and good practice

Same as the [Meshtastic bridge](meshtastic-bridge.md#6-legal-and-good-practice-poland-eu): licence-exempt 868 MHz SRD sub-band, 500 mW e.r.p., 10% duty cycle, CE-marked hardware, no call sign needed. A Gate should never relay a busy MishMesh group into a LoRa channel.

## Sources

- [MeshCore](https://github.com/meshcore-dev/MeshCore) (`src/helpers/BaseChatMesh.h`, `src/MeshCore.h`: `MAX_TEXT_LEN`, `MAX_PACKET_PAYLOAD 184`), [companion protocol](https://docs.meshcore.io/companion_protocol/)
- [meshcore_py](https://github.com/meshcore-dev/meshcore_py) (`create_serial`, `create_ble`, `send_msg`, events)
- Seeed: [Get started with ESP32 MeshCore](https://wiki.seeedstudio.com/get_started_with_esp32s3_meshcore/)
- Radio presets: [EastMesh wiki](https://wiki.eastmesh.au/meshcore/radio-layer/), [K-Space wiki](https://wiki.k-space.ee/projects/radio/MeshCore)
- Third-party Meshtastic ↔ MeshCore bridges (not tested by the project): [MTMC Bridge](https://sourceforge.net/projects/mtmc-bridge/), [MESH-API](https://github.com/mr-tbot/mesh-api) (MeshCore support marked beta)
