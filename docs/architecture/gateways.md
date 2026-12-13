# Gateways

Gateways connect MishMesh to other systems. They are optional services on a **Gate** node. See the table in [`services/gateways/README.md`](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md).

## Legal reminders

- **Amateur bands**: no encryption, call sign identification, no commercial use. A gateway into amateur radio must be operated by a licensed amateur and must not carry paid traffic.
- **CB and PMR446**: power and antenna limits; automated relaying may be restricted. Check national rules.
- **SMS and internet uplinks**: operator terms and liability for public access apply.

Practical design for messages to DMR radios (BrandMeister, APRS, MMDVM hotspots) and the licence rules in Poland: [Bridge to amateur radio over DMR](../guides/dmr-bridge.md).

Messages to and from Meshtastic, MeshCore and SMS (cheapest hardware, step-by-step setup, address mapping, limits, legal notes): [Bridges](../guides/bridges.md) and [Building a message gateway](../guides/gateway-implementation.md).
