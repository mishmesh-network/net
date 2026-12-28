# What this repository does and how to use it

!!! warning "Pre-alpha"
    As of 2026-12-04 there is **no installable release** yet. This page says honestly what exists today and what comes next.

## What it contains today

| Directory | What is there now | Status |
|---|---|---|
| `docs/` | architecture, [core model](../architecture/core-model.md), [deployment scenarios](../architecture/deployment-scenarios.md), ADRs, guides; published with MkDocs | design |
| `spec/` | block manifest schema (`mm-block/1`) and example blocks | draft |
| `agent/` | `mm-agent` in Go: vocabulary and function derivation (`internal/model`), leaf/mesh decision (`internal/role`); the binary only prints its version | skeleton |
| `drivers/` | Python package for stock router drivers: the target router settings (`RouterPlan`) with validation | skeleton |
| `image/` | plan for the Box Pro (Raspberry Pi) image | planned, separate workstream |
| `openwrt-feed/` | plan for Box Lite and native OpenWrt nodes | planned |
| `mesh/`, `rns/` | reference network settings, Reticulum notes | reference |
| `services/` | portal and gateways plans | planned |
| `lab/` | test bench and emulator plans | planned, separate workstream |
| `.github/workflows/` | CI (Go tests and cross-compile for arm64/arm/mipsle/amd64, Python lint and tests, docs build, manifest validation, Reticulum-code policy), docs to GitHub Pages and Cloudflare Pages ([docs hosting](docs-hosting.md)), release-please versioning | working |

## How to use it today

- **Read**: start with the [core model](../architecture/core-model.md) and the [scenarios](../architecture/deployment-scenarios.md).
- **Build and test the agent**: `cd agent && go test ./... && go build ./cmd/mm-agent`.
- **Test the drivers package**: `cd drivers && pip install -e ".[dev]" && pytest`.
- **Write a block**: copy a manifest from `spec/blocks/` and validate it against `spec/block-manifest.schema.json`.
- **Discuss**: [GitHub Discussions](https://github.com/mishmesh-network/net/discussions), [chat](https://chat.mishmesh.network).

## What comes next

1. Box Pro image for Raspberry Pi built automatically on every release (download as `.img.xz`).
2. Setup hotspot and LAN panel in the image (scenarios S1, S6, S14).
3. Emulated tests of every commit (QEMU for the image, `mac80211_hwsim` for virtual WiFi AP, client and mesh).
4. Web page with image download, the browser-made setup file and Web Serial flashing for radios.
