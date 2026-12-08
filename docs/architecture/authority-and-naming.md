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

- **Technical code**, automatic, from the key: `9yka.mm.internal`, with owner names under it (`alice.9yka.mm.internal`); see [Technical codes, name prefixes and uniqueness](#technical-codes-name-prefixes-and-uniqueness).
- **One flat personal name per person key** (`darek.mm.internal`) with **unlimited subdomains** managed by the owner (`shop.darek.mm.internal`).
- **Island names for everyone** (`bakery.krk.mm.internal`), managed by the island's Anchor, working offline.
- **Registrar quotas** (for example 10 new people a month per registrar), growing with the node's age and contribution points ([ADR 0003](../adr/0003-points-before-token.md)); Anchor vouching for a registrar's first enrolment.
- **Expiry** after one year without renewal, or after 90 days without the node for names that require one.

## Registration while islands are disconnected

| Situation | What works | Who assigns |
|---|---|---|
| Island without an Anchor | key-derived technical codes with owner names under them (`alice.9yka.mm.internal`, also `alice.9yka.local` over mDNS), provisional until registered | nobody; derived from keys |
| Island with an Anchor that was never connected | island names under a provisional key-derived code (`krk.4wbe.mm.internal`, the Anchor's own code), provisional island CA | the island's Anchor |
| Island with a delegation, temporarily offline | island names, island CA, read-only copy of the whole registry | the island's Anchor |
| Global name requested offline | shown locally as *pending*, no certificate | the ledger, after reconnection |
| Islands join | the first committed claim wins; the other stays as an island name and its owner is notified | validators |

The key is the identity and a name is only an attribute; no one ever loses a name silently; provisional names and certificates are marked; conflicts follow a fixed rule.

## Technical codes, name prefixes and uniqueness

Added 2026-12-08 after the founder's follow-up questions. This section replaces the earlier `n-7f3a` and `i-9c2e` examples.

### How Discord does it

| Layer | Example | Unique? | Who checks |
|---|---|---|---|
| Technical ID (Snowflake) | `80351110224678912` | yes, globally | Discord's servers: 64 bits made of a millisecond timestamp, worker, process and sequence number |
| Username (since 2023, replaced `name#1234`) | `darek` | yes, globally | Discord's central database (lowercase, 2 to 32 characters) |
| Display name and per-server nickname | `Darek (Wroclaw)` | no | nobody; free text shown next to the username |

Discord has one central registry, so uniqueness is trivial there. MMN has no central server and islands can be cut off for months, so we cannot copy the username layer as it is. We copy the idea of three layers instead:

| Discord | MMN |
|---|---|
| Snowflake | the node's or person's public key (always unique, no registry needed) |
| short readable form of the ID | **technical code** derived from the key, for example `9yka` |
| username | names **under** the technical code, chosen by the owner: `alice.9yka` (no registry needed); optional flat names in the ledger later |
| display name / nickname | free label in the app and panel, not unique, not used for addressing |

### Why not `.local` first and `.mm.internal` after connecting

- `.local` belongs to multicast DNS (RFC 6762). It works only on one LAN segment, it is not unique across islands, and no CA can issue a trusted certificate for it.
- Changing a name when an island connects breaks bookmarks, links, QR codes and certificates. Users would see a different address on Tuesday than on Monday.
- So names are **final from the start**, in the form `alice.9yka.mm.internal`. The Box answers for its own subtree `9yka.mm.internal` in its Unbound resolver, with or without the rest of the network.
- `9yka.local` and `alice.9yka.local` are still published over mDNS on the LAN as convenience aliases, at the same time, not instead.

### Owner prefixes: `alice.9yka`

The founder's proposal fits the model directly: every node and every person with a key gets a technical code, and anyone can put their own name in front of it.

- Recommended form: `alice.9yka.mm.internal` (a dot), not `alice9yka`. With a dot the owner of `9yka` controls the whole subtree, DNS delegation and certificate name constraints work per label, and the code can always be read back. In `alice9yka` the boundary is ambiguous (`alice9yka` could be `alice` + `9yka` or `alice9` + `yka`).
- The owner of the key behind `9yka` decides about names under it. Nothing needs the ledger, it works offline, and two islands cannot produce the same `alice.9yka` unless they already share the code `9yka` (see below).
- DNS is case-insensitive: `WhiteBarber.9yka` is stored as `whitebarber.9yka`; the app and the panel keep the original case for display.
- The name field appears **first** in the Box setup wizard and in the captive portal of a guest network, with a live preview (`whitebarber.9yka.mm.internal`) and a check against names already under that code.
- Certificates: when the node is online at least once, it receives a short-lived certificate for `*.9yka.mm.internal` from the island or global issuing CA (ACME). A node that was never online serves its names over HTTP or with a self-signed certificate pinned by key in the MMN app, and gets a real certificate the first time it reaches an Anchor.
- The upper layers stay optional: island names (`bakery.krk.mm.internal`, managed by the island's Anchor) and flat names (`darek.mm.internal`, in the ledger with quotas) from the naming model above.

### Why the earlier example had a hyphen (`n-7f3a`)

The prefix `n-` marked a technical name so it could never clash with a human name, and the hyphen separated the prefix from four hexadecimal characters. The founder's format, one digit followed by three letters (`9yka`), does the same job with a simpler rule: **human labels may not start with a digit**, so a technical code and a human name can never look alike. Confusable characters are left out of codes (`0/o`, `1/l/i`).

### How many codes and how likely a clash

A code is derived from a hash of the public key, so clashes are random. The table uses the birthday formula.

| Format | Codes | 50 % chance of a clash at | 50 nodes | 500 nodes | 2,000 nodes | 10,000 nodes | 100,000 nodes |
|---|---|---|---|---|---|---|---|
| digit + 3 letters (`9yka`) | 175,760 | ~494 nodes | 0.7 % | 51 % | >99.9 %, ~11 pairs | ~284 pairs | ~28,000 pairs |
| digit + 4 letters (`9ykam`) | 4,569,760 | ~2,500 nodes | 0.03 % | 2.7 % | 35 % | ~11 pairs | ~1,100 pairs |
| digit + 5 letters | 118,813,760 | ~12,800 nodes | 0 % | 0.1 % | 1.7 % | 34 % | ~42 pairs |
| 8 base32 characters | 1.1 × 10¹² | ~1.2 million nodes | 0 % | 0 % | 0 % | 0 % | 0.45 % |

Two separate regions with 500 nodes each share at least one `digit + 3 letters` code with 76 % probability; with `digit + 4 letters` it is 5 %. Two villages of 50 nodes each: 1.4 % and 0.05 %. Short codes also make squatting cheap: a laptop can generate keys until it gets a chosen code such as `1abc` in seconds.

### How clashes are resolved

1. **The key is the identity, the code is an alias.** Every node also has a long form that is always valid and practically never clashes: 8 base32 characters of the same hash (`9ykam4qz.mm.internal`). Short codes are extended from the same hash, so the long form begins with the short one.
2. **Inside an island**, a new node checks its code against the island's neighbour list before it shows the setup wizard. If it is taken, it takes one more character of its own hash (`9yka` becomes `9ykam`). No one is renamed.
3. **When islands join**, the ledger records codes on a first-committed basis. The node that registered `9yka` first keeps it. The other one moves to its next extension (`9ykat`); it can compute that itself, nobody chooses for it.
4. **The losing node's names do not disappear.** `alice.9ykat` and the long form `alice.9ykat4pq.mm.internal` work at once; in its own island the old `alice.9yka` keeps resolving for a 90-day grace period, the owner and the people under it get a notice, and the Box re-issues certificates for the new code.
5. **Provisional codes are marked** until they are registered, in the panel and in the app, so nobody prints a provisional code on a shop sign without knowing.
6. Codes on islands that were never connected are therefore always provisional; registered codes are permanent while the node keeps renewing them.

The founder's `digit + 3 letters` works with this rule, but at ten thousand nodes about 280 nodes would be moved to a longer code at merge. `digit + 4 letters` reduces that to about 11 and stays short enough to say out loud. This choice is open question 11.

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

### Names and addresses on LoRa and in key-derived systems

Added 2026-12-08. LoRa itself (the radio modulation) has no addresses at all: a frame is just bytes on a channel, and every protocol on top brings its own identifiers. Airtime is very expensive (a few hundred bytes per frame, often seconds per frame), so LoRa protocols put **short** identifiers in each packet and keep long keys and human names in occasional announcements.

| Protocol | What is in every packet | Long identity | Human name | Example (illustrative) |
|---|---|---|---|---|
| LoRaWAN (star, not mesh) | DevAddr, 32 bits, assigned by the network server at join | DevEUI, 64 bits, set by the manufacturer | none in the protocol; names live in the operator's console | DevAddr `260B1A2C`, DevEUI `70B3D57ED005A1B2` |
| APRS (ham radio, AX.25) | callsign + SSID | the licence | the callsign is the name | `SP6ABC-9` (mobile), `SP6ABC-10` (internet gateway) |
| Meshtastic | 4-byte node number for sender and destination, `!ffffffff` = broadcast | node number from the radio's MAC (random if taken) + Curve25519 key since 2.5 | long name (up to ~39 bytes) and short name (up to 4 characters), both free | `!a1b2c3d4`, default long name `Meshtastic c3d4`, short name `c3d4`; user sets e.g. `Darek Wro` / `DRK` |
| MeshCore | 1-byte prefix of the public key per hop (1 to 3 bytes in newer path encoding) | Ed25519 public key, 32 bytes | name in a signed advert, up to 32 bytes | key `a3f29c…` (64 hex), path `a3 → 7e → 15`, name `Darek Repeater` |
| Reticulum | 16-byte destination hash | 16-byte identity hash of the key; destination = hash of identity + app name + aspects | display name in the announce (Sideband, NomadNet) | `<4faf1b2e0a077e6a9d92fa051f256038>` for `lxmf.delivery`, display name `Darek` |
| AREDN (Wi-Fi, ham) | IPv4 10.x derived from the MAC | MAC | node name with callsign, required by licence | `SP6ABC-ROOF.local.mesh` |

Projects that **derive names from keys and need no connection or registry**:

| Project | Form of the name | Length | Example (illustrative) | How people cope with the length |
|---|---|---|---|---|
| Yggdrasil | IPv6 from the Ed25519 key (`200::/7`, `/64` per node in `300::/8`) | 39 characters | `200:6f2a:91c4:7d1e:22b0:93a4:5c61:e8f0` | DNS or Meshname on top |
| cjdns (Hyperboria) | IPv6 `fc00::/8` from a double SHA-512 of the key; key as `….k` | 39 characters | `fc4b:7d1e:22b0:93a4:5c61:e8f0:aa12:3c09` | DNS on top |
| Meshname | base32 of a Yggdrasil/cjdns address + `.meshname` | 26 + suffix | `aiag6rg2ugb5s7qhbqycqrscuu.meshname` | each node runs its own authoritative DNS for its subdomains, like `alice.9yka` in MMN |
| Tor onion services v3 | base32 of the Ed25519 key + checksum + version | 56 + `.onion` | `duckduckgogg42xjoc72x3sjasowoarfbgcmvfimaftt6twagswzczad.onion` (real) | bookmarks; vanity prefixes ground with tools such as mkp224o |
| I2P | base32 of a hash of the destination | 52 + `.b32.i2p` | 52 base32 characters + `.b32.i2p` | local address books, optional registrars for short `.i2p` names |
| Lokinet | z-base32 of the key | 52 + `.loki` | 52 characters + `.loki` | ONS names bought on the Oxen/Session chain |
| GNU Name System (RFC 9498) | zone key as zTLD, names delegated per zone | about 52 + labels | `www.<zone key>` or `www.bob.<your zone>` | **petnames**: each user gives local short names to keys |
| Secure Scuttlebutt | `@` + base64 Ed25519 key + `.ed25519` | 53 | `@Qm3x…(44 base64 characters)….ed25519` | self-chosen names, shown as unverified |
| Nostr | `npub1` + bech32 of the key | 63 | `npub1…` (63 characters) | NIP-05: `alice@example.com` checked against a web domain |
| Briar | no visible identifier | – | – | contacts are added face to face or by link, names are local |

The pattern is the same everywhere and has a name, **Zooko's triangle**: a name can be at most two of *secure*, *decentralised* and *human-friendly*. Key-derived names are secure and decentralised but long; free display names are friendly and decentralised but not secure; registries are secure and friendly but need someone to agree. MMN uses all three corners on purpose: the key and its code (`9yka`) are secure and decentralised, owner names under the code (`alice.9yka`) stay secure because only the key owner can create them, and flat or island names (`darek`, `bakery.krk`) are friendly and secured by the ledger or the island's Anchor. The short code also follows the LoRa lesson: short and convenient for people, with the full key always behind it.

On a LoRa link MMN does not invent its own addressing: a bridge uses the native identifiers of each protocol (Meshtastic node number, MeshCore key prefix, Reticulum hash) and maps them to MMN keys and names in the Box.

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
11. Technical code format: digit + 3 letters (`9yka`), digit + 4 letters (`9ykam`) or longer, always with automatic extension on a clash?
