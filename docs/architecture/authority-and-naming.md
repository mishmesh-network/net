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

Discord has one central registry, so uniqueness is trivial there. MishMesh has no central server and islands can be cut off for months, so we cannot copy the username layer as it is. We copy the idea of three layers instead:

| Discord | MishMesh |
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
- Certificates: when the node is online at least once, it receives a short-lived certificate for `*.9yka.mm.internal` from the island or global issuing CA (ACME). A node that was never online serves its names over HTTP or with a self-signed certificate pinned by key in the MishMesh app, and gets a real certificate the first time it reaches an Anchor.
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
| **MishMesh (proposal)** | key in secure element | technical + personal + island names | yes, ledger + validators | MM root (Besu QBFT) | only the owner's key | yes, with island delegations |

Meshtastic, MeshCore and Reticulum have no unique names at all, which is exactly why they work offline. MishMesh wants unique names and offline operation, so it combines both: keys and island names locally, global names through the ledger.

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
| Meshname | base32 of a Yggdrasil/cjdns address + `.meshname` | 26 + suffix | `aiag6rg2ugb5s7qhbqycqrscuu.meshname` | each node runs its own authoritative DNS for its subdomains, like `alice.9yka` in MishMesh |
| Tor onion services v3 | base32 of the Ed25519 key + checksum + version | 56 + `.onion` | `duckduckgogg42xjoc72x3sjasowoarfbgcmvfimaftt6twagswzczad.onion` (real) | bookmarks; vanity prefixes ground with tools such as mkp224o |
| I2P | base32 of a hash of the destination | 52 + `.b32.i2p` | 52 base32 characters + `.b32.i2p` | local address books, optional registrars for short `.i2p` names |
| Lokinet | z-base32 of the key | 52 + `.loki` | 52 characters + `.loki` | ONS names bought on the Oxen/Session chain |
| GNU Name System (RFC 9498) | zone key as zTLD, names delegated per zone | about 52 + labels | `www.<zone key>` or `www.bob.<your zone>` | **petnames**: each user gives local short names to keys |
| Secure Scuttlebutt | `@` + base64 Ed25519 key + `.ed25519` | 53 | `@Qm3x…(44 base64 characters)….ed25519` | self-chosen names, shown as unverified |
| Nostr | `npub1` + bech32 of the key | 63 | `npub1…` (63 characters) | NIP-05: `alice@example.com` checked against a web domain |
| Briar | no visible identifier | – | – | contacts are added face to face or by link, names are local |

The pattern is the same everywhere and has a name, **Zooko's triangle**: a name can be at most two of *secure*, *decentralised* and *human-friendly*. Key-derived names are secure and decentralised but long; free display names are friendly and decentralised but not secure; registries are secure and friendly but need someone to agree. MishMesh uses all three corners on purpose: the key and its code (`9yka`) are secure and decentralised, owner names under the code (`alice.9yka`) stay secure because only the key owner can create them, and flat or island names (`darek`, `bakery.krk`) are friendly and secured by the ledger or the island's Anchor. The short code also follows the LoRa lesson: short and convenient for people, with the full key always behind it.

On a LoRa link MishMesh does not invent its own addressing: a bridge uses the native identifiers of each protocol (Meshtastic node number, MeshCore key prefix, Reticulum hash) and maps them to MishMesh keys and names in the Box.

## Internet domains in MishMesh

Anyone who holds an internet (ICANN) domain could register it inside MishMesh if they run a node and serve the content there.

