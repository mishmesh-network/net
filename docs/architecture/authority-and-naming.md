# Authority and naming

!!! note "Status"
    Concept draft (2026-12-08) for discussion with the founder; open questions at the end. It extends [RFC 0003 (MM root)](../rfcs/0003-mm-root.md) and the [core model](core-model.md).

Three things are easy to mix up and are kept apart here:

1. **Links**: who connects to whom by radio or cable (a Box may join a neighbour's Spot as a WiFi client).
2. **Authority**: who may configure what.
3. **Registration**: who may write names and addresses to the MM root ledger.

## Authority: one owner per device

Every device has exactly one **owner**: the key of the person who set it up. Nobody else can configure it.

| Who | Has authority over | Cannot |
|---|---|---|
| Owner (a person's key) | their own Boxes and Spots, their own names | anyone else's devices or names |
| Box (manager function) | only the Spots of its own owner | configure a Spot it joins as a guest |
| Box as a guest on another Spot | nothing; it only forwards traffic | change channel, passwords or settings |
| Registrar (a node allowed to register) | ledger entries within its quotas | other people's names, network rules |
| Validators (Anchors) | committing ledger writes that follow the rules | changing the rules |
| Council (multisig) | rules, disputes, reserved names, in public | configuring anyone's device |
| Client (phone) | nothing in the network; may own a personal name | – |

Several managers therefore never decide about one Box: a Box accepts commands only from its owner's key (as a Meshtastic node accepts admin messages only from the keys in its `admin_key` list). Shared matters between neighbouring nodes (mesh channel, which node bridges to another island) are settled by **algorithms** (batman-adv route and gateway selection, fixed channel rules), not by anyone's decision.

**Registrar** is a new permission of a node, independent of the functions it performs (client, ap, manager, bridge, gateway).

## One radio, several routers

- One WiFi radio can be associated with several access points at the same time **only if they are on the same channel**. Linux allows several managed (STA) virtual interfaces on one radio when the driver's interface combinations permit it, always with `#channels <= 1`: MediaTek MT7612U (up to 8), MT7615, MT7915 (up to 19 managed), Atheros ath9k, ath10k IPQ40xx (up to 16).
- A router on **another channel needs another radio** (a USB adapter) or a chip with multi-channel concurrency (MT7921/MT7922, some ath11k parts), which time-shares and costs throughput and latency.
- Intel iwlwifi, Realtek rtw89 and the Raspberry Pi's built-in brcmfmac: in practice one STA. A Raspberry Pi Box needs a USB radio for links.
- Wi-Fi 7 **Multi-Link Operation does not help**: a client device associates with one AP MLD (one router) over several bands, not with several routers.
- Between Boxes, **802.11s mesh** is the native answer: one radio talks to many peers on one channel.
- **batman-adv over a client link** to a stock router needs a tunnel: three-address mode does not carry other MAC addresses and stock firmware rarely offers four-address/WDS mode. The Box joins the Spot, gets an IP address and runs batman-adv inside WireGuard + VXLAN to the neighbour's Box (as Freifunk Gluon does).
- **Router limits**: stock home routers handle roughly 32 to 64 clients per band in practice, with throughput dropping near 30 active clients. Guest Boxes cost airtime even when idle. Proposed limit: 3 to 4 guest Boxes per Spot.

## Naming model

The founder's proposal: one name per manager plus one name per client registered by that manager.

| Stage | Nodes | People with a name | Flat names |
|---|---|---|---|
| One city | 50 | 500 | 550 |
| Region | 2,000 | 30,000 | 32,000 |
| Country | 10,000 | 200,000 | 210,000 |
| Several countries | 100,000 | 3,000,000 | 3,100,000 |

It is fair and grows linearly, but keys are free: a dishonest manager can invent thousands of "clients", and a fake operator can run a hundred virtual managers. Common words disappear from the flat namespace fast, and a business or family needs more than one name.

Proposed refinement:

- **Technical node name**, automatic, from the key: `n-7f3a.mm.internal`.
- **One flat personal name per person key** (`darek.mm.internal`) with **unlimited subdomains** managed by the owner (`shop.darek.mm.internal`).
- **Island names for everyone** (`bakery.krk.mm.internal`), managed by the island's Anchor, working offline.
- **Registrar quotas** (for example 10 new people a month per registrar), growing with the node's age and contribution points ([ADR 0003](../adr/0003-points-before-token.md)); Anchor vouching for a registrar's first enrolment.
- **Expiry** after one year without renewal, or after 90 days without the node for names that require one.

## Registration while islands are disconnected

| Situation | What works | Who assigns |
|---|---|---|
| Island without an Anchor | key-derived technical names, mDNS `.local`, local petnames on phones | nobody; derived from keys |
| Island with an Anchor that was never connected | island names under a provisional key-derived code (`i-9c2e.mm.internal`), provisional island CA | the island's Anchor |
| Island with a delegation, temporarily offline | island names, island CA, read-only copy of the whole registry | the island's Anchor |
| Global name requested offline | shown locally as *pending*, no certificate | the ledger, after reconnection |
| Islands join | the first committed claim wins; the other stays as an island name and its owner is notified | validators |

The key is the identity and a name is only an attribute; no one ever loses a name silently; provisional names and certificates are marked; conflicts follow a fixed rule.

## How other mesh systems do it

| System | Identity | Human name | Unique / verified | Registry | Who administers a node | Works when partitioned |
|---|---|---|---|---|---|---|
| Meshtastic | 32-bit node number + key (since 2.5) | long and short name, free text | no / no | none | up to 3 admin keys stored on the node, managed mode | yes |
| MeshCore | Ed25519 key (1-byte prefix in paths) | name in signed advert | no / signed, not unique | none | admin password (default `password`) | yes |
| Reticulum | 128-bit hash of app name + key | free display name | hash yes, name no | none (distributed naming planned) | list of allowed identities | yes |
| Yggdrasil, cjdns | IPv6 address from key | none | yes (cryptographic) | none | local | yes |
| Freifunk | MAC / VPN key | hostname | no | key registration, map | owner; community signs firmware | mostly |
| AREDN | callsign-based name | `CALL-NAME.local.mesh` | by licence convention | none | local password | yes |
| Guifi.net | web database record | name from database | yes (central) | website | owner, config from database | allocation no |
| dn42 | Git registry objects | maintainer, AS | yes | Git with review | – | registry no |
| **MMN (proposal)** | key in secure element | technical + personal + island names | yes, ledger + validators | MM root (Besu QBFT) | only the owner's key | yes, with island delegations |

Meshtastic, MeshCore and Reticulum have no unique names at all, which is exactly why they work offline. MMN wants unique names and offline operation, so it combines both: keys and island names locally, global names through the ledger.

## Internet domains in MMN

Anyone who holds an internet (ICANN) domain could register it inside MMN if they run a node and serve the content there.

1. The holder of `bakery-example.pl` publishes `_mmroot.bakery-example.pl TXT <owner key>`.
2. Several Anchors with internet access check the record **independently** (multi-perspective, like Let's Encrypt). With **DNSSEC** the proof is a signed chain from the DNS root that validators can check even offline, as ENS does for DNS name import.
3. The ledger records **`bakery-example.pl.mm.internal`** in a separate branch: a first label under `mm.internal` that equals an ICANN top-level domain is reserved for imported domains and never collides with MMN names or island codes.
4. **Node and mirror required.** MMN clients have no internet, so a redirect to the internet site does not work. The service must exist inside MMN: a static mirror refreshed when the node has internet, an offline version of a shop, or the full service on the node.
5. The name lapses when the internet domain lapses (checked yearly) or the node is gone for more than 90 days.
6. Optional **sunrise**: priority to the matching flat name (`bakery-example.mm.internal`), as ICANN gives trademark holders priority, so that nobody squats a known brand inside MMN.

This is a voluntary bridge, not a dependency: the network works without it.

### Other incentives to run nodes (no token, per ADR 0003)

| Incentive | For | How |
|---|---|---|
| Flat name and higher quotas | node operators | personal flat names for people with a node or a voucher; quotas grow with uptime |
| Contribution points | everyone | uptime, forwarded traffic, vouching, bridges; shown on the map |
| Visibility on the map | businesses, institutions | logo and link at the node, "Anchor of the city" badge |
| Free local services | businesses | certificate, name, mirror hosting, neighbourhood notice board |
| Resilience | schools, municipalities, fire brigades | communication during power or internet outages, drills |
| Anchor sponsorship | businesses | a business funds a rooftop Anchor and is credited |
| Hardware kits | newcomers | ready Box image, USB radio, guide; "set up a node with your neighbour" events |

## Open questions for the founder

1. One owner per device, guest Boxes without any authority: agreed?
2. Registrar as a separate node permission, independent of the manager function?
3. Does a person (client) hold their own key (app, browser, hardware key), or does the manager hold names for them?
4. One flat personal name plus unlimited subdomains, instead of one name per manager and one per client?
5. Two WiFi radios in every Box as standard (clients, links)?
6. Maximum guest Boxes per Spot: 3, 4 or more?
7. Who approves the first delegation of an island that was never connected?
8. Imported internet domains: sunrise priority to flat names, or only the `domain.tld.mm.internal` branch?
9. Must an imported domain be mirrored on the node, or is owning any node enough?
10. Who sits on the first council?
