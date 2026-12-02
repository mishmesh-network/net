# OpenWrt package feed

MMN packages for **Box Lite** (cheap OpenWrt travel router with two radios) and for **native nodes** (the roughly 13% of routers that can run OpenWrt themselves). Modelled on Freifunk Gluon.

Target: OpenWrt 24.10. Planned packages: `mmn-agent`, `mmn-mesh` (802.11s + batman-adv profile), `mmn-yggdrasil` (config on top of the existing `yggdrasil` package), `mmn-portal`, `mmn-setup-wizard`.

Use in `feeds.conf`:

```text
src-git mmn https://github.com/mishmesh-network/net.git;main
```
