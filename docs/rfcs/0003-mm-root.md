# RFC 0003: MM root, one system for addresses, names and certificates

- Author(s): MishMesh Network founder (requirements), drafted with an AI assistant (see [AI policy](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md)); needs human review before any part is accepted
- Status: Draft
- Created: 2026-12-07
- Related: [authority and naming](../architecture/authority-and-naming.md), [core model](../architecture/core-model.md), [ADR 0006](../adr/0006-capability-based-functions-and-blocks.md), [addressing and transport](../architecture/addressing-and-transport.md), [security](../architecture/security.md), [ADR 0009](../adr/0009-mm-root.md)

## Summary

MishMesh Network needs its own way to hand out IPv6 addresses, DNS names and the certificates that let browsers open MishMesh services over HTTPS without warnings. On the internet these jobs belong to IANA, the regional internet registries (RIPE NCC, ARIN, ...), ICANN with the domain registries, and the public certificate authorities that the browser root programs trust. MishMesh does not use those authorities inside the mesh, but it must not become a free-for-all either.

**MM root** is the answer. It is not new technology: it assembles mature open-source components so that MishMesh writes as little code of its own as possible.

| Job | Internet today | MM root |
|---|---|---|
| IP addresses | IANA → RIR → LIR → user | **Self-certifying**: Yggdrasil derives `200::/7` node addresses and the `300::/8` client `/64` from the node key, so no one has to allocate them. The registry only records bindings and the few non-Yggdrasil pools. |
| Ledger of who owns what | RIR databases, root zone, registry databases | **MM root ledger**: a permissioned Ethereum-compatible chain (Hyperledger Besu, QBFT proof of authority, no mining, no token), replicated on Anchors and read by every Box |
| Names | ICANN root, TLD registries, registrars | `*.mm.internal` (`.internal` is reserved for private use by ICANN, so it can never collide); names are ENS-style records on the ledger, exported to ordinary signed DNS zones |
| Certificates | ~100 public CAs, CA/Browser Forum rules, Certificate Transparency | **MM Root CA** kept offline in HSMs, **name-constrained** to `.mm.internal` and MishMesh address space, regional issuing CAs speaking ACME (step-ca), short-lived certificates, every certificate logged in a MishMesh transparency log |
| Rules and disputes | ICANN policy, UDRP, root programs | Written charter, council with multisig on the ledger, quotas, renewal, dispute procedure; everything public |

## Motivation

1. **Inside MishMesh there is no internet.** A phone on `MM-xxxx` gets IPv6 and a gateway to the mesh only. Public DNS and public CAs are unreachable or meaningless there.
2. **Services must look normal.** Chat, map, notice board and user-run servers must open as `https://chat.mm.internal` with a padlock, because browsers restrict plain HTTP more every year (secure contexts, HTTPS-by-default) and WebRTC, service workers and PWAs require HTTPS.
3. **No anarchy, no takeover.** Whoever controls names and certificates can impersonate every service. The system must survive a stolen key, a malicious operator and a malicious node, and must be auditable by anyone.
4. **Islands go offline.** An island may be cut off for days. Reading names and verifying certificates must keep working, and local work must continue.

## Design principles

