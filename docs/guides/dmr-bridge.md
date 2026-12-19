# Bridge to amateur radio over DMR

*English · [Polski](../pl/guides/dmr-bridge.md)*

!!! note "Status"
    Research and design note, December 2026. Labels: **today** = works now with existing third-party tools, outside MishMesh code; **partial** = possible with manual steps, not tested end to end by the project; **planned** = designed, not implemented in [mishmesh-network/net](https://github.com/mishmesh-network/net). Nothing below was tested on air by the project yet. The legal section is an engineering summary, not legal advice.

**Question.** Can a MishMesh user send a text message to a radio amateur identified by a call sign (for example `SP6ABC`) who carries a DMR handheld such as the Baofeng DM-32UV?

**Short answer.** Technically yes, without any radio at the gateway: BrandMeister turns APRS messages into DMR SMS. Legally, only a **licensed** operator may originate such a message, under **their own call sign**, in **plain text**. A gateway that lets unlicensed MishMesh users write into amateur radio is not allowed. So the bridge is useful for licensed amateurs who use MishMesh, and in the opposite direction (amateur radio → MishMesh) for everyone.

## 1. How the message can travel

| Path | Chain | RF at the gateway | Status |
|---|---|---|---|
| **A. APRS-IS → BrandMeister → DMR SMS** | MM user → Gate → APRS-IS (verified login of the sender's call sign) → BrandMeister APRS bridge → DMR SMS on the BM repeater or hotspot the recipient uses | none | partial (manual) |
| **B. BrandMeister SMSC** | sender on DMR sends private SMS `SP6ABC text` to service ID 262995; stored and delivered when the recipient is on BM | none, but sender must be on DMR | today, DMR side only |
| **C. Own DMR RF (hotspot)** | Gate → own DMR server (HBlink3/HBNet data gateway) → MMDVM hotspot → DMR SMS straight to the recipient's DMR ID, no BrandMeister | yes (licensed station) | partial (WIP software) |
| **D. Analogue APRS on 2 m** | Gate → Direwolf soundmodem → any FM radio via audio interface → 144.800 MHz → recipient's APRS radio or iGate | yes (licensed station) | partial (manual) |
| **E. LoRa-APRS** | Gate → LoRa-APRS iGate (433.775 MHz) → recipient's LoRa-APRS tracker | yes (licensed station) | partial (manual) |

Path A is the most practical: the recipient keeps their normal DMR setup, the Gate only needs internet.

### Path A in detail

1. **Recipient** (radio amateur): has a DMR ID (radioid.net), is registered on BrandMeister and in SelfCare sets the radio **Brand** to `Motorola` and an **APRS call sign** (for example `SP6ABC-7`). Radio: SMS format set to Motorola-compatible (DM-32UV: Digital → SMS Format `M-SMS`). The repeater or hotspot must pass DMR data; not every BM repeater does.
2. **Sender**: a licensed amateur with a MishMesh identity linked to their call sign (see §4).
3. **Gate**: logs in to APRS-IS with the sender's call sign and passcode and sends one APRS message:

    ```text
    SP6XYZ>APRS,TCPIP*::SP6ABC-7 :Hello from MishMesh{01
    ```

    The addressee field is exactly 9 characters (pad with spaces), the text is up to 67 characters, `{01` is the message number for acknowledgement.
4. **BrandMeister** sees a message for the APRS call sign of one of its users and delivers it as DMR SMS to the last repeater or hotspot that user was heard on.
5. **Reply**: the recipient sends a private SMS to the BM APRS gateway ID of their master server (first three digits of the master + `999`, for example `262999` in Germany; for Poland `260999` by the same pattern, **not confirmed**) with text `SP6XYZ-10 reply text` (call sign in capitals). The Gate receives it from APRS-IS as a message to `SP6XYZ-10` and hands it to the MishMesh user.

Limits: APRS text ≤ 67 characters; some DMR handhelds show only ~127 characters; delivery is best effort and acknowledgements depend on the radio.

## 2. What the DM-32UV can and cannot do

Reference unit: ROW variant (ribbed SK1/SK2), stock firmware `DM32.NRF.01.049`.

| Function | Stock 049 | Source |
|---|---|---|
| DMR SMS send/receive | yes (Motorola-compatible `M-SMS` format) | Baofeng blog, part 7 |
| GPS + position over DMR (BM "digital APRS") | yes, built-in GPS; position via private call to the BM APRS ID | Baofeng blog, part 7 |
| Analogue AFSK APRS (144.800) | **no**, neither TX nor decode | Baofeng blog, part 7 |
| Data port to a computer (KISS/TNC, PC data) | **not documented**; the K1 cable is for CPS programming and flashing only | own research 2026-11-27 |
| Bluetooth | not found in any specification | |
| Use as hotspot RF modem | stock: no. OpenDMR (va3bpf) lists an MMDVM hotspot mode; **not verified** on DM-32UV | project report 2026-11-27 |

Conclusion: the DM-32UV is a good **end device** (it receives the SMS) but not a gateway modem. The gateway side should be a hotspot board or a radio with a real data interface.

## 3. Gateway architecture in MishMesh

```text
MishMesh user ──(chat/LXMF over MM)──► Gate (Box)
                                        ├─ identity check: MM key ↔ call sign ↔ DMR ID
                                        ├─ policy: licensed sender? plain text? rate limit
                                        ├─ adapter A: APRS-IS client ─► BrandMeister ─► DMR SMS
                                        ├─ adapter C: HBlink3 data gateway ─► MMDVM hotspot (RF)
                                        └─ log: call sign, time, text (station log duty)
```

- **Element and function**: a **Gate** node, function `gateway` ([core model](../architecture/core-model.md)). Paths C and D need the `serial-radio` capability (USB MMDVM board, or sound card + PTT for Direwolf).
- **Block**: a future `aprs-dmr` gateway block with its own enable switch, disabled by default, configured with the operator's call sign.
- **Addressing**: MishMesh user writes to `SP6ABC`. The Gate resolves the call sign to a DMR ID (radioid.net database) and to the APRS call sign with SSID (ask the user or try the common `-7`/`-9`).
- **Direction amateur → MishMesh**: anyone on MishMesh may receive; the Gate listens for messages addressed to the APRS call signs it serves.
- **No encryption on the radio leg**: MishMesh end-to-end encryption ends at the Gate; the user must see a clear warning before sending.

Hardware for path C: Raspberry Pi Zero 2 W + MMDVM_HS hat (UHF), Pi-Star or WPSD, or an OpenGD77-family radio in USB hotspot mode (GD-77, DM-1801, MD-UV380; DM-32UV only with unverified firmware). Data handling on a self-hosted server: HBlink3 + KF7EEL HBNet data gateway (APRS and SMS marked work in progress by its author).

## 4. Legal requirements (Poland, EU/CEPT)

| Rule | Source | Consequence for the gateway |
|---|---|---|
| Transmitting in amateur bands needs an amateur licence (PL: category 1 or 3) and a call sign | Prawo komunikacji elektronicznej 2024, art. 143; Regulation of the Minister of Digital Affairs of 19 March 2026 (Dz.U. 2026 poz. 406) | Only licensed users may send; the sender's call sign must appear in the message |
| Unattended (automatic) amateur stations need a category 5 licence, call sign prefix `SR`, max 15 W above 30 MHz | Dz.U. 2026 poz. 406, § 2 and § 21 | A Gate with its own transmitter (paths C, D, E) that runs unattended may need a category 5 licence; ask UKE. Path A has no transmitter at the Gate |
| Amateur service is for self-training, intercommunication and technical investigation, without pecuniary interest | ITU RR No. 1.56 | No paid traffic, no adverts, no business messages |
| International messages on behalf of third parties only in emergencies (unless the administrations agree) | ITU RR Art. 25.3 | Unlicensed MishMesh users must not write into amateur radio |
| No encoding to obscure meaning | ITU RR Art. 25.2A | Plain text only; no MishMesh encryption on the radio leg |
| APRS-IS passcode is tied to the call sign; it only allows licensed users to inject traffic that may be gated to RF | APRS-IS server design | The Gate must use the **sender's** call sign, not one shared operator call sign |

CEPT T/R 61-01 lets licensed visitors operate in other CEPT countries, but national rules on unattended stations and third-party traffic still apply.

## 5. Feasibility

| Scenario | Verdict |
|---|---|
| Licensed MM user → amateur with DMR radio, via APRS-IS + BrandMeister | feasible now with manual steps; Gate adapter is planned |
| Amateur (DMR/APRS) → any MM user | feasible; receive-only for MM users without a licence |
| Unlicensed MM user → amateur over radio | **not allowed** (except real emergencies) |
| DM-32UV as the gateway radio | no on stock firmware |
| Gate code in this repository | planned: `serial-radio` capability and `gateway` function exist in the agent model; there is no APRS or DMR block yet ([gateways](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md)) |

## 6. Try it by hand (licensed operators)

1. Get a DMR ID at radioid.net and register on BrandMeister; set Brand `Motorola` and an APRS call sign in SelfCare.
2. Program the DM-32UV: SMS format `M-SMS`, a channel on a BM repeater or your hotspot that passes data.
3. Send `ECHO` as a private SMS to 262995 (BrandMeister SMSC). If a reply arrives, SMS works on your setup.
4. From an APRS client with your verified passcode (APRSdroid, YAAC, Xastir), send a message to your own APRS call sign, for example `SP6ABC-7`. It should arrive on the radio as SMS.
5. Report the result in the [Field Tests](https://github.com/mishmesh-network/net/wiki/Field-Tests) wiki page or on Discord. Confirmed results will move rows here from partial to today.

## 7. Alternatives

- **Analogue APRS** (path D): any 2 m FM radio (Quansheng UV-K5 with custom firmware, AnyTone D878UV) + Direwolf. Mature, works with every APRS iGate, needs a licence.
- **AnyTone D878UV / D578**: DMR SMS, analogue APRS and Bluetooth; reported working with HBNet SMS.
- **LoRa-APRS** (path E): cheap ESP32 LoRa boards on 433.775 MHz; amateur band, needs a licence.
- **Meshtastic / MeshCore** on 868 MHz: licence-exempt and open to everyone; the intended MishMesh gateway for unlicensed users (planned). Not the amateur network.

## Sources

- Baofeng: [Programming the DM-32UV, part 7: APRS](https://baofengradio.com/blogs/news/programming-the-baofeng-dm-32uv-part-seven-aprs)
- BrandMeister wiki: [APRS](https://wiki.brandmeister.network/index.php/APRS); DARC guide to SMSC 262995 (2018)
- M5MAT: [GPS and SMS messaging via APRS on MOTOTRBO](https://m5mat.github.io/gps-and-sms-messaging-via-aprs-on-motorola-mototrbo-radios.html)
- [BrandMeister/bm-pos2aprs](https://github.com/BrandMeister/bm-pos2aprs), [kf7eel/hbnet](https://github.com/kf7eel/hbnet)
- [APRS-IS server design](https://aprs-is.net/ServerDesign.aspx)
- [Dz.U. 2026 poz. 406](https://eli.gov.pl/eli/DU/2026/406/ogl), Prawo komunikacji elektronicznej (Dz.U. 2024 poz. 1221), ITU Radio Regulations Art. 25