1. The holder of `bakery-example.pl` publishes `_mmroot.bakery-example.pl TXT <owner key>`.
2. Several Anchors with internet access check the record **independently** (multi-perspective, like Let's Encrypt). With **DNSSEC** the proof is a signed chain from the DNS root that validators can check even offline, as ENS does for DNS name import.
3. The ledger records **`bakery-example.pl.mm.internal`** in a separate branch: a first label under `mm.internal` that equals an ICANN top-level domain is reserved for imported domains and never collides with MishMesh names or island codes.
4. **Node and mirror required.** MishMesh clients have no internet, so a redirect to the internet site does not work. The service must exist inside MishMesh: a static mirror refreshed when the node has internet, an offline version of a shop, or the full service on the node.
5. The name lapses when the internet domain lapses (checked yearly) or the node is gone for more than 90 days.
6. Optional **sunrise**: priority to the matching flat name (`bakery-example.mm.internal`), as ICANN gives trademark holders priority, so that nobody squats a known brand inside MishMesh.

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

## Founder's follow-up, 2026-12-09

Answers and analysis for the founder's message of 2026-12-09. Decisions taken there: personal data is never checked; valuable flat names are earned by running and keeping nodes, islands and managers; names expire when the **node** stops forwarding traffic, not when the owner forgets to click "renew"; nodes and names can be transferred; a Box does not need two radios; Internet (ICANN) domain owners get priority after a DNS proof checked from several places.

### Drop `mm` and use bare `*.internal`?

Proposal under discussion: `alice.009yka.internal`, `darek.internal`, `example.com.internal` instead of the same names under `mm.internal`.

| | `*.mm.internal` (current) | bare `*.internal` |
|---|---|---|
| Typing | 3 characters longer | shorter |
| Other private networks | they use `corp.internal`, `home.internal` etc.; MishMesh owns only the `mm` branch | MishMesh claims the **whole** `.internal`, which ICANN reserved for every private network |
| Real clashes today | none known | Google Cloud VMs resolve `metadata.google.internal` and `<vm>.<zone>.c.<project>.internal`; AWS uses `ec2.internal` and `<region>.compute.internal`. `google.internal` and `ec2.internal` registered in MishMesh would break or hijack those for anyone who uses both |
| Laptop with a company VPN | only `mm.internal` goes to the Box | every `.internal` name must go to the Box, which breaks company names, or to the company, which breaks MishMesh |
| MM Root CA name constraint | `.mm.internal`: a stolen MishMesh key cannot touch anyone else's `.internal` names | `.internal`: our CA could issue certificates for every company's internal names, so no administrator would allow it on a work laptop |
| Imported ICANN domains | `example.com.mm.internal`, `example.mm.mm.internal` (Myanmar's `.mm` is just another TLD label in the branch) | `example.com.internal`; every TLD string (`com`, `pl`, `mm`...) must be reserved as a first label |

**Opinion:** the idea is coherent (technical code + unlimited prefixes + optional unique name) and it does solve the family and company problem, but that part works equally well under `mm.internal`. Dropping the `mm` label gains three characters and costs safety: it collides with large real users of `.internal` and turns our root CA into one nobody should install. Recommendation: keep one MishMesh label under `.internal` (`mm`, or another short label if the brand changes), and keep everything else from the proposal. Myanmar's `.mm` never conflicts, because `.internal` is never delegated in the public DNS and imported Myanmar domains simply become `<name>.mm.mm.internal`.

**Who "owns" a name under `.internal`?** Nobody. ICANN only promised never to put `.internal` in the public DNS; there is no registry, no registration and no priority. Google using `google.internal` and AWS using `ec2.internal` gives them no right to those names, and anyone may use `ec2.internal` in their own network. In the same way, MishMesh declaring `mm.internal` its own gives no legal right: AWS could use `mm.internal` inside its networks and would not need to ask. There are no legal restrictions on a device that is connected to two such networks. (Trademark law is a separate matter: a label such as `ec2` or `google` used to offer services can infringe a mark whatever the domain, see the section on brands.)

The only real consequence is technical: a device sends each name to one resolver, so whichever network answers wins. That is why the label choice is about the **probability** of meeting someone else's name, not about rights:

| Label | Example | Legal position | Chance that another network uses the same label |
|---|---|---|---|
| none (bare `.internal`) | `alice.internal` | free to use | certain: every company's names live there, and large clouds use `google.internal`, `ec2.internal`, `compute.internal` |
| `mesh` | `alice.mesh.internal` | free to use, nobody can forbid it, nobody can be forbidden either | moderate: "mesh" is a common word in IT (service mesh, home mesh Wi-Fi, other mesh projects) |
| `mm` | `alice.mm.internal` | the same | low: short and without an obvious meaning |
| distinctive brand word | `alice.meshternal.internal`, `alice.mishmesh.internal` | the same, and the brand can be protected as a trademark | very low |

### Technical codes: `009yka` and word codes

| Format | Codes | 50 % chance of one clash at | Expected clashes at 10,000 / 100,000 nodes |
|---|---|---|---|
| digit + 3 letters (`9yka`) | 175,760 | ~490 nodes | 284 / 28,000 pairs |
| 3 digits + 3 letters (`009yka`) | 17,576,000 | ~4,900 nodes | 3 / 284 pairs |
| adjective + noun + 3 digits, 1,024-word lists (`bluepanda009`) | ~1.05 × 10⁹ | ~38,000 nodes | 0.05 / 5 pairs |
| the same with 2,048-word lists | ~4.2 × 10⁹ | ~76,000 nodes | 0.01 / 1 pair |

All of these are computed from a hash of the key, so they **work fully offline**: every node can compute its own code and anyone else's from the key alone. Word codes are easier to say and remember (like Docker container names or what3words), but they need a fixed word list for all time, chosen in one language (English), with offensive and confusable combinations removed, and they are longer to type. DNS is case-insensitive, so `BluePanda009` is stored as `bluepanda009`; the case is kept only for display. The clash rule stays the same for every format: first committed keeps the code, the other extends it from its own hash.

### Two kinds of names from the first minute

| Situation at first registration | What the user gets | Later |
|---|---|---|
| Connected to a node that has the registry (directly or through its island) | technical code **and**, if they qualify, a unique own name in the MM registry (`darek.mm.internal`) | – |
| Offline (island never connected, or island without a registry copy) | technical code only, marked *provisional*, with a message: "connect to an island with the registry to claim your own name" | after joining, the user can claim a unique own name; the technical code and everything under it keep working |

This is the same model as the documents describe, with clearer wording. Unique own names are scarce and valuable, so they are earned (see below), while technical codes and unlimited prefixes are free for everyone.

### Well-known brands as names (`google`, `amazon`, `mercedes`, `hugoboss`)

**Law (not legal advice; a trademark attorney should review the policy before launch):**

- `.internal` is outside ICANN's dispute rules (UDRP), so no ICANN procedure applies. Normal law still applies inside a private network.
- Trademark law (EU Regulation 2017/1001 art. 9, Polish Industrial Property Law art. 296) forbids using a sign identical or similar to a mark **in the course of trade**. A shop called `mercedes` selling car parts in MishMesh is infringement; a private hobby page probably is not, but a famous mark also protects against free-riding and harm to reputation.
- Using a brand name to look like the brand (phishing, fake shops) is fraud and unfair competition (Polish Act on Combating Unfair Competition art. 5 and 10) regardless of the domain.
- MishMesh as the registry operator is an intermediary: it is not liable for a user's name until it is notified, but it must then act (EU Digital Services Act notice-and-action). We need a notice address and a takedown and dispute procedure.
- Technically, `google` and `amazon` clash with real `.internal` names (see above).

**Proposal:** reserve brand and other sensitive names from the start, then release them only with proof.

1. **Blocked forever:** all ICANN TLD strings, the names of the infrastructure (`mm`, `www`, `ns`, `root`...), and the labels of large cloud internal DNS (`google`, `ec2`, `compute`...).
2. **Reserved for proven owners:** the second-level label of well-known domains (for example the top 100,000 of a public ranking such as Tranco) and marks from a public trademark database. Released only to someone who proves control of the ICANN domain by DNS (`google` for the owner of `google.com`), checked from several places.
3. **Everything else:** first come, first served, with a written dispute procedure (complaint, evidence, decision by the council, appeal) modelled on UDRP.

### Device identity, reputation and vouching

The founder's rule: we prove that the **device** is real, unique, sends a real radio signal and is active, not who the human is. No single technique proves all four, so they are combined into a score.

| Property | Technique | Limits |
|---|---|---|
| Real hardware | hardware-backed key with a manufacturer certificate: TPM 2.0 endorsement key (most laptops since about 2016), Android Key Attestation, a secure element (ATECC608 or a TPM add-on, about EUR 10 for a Raspberry Pi) | old devices without a chip get a lower score, not a refusal; Android attestation roots at Google |
| Unique | one registration per hardware key (only a hash of it goes on the ledger) | a person with ten real devices has ten nodes, which is fine: they are real |
| Real signal at a place | neighbours witness it over the air: signed "I heard node X at strength Y" receipts, optionally Wi-Fi round-trip time (802.11mc FTM) to bound the distance | Helium's proof-of-coverage showed that witnesses can collude; require several independent witnesses and penalise vouchers |
| Active | neighbours sign how much traffic they exchanged with the node; the island Anchor aggregates receipts and writes one hash a day to the ledger | needs neighbours; a lonely node gets a provisional status |

**Vouching** (the founder's idea of references): an established node or person signs a record "I vouch for node K". Rules that keep it honest:

- The voucher must have a direct radio link with the new node at the time of vouching (physical presence, no remote mass vouching).
- Each voucher has a monthly vouching limit that grows with its own age and score.
- If a vouched node turns out to be fake, the voucher loses score too, so vouching carries risk.
- At the start the founder and the first council are the roots of trust; their extra weight decays as the network grows, so the project does not depend on one person.

GitHub or Google accounts are not used as proof, as the founder said: they are cheap to create.

**What an Anchor's vouch looks like technically:** a signed record submitted to the ledger: new node's public key, the hash of its hardware key and attestation, voucher's key, evidence (direct link type, signal strength, hours observed), time, and the voucher's signature. The ledger contract checks the voucher's limit and score before it accepts the record.

### Liveness-based expiry and transfers

- A name stays alive while the node it is bound to forwards traffic, proven by neighbours' receipts (above). The owner does not need to log in.
- No liveness for 30 days: the name is **frozen** (it resolves to a "node offline" page, nobody else can take it). After a further 150 days it is **released**. The numbers are proposals.
- **Transfer:** the current owner signs a transfer to a new owner key; the ledger records it. For a device the hardware key stays the same and only the owner binding changes.
- **Lost owner key:** recovery by guardians chosen in advance (for example 2 of 3 trusted people) or by physical possession of the device plus a 30-day public waiting period during which the old key can object.

### What happens when a Spot's owner Box disappears

The Spot is an ordinary router, so it keeps working. Guest Boxes keep their links and tunnels to each other, and phones keep using the Wi-Fi. What stops is any change of the Spot's settings. After 30 days without the owner Box, ownership can be claimed by whoever proves physical control of the router (its admin password or a reset followed by setup) and has a local vouch. The previous owner can also transfer the Spot in advance.

### Minimal setup: computer + any router

Agreed. A **Spot** is "any unused router + any device running MMbox" (any spare laptop, Raspberry Pi, Linux box, Android phone) connected by cable or Wi-Fi, or "computer with its own Wi-Fi card". One radio is enough. A second link is only needed for the **manager / bridge** function (a second card, a card with several interfaces on one channel, a cable, or a tunnel over an existing Internet link). Android limits: without root it cannot load batman-adv, so on Android MMbox runs Yggdrasil as a VPN service and joins as a lighter node.

### What "delegation" means

A delegation is a ledger record that says: "Anchor key K is authoritative for island `krk`: it may register island names under `krk.mm.internal`, run the island CA limited to `.krk.mm.internal` and the island's address block, and accept registrations while offline, within quotas Q, until date D." It is the island-level version of the founder's identity rules: an island earns a delegation by proving real, active, vouched devices. Who approves the first one is open question 7.

### Other names for "Anchor"

"Anchor" was chosen because it is the fixed point that ties an island to the global trust: it keeps the registry copy, signs, and holds the island steady when links come and go. Alternatives:

| Name | Pro | Con |
|---|---|---|
| Anchor (current) | clear metaphor, short, works in many languages | sounds static |
| Keeper | says it keeps the registry and keys | less clear in Polish |
| Notary | says it attests and signs | sounds bureaucratic |
| Lighthouse | visible, guides others | long; radio "beacon" is a different thing |
| Steward | care, responsibility | uncommon word |
| Pillar | stability | neutral, little meaning |

Recommendation: keep **Anchor** unless the brand work suggests otherwise.

### Status of the open questions (2026-12-09)

| # | Question | Status |
|---|---|---|
| 1 | One owner per device | answered: yes, with ownership transfer |
| 2 | Registration as a separate permission | **decided 2026-12-11: yes** |
| 3 | Own key for a client | **decided 2026-12-11: yes** |
| 4 | One flat name per person + subdomains | **decided 2026-12-11: 1 own name, more earned automatically up to 5** |
| 5 | Two Wi-Fi cards as standard | answered: no; second link only for manager or bridge |
| 6 | Maximum guest Boxes per Spot | **decided 2026-12-11: 3** |
| 7 | Who approves the first delegation of an island | **decided 2026-12-11: the nearest Anchor** |
| 8 | Priority for ICANN domain owners | answered: yes, after DNS proof from several places |
| 9 | Mirror required for imported domains | **decided 2026-12-11: not required** |
| 10 | First council | **decided 2026-12-11: automation-first design below; names of the 4 Anchor operators still open** |
| 11 | Technical code format | **decided 2026-12-11: `009yka`; words only for reading aloud** |
| 12 | `mm.internal` or another ending | **decided 2026-12-10: `*.mm.internal`** |

## Founder's follow-up, 2026-12-10: our own top-level name and fake Spots

### Is a second network really likely?

The founder's scenario: MishMesh is used when there is no Internet, or when someone does not want to send data over the Internet, so most devices are on one network at a time. That is a fair point and it lowers the collision risk described above. Two cases remain:

- **Phones keep mobile data on.** When a Wi-Fi network has no Internet, Android and iOS mark it "no Internet" and send most traffic, including DNS, over mobile data. MishMesh names then go to the mobile operator's resolver and fail, whatever top-level name we choose. The fix is the same for every option: the MishMesh app runs as a local VPN or sets a per-network resolver so MishMesh names always go to the Box.
- **Work laptops** keep a company VPN or a company resolver. This is where a shared suffix such as `.internal` collides.

### How many networks use `.internal`?

There is no public count. ICANN chose `.internal` in 2024 because it was already one of the most common private suffixes seen leaking to the root servers, and it now recommends it to every organisation, so its use grows. Every Google Cloud VM resolves names under `.internal`, and AWS uses `ec2.internal` and `compute.internal` in every private network (VPC), so the cloud alone accounts for millions of machines.

### Limiting what our CA can sign

The MM Root CA carries a name constraint, and browsers refuse any certificate outside it, even if our key is stolen. The constraint can only be as narrow as our namespace:

| Our namespace | Constraint | What a stolen or misused MishMesh CA key could sign |
|---|---|---|
| `*.mm.internal` | permitted `.mm.internal` | only MishMesh names |
| bare `*.internal` | permitted `.internal`, excluded known labels (`google.internal`, `ec2.internal`, `compute.internal`, `corp.internal`...) | every other company's internal names; an exclusion list can never be complete |
| own top-level name such as `*.mishmesh` | permitted `.mishmesh` | only MishMesh names |

Further protections for any option: the root key stays offline in an HSM with multi-person ceremonies, every certificate goes to a public transparency log (anyone can see a certificate for a name that is not in the registry), and the root is installed by the MishMesh app with a clear warning.

### Own top-level name (`*.mesh`, `*.mishmesh`) compared

Tor's `.onion` is the model the founder has in mind. `.onion` was reserved through the IETF (RFC 7686) as a special-use name, so it can never be sold. Any other made-up top-level name has no such protection: ICANN can sell it in a future round. For names that are not DNS at all, the IETF reserved `.alt` in 2023 (RFC 9476), for example `alice.mesh.alt`.

| Option | Example own name | Example technical name | Can ICANN sell it? | Collision with other private networks | Our CA can be limited to it | Typing in a browser |
|---|---|---|---|---|---|---|
| `*.mm.internal` (current) | `alice.mm.internal` | `alice.009yka.mm.internal` | no, `.internal` is reserved forever | low | yes | long |
| bare `*.internal` | `alice.internal` | `alice.009yka.internal` | no | high (companies, Google Cloud, AWS) | only partly | medium |
| `*.mesh` | `alice.mesh` | `alice.009yka.mesh` | **yes**: `.mesh` has applications in the 2026 round; once delegated, `alice.mesh` outside MishMesh belongs to the buyer, public CAs can issue for it, and users can be sent to the real `.mesh` by mistake | medium (home "mesh" Wi-Fi, NYC Mesh) | yes | short; may need `alice.mesh/` because browsers treat unknown endings as a search |
| `*.mishmesh` or `*.meshternal` | `alice.mishmesh` | `alice.009yka.mishmesh` | in theory yes, in practice unlikely (someone would have to pay about USD 227,000 for our brand, and a trademark helps object) | very low | yes | short; same browser caveat |
| `*.meshtor` | `alice.meshtor` | `alice.009yka.meshtor` | as above | very low | yes | short; "tor" suggests the Tor Project and could cause a trademark complaint |
| `*.mesh.alt` | `alice.mesh.alt` | `alice.009yka.mesh.alt` | no, reserved by RFC 9476 | low | yes | medium; `.alt` is meant for non-DNS systems, and we do serve DNS, so this stretches its purpose |
| `*.mm` | – | – | already Myanmar's country domain | – | – | ruled out |

**Can `.internal` be our top-level name inside MishMesh?** Yes: inside the network the Box answers for whatever we choose, and nobody can forbid it. The question is only which option causes the fewest surprises.

**Recommendation:** two options are defensible. `*.mm.internal` (or `*.mishmesh.internal`) is the safest because ICANN guarantees `.internal` will never be sold. `*.mishmesh` is shorter and feels like Tor's `.onion`, with a small risk that is reduced further by registering MISHMESH as a trademark. Avoid `*.mesh` (it is likely to be sold), bare `*.internal` (collides with companies and clouds and our CA cannot be properly limited) and `*.meshtor` (Tor trademark). The SSID can carry the brand independently of the DNS name.

### Using `.alt` as our ending (alice.alt or alice.mishmesh.alt)

What RFC 9476 says about `.alt`:

- It is free and unmanaged. Nobody registers, sells or governs names under it, and ICANN can never delegate it.
- It marks names that belong to an alternative, non-DNS namespace and "should not be looked up in a DNS context". Our names do live in a non-DNS registry (the MM root ledger), but phones and laptops reach them through ordinary DNS on the Box, so we bend that intent. Ordinary DNS software treats `.alt` like any other unknown ending, so today it works.
- Groups are expected to create their namespace under their own label, such as `mishmesh.alt`. There is no registry, so the label is unique only by custom, and collisions are outside the IETF's remit.
- Public CAs do not issue for `.alt`; our MM Root CA can.

| Option | Own name | Technical name | Collision risk | Our CA can be limited to our names | Fits the RFC |
|---|---|---|---|---|---|
| bare `*.alt` | `alice.alt` | `alice.009yka.alt` | medium: every other `.alt` project shares the same first level, so `alice.alt` can mean something else in another system | no: a constraint on all of `.alt` would let our CA sign other projects' names | no: the RFC expects a namespace label |
| `*.mishmesh.alt` | `alice.mishmesh.alt` | `alice.009yka.mishmesh.alt` | very low | yes | yes, except that we serve it over DNS |
| `*.mm.alt` | `alice.mm.alt` | `alice.009yka.mm.alt` | low (two letters are easy to pick by chance) | yes | as above |

Verdict: bare `*.alt` repeats the problem of bare `*.internal` in a smaller form, so it is not recommended. `*.mishmesh.alt` is a sound free option, as safe from ICANN as `.mm.internal` and tied to our brand. `*.mm.internal` stays slightly ahead because `.internal` was reserved exactly for private DNS, which is how Boxes serve names, so no future software has a reason to skip it.

### Fake Spots and copied SSIDs

Anyone can broadcast any network name, so the SSID alone proves nothing. Hiding the SSID does not help (phones then call out the hidden name everywhere, which makes copying easier), and changing it dynamically only confuses users. The established solutions authenticate the **access point**:

| Layer | Technique | What it stops | Client support |
|---|---|---|---|
| Wi-Fi, open network | Enhanced Open (OWE, RFC 8110) | passive eavesdropping; it does **not** prove which access point you joined | Android 10+, iOS, Windows, Linux |
| Wi-Fi, printed password | WPA3 **SAE-PK**: the password is derived from the access point's public key, so knowing it does not let anyone build a matching fake network | evil twins with the same SSID and password | hostapd and wpa_supplicant support it; phone support varies and must be tested |
| Wi-Fi, with the MishMesh app | WPA2/WPA3-Enterprise with EAP-TLS or Passpoint (Hotspot 2.0), the way **eduroam** and **OpenRoaming** work: one network name everywhere, and the phone checks the access point's certificate against the MM Root CA before connecting | fake Spots completely, as long as the profile is installed | all modern phones and laptops; profile installed by the MishMesh app |
| Wi-Fi management | Protected Management Frames (802.11w, required in WPA3) and beacon protection | knocking users off the real Spot so they jump to the fake one | WPA3 devices |
| Above Wi-Fi | every MishMesh service uses TLS with the MM Root CA, and Yggdrasil encrypts end to end | reading or changing traffic even through a fake Spot; the worst a fake Spot can do is block access or show a fake welcome page | all |
| Box to Box | 802.11s with SAE, WireGuard and Yggdrasil keys from the registry | a fake node joining the mesh | built in |
| Detection | Boxes scan for networks that use the MishMesh name but whose access point key is not in the registry, report them on the map and warn nearby users | long-lived fake Spots | built in |
| People | the MishMesh app shows the verified node name and a green mark; the welcome page never asks for passwords | phishing through a fake welcome page | built in |

**Proposal:** offer three levels at the same time. Level 0, any phone without the app: an open network with OWE and a welcome page, plus TLS everywhere above it. Level 1: SAE-PK with a password printed on the Spot sticker, where devices support it. Level 2, recommended: the MishMesh app installs a Passpoint/EAP-TLS profile, so phones join only real Spots, as with eduroam. Box-to-Box links are always key-authenticated.

## Founder's answers, 2026-12-11

Decided (all recommendations below accepted by the founder on 2026-12-11): **2** registration is a separate node permission; **3** every participant holds their own key; **6** at most **3** guest Boxes per Spot; **7** the first delegation of an island is approved by the **nearest Anchor**. Questions 4, 9, 10 and 11 asked for a recommendation; they follow.

### Node identity: the long unique identifier

Yes, every node has a long, unique, permanent identifier, and every participant has one too. It is **not** a hardware hash. It is the node's public key:

| Layer | What it is | Example | Where it is described |
|---|---|---|---|
| Node key | Ed25519 key pair created on first boot; the private half never leaves the device (TPM, ATECC608B or Android Keystore where available) | 32 bytes | RFC 0003, "Self-certifying first" |
| Node ID | the public key written out in full (base32, 52 characters); this is the long unique identifier | `ftjjrj7g...` | RFC 0003, ledger record `node` |
| Yggdrasil address | IPv6 address derived from the same key | `200:...` | RFC 0003, addresses |
| Technical code | a short form of the hash of the same key, extended automatically on a clash | `009yka` | this document, "Technical codes" |
| Person key | the participant's own key in the app or on a hardware key (answer 3); owns names and nodes | 32 bytes | this document, "Authority" |

Hardware identity (TPM endorsement key, Android Key Attestation) is used only as **proof** that a device is real and unique (see "Device identity"), not as the identifier, because hardware IDs leak privacy, change when hardware is replaced, and cannot be moved to a new device. A key can be moved, so a node and its names survive a hardware swap.

### 4. Own names: start with 1, earn more

Recommendation: everyone starts with **1** unique own name; more slots are **earned automatically** from what the ledger can already measure, up to a cap.

| Earned by (measured automatically) | Extra slots |
|---|---|
| A node of yours forwarding traffic for 90 days (liveness attestations from neighbours) | +1 |
| Each further node of yours, live for 90 days, in a different place (other hexagon) | +1 |
| Running an Anchor or an island's registrar for 180 days | +2 |
| Vouching for new nodes that stay live for 90 days (5 such nodes) | +1 |
| **Cap per participant** | **5** |

Slots shrink the same way: when nodes stop forwarding, the extra names freeze and later expire (liveness rule of 2026-12-09); the first name is kept longest. Technical names (`alice.009yka.mm.internal`) and subdomains of your own names stay unlimited. The rule lives in the `MMRegistrar` contract, so nobody has to approve it by hand. Precedent: Stack Overflow privileges by reputation; ENS has no limit but charges per name, which we do not want.

### 9. Mirror for imported internet domains: not required

Recommendation: **not required**. To import `shop.example.com` the owner needs the DNS proof from several places and one live node. A mirror (the service running inside MishMesh) is optional and shown as a badge. Without one, the Box answers the name with a short local page: "this site is on the internet and is not available inside MishMesh; owner: ...". Users are not confused, and owners are not forced to host anything.

### 10. The council: how others do it, and how to automate it

| Project | Who decides | Emergency power |
|---|---|---|
| Tor | 9 directory authorities run by trusted people; the network consensus is computed by an algorithm every hour | operators can drop bad relays by vote |
| ENS (names on Ethereum) | token holders vote (DAO); rules run in contracts | Security Council 4 of 8 that can only cancel a proposal, with an end date |
| Arbitrum | DAO votes, contract upgrades with a delay | Security Council 12 members, 9 of 12 can act at once; half elected every 6 months |
| Handshake, Namecoin | nobody: only code and miners | none; changes need a fork |
| dn42 | registry maintainers merge Git pull requests by written rules | maintainers |
| Freifunk | each local community and its association | local |
| Debian | elected leader + Technical Committee under a written constitution | committee overrides by 2/3 or 3/1 votes |

Lesson: the networks that work keep **day-to-day decisions in code** and give people only a small, slow and visible role; a council with unlimited power is a single point of failure, and a network with no council cannot react to an attack.

**What runs automatically (contracts and Box software, no people):**

- name registration, quotas and earned slots (answer 4), clash rule, expiry by liveness, transfers;
- import of internet domains after the multi-place DNS proof;
- island delegation approved by the nearest Anchor (answer 7) and checked by the contract;
- reputation and vouching limits; penalties when vouched nodes turn out fake;
- issuing certificates by island CAs within name constraints;
- validator health: a validator that misses blocks is flagged automatically.

**What the council does (only these, all on the ledger, all public):**

| Power | Limit |
|---|---|
| Emergency freeze of a name, registrar or island CA (attack, stolen key, illegal content order) | 3 of 5 signatures; expires by itself after 14 days unless confirmed by the normal procedure |
| Rule changes (quotas, cap, reserved list) | 3 of 5, then a public 14-day delay before it takes effect; any 3 Anchors can object and push it to a vote of node operators |
| Adding or removing validators | proposal by the council, executed by QBFT vote of the validators |
| Brand and name disputes | written procedure (complaint, evidence, decision, appeal) |
| Root CA ceremonies | k of n keys held by different people, in public |

The council cannot configure anyone's device, cannot take a name outside the dispute procedure, and cannot act secretly.

**Composition:** start with **5**: the founder plus 4 operators of the first Anchors in different places. After the first year, 2 seats are elected each year by node operators (one vote per participant with a live node, so no one buys votes), 2-year terms. The founder's seat becomes elected after 2 years (sunset clause, as ENS did with its Security Council). If the council cannot reach quorum for 30 days, a caretaker rule lets the Anchors fill seats (lesson from AFRINIC).

### 11. Technical code format and the word list

Recommendation: keep **3 digits + 3 letters** (`009yka`) as the one technical code. Words are only an optional way to **read the same code aloud** in the app, not a second code.

| | `009yka` (digits + letters) | `bluepanda009` (words + digits) |
|---|---|---|
| Combinations | 1,000 × 26³ ≈ 17.6 million, extended on a clash | 2,048 × 2,048 × 1,000 ≈ 4.2 billion |
| Length on LoRa and in a name | 6 characters | 10 to 16 characters |
| Language | neutral | English words; Polish, Ukrainian and Russian users must spell them |
| Needs a dictionary | no | yes, frozen forever, because codes are derived from it |
| Risk of rude or brand-like combinations | low; a simple filter removes the few bad three-letter groups | real ("deadbaby", brand names); must be filtered |

**If words are used**, the list:

- lives in the specification, `spec/naming/wordlist-v1.txt` (Apache-2.0), with its SHA-256 recorded on the ledger and built into every Box image; once published it never changes (a new version gets a new name and old codes keep the old list);
- has 2,048 words (11 bits each, as BIP-39);
- criteria: 3 to 7 letters, ASCII only, the first 4 letters unique, no homophones or near-duplicates, no rude words in English, Polish, Ukrainian or Russian, no brand names or trademarks, no numbers or names of people, easy to spell for non-native speakers; start from a public list (EFF short word list, BIP-39 English) and filter it.

In the app, `009yka` can be shown as "zero zero nine yankee kilo alpha" (NATO alphabet), which needs no new list at all.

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
12. Keep the `mm` label (`*.mm.internal`), use bare `*.internal`, our own top-level name such as `*.mishmesh`, or `*.mishmesh.alt` (see the comparison of 2026-12-10)? **Decided 2026-12-10: `*.mm.internal`** (own names `alice.mm.internal`, technical names `alice.009yka.mm.internal`, public mirror `*.mm.mishmesh.network`).

The status of each question is tracked in [Status of the open questions](#status-of-the-open-questions-2026-12-09).
