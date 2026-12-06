# Flasher on the Netol Docker Swarm

The container image `ghcr.io/mishmesh-network/mmn-flasher` is built and pushed by
[`flasher-image.yml`](../../../.github/workflows/flasher-image.yml) on every change to
`provisioning/` on `main` (tags `latest` and `sha-<commit>`).

## Traffic path

```text
browser ──HTTPS──> Cloudflare (orange cloud, Full strict) ──> HAProxy on ns2 (TLS, SNI)
        ──HTTP──> Traefik 2.11 entrypoint `web` ──> mmn-flasher_flasher:8080
```

Web Serial, WebUSB and the File System Access API need a secure context, so the page
must be served over HTTPS (it is, at the edge).

## First deploy

1. DNS: `flash.mishmesh.network` proxied (orange cloud) to the same origin as the other Netol services.
2. HAProxy on ns2: add `flash.mishmesh.network` to the frontend that forwards to Traefik, with a
   certificate that covers it (Cloudflare Origin CA for `*.mishmesh.network`, or acme.sh DNS-01).
3. On a Swarm manager: copy this directory and run `sh deploy.sh`.
   It creates `/mnt/gv1/flash.mishmesh.network` (owner uid 1000, mode 700) and deploys the stack.
4. Check: `curl -H 'Host: flash.mishmesh.network' http://<traefik>/healthz` prints `ok`,
   then open <https://flash.mishmesh.network>.

## Update

`TAG=sha-<commit> sh deploy.sh` (or `latest`). Data in `/mnt/gv1/flash.mishmesh.network` survives.

## Data and privacy

- `images/`: copies of the generic image parts from GitHub releases (public), refreshed hourly.
- `drops/`: end-to-end encrypted one-time links; deleted on first read or after their TTL (max 24 h).
- The service writes no access logs. Traefik and HAProxy logs, if enabled, should not keep
  `/api/drop/*` paths longer than 24 h.
