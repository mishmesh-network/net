# 0009. MM root: self-certifying addresses, a BFT ledger for names and trust anchors, a name-constrained CA

- Status: Proposed (ledger engine and naming chosen by the founder on 2026-12-07/08; manager admission still open)
- Date: 2026-12-07

## Context

MishMesh must assign IPv6 addresses, DNS names and HTTPS certificates without IANA, the RIRs, ICANN or public CAs inside the mesh, yet without anarchy and without any single point that could take the network over. The founder asked for an Ethereum-like ledger replicated on managers, built from mature open-source technology with as little own code as possible. Full analysis: [RFC 0003](../rfcs/0003-mm-root.md).

## Decision (proposed)

- **Addresses stay self-certifying** (Yggdrasil `200::/7`, client `/64` from `300::/8`). The ledger records only bindings, delegations and the few non-Yggdrasil pools.
- **MM root ledger**: Hyperledger Besu with QBFT proof of authority (Apache-2.0), 4 validators at start and up to about 10, keys in HSMs, run by independent operators on Anchors. Boxes do not run the chain; they verify signed exports. Fallback engine: CometBFT with a small ABCI application.
- **Names** under `mm.internal` (reserved for private use by ICANN), ENS contracts with a MishMesh registrar (free, quotas, yearly renewal, reserved names, public dispute path), exported to DNSSEC-signed zones served by Unbound on every Box.
- **Certificates**: offline MM Root CA in HSM, name-constrained (critical) to `.mm.internal` and MishMesh address space; global and per-island issuing CAs on step-ca with ACME; leaves 7–30 days; every certificate in a MishMesh transparency log whose checkpoints go on the ledger.
- **Governance**: written charter, council multisig separate from validators, public ceremonies modelled on the IANA root key ceremony.

## Pending founder choices

1. Ledger engine: **decided 2026-12-07 by the founder: Hyperledger Besu with QBFT.**
2. Browser trust: **decided 2026-12-08 by the founder: dual, `.mm.internal` (MM Root CA) plus the public mirror `*.mm.mishmesh.network` (Let's Encrypt).**
3. Manager admission: open with Anchor vouching and quotas (proposed) / quotas only / council approval.

## Consequences

- Installing the MM root is safe for users: its constraints prevent use against public internet names (tested in `lab/tests/test_mmroot_pki.py`).
- Writes to the global registry stop in a partition without 2/3 of validators; islands keep reading and keep working inside their delegated sub-zone and pools.
- New own code is limited to three contracts, an exporter and one agent block (estimated 2,600 lines), all security-relevant and reviewed by two humans.
- Anchors that act as validators need Raspberry Pi 5 8 GB with SSD or better.
