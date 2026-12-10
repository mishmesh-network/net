# 0008. Licensing: GPL for nodes, AGPL for services, Apache for specifications

- Status: Accepted
- Date: 2026-12-04

## Context

Until now the README marked the code licence (GPL-3.0-or-later) as "proposed; Apache-2.0 is under discussion".
Changing the licence later needs the consent of every contributor, so the choice should be made before the first outside contributions.

MishMesh has three kinds of code with different goals:

- **Node software** (agent, drivers, OS image, OpenWrt packages) runs on devices that people and companies may sell. We want improvements to come back to the community and no closed firmware forks that split the network.
- **Network services** (flasher backend, portal, future Core API) are used over the network. GPL-3.0 does not require a service operator to share changes.
- **Specifications and schemas** (block manifests, provisioning payload) should be implemented as widely as possible, including in proprietary router firmware.

MishMesh also works next to projects with other licences: Linux, batman-adv and WireGuard (GPL-2.0-only), OpenWrt (GPL-2.0 and others), Yggdrasil (LGPL-3.0 with a linking exception), ZeroTier (MPL-2.0 client), Stoat (AGPL-3.0), Meshtastic and RNode (GPL-3.0), and Reticulum (Reticulum License, not OSI-approved).

## Decision

| Part | Licence |
|---|---|
| Node software | GPL-3.0-or-later |
| Network services (`provisioning/worker/`, `provisioning/deploy/`, `services/`) | AGPL-3.0-or-later |
| Specifications and schemas (`spec/`, `provisioning/schema/`) | Apache-2.0 |
| Documentation and wiki | CC BY-SA 4.0 (unchanged) |
| Repository configuration | CC0-1.0 |

Every source file carries an SPDX header; `REUSE.toml` covers files without comments. Contributions are inbound = outbound under the directory's licence, certified with the Developer Certificate of Origin (`Signed-off-by`), checked in CI. No CLA.

## Consequences

- Anyone may use MishMesh commercially. Whoever distributes modified node software must share the source; whoever runs a modified service must offer its source to its users.
- Vendors can implement the specifications without copyleft obligations and with an explicit patent grant.
- GPL-3.0 and AGPL-3.0 code may be combined; Apache-2.0 code (e.g. esptool-js) may be used in both.
- If MishMesh ever ships devices with verified boot, GPL-3.0 requires a way for owners to install modified software (installation information).
- Patches to GPL-2.0-only upstream projects use the upstream licence.
- Reticulum stays an optional external package; its use restrictions are not changed or absorbed by MishMesh licences.
- Without a CLA the project cannot later sell proprietary licences or relicense without contributors' consent. This is intended.
- The project name and logo are governed by the brand policy, not by these licences.
