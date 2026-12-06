# Provisioning: personal images and the web flasher

Status: **prototype** (code in [`provisioning/`](https://github.com/mishmesh-network/net/tree/main/provisioning), not deployed).
Role names follow the current working set (client, AP, manager, island, bridge); the final names are decided in the core model work.

## Goal

A tester with **any router** and a Raspberry Pi should go from "nothing" to a working MMN Box with as few steps as possible:

1. Open the flasher page, type the router address, user and password.
2. Download a personal image (or write a settings file onto a card).
3. Flash the card with Raspberry Pi Imager, plug the Box into the router with a cable, power on.

The Box logs in to the router, turns it into an MMN access point and **changes the router admin password to a random one** that it keeps encrypted on the device.

## Key decision: the router password never reaches our servers

The founder's proposal was: the user types router credentials on our website, the server generates a personal image bound to that router and returns a short-lived link. We keep the user experience but move the work **into the browser**:

| | Server-side generation | **Browser-side generation (chosen)** |
|---|---|---|
| Where the password goes | Our server (must be trusted, logged nowhere, deleted on time) | Stays in the user's browser |
| Server cost per image | Decompress and recompress ~1 to 3 GB, or store per-user copies | None; the server only serves public generic parts |
| Breach impact | Every router password typed in the retention window | No passwords to steal |
| Matches [security.md](security.md) ("credentials never uploaded") | No | Yes |
| Short-lived link | Native | Optional, **end-to-end encrypted** (see below) |

### How a personal image is built without recompression

Every MMN image reserves a **64 KiB provisioning slot at byte offset 1 MiB**, in the gap before the first partition (the Raspberry Pi image starts partition 1 at 8 MiB). The release pipeline publishes the image in three parts:

```text
<name>.head.img.gz   bytes 0 .. 1 MiB            (gzip)
<name>.tail.img.gz   bytes 1 MiB + 64 KiB .. end  (gzip)
<name>.parts.json    sizes and SHA-256 of each part
```

gzip allows several members in one file, and decompressors (gunzip, libarchive used by Raspberry Pi Imager, Node zlib used by balenaEtcher) output them back to back. The page builds:

```text
personal.img.gz = head.img.gz + gzip(slot with payload) + tail.img.gz
```

It streams the parts straight to disk (File System Access API in Chromium, a Blob elsewhere) and checks the SHA-256 of each part on the fly. CPU cost: compressing 64 KiB. This is verified in CI by `provisioning/tests` (including libarchive) and `provisioning/worker/test`.

Slot format: magic `MMNPROV1`, u32 little-endian length, UTF-8 JSON ([schema `provision.v1.json`](https://github.com/mishmesh-network/net/blob/main/provisioning/schema/provision.v1.json)), zero padding. The same JSON can instead be copied to `/boot/firmware/mmn/provision.json`. On first boot `mmn-agent` reads the slot, then the file ([`agent/internal/provision`](https://github.com/mishmesh-network/net/tree/main/agent/internal/provision)), applies the settings and erases both.

## Delivery modes

| Mode | What the user does | Needs | Password exposure |
|---|---|---|---|
| **A. Personal image** (default) | "Download my image", flash with Imager or Etcher | Any modern browser | Only in the downloaded file until first boot |
| **B. Settings onto a flashed card** | Flash the generic image, then "Write settings to a flashed SD card" (or copy `provision.json` by hand) | Chrome, Edge or Opera for the direct write; any browser for the file | Same as A |
| **C. 1-hour link** | "Create a link", open it on another device (or send it to a helper), then A or B | Any browser; our drop API | Server stores only AES-256-GCM ciphertext; the key is in the URL fragment, which browsers never send to the server |
| **D. Local panel** | Generic image, Box on the router by cable, open `http://mmn-setup.local` from a computer in the same network, type the router login there | No internet | Only on the local network |
| **E. Remote panel over ZeroTier** | Generic image with a ZeroTier network id (from the page), Box joins, an operator types the router login remotely | Internet at the Box; a ZeroTier controller | The controller operator can reach every Box in that network; opt-in only |

Modes D and E are implemented in the Box image (`mmn-agent boot` and the local panel); the flasher page only writes their settings (`mode`, `zerotier_network`, `panel.password_hash`).

## Binding to one router

"The image must not work elsewhere" is handled in layers. Being honest about what each layer gives:

1. **Optional MAC binding.** If the user types the MAC printed on the router label, the Box applies the payload only when the router at the given IP answers ARP with a MAC from the same vendor prefix and within ±4 of the label value (label and LAN MAC often differ by a few units). Without a MAC, the Box binds to the first router it sees (trust on first use) and stores that MAC.
2. **Expiry.** `not_after` (24 h, 7 days or 30 days). Checked when the Box knows the time (NTP, or the router's HTTP `Date` header). A Pi without a clock and without either source cannot check it.
3. **Consumed on first boot.** The slot and file are erased after a successful apply; a copied card is then empty.
4. **Password rotation.** After the first login the Box replaces the router admin password with a random one (unless the user opts out). A leaked image then holds a password that no longer works. This is the layer that actually protects the user.

The payload is not encrypted inside the image: a key stored in the same image, or derived from a 48-bit MAC, would only be obfuscation. We say so in the docs and on the page rather than promise more.

## Short-link service (mode C)

- `POST /api/drop` takes `{v, iv, ct, ttl}` (ciphertext at most 16 KiB, TTL 5 min to 24 h, default 1 h), returns a random 130-bit id.
- `GET /api/drop/:id` returns the ciphertext **once** and deletes it; expired drops return 410 and are deleted. A cron job deletes unread expired drops; an R2 lifecycle rule (1 day) is the backstop.
- No request logging (Workers observability off), no cookies, per-IP rate limit, strict CSP, `Referrer-Policy: no-referrer`; the page removes the key from the address bar after reading it.
- Known limit: R2 has no atomic read-and-delete, so two requests in the same few milliseconds could both read a drop. Both would still need the key from the link. A Durable Object can close this if needed.

## Threat model (short)

| Threat | Mitigation |
|---|---|
| Our server or CDN is compromised and serves malicious JS that exfiltrates passwords | CSP `connect-src 'self'`, no third-party scripts (esptool-js is vendored), no build step so the served files can be compared with the repository; long term: signed releases of the page |
| Tampered image parts | SHA-256 per part from `parts.json`, checked while streaming; `parts.json` will be signed with the MMN release key (with the image pipeline) |
| Lost or shared SD card before first boot | Expiry, MAC binding, then rotation; tell the user to flash right away |
| Someone else's Box on my router | Needs the router password, which only the owner has |
| Link sent over an insecure channel | Page warns; one-time use; 1 h default TTL |
| ZeroTier operator abuse | Off by default; separate network per group; documented trade-off |

## Deployment

- **Netol Docker Swarm (chosen 2026-12-06):** the same code runs on Node (`server-node.mjs`) in a container, storage on Gluster, hostname `flash.mishmesh.network` behind Cloudflare, HAProxy and Traefik. The container image is built by `flasher-image.yml` on every change on `main`. The server mirrors image parts from GitHub releases into its own storage every hour (browsers cannot download release assets directly). Steps: [`provisioning/deploy/swarm/README.md`](https://github.com/mishmesh-network/net/blob/main/provisioning/deploy/swarm/README.md).
- **Cloudflare (alternative):** one Worker with static assets, R2 buckets `mmn-flasher-drops` and `mmn-images`, rate-limit binding, cron. Config: `provisioning/worker/wrangler.toml`; workflow `flasher-deploy.yml` is manual only and needs the `production` environment approval.

## Scenarios

How a person can join MMN, from simplest to most advanced. "Image" means the MMN OS image for a Raspberry Pi class computer (Box).

| # | Hardware | Role(s) | Setup path | Internet needed | Status |
|---|---|---|---|---|---|
| 1 | Any stock router + Raspberry Pi by Ethernet | AP (router), Box drives it | Mode A or B with router login | Only to download | Prototype |
| 2 | Stock router + Pi, user prefers not to type the password on a website | AP | Mode D: local panel `mmn-setup.local` | No | Image work |
| 3 | Pi far away, helper configures | AP | Mode E (ZeroTier) or mode C link | Yes | Image work / prototype |
| 4 | Pi with one WiFi card that supports AP and mesh (e.g. MT7612U) | AP + manager | Mode A/B, no router section (mode `lan`) | Only to download | Planned |
| 5 | Pi with two or more radios or Ethernet ports | Bridge between islands | Mode A/B, roles `bridge` | No | Planned |
| 6 | Pi + Bluetooth + MeshCore or Meshtastic LoRa board | Gateway (radio to IP) | Flash the LoRa board on the "LoRa" tab, then mode A/B with role `gateway` | No | Flasher prototype |
| 7 | Old Android phone | Manager of a LoRa device, or hotspot AP | Phone app (see [old phones](../guides/old-phones.md)) | No | Planned |
| 8 | Router that runs OpenWrt | Native node (no Box) | OpenWrt package feed; router firmware is not flashed from the browser | Only to download | Planned |
| 9 | Pi Zero 2 W or Compute Module without a card reader | Box | USB boot (rpiboot) from a desktop tool; see [web flashing research](../research/web-flashing.md) | Only to download | Research |
| 10 | Lab / CI | Any | Emulated Box (QEMU) boots the image with a test payload | No | CI work |
