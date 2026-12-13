# SMS bridge (GSM)

*English · [Polski](../pl/guides/sms-bridge.md) · part of [Bridges](bridges.md)*

!!! note "Status"
    Research and design note, December 2026. **Today**: sending and receiving SMS from Linux (ModemManager, Gammu) or from an Android phone (SMS Gateway for Android). **Partial**: a bridge script on a Box, by hand, not tested end to end by the project. **Planned**: the MishMesh `sms` gateway block. Prices are indicative; the legal notes are not legal advice.

## For everyone

**What it gives you.** Almost every phone in the world receives SMS, even without internet or a smartphone. An SMS bridge lets a MishMesh user reach a person who is not in MishMesh (a neighbour, a parent with a basic phone), and lets that person answer.

**The honest limit.** SMS is **not** private and **not** free of companies: every message passes a mobile operator, which sees the text and both phone numbers, and in Poland every SIM card is registered to a person. The SMS bridge is a door to people outside the network, not a private channel. Inside MishMesh your messages stay end-to-end encrypted; on the SMS leg they do not.

**How it looks to the user.**

- A MishMesh user writes to a contact of type phone, for example `sms:+48600100200`. The recipient gets an SMS from the Gate's number: `alice.9yka: see you at 6 (reply: @alice.9yka text)`.
- The phone user answers by SMS to the Gate's number, starting with the MishMesh name: `@alice.9yka OK`. If they just press "reply", the Gate sends the answer to the last MishMesh user who wrote to that number.

**What you need (cheapest first).**

| Option | Hardware | Indicative price | Notes |
|---|---|---|---|
| 1. Phone as SMS Gate | any unused Android phone + SIM, on a charger, in the same network as the Box | 0 if you have one | open-source app SMS Gateway for Android (Apache-2.0) in **local server** mode |
| 2. LTE modem on the Box | SIMCom A7670E board or Raspberry Pi HAT (LTE Cat-1 with 2G fallback) | module about 5.50 USD, Pi HAT about 149 PLN | needs a 2 A power supply for transmit peaks |
| 3. USB modem | any USB modem supported by ModemManager (choose "stick"/serial mode, not "HiLink" web-router mode) | used ones are cheap | check support before buying |
| Not recommended | SIM800L (2G only) | very cheap | 2G networks are being switched off; T-Mobile Polska announced 2G until 31 December 2027 |

Plus a SIM card with an SMS package. Many Polish prepaid plans include unlimited domestic SMS, but check your plan's terms (see legal notes).

## For technical users: step by step

### Option 1: Android phone as SMS Gate

1. Install **SMS Gateway for Android** (capcom6, Apache-2.0) from its official release page or F-Droid/Play listing, grant SMS permissions, switch on **Local Server**, start it. The app shows the local IP, port (8080) and generated user and password.
2. Do **not** enable cloud mode: it routes messages through an external server, which is against the point of MishMesh.
3. Test from the Box:

    ```bash
    curl -X POST -u USER:PASS -H "Content-Type: application/json" \
      -d '{"textMessage":{"text":"Test from MishMesh Gate"},"phoneNumbers":["+48600100200"]}' \
      http://PHONE_IP:8080/message
    ```

