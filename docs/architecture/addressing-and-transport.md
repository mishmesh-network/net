# Addressing and transport

!!! note "Status"
    Proposal from the Reticulum deep analysis (2026-11-28), see [ADR 0004](../adr/0004-ip-core-reticulum-resilience-layer.md). Final details go into RFC 0001.

## Principles

1. **No app changes.** A phone joining `MM-xxxx` gets ordinary IPv4 (DHCP) and IPv6 (SLAAC). TCP and UDP work as usual.
2. **No central address plan.** Addresses derive from the Box's public key, so they are the same in every island and across every bridge.
3. **One identity, many addresses.** The node master key (in an ATECC608 or TPM) signs the Yggdrasil key and the optional Reticulum identity.

![Addressing](../assets/diagrams/addressing.svg)

## Addresses

| What | Range | Notes |
|---|---|---|
| Box (node) address | Yggdrasil `200::/8` | derived from the Box's Yggdrasil public key |
| Client subnet | Yggdrasil `300::/8`, one `/64` per Box | phones get global MishMesh IPv6 by SLAAC |
| Client IPv4 | `10.x.y.0/24` or `100.64.0.0/10` per Box | **local only**, NAT44 towards MishMesh services |
| Names | `*.mm.internal` served by DNS on the Box (see [RFC 0003, MM root](../rfcs/README.md)) | local and global services; user names signed with their key; distributed directory later |
| Registry | mishmesh.network | stores only public keys and an approximate location (300 to 500 m hexagon); local copies on Anchors |

## How a TCP/UDP packet flows

![Packet flow](../assets/diagrams/packet-flow.svg)

1. Phone → stock router (AP only, bridged) → Box: Ethernet, plain IP.
2. Box → island: IPv6 over `bat0` (batman-adv over 802.11s on a dedicated 5 GHz channel).
3. Island → other islands: Yggdrasil over WireGuard tunnels (internet) or 5 GHz point-to-point links; spanning tree plus key-based source routing, no server needs to know the whole network.
4. IPv4 from the phone is translated by the Box (NAT44 / proxy) to the IPv6 service.

## MTU, QoS, multicast

- batman-adv adds 32 bytes: mesh interface MTU **1532**, MSS clamping on the Box; Yggdrasil and WireGuard tunnels are MSS-adjusted too.
- Priority queues with CAKE / fq_codel: **voice > messages > pages > files**. Voice (SIP/WebRTC, LXST) works well up to about 4 to 5 radio hops.
- Multicast and broadcast stay in the Box cell; only what is needed crosses the mesh (mDNS proxy).

## Roaming and internet exit

- Phase 1: moving to another Box changes the IP address (apps reconnect; LXMF messages arrive anyway). Phase 2: seamless roaming inside an island (shared client L2, as in Freifunk).
- **No internet exit in phase 1.** MishMesh carries only intra-MishMesh traffic; any exit later only via formal operators.

## When there is no IP link

An island connected only by LoRa or packet radio cannot carry IP. Messages and small files still pass through the optional **Reticulum** layer (LXMF store-and-forward over RNode), with delay. See [Reticulum in MishMesh](reticulum.md).

## Protocol versioning

The MishMesh control protocol (agent-to-agent, registry) has its own version (`mm-proto/1`), independent of software releases.
