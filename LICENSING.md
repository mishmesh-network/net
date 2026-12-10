# Licensing

MishMesh Network uses different licences for different kinds of material.
The decision and its reasons are recorded in [ADR 0008](docs/adr/0008-licensing.md).
Every source file carries an `SPDX-License-Identifier` header; files that cannot hold a comment (JSON, images) are covered by [`REUSE.toml`](REUSE.toml).

| Part | Licence | Licence file | Why |
|---|---|---|---|
| Node software: `agent/`, `drivers/`, `lab/`, `image/`, `mesh/`, `openwrt-feed/`, `rns/` configuration, `provisioning/web/`, `provisioning/tools/` | GPL-3.0-or-later | [`LICENSE`](LICENSE) | Improvements to software that runs on nodes and devices stay open for everyone. |
| Network services: `provisioning/worker/`, `provisioning/deploy/`, `services/` (portal, gateways) | AGPL-3.0-or-later | [`provisioning/worker/LICENSE`](provisioning/worker/LICENSE), [`services/LICENSE`](services/LICENSE) | Anyone who runs a modified version as a service must offer its source to the users of that service. |
| Specifications and schemas: `spec/`, `provisioning/schema/` | Apache-2.0 | [`spec/LICENSE`](spec/LICENSE), [`provisioning/schema/LICENSE`](provisioning/schema/LICENSE) | Router makers and other projects can implement MishMesh in any product, with an explicit patent grant. |
| Documentation, wiki, diagrams | CC BY-SA 4.0 | [`LICENSE-DOCS`](LICENSE-DOCS) | Shared and improved like a wiki. |
| Code snippets and example configuration inside the documentation | CC BY-SA 4.0 **or**, at your choice, CC0-1.0 | – | Copy examples into your own programs and configs without licence worries. |
| Repository configuration (CI workflows, issue templates, lint and editor settings) | CC0-1.0 | – | Copy it into your own project without paperwork. |

AGPL-3.0 and GPL-3.0 code may be combined (section 13 of both licences), and Apache-2.0 code may be used in GPL-3.0 and AGPL-3.0 programs.

## Name and logo

The licences above cover copyright only. They give no right to use the MishMesh Network name or logo to suggest that a product or service is official or endorsed. Logo, mark and pictogram files are all rights reserved and are not covered by any licence above. See the [brand policy](https://github.com/mishmesh-network/.github/blob/main/TRADEMARKS.md) and [docs/community/brand.md](docs/community/brand.md). An overview of all project repositories is in [the organisation LICENSING.md](https://github.com/mishmesh-network/.github/blob/main/LICENSING.md).

## Third-party components

Third-party components keep their own licences; see [`NOTICE`](NOTICE) and [docs/related-projects.md](docs/related-projects.md).

- Reticulum is under the Reticulum License (not an OSI open source licence). It is an optional, unmodified external package and is **not** part of this repository or covered by its licences.
- ZeroTier One in the MishMesh OS image is the client (MPL-2.0 since v1.16). ZeroTier's network controller is under a source-available licence that requires a paid licence for commercial and government use. Rule: before MishMesh Core runs a ZeroTier controller as part of any paid service, either buy that licence or switch the remote-setup block to a fully open alternative (Headscale with Tailscale clients, Nebula, or plain WireGuard).
- Kernel-side projects (Linux, batman-adv, WireGuard) are GPL-2.0-only. Patches we send to them use their licence, not ours.
- The MishMesh OS image is a compilation: every Debian package in it keeps its own licence. Each release lists the packages and versions in `*.packages.tsv`; the matching sources are in the Debian and Raspberry Pi source archives.

## Contributions

Contributions are accepted under the licence of the directory they change (inbound = outbound), certified with a `Signed-off-by:` line ([Developer Certificate of Origin](https://developercertificate.org)). See [CONTRIBUTING.md](CONTRIBUTING.md).

This page explains our choices; it is not legal advice.
