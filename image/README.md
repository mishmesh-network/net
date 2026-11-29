# Box Pro system image

Debian/Armbian-based image for **Box Pro** (Raspberry Pi 4/5 or similar + USB WiFi adapter with mesh support, MediaTek MT7612U / MT7921AU, mt76 driver). Box Lite and native nodes use the [OpenWrt feed](../openwrt-feed/README.md).

Planned: automated reproducible build, A/B updates (RAUC or SWUpdate) signed by MMN with rollback, first-boot wizard, `mmn-agent`, router drivers with a headless browser, batman-adv, Yggdrasil, WireGuard, optional `rnsd` + LXMF, local services.

Realtek-based adapters usually do not support mesh mode; the list of tested adapters lives in [docs/guides/hardware.md](../docs/guides/hardware.md).
