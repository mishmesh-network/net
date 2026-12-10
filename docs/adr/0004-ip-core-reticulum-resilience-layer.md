# 0004. IP core, Reticulum as resilience layer

- Status: Proposed (recommended by the Reticulum deep analysis, awaiting founder confirmation)
- Date: 2026-11-28

## Context

MishMesh must carry ordinary TCP/UDP traffic from unmodified phones and laptops at WiFi speeds across dense meshes of many thousands of Boxes, and still deliver messages when only LoRa or radio links exist. Reticulum fits the second need very well but not the first: it does not carry IP, uses a 500-byte MTU and a Python stack, has a single maintainer, a public mirror only, and a non-OSI licence since 2025.

## Decision

- Core: **IP**. 802.11s (forwarding off) + batman-adv inside an island on a dedicated 5 GHz channel; **Yggdrasil** between islands and regions, with addresses derived from keys (`200::/8` nodes, `300::/8` client `/64` per Box); WireGuard for bridges over the internet.
- Resilience layer: **unmodified Reticulum** (`rnsd` + LXMF) as an optional package from the first pilot, running over the IP core and over RNode LoRa on Anchors.
- Agent in **Go** (matches Yggdrasil, single binary, runs on OpenWrt).

## Consequences

- All existing apps work; throughput limited by radio physics, not by the stack.
- Two stacks to operate, but on the same hardware.
- Reticulum stays replaceable (Reticulum-Go, microReticulum, RetiNet).
- See [ADR 0005](0005-own-repository-no-fork.md) for licensing and AI rules.
