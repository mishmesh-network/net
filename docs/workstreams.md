# Workstreams

How the work is split. Each workstream has an owner (a maintainer, a contributor, or an AI-assisted thread supervised by a human, see [AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md)) and a GitHub label.

| No. | Workstream | Output | Depends on | Directory |
|---|---|---|---|---|
| W1 | Box system image (Pro and Lite) | image with agent, A/B updates, first boot | W3, W4 | `image/`, `openwrt-feed/` |
| W2 | Router drivers | framework + 20 models popular in Poland, tests against recorded web UIs | router market sheet | `drivers/` |
| W3 | Networking | island mesh, Yggdrasil, addressing, MTU, QoS, channels; tests on 5 to 10 Boxes | – | `mesh/`, `agent/` |
| W4 | Identity and security | keys in ATECC608/TPM, offline Anchor certificates, threat model | – | `agent/`, `docs/` |
| W5 | Reticulum and gateways | `rnsd` + LXMF on Boxes, propagation node, RNode, Meshtastic bridge (human-written) | W3 | `rns/`, `services/gateways/` |
| W6 | Local services | portal, chat, Kiwix, maps, notice board | W1 | `services/` |
| W7 | Registry, map, install app | mishmesh.network/register, hexagon map, phone wizard | W4 | separate repo |
| W8 | Points and rewards | neighbour-confirmed proof of coverage, points ledger (no token) | W4, W7 | `agent/` |
| W9 | Legal | UKE, GDPR, Reticulum licence, MiCA, terms, user agreement | – | `docs/` |
| W10 | Pilot | 10 to 30 nodes in one building or estate, measurements, report | W1 to W6 | `lab/` |
| W11 | Website and community | website, this repository, Discord, campaign | – | `mishmesh-network/website` |
| W12 | Core model and blocks | vocabulary, block manifest, resource arbiter, function engine | – | `docs/architecture/core-model.md`, `spec/`, `agent/` |
| W13 | Image delivery and flasher | automatic image releases, browser-made setup file, Web Serial flasher for radios | W1 | `image/`, website |
| W14 | Emulated test lab | QEMU image boot, `mac80211_hwsim` WiFi, recorded router UIs, CI on every commit | W1, W2 | `lab/` |

## Milestones

| Milestone | When | Content |
|---|---|---|
| M0 | +2 weeks | lab: 3 Boxes, mesh + Yggdrasil + LXMF on a desk |
| M1 | +6 weeks | 5 router drivers, Box Pro image 0.1 |
| M2 | +3 months | pilot in one building, 10 to 30 nodes |
| M3 | +6 months | two islands with a 5 GHz bridge and LoRa, points |
| M4 | +12 months | first city, institutional partner, own Box |
