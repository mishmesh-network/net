# Gateways

Gateways connect MishMesh to other systems. They are optional services on a **Gate** node. See the table in [`services/gateways/README.md`](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md).

## Open to every open network

MishMesh is open to every communication protocol that is **open source** and **still developed**, on LoRa or any other medium. A gateway is a **block** ([core model, blocks](core-model.md#6-blocks)): a separate program in any language with a manifest in [`spec/blocks/`](https://github.com/mishmesh-network/net/tree/main/spec/blocks). It declares the capability it needs (`lora`, `serial-radio`, `cellular`, `ble`), the resources it claims and its message-plane link; the agent starts and supervises it. Adding a network never needs a change in the core, so anyone can write a bridge to another network.

The project documents, lists and ships gateway blocks only for networks that:

1. are open source (an OSI-approved licence, or an open protocol with at least one open implementation),
2. had a release or a commit in the last 12 months,
3. can be bridged legally (amateur radio only through licensed operators, without encryption).

Candidates beyond Meshtastic and MeshCore (Reticulum through microReticulum or Reticulum-rs, LoRa APRS, MeshCom, LoRaWAN, Bitchat, Briar, Delta Chat, Freifunk and others), with licences and the date of their last release: [open mesh and LoRa projects](../research/open-mesh-projects.md).

## Legal reminders

- **Amateur bands**: no encryption, call sign identification, no commercial use. A gateway into amateur radio must be operated by a licensed amateur and must not carry paid traffic.
- **CB and PMR446**: power and antenna limits; automated relaying may be restricted. Check national rules.
- **SMS and internet uplinks**: operator terms and liability for public access apply.

Practical design for messages to DMR radios (BrandMeister, APRS, MMDVM hotspots) and the licence rules in Poland: [Bridge to amateur radio over DMR](../guides/dmr-bridge.md).

Messages to and from Meshtastic, MeshCore and SMS (cheapest hardware, step-by-step setup, address mapping, limits, legal notes): [Bridges](../guides/bridges.md) and [Building a message gateway](../guides/gateway-implementation.md).
