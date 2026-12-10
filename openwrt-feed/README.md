# OpenWrt package feed

MishMesh packages for **Box Lite** (cheap OpenWrt travel router with two radios) and for **native nodes** (the roughly 13% of routers that can run OpenWrt themselves). Modelled on Freifunk Gluon.

Target: OpenWrt 24.10. Planned packages: `mm-agent`, `mm-mesh` (802.11s + batman-adv profile), `mm-yggdrasil` (config on top of the existing `yggdrasil` package), `mm-portal`, `mm-setup-wizard`.

Use in `feeds.conf`:

```text
src-git mm https://github.com/mishmesh-network/net.git;main
```
