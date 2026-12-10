# 0007. Box Pro OS image: official base image customised in a chroot

- Status: Proposed
- Date: 2026-12-04

## Context

Testers need a ready image for Raspberry Pi first, and later for other popular boards (Orange Pi, Radxa, x86 mini PCs). The image must be built automatically on every release, be small to maintain, keep vendor kernels and firmware working, and leave the 1 MiB provisioning slot used by the web image generator untouched. Options considered:

| Option | For | Against |
|---|---|---|
| **pi-gen** (builds Raspberry Pi OS from scratch) | official tool, full control | Raspberry Pi only, 30 to 60 min builds, we would maintain stages that Raspberry Pi already maintains |
| **rpi-image-gen** (new Raspberry Pi tool) | official, declarative | Raspberry Pi only, young |
| **debos / mkosi / Armbian build** | general | slower, more to maintain, vendor kernels need extra work |
| **Customise the official image in a chroot** | uses the vendor's tested kernel, firmware and bootloader; about 3 minutes; the same script works for any Debian-family board image; Raspberry Pi Imager customisation (cloud-init) keeps working | not bit-for-bit reproducible (packages come from the live archive) |

## Decision

Build the image by downloading the board's official base image (pinned by SHA256 in `image/boards/<board>.env`), installing `mm-agent` and MishMesh packages in a chroot (native on arm64 runners, `qemu-user-static` elsewhere), and publishing it from GitHub Actions on every release with checksums, a package list, a Raspberry Pi Imager entry and Sigstore build attestations.

## Consequences

- New boards are a small board file, not a new build system.
- We depend on the vendor's image quality and release cadence; bumping the base is a one-line change reviewed like code.
- Reproducibility is "same inputs, recorded outputs" (`packages.tsv`), not bit-for-bit. Revisit when A/B updates (RAUC or SWUpdate) land.
