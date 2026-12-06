# Provisioning: image generator and web flasher

Prototype of the MMN flasher page (proposed at `flash.mishmesh.network`). Design and security: [docs/architecture/provisioning.md](../docs/architecture/provisioning.md). Research on flashing from browsers: [docs/research/web-flashing.md](../docs/research/web-flashing.md).

```text
provisioning/
├── schema/provision.v1.json   First-boot payload schema (shared with mmn-agent)
├── tools/mmn_image.py         Split a release image into head/tail parts; build or read a personal image
├── tests/                     pytest for the tool + shared JSON fixtures
├── web/                       Static page (no build step): personal image builder, ESP32 / UF2 flasher, EN/PL
│   ├── js/                    provision, image, drop (E2E links), flasher, sha256, app, i18n
│   ├── vendor/                esptool-js 0.7.1 (Apache-2.0), vendored so the page loads no third-party scripts
│   ├── firmware/manifest.json Firmware list (entries disabled until tested on hardware)
│   └── images/index.json      Published images (filled by the release workflow)
├── worker/                    Cloudflare Worker: drop API, image/firmware files from R2, static assets
│   ├── server-node.mjs        Same Worker on Node.js for Docker / Netol Swarm
│   └── test/                  node --test (worker + browser modules)
├── Dockerfile                 Self-hosted container
└── deploy/swarm/stack.yml     Netol Docker Swarm stack (Traefik, Gluster)
```

## Run locally

```sh
# 1. a demo image split into parts (any .img whose first partition starts at >= 2 MiB)
python3 provisioning/tools/mmn_image.py split my.img /tmp/mmn-data/images --name mmn-os-dev-rpi-arm64
cat > /tmp/mmn-data/images/index.json <<'EOF'
{ "format": "mmn-image-index/1", "images": [ { "title": "Dev image", "version": "dev",
  "name": "mmn-os-dev-rpi-arm64", "board": "rpi-arm64", "parts": "images/mmn-os-dev-rpi-arm64.parts.json" } ] }
EOF
# 2. server
cd provisioning/worker && PORT=8787 DATA_DIR=/tmp/mmn-data node server-node.mjs
# open http://localhost:8787 (localhost counts as a secure context, so Web Serial works)
```

Tests: `python3 -m pytest provisioning/tests` and `cd provisioning/worker && npm test`. The Go reader is tested with `cd agent && go test ./internal/provision/...`.

## Release pipeline contract (with `image/`)

The image build must keep bytes `1 MiB .. 1 MiB + 64 KiB` zero and outside every partition. After building, run:

```sh
python3 provisioning/tools/mmn_image.py split mmn-os-$VERSION-rpi-arm64.img dist --name mmn-os-$VERSION-rpi-arm64
```

and upload `dist/*.head.img.gz`, `*.tail.img.gz`, `*.parts.json` to the `mmn-images` bucket under `images/`, then add the entry to `images/index.json`.

## Deploy

### Netol Docker Swarm (chosen 2026-12-06)

The container is built and pushed to `ghcr.io/mishmesh-network/mmn-flasher:{latest,<sha12>}` by the **Provisioning** workflow on every push to `main` that touches `provisioning/`. The stack in [`deploy/swarm/`](deploy/swarm/) has two services:

| Service | What it does |
|---|---|
| `flasher` | the web page and the short-link API on port 8080, behind Traefik (`Host(flash.mishmesh.network)`, entrypoint `web`, network `PROXY_NETOL_PROD`) |
| `sync` | every hour copies `*.head.img.gz`, `*.tail.img.gz` and `*.parts.json` of the 3 newest MMN OS releases from GitHub into `/data/images/`, checks their SHA-256 and writes `images/index.json` (browsers cannot read GitHub release assets directly) |

Data: `/mnt/gv1/flash.mishmesh.network` (Gluster), owned by uid 1000. About 3 GB per kept release.

One-time setup:

1. DNS: `flash.mishmesh.network` proxied (orange cloud) to the same origin as `chat.mishmesh.network`.
2. HAProxy on the edge: route the host to the Swarm Traefik like the other `*.mishmesh.network` hosts (TLS with the Cloudflare Origin certificate).
3. GHCR package `mmn-flasher` public, or `docker login ghcr.io` on the manager (the stack uses `--with-registry-auth`).

Deploy or update, on a manager: `provisioning/deploy/swarm/deploy.sh [TAG]`. Check: `curl -fsS https://flash.mishmesh.network/images/index.json`.

### Cloudflare Workers (alternative)

1. Create R2 buckets `mmn-flasher-drops` (lifecycle rule: delete prefix `drops/` after 1 day) and `mmn-images`.
2. Add repository secrets `CLOUDFLARE_API_TOKEN` (Workers + R2 edit) and `CLOUDFLARE_ACCOUNT_ID`, and a `production` environment with a required reviewer.
3. Run the **Deploy web flasher (manual)** workflow with target `cloudflare`. The custom domain in `wrangler.toml` is created on the first deploy.

## Licence

| Path | Licence |
|---|---|
| `worker/`, `deploy/` (network service) | [AGPL-3.0-or-later](worker/LICENSE) |
| `schema/` | [Apache-2.0](schema/LICENSE) |
| `web/`, `tools/`, `tests/`, `Dockerfile` | [GPL-3.0-or-later](../LICENSE) |
| `web/vendor/esptool-js-*` | Apache-2.0 (third party, see [NOTICE](../NOTICE)) |

The flasher page links to this source, which is how a hosted copy meets AGPL section 13. Keep that link if you run a modified copy. See [LICENSING.md](../LICENSING.md).