1. **Adopt, do not invent.** Every function uses a component with a long record in production (table in [Components](#components-and-licences)). MishMesh code is limited to glue: smart contracts on top of audited libraries, an exporter, an enrolment helper and the agent block.
2. **Self-certifying first.** Anything that can be derived from a key (addresses, node identity) is derived, not registered. The ledger is only for what needs agreement: human names, delegations, trust anchors.
3. **Constrain the blast radius.** Every MishMesh CA key is technically limited (X.509 name constraints) to MishMesh names and addresses. Even a full compromise of MishMesh cannot be used to intercept the public internet, so installing the MM root is safe for users.
4. **Separation of duties.** No single person, machine or key can change the rules, the validator set or the root CA. Threshold control everywhere: QBFT (≥ 2/3 of validators), council multisig, k-of-n HSM ceremonies.
5. **Transparency.** Every ledger change and every certificate is public and verifiable by anyone, as on Ethereum and in Certificate Transparency.
6. **Local first.** Reads, DNS and certificate checks work from local replicas; islands have delegated pools they control while offline.

## 1. How the internet does it (short)

- **IP**: IANA hands blocks to five RIRs, RIRs to LIRs (ISPs), LIRs to users. Ownership is a signed database; route origins are signed with RPKI (ROAs). Failure modes: registry governance freezing (AFRINIC 2022–2025), routers that do not check RPKI (YouTube 2008, Route 53 hijack 2018).
- **DNS**: one root zone, edited by IANA, signed and published by Verisign, served by 13 root identities run by 12 operators from over 2,000 anycast instances. The root key (KSK) lives in HSMs in two facilities; ceremonies need 3 of 7 Crypto Officers; 5 of 7 Recovery Key Share Holders can rebuild it; scripts are public and ceremonies are filmed. The second KSK rollover took effect on 11 October 2026 after about two years of preparation.
- **Web PKI**: any of about 100 trusted CAs may issue for any name (the weakest-link problem). Browser root programs decide trust; Certificate Transparency logs make every certificate public; ACME (RFC 8555) automates issuance; validity drops to 200 days (2026), 100 (2027) and 47 days (2029). CAs are removed for process failures, not only for hacks (DigiNotar 2011, Symantec 2018, Entrust 2024).

**What MM root copies:** a signed public ledger instead of private databases; threshold key ceremonies with public scripts; name constraints and transparency logs against the weakest-link problem; short certificate lifetimes instead of revocation; written policy with a dispute process.

**Working precedent: dn42.** A hobbyist network of about 15 years runs exactly this kind of system without IANA: a Git registry where every change is a commit signed by the owner's key, ROAs generated from it, its own `.dn42` TLD and a root CA name-constrained to `.dn42` and its address ranges. MM root follows dn42's model and replaces the Git repository with a BFT ledger so that no single maintainer can merge changes.

## 2. Architecture

```mermaid
flowchart TB
  subgraph Ledger["MM root ledger (Besu QBFT)"]
    V1[Validator 1] --- V2[Validator 2] --- V3[Validator 3] --- V4[Validator 4]
  end
  subgraph Anchor["Anchor (per island)"]
    FN[Besu full node + RPC]
    EX[exporter: zone + trust bundle]
    CA[regional issuing CA: step-ca + HSM]
    CT[transparency log: TesseraCT]
  end
  subgraph Box["Box (every node)"]
    F[mmroot block: follower + verifier]
    U[Unbound: local copy of mm.internal]
    AC[ACME client for local services]
  end
  Ledger --> FN --> EX --> F --> U
  CA --> CT
  AC -->|ACME| CA
  CT -->|checkpoints| Ledger
  Phone((Client)) -->|RA RDNSS / DHCP| U
```

| Participant | Runs | Hardware |
|---|---|---|
| **Validator** (4 at start, up to 7 to 10) | Besu validator, key in HSM through the Besu security module | Anchor-class: Raspberry Pi 5 8 GB with NVMe SSD, UPS, wired uplink; or a small x86 server |
| **Anchor** (non-validator) | Besu full node with RPC, exporter, regional CA, transparency log, DNS authoritative copy | Pi 5 8 GB + SSD |
| **Box** (manager function) | `mmroot` block: pulls signed exports from an Anchor, checks validator seals, feeds Unbound and the trust bundle, submits signed registrations through an Anchor | Pi 4/5, 4 GB is enough (no chain on the Box) |
| **Box Lite** (OpenWrt) | DNS data and CA bundle only, verified by signature from its Box | 128–512 MB |
| **Client** | nothing new; optional MM root install for `.mm.internal` names | any phone or laptop |

### Why a blockchain, and why this one

A permissioned BFT ledger gives what the founder asked for, "trust as in cryptocurrencies": every change is a signed transaction, every Box can verify the history, and the rules are code that no single operator can bypass. It does **not** give Ethereum's economic security (thousands of independent stakers); MM root's security comes from an honest two-thirds majority of known validators run by different people in different places, plus full transparency.

| Candidate | Licence | Verdict |
|---|---|---|
| **Hyperledger Besu, QBFT** (LF Decentralized Trust, 26.11.x) | Apache-2.0 | **Chosen by the founder (2026-12-07).** Mature Ethereum client with proof of authority, instant finality, validator voting built in, HSM plugin, arm64 images. Lets MishMesh reuse ENS (MIT), OpenZeppelin (MIT) and Safe contracts. |
| CometBFT 0.40 + small Go ABCI app | Apache-2.0 | Fallback if Java is too heavy. More own code. Do **not** use the Cosmos SDK "Enterprise" PoA modules: source-available licence. |
| go-ethereum private network | LGPL/GPL | No proof of authority since v1.14 (Clique removed). Rejected. |
| Substrate (Aura + GRANDPA) | GPL-3.0 + Classpath / Apache-2.0 | Solid but every registry is a custom Rust pallet. Rejected for own-code size. |
| Ethereum L2 / own rollup | OP Stack MIT, Arbitrum BSL | Depends on public Ethereum being reachable; Arbitrum's licence is incompatible. Rejected. Optional **anchoring** of checkpoints to a public chain instead (section 9). |
| Hyperledger Fabric 3 | Apache-2.0 | Heavy, no naming ecosystem. Rejected. |
| No chain: Git registry (dn42) or transparency log + k-of-n signatures | various | Simplest honest alternative; kept as plan B. |

### Validators and partitions

- Start with **4 validators** (tolerates 1 faulty), grow to **7** (tolerates 2), cap around **10**. Each validator is run by a different person or organisation, in a different place, with its key in an HSM.
- Place most validators on the best-connected Anchors (internet-peered Yggdrasil), not one per island: a minority partition must not stop the majority.
- QBFT **halts writes** when fewer than 2/3 of validators can talk. This is safety over liveness and it is wanted: no island can fork the registry.
- **Offline islands keep working**:
  - reads, DNS and certificate checks use the last signed export (height, time and validator seals included);
  - each island has a **delegated pool** written on the ledger while online: a sub-zone `<island>.mm.internal`, a regional issuing CA name-constrained to it, and any non-Yggdrasil address pool. The island's Anchor manages those locally and syncs the result when the island reconnects;
  - global registrations made offline wait in an outbox and are submitted on reconnect; first committed wins.

## 3. Addresses

Nothing changes in the address plan of [addressing and transport](../architecture/addressing-and-transport.md):

- node: Yggdrasil `200::/8` from the node key;
- clients: one `/64` from `300::/8` per Box, also from the key, handed out by SLAAC;
- IPv4: local `10.x.y.0/24` per Box behind NAT44, never global.

These need **no allocation and cannot collide** (they are hashes of public keys). The ledger records:

| Record | Why |
|---|---|
| `node`: Yggdrasil public key → node certificate, Box owner key, island, coarse location (hexagon) | binds a human-facing node to its key, enables vouching and quotas |
| `service-address`: a name's AAAA target | ordinary DNS data, written through the name registry |
| `pool`: non-Yggdrasil ranges (island ULA, IPv4 per island if ever routed, future public space) | the few cases where real allocation is needed |
| `route-origin`: which key may announce a pool (like RPKI ROAs) | Boxes drop announcements that do not match |

## 4. Names

### Namespace

- Root: **`mm.internal`**. `.internal` was reserved by ICANN on 29 July 2024 for private use and will never be delegated in public DNS. A made-up TLD is not safe: `.mesh` has two applications in ICANN's 2026 round, and any unused string can be sold in a later round. Chosen by the founder on 2026-12-08, together with the public mirror below.
- Global names: `<name>.mm.internal` (for example `chat.mm.internal`, `map.mm.internal`), registered on the ledger.
- Island names: `<name>.<island>.mm.internal`, managed by the island's Anchor inside its delegation, work offline.
- Self-certifying fallback: Meshname-style names that encode the Yggdrasil address (no registration, no certificate from MishMesh needed for non-browser use).
- Public mirror: `<name>.mm.mishmesh.network` with Let's Encrypt certificates, for users who have not installed the MM root (section 6).

### Registry rules (in contracts)

The name registry is **ENS** (registry + resolver contracts, MIT) deployed on the MM root ledger with a MishMesh registrar contract:

- registration is free (no token); every name has an owner key and an expiry (1 year), renewal is a signed transaction;
- **quotas** per manager and per owner key, rate limits per day;
- **reserved names** list (infrastructure, abuse-prone words, names of existing public services);
- **dispute path**: the council multisig (Safe) can suspend or transfer a name after a public procedure, never silently; every action is an on-chain event;
- managers that register names must be enrolled (section 7).

### From ledger to DNS

1. The **exporter** on each Anchor reads ledger events and writes an ordinary zone file for `mm.internal`, signs it with DNSSEC (zone key published on the ledger), and publishes it with the ledger height and validator seals.
2. Every Box's `mmroot` block downloads the export, checks the seals and the DNSSEC signature, and loads it into **Unbound** as a local authoritative zone (`auth-zone`). Box Lite gets the same file from its Box (`dnsmasq`/`unbound` local data).
3. Clients get the Box as resolver through IPv6 RA RDNSS (RFC 8106) and DHCPv4. The Box answers the Firefox canary `use-application-dns.net` with NXDOMAIN so browsers do not switch to a public DoH resolver. Strict encrypted DNS settings (Android Private DNS with a fixed hostname, Chrome "Secure DNS" with a custom provider) bypass any local resolver; the onboarding page explains this.

## 5. Certificates

### Hierarchy

| Level | Key | Validity | Constraints | Where |
|---|---|---|---|---|
| **MM Root CA** | ECDSA P-384 | 20 years, rollover planned at 10 | critical nameConstraints: DNS `.mm.internal`, IP `200::/7` and the MishMesh IPv4 range; pathLen 1 | **offline**, generated in an HSM (Nitrokey HSM 2 / NetHSM, or YubiHSM 2) at a recorded ceremony; key backup split by Shamir, 3 of 5 holders |
| **Global issuing CA** | ECDSA P-256 | 2–3 years | DNS `.mm.internal` minus island sub-zones | on validators' Anchors, key in HSM; only for ledger-registered global names |
| **Island issuing CA** (one per island) | ECDSA P-256 | 1–2 years | DNS `.<island>.mm.internal`, the island's address pools | on the island's Anchor, key in HSM or TPM; keeps working offline |
| **Leaf** (service) | ECDSA P-256 | 7 to 30 days (30 for islands that are often offline) | SAN = registered name(s) | on the service host, renewed automatically by ACME |

Constraints are written into **both** the root and every intermediate. Chrome (since 112) and Firefox enforce constraints even on a locally installed root; for platforms that only enforce them on intermediates, the intermediate constraints still hold.

### Issuance

- Issuing CAs run **smallstep step-ca** (Apache-2.0) with ACME and an x509 policy matching their constraints; keys through PKCS#11.
- Services use any ACME client (Caddy, certbot, acme.sh) pointed at the regional directory URL.
- **Validation is tied to the ledger**: ACME `dns-01` is checked against the MM DNS that is generated from the ledger, and the ACME account must be bound (External Account Binding) to the name owner's key recorded on the ledger. Only the owner of `chat.mm.internal` can get its certificate.
- Short lifetimes replace revocation; emergency revocation is a ledger event plus a CRL served by every Box.

### Transparency

- Every certificate is submitted to a MishMesh transparency log (**TesseraCT**, Apache-2.0, or **Sunlight**, ISC; both static-ct-api) **before** issuance. Logs run on several Anchors.
- Log checkpoints (tree head hashes) are written to the ledger every few minutes, so a log cannot rewrite history.
- Monitors on every Anchor compare logged certificates with ledger-registered names and alarm on anything unexpected. Browsers do not check MishMesh logs, but any mis-issuance becomes visible to everyone.

## 6. How browsers trust MM names

Three variants were considered; the founder chose **C, dual** on 2026-12-08:

| Variant | What the user sees | Cost |
|---|---|---|
| **A. Sovereign** | `https://chat.mm.internal` with padlock after installing the MM root once | every device needs the root installed (iOS: profile + "full trust" switch; Android: manual install in Settings, native apps ignore user CAs) |
| **B. Public mirror** | `https://chat.mm.mishmesh.network`, padlock on any device with no setup | depends on ICANN, the registrar and Let's Encrypt; renewals need a gateway with internet; all names appear in public CT logs; Let's Encrypt limit 50 certificates per registered domain per week |
| **C. Dual (chosen)** | new users start on public mirror names; onboarded users and offline islands use `.mm.internal` | both systems to run; the sovereign one is the source of truth |

**Onboarding** (variant A or C): the setup page on the Box (plain HTTP, captive portal) serves the root as a signed `.mobileconfig` for iOS and macOS, a `.crt` with illustrated steps for Android, `.cer` for Windows, and shows the root fingerprint as text and QR code to compare with the printed flyer and the ledger. The page also explains that the root is name-constrained and **cannot** be used to read the user's banking or other internet traffic.

## 7. Joining the network

### Client

1. Connects to `MM-xxxx` (WiFi) or a Spot.
2. Gets IPv6 by SLAAC from the Box's `/64` (`300::/8`), IPv4 by DHCP, the Box as resolver and as gateway to MishMesh only (no internet).
3. Opens `http://mm.local` or the captive portal: MishMesh services list, optional MM root install.

### Box becomes a registering manager

1. The Box generates its identity in the secure element (ATECC608B or TPM 2.0); its Yggdrasil address follows from it.
2. It syncs the ledger export from the nearest Anchor and verifies it.
3. It submits an `enrol` transaction signed by its node key. (Admission rule is a founder decision: proposed is **vouching by a nearby Anchor**, i.e. the Anchor countersigns after a direct link has been seen, plus quotas.)
4. Once enrolled, the Box can register names and island pools for its users and services within its quotas, and request certificates for services it hosts.

### User gets a name and a certificate through a manager

```mermaid
sequenceDiagram
  participant U as User (owner key in app or browser)
  participant B as Box (manager)
  participant A as Anchor (RPC, CA)
  participant L as Ledger (validators)
  U->>B: request "shop.mm.internal" → my server 300:…::5
  B->>A: registrar.register(name, owner, target) signed by Box + owner
  A->>L: transaction
  L-->>A: final in one block (~5 s)
  A-->>B: zone export with the new record
  U->>A: ACME order for shop.mm.internal (EAB bound to owner key)
  A->>A: dns-01 check against MM DNS, log to CT log
  A-->>U: certificate, 30 days, auto-renew
```

## 8. Security

### Threat model

| Threat | Defence |
|---|---|
| Stolen validator key | key in HSM; QBFT needs ≥ 2/3; validators vote the key out; event visible on ledger |
| Malicious minority of validators | cannot change state (BFT); can only slow down; council replaces them |
| Malicious majority (≥ 1/3 colluding stops writes; ≥ 2/3 can rewrite rules) | validators chosen from independent operators; council multisig separate from validators; every Box keeps history and refuses a rewritten past; optional anchoring to a public chain makes a rewrite provable |
| Stolen issuing CA key | name constraints limit damage to its zone; CT monitors detect unexpected certificates; intermediate revoked by ledger event, short leaf lifetimes |
| Stolen MM Root key | root never online; HSM + Shamir 3-of-5; ceremony scripts public; constraint keeps the public internet safe; pre-planned rollover |
| Rogue manager mass-registering names (Sybil) | enrolment by Anchor vouching, quotas, renewals, reserved names, dispute process |
| Fake Box answering DNS on a WiFi | Box only serves data verified against validator seals and DNSSEC; certificates still fail for a fake server (it has no key for the name) |
| Eavesdropping | Yggdrasil encrypts node to node; HTTPS end to end; WireGuard on bridges; WPA2/WPA3 on access |
| Break-in into Anchors/servers | minimal services, signed images (TUF-style metadata, reproducible builds), A/B updates, no shared passwords, HSM-held keys, monitoring |
| Supply-chain attack on components | pinned versions with hashes, reproducible builds, SBOM, two-person review for security-relevant changes ([AI policy](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md)) |

### Keys and ceremonies

- **Every long-lived key lives in hardware**: validator keys and issuing CA keys in an HSM (YubiHSM 2, Nitrokey HSM 2 or NetHSM) or TPM 2.0; node identity in ATECC608B/TPM; the root only offline.
- **Root ceremony** modelled on the IANA DNSSEC root key ceremony: published script, air-gapped laptop booted from a reproducible image, video, external witnesses, tamper-evident bags with logged serial numbers, signed minutes with hashes published on the ledger. Operators (who activate the HSM, 2 of 3) and recovery holders (who hold Shamir shares, 3 of 5) are different people.
- **Rotation**: leaves 7–30 days; issuing CAs 1–3 years; validator keys yearly or on any doubt; root rollover rehearsed early and announced two years ahead.

### Governance

- A written **charter** (public, versioned) with the registry policy, quotas, reserved names and the dispute procedure.
- A **council** of at least 5 people from different places; on-chain changes of rules need a Safe multisig (for example 3 of 5) plus a public notice period; validators are added and removed by QBFT vote.
- Terms, quorum and caretaker rules so that the council cannot freeze (lesson from AFRINIC).
- Every decision, ceremony and incident is published.

## 9. Optional anchoring to a public chain

When any gateway has internet, the ledger's latest block hash can be time-stamped for free through **OpenTimestamps** (anchors into Bitcoin), or for a few cents through one Ethereum transaction. This proves to outsiders that MishMesh's history was not rewritten. Phase 1 has no money, so OpenTimestamps is the default.

## Components and licences

| Component | Use | Licence |
|---|---|---|
| Yggdrasil | addresses from keys, encrypted overlay | LGPL-3.0 |
| Hyperledger Besu (QBFT) | MM root ledger | Apache-2.0 |
| Besu HSM plugin (PKCS#11) | validator keys in HSM | Apache-2.0 (to be confirmed) |
| ENS contracts | name registry and resolver | MIT |
| OpenZeppelin Contracts | base for MishMesh contracts | MIT |
| Safe smart account | council multisig | LGPL-3.0 (to be confirmed) |
| Knot DNS or NSD; ldns tools | zone signing and authoritative serving on Anchors | GPL-3.0 / BSD-3 |
| Unbound | resolver on every Box | BSD-3 |
| smallstep step-ca | ACME issuing CAs | Apache-2.0 |
| Caddy, certbot, acme.sh | ACME clients for services | Apache-2.0 / Apache-2.0 / GPL-3.0 |
| TesseraCT or Sunlight | certificate transparency logs | Apache-2.0 / ISC |
| OpenTimestamps | optional external anchoring | LGPL-3.0 (to be confirmed) |
| Nitrokey HSM 2 / NetHSM, YubiHSM 2, TPM 2.0, ATECC608B | key hardware | open firmware (Nitrokey) / proprietary (Yubico) |
| OpenSSL | lab PKI, verification | Apache-2.0 |

All are permissive or LGPL and can be used with MishMesh's GPL-3.0 node software and AGPL-3.0 services. They are installed as unmodified upstream packages; their names and licences are listed in [related projects](../related-projects.md) and `NOTICE` when the code lands. Excluded on licence grounds: Arbitrum Nitro (BSL), Cosmos SDK Enterprise modules (source-available).

## Own code (inventory)

Everything else is configuration.

| Piece | Language | Estimate | Notes |
|---|---|---|---|
| `MMRegistrar` (names: quotas, renewal, reserved list, council hooks) | Solidity on ENS + OpenZeppelin | ~400 lines | audited libraries underneath |
| `MMPools` (pools, route origins, island delegations) | Solidity | ~250 lines | |
| `MMTrust` (CA keys, log checkpoints, zone key) | Solidity | ~150 lines | |
| exporter (events → zone file + trust bundle, signed) | Go | ~800 lines | runs on Anchors |
| `mmroot` agent block (follower, seal check, Unbound feed, enrol, outbox) | Go | ~1,000 lines | block manifest per [ADR 0006](../adr/0006-capability-based-functions-and-blocks.md) |
| onboarding page (root install per platform) | HTML | small | part of the portal block |

All of it is security-relevant: two human reviewers per change, and an external audit of the contracts before the ledger holds real names.

## Simulation model

Built in three stages in the existing [lab](../guides/testing.md) and on the Proxmox test environment.

| Stage | Where | What it proves | Status |
|---|---|---|---|
| **1. PKI** | `lab/mmroot/mkpki.sh`, `lab/tests/test_mmroot_pki.py`, runs in CI without root | a service in its region is trusted; a stolen regional key cannot sign for another region or for `www.google.com`; even an unconstrained intermediate issued by mistake cannot, because the root is constrained; foreign IPs refused | **in this PR** |
| **2a. Names in an island** | `lab/mmlab/mmroot.py`, `lab/tests/test_s8_mmroot_names.py` (netns) | the Box installs a registry export only with 3 of 4 validator signatures and a newer height (tampered, under-signed and rolled-back exports refused); Unbound on the Box serves `mm.internal`; the phone resolves `shop.krk.mm.internal` and opens it over HTTPS trusting only the MM root; the island CA issues only registered names in its sub-zone; DoH canary gets NXDOMAIN; with the Anchor gone everything keeps working | **in this PR** |
| **2b. ACME and two islands** | lab harness, two islands joined by Yggdrasil | step-ca with ACME instead of the stand-in CA; certificate renewal while offline; names from another island across a bridge | next |
| **3. Ledger on Proxmox** | 4 validator VMs + 2 Anchor VMs (Besu QBFT) + Box VMs (x86 MishMesh image from the test-environment work) | registration end to end; validator failure (1 of 4); partition of an island (writes stop there, reads continue, outbox resubmits); malicious validator; key rotation drill; resource use on Pi 5 as a validator | after the founder confirms the engine |

Metrics to record: time to finality, registration latency, export size and sync time over a slow link, Besu memory on Pi 5, DNS answer time on Box, certificate renewal success while offline.

## Security and privacy considerations

See section 8. Privacy: the ledger is public to MishMesh members; it stores public keys, names, service addresses and only a coarse node location (hexagon). No personal data. Name owners are keys, not people. GDPR applies to anything an operator keeps beyond that.

## Legal and spectrum considerations

`.internal` is reserved for private use, so using it is consistent with ICANN policy and RFC 2826 (MishMesh does not run an alternative public root). The optional public mirror uses a domain registered normally. No token, so no financial regulation (MiCA) applies in phase 1. Encryption is not used over amateur bands (unchanged).

## Alternatives

- **No blockchain, Git registry like dn42**: proven, simplest; but merges depend on a few maintainers.
- **Transparency log + k-of-n signatures** (Tessera/Sigsum witnesses): tamper-evident and light; rules enforced outside the log.
- **Alfis** (blockchain DNS used in the Yggdrasil community, AGPL-3.0): one maintainer, first-come squatting, no dispute process; useful for interoperability only.
- **Handshake, ENS on public Ethereum, Namecoin**: need a token and money; Handshake is in decline (2026).
- **Own TLD like `.mm`**: nicer but may be delegated by ICANN to someone else later.

## Unresolved questions

1. ~~Ledger engine~~: decided by the founder on 2026-12-07: Hyperledger Besu with QBFT.
2. ~~Namespace and browser trust~~: decided by the founder on 2026-12-08: dual, `mm.internal` with the MM Root CA plus the public mirror `*.mm.mishmesh.network` with Let's Encrypt.
3. Admission of managers: open with Anchor vouching and quotas (proposed), open with quotas only, or council approval.
4. Who are the first 4 validator operators and the first council?
5. HSM model for the root: Nitrokey (open firmware) or YubiHSM 2.
6. Should names be transferable or tradable? (Proposed: transferable by owner, never sold by MishMesh.)