4. Incoming SMS: register a webhook for the event `sms:received` pointing to the bridge program on the Box (see the app's webhook docs; in local mode private addresses need HTTPS, plain HTTP only for `127.0.0.1`).
5. Keep the phone on Wi-Fi of the island (or a USB tether) and on power; turn off battery optimisation for the app.

### Option 2 or 3: modem on the Box

1. Connect the modem, insert the SIM (PIN off, or set it in ModemManager), and check:

    ```bash
    sudo apt install modemmanager
    mmcli -L                                   # list modems, e.g. /Modem/0
    mmcli -m 0                                 # status, signal, operator
    ```

2. Send and read SMS:

    ```bash
    mmcli -m 0 --messaging-create-sms="text='Test from MishMesh Gate',number='+48600100200'"
    mmcli -s 0 --send                          # 0 = SMS index printed above
    mmcli -m 0 --messaging-list-sms            # incoming messages
    mmcli -s 1                                 # read one
    ```

3. Alternatives: **Gammu** (`gammu-smsd` daemon with a spool directory or database, `gammu-smsd-inject TEXT +48... -text "..."`), or raw AT commands over the serial port (`AT+CMGF=1`, `AT+CMGS="+48..."`, text, Ctrl-Z; `AT+CSCS="UCS2"` for Polish letters). Some modems need the SMS centre number set (`AT+CSCA`).

### Address mapping

| SMS | MishMesh (proposal, see technical guide) |
|---|---|
| phone number in E.164 form, `+48600100200` | foreign contact `sms:+48600100200` reached via the named Gate |
| no names, no keys | the Gate keeps a small table: phone number ↔ MishMesh users it talked to |
| text starting with `@alice.9yka` | MishMesh recipient name |

### Length and encoding

- One SMS: **160** characters in the GSM 7-bit alphabet, or **70** in UCS-2. A single Polish letter such as ą, ć, ę, ł, ń, ó, ś, ź, ż switches the whole message to UCS-2.
- Long messages are split into parts of 153 (GSM) or 67 (UCS-2) characters and joined by the phone; each part is billed.
- Gate policy (proposal): offer the sender a choice "Polish letters (70 per SMS)" or "without diacritics (160 per SMS)", cap a bridged message at 3 parts.

### Rules the Gate must enforce

- **Opt-in**: send SMS only to numbers that first wrote to the Gate (for example `START`), or that the MishMesh user confirmed. `STOP` blocks the number.
- **Rate limits** per MishMesh user and per number; no bulk messages; no links in outgoing SMS (operators block smishing patterns).
- **No spoofing**: the sender is always the Gate's own number; the MishMesh name goes in the text.
- **Logs**: phone numbers are personal data. Keep only what delivery needs, delete after delivery, publish the Gate's rules.

### Legal notes (Poland)

- **SIM registration**: since the 2016 anti-terrorism law every Polish prepaid SIM is registered to a person. The Gate's number identifies its operator.
- **Abuse rules**: the Act on combating abuse in electronic communications (Dz.U. 2023 poz. 1703) obliges operators to block smishing and number spoofing; a Gate that forwards anonymous text to arbitrary numbers can be blocked. Opt-in and rate limits matter.
- **Operator terms**: some Polish operator terms forbid routing other networks' traffic through a SIM without the operator's consent (for example a Play SMS-package clause). A small community Gate with opt-in is usually personal use, but read your plan's terms; a business or bulk service needs an SMS provider contract.
- **GDPR**: the Gate operator is responsible for the phone numbers and texts it processes.
- The SMS leg can be lawfully intercepted and operators retain metadata; say so to users before they send.

## Sources

- [SMS Gateway for Android](https://github.com/capcom6/android-sms-gateway), [local server](https://docs.sms-gate.app/getting-started/local-server/), [webhooks](https://docs.sms-gate.app/features/webhooks/)
- [ModemManager `mmcli`](https://modemmanager.org/docs/modemmanager/), [Gammu SMSD](https://wammu.eu/docs/manual/smsd/)
- SIMCom A7670E: [Waveshare wiki](https://www.waveshare.com/wiki/A7670E_Cat-1/GNSS_HAT), LCSC listing (December 2026)
- 2G in Poland: [Spider's Web, May 2026](https://spidersweb.pl/2026/05/t-mobile-siec-2g-wylaczenie-termin-data.html)
- [Dz.U. 2023 poz. 1703](https://eli.gov.pl/eli/DU/2023/1703/ogl); SIM registration: [PAP](https://www.pap.pl/mediaroom/od-kiedy-karty-sim-nie-mozna-juz-kupic-anonimowo-co-mowia-przepisy)
