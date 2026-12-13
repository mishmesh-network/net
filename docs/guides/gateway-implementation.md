# Building a message gateway (technical)

*English · [Polski](../pl/guides/gateway-implementation.md) · part of [Bridges](bridges.md)*

!!! note "Status"
    Design note for the **planned** gateway blocks `meshtastic`, `meshcore-companion` and `sms`, December 2026. Nothing on this page is implemented in [mishmesh-network/net](https://github.com/mishmesh-network/net) yet, except: the `lora`, `serial-radio` and `cellular` capabilities and the `gateway` function in the agent model, serial-radio detection in `agent/internal/caps`, and the `meshcore-companion` block manifest. The address forms and the message envelope below are **proposals** for discussion, not a frozen spec. Code sketches use the public APIs of the upstream libraries and were not run by the project.

## 1. Where a gateway lives

In the [core model](../architecture/core-model.md) a gateway is a **block** of kind `gateway` running on a Box; the Box then has the **gateway** function and is called a **Gate**. The block:

- requires a capability (`lora` for a USB LoRa radio, `cellular` for a modem; an Android phone over HTTP needs only the island network);
- claims resources through the agent's arbiter: the serial port **exclusively** (`serial:auto`), the 868 MHz band **shared** with other LoRa blocks (`band:868`, `max_duty_cycle: 0.1`);
- declares a message-plane link with an MTU (184 bytes for MeshCore in the existing manifest);
- runs as its own process (`run.exec`), so a crash in one adapter does not stop the Box.

Proposed manifests, to be added next to [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json) when the code exists:

| Block | requires | claims | link MTU | exec |
|---|---|---|---|---|
| `meshtastic` | `lora` (USB) or none (TCP 4403) | `serial:auto` exclusive, `band:868` shared | 200 (text) | `mm-block-meshtastic` |
| `meshcore-companion` | `lora` | `serial:auto` exclusive, `band:868` shared | 184 (existing manifest; text 160) | `mm-block-meshcore` |
| `sms` | `cellular`, or none for an Android phone over HTTP | `modem:auto` exclusive | 160 GSM-7 / 70 UCS-2 per part | `mm-block-sms` |

## 2. Pipeline

```text
adapter-in ─► normalise ─► policy ─► queue (persistent) ─► route ─► adapter-out ─► ack/receipt
   ▲                                                                                   │
   └─────────────────────────── delivery status back to sender ◄──────────────────────┘
```

| Stage | What it does |
|---|---|
| adapter-in | Talks the native protocol (Meshtastic API, MeshCore companion protocol, ModemManager or HTTP). Receives **direct messages to the Gate** and at most one configured channel. |
| normalise | Builds the envelope (below), converts text to UTF-8 NFC, strips control characters. |
| policy | Allow lists, opt-in, rate limits, size limit, loop check, warning that end-to-end encryption ends here. |
| queue | SQLite (or files) on the Box, so messages survive restarts and wait while a LoRa link is busy or a phone is off. |
| route | Parses the target: `@name` prefix from foreign networks, foreign-contact address from MishMesh. |
| adapter-out | Splits or shortens, sends, waits for ack, retries with backoff (for example 30 s, 2 min, 10 min, then give up after 24 h). |

### Message envelope (proposal)

```json
{
  "id": "01JF8Z6M2K7Q9W3X5Y1T4R8V0N",
  "from": "mm:alice.9yka",
  "to": "mt:!a1b2c3d4",
  "via": "gate:wro-1.9yka",
  "text": "see you at 6",
  "created": "2026-12-13T10:15:00Z",
  "ttl_s": 86400,
  "hops": ["mm", "gate:wro-1.9yka"],
  "origin_net": "mm"
}
```

- `id` is a ULID made at the first Gate; the queue drops duplicates by `id` and by a hash of (`from`, `to`, `text`, minute) for networks that do not carry ids.
- `hops` stops loops: a Gate never sends a message back to a network already listed, and never bridges a message it sent itself (it also ignores packets from its own node number or key).

## 3. Addresses and identity

Each foreign network keeps its own identifiers; the Gate maps them (see [authority and naming](../architecture/authority-and-naming.md)). Proposed foreign-contact forms on the MishMesh side:

| Network | Native identifier | Proposed MishMesh form | Trust |
|---|---|---|---|
| Meshtastic | node number `!a1b2c3d4`, Curve25519 key (firmware 2.5+) | `mt:!a1b2c3d4` | key pinned on first contact (TOFU); key change = warning |
| MeshCore | Ed25519 public key (32 bytes) | `mc:` + 12 hex digits of the key, full key in the Gate | signed adverts; key pinned |
| SMS | E.164 phone number | `sms:+48600100200` | number only; can be spoofed by the network side, so no authority is given to it |

Foreign users address MishMesh users with a text prefix: `@alice.9yka text`. The Gate looks the name up in its island or ledger cache. Without a prefix, a reply goes to the last MishMesh user who wrote to that foreign contact (session table with expiry, for example 24 h).

Outgoing text always starts with the MishMesh sender's short name: `alice.9yka: text`. Display names of foreign users are shown as labels in quotes, never used as identity.

## 4. Size limits

| Target | Limit per message | Gate behaviour (proposal) |
|---|---|---|
| Meshtastic | about 200 bytes of UTF-8 text (233-byte data payload) | split into at most 3 parts `(1/3)`, spaced to respect airtime |
| MeshCore | 160 bytes (`MAX_TEXT_LEN`) | same |
| SMS | 160 GSM-7 or 70 UCS-2 characters; 153/67 per part when concatenated | optional transliteration of Polish letters; at most 3 parts |
| MishMesh | large | no change; mark `[cut]` if the foreign side truncated |

Count **bytes**, not characters, for LoRa: Polish letters take 2 bytes, emoji 4.

## 5. Airtime and queues

- EU 869.4 to 869.65 MHz: 10% duty cycle per device. A long-range Meshtastic or MeshCore packet can take over a second, so a Gate can send only tens of packets per minute at most, and the whole local mesh shares the channel.
- The block keeps a token bucket per link (for example 6 packets per minute, burst 3) below the `max_duty_cycle` declared in the manifest.
- Direct messages first, channel traffic later; drop messages older than `ttl_s`.
- Never mirror a MishMesh group or a public channel into LoRa. A bridged channel must be opt-in for both sides.

## 6. Security and privacy

- **End-to-end ends at the Gate.** The MishMesh client must show which Gate a foreign contact uses and that the Gate reads the text. Default: users choose their Gate; an island may offer one.
- Re-encryption: Meshtastic direct messages use PKI (2.5+); MeshCore direct messages are encrypted between keys; SMS is plain text.
- The Gate's radio is a node in the foreign mesh: set its admin keys (Meshtastic `admin_key`), change MeshCore default admin passwords on repeaters and room servers, set a BLE PIN or use USB.
- Run each block as its own user, with access only to its device (`dialout` group or a udev rule for one port).
- Abuse controls: per-sender and per-recipient rate limits, SMS opt-in and `STOP`, block list, size caps.
- Logs: counters and errors only; message bodies live in the queue until delivered, then are deleted. Publish the Gate's rules.

## 7. Step-by-step prototype on a Box (partial)

1. Box: Raspberry Pi (any model the MM OS supports) or any Debian/Ubuntu computer; Python 3.11+.
2. Radios: flash one board with Meshtastic and one with MeshCore companion (USB) ([Meshtastic bridge](meshtastic-bridge.md), [MeshCore bridge](meshcore-bridge.md)); optional SMS modem or Android phone ([SMS bridge](sms-bridge.md)).
3. Stable device names with udev, so ports do not swap after reboot:

    ```text
    # /etc/udev/rules.d/90-mm-gate.rules (find serials with: udevadm info -a /dev/ttyACM0)
    SUBSYSTEM=="tty", ATTRS{serial}=="<meshtastic-serial>", SYMLINK+="mm-meshtastic"
    SUBSYSTEM=="tty", ATTRS{serial}=="<meshcore-serial>",   SYMLINK+="mm-meshcore"
    ```

4. Virtual environment: `python3 -m venv /opt/mm-gate && /opt/mm-gate/bin/pip install meshtastic meshcore`.
5. Sketch of the two radio adapters (Meshtastic ↔ MeshCore direct messages, `@name` routing omitted):

    ```python
    # Untested sketch. Meshtastic's library calls back from its own thread;
    # MeshCore's library is asyncio. A queue joins them.
    import asyncio, meshtastic.serial_interface
    from pubsub import pub
    from meshcore import MeshCore, EventType

    q_to_mc, q_to_mt = asyncio.Queue(), asyncio.Queue()

    async def main():
        loop = asyncio.get_running_loop()
        mt = meshtastic.serial_interface.SerialInterface("/dev/mm-meshtastic")
        my_mt = mt.getMyNodeInfo()["user"]["id"]

        def on_mt_text(packet, interface):
            if packet.get("toId") != my_mt:        # direct messages to the Gate only
                return
            msg = (packet["fromId"], packet["decoded"]["text"])
            loop.call_soon_threadsafe(q_to_mc.put_nowait, msg)
        pub.subscribe(on_mt_text, "meshtastic.receive.text")

        mc = await MeshCore.create_serial("/dev/mm-meshcore", 115200)
        await mc.start_auto_message_fetching()
        async def on_mc_dm(event):
            await q_to_mt.put((event.payload["pubkey_prefix"], event.payload["text"]))
        mc.subscribe(EventType.CONTACT_MSG_RECV, on_mc_dm)

        async def pump_to_mc():
            while True:
                src, text = await q_to_mc.get()
                target = mc.get_contact_by_key_prefix(ROUTES_MT_TO_MC[src])  # your mapping table
                if target:
                    await mc.commands.send_msg(target, f"{src}: {text}"[:160])
                await asyncio.sleep(10)            # crude airtime spacing
        async def pump_to_mt():
            while True:
                src, text = await q_to_mt.get()
                mt.sendText(f"mc:{src}: {text}"[:200], destinationId=ROUTES_MC_TO_MT[src], wantAck=True)
                await asyncio.sleep(10)
        await asyncio.gather(pump_to_mc(), pump_to_mt())

    ROUTES_MT_TO_MC, ROUTES_MC_TO_MT = {}, {}      # filled from config in a real Gate
    asyncio.run(main())
    ```

    Slicing to 160/200 characters is only a placeholder: a real block cuts by **bytes** and splits as in §4.

6. Run it as a systemd service under a dedicated user, with `Restart=on-failure`.
7. Test on a desk with low transmit power and the antennas fitted; then with one remote node; then report on [Field Tests](https://github.com/mishmesh-network/net/wiki/Field-Tests).
8. Before code goes into this repository: [AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md) and [LICENSING.md](https://github.com/mishmesh-network/net/blob/main/LICENSING.md) apply (the existing block manifest declares GPL-3.0-or-later; the `meshtastic` Python library is GPL-3.0, `meshcore` Python is MIT). A bridge to Reticulum/LXMF has extra rules: human-written code, public interfaces only, label `area: rns`.

## 8. Legal checklist

| Topic | Meshtastic / MeshCore | SMS |
|---|---|---|
| Spectrum | licence-exempt SRD 869.4 to 869.65 MHz, 500 mW e.r.p., 10% duty (PL: Dz.U. 2022 poz. 567 with 2023 amendment; new regulation in draft 2026) | operator network, no spectrum issue for you |
| Equipment | CE-marked radio, power within limits for the antenna gain | CE-marked modem or phone |
| Identity | none required | SIM registered to the Gate operator |
| Content | encryption allowed | operators filter smishing and spoofing (Dz.U. 2023 poz. 1703); no links, no bulk |
| Contract | none | operator terms may restrict gateway use; read your plan |
| Data protection | queue and logs minimal | phone numbers are personal data (GDPR) |

Amateur radio is different (call sign, no encryption, licensed senders only): see the [DMR bridge](dmr-bridge.md).

## Gateways for other networks

The same pipeline fits any network. MishMesh accepts gateway blocks for every protocol that is open source and still developed (rule and candidates: [open mesh and LoRa projects](../research/open-mesh-projects.md)). A new block needs only a manifest in `spec/blocks/`, its own program (`run.exec`, any language) and an entry in the [gateways table](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md); the agent and the core stay unchanged. Say in the block's documentation what it carries, its size limit and where end-to-end encryption ends.
