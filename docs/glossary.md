# Glossary

| Term | Meaning |
|---|---|
| MMN | MishMesh Network |
| Box | MMN microcomputer attached to a router: Box Lite (OpenWrt) or Box Pro (Raspberry Pi class) |
| mmn-agent | Go daemon on every Box |
| Leaf | Box that serves its cell but does not mesh, used in dense areas |
| Spot, Anchor, Core, Gate, Bridge, Island, Region | Elements of the network, see [node roles](architecture/node-roles.md) |
| client, ap, manager, bridge, gateway | Functions an element performs, see [core model](architecture/core-model.md) |
| Capability | What a device's hardware can do (`wifi-ap`, `wifi-mesh`, `lora`...); functions are derived from capabilities |
| Block | A technology added to a Box through a manifest (`link`, `ap-driver`, `gateway`, `service`, `provisioner`) |
| Provisioner | A block that brings router data to the Box: setup hotspot, LAN panel, SD-card file, Improv, remote panel |
| 802.11s | IEEE WiFi mesh standard |
| batman-adv | Layer-2 mesh routing protocol in the Linux kernel |
| Reticulum (RNS) | Cryptography-based networking stack for any medium |
| LXMF | Messaging format and router on top of Reticulum |
| Yggdrasil | End-to-end encrypted IPv6 overlay network |
| ADR / RFC | Architecture Decision Record / Request for Comments |
