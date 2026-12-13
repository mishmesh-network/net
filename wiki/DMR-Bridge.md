# DMR Bridge

Can a MishMesh user message a radio amateur by call sign (for example `SP6ABC`) on a DMR handheld such as the Baofeng DM-32UV?

- **Technically yes, without a radio at the gateway:** a Gate sends an APRS message through APRS-IS, and BrandMeister delivers it as DMR SMS to the recipient's repeater or hotspot. Own-RF options: MMDVM hotspot + HBlink3 data gateway, Direwolf analogue APRS, LoRa-APRS.
- **Legally only licensed operators may send**, under their own call sign and in plain text. Unlicensed MishMesh users can receive messages from amateurs, not send to them.
- **DM-32UV** (stock firmware 049): DMR SMS and GPS yes, analogue APRS no, no documented data port. Good recipient, not a gateway modem.
- **Status:** design and manual tests; no gateway code in MM OS yet.

Full guide with paths, architecture, Polish and EU/CEPT rules and a manual test: [Bridge to amateur radio over DMR](https://docs.mishmesh.network/guides/dmr-bridge/).

Tested it on air? Add your result to [[Field Tests]].

Po polsku: [[Most DMR|PL-Most-DMR]].
