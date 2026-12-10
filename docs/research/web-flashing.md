# Flashing devices from a web page

Research note, 2026-12-04. Input for the MishMesh web flasher ([provisioning](../architecture/provisioning.md)).

## How grid.radio/opengd77 does it

[grid.radio/opengd77](https://grid.radio/opengd77/) is a web CPS (codeplug editor) and firmware updater for DMR radios that run OpenGD77. We read its public page and its JavaScript (plain scripts, no framework, no public repository link found).

| Radio family | MCU / bootloader | Browser API | How the page talks to it |
|---|---|---|---|
| GD-77, GD-77S, DM-1801, RD-5R | NXP MK22, vendor HID bootloader (USB `1fc9:0094`) | **WebHID** (and WebUSB for the running radio) | Vendor HID reports; firmware is encrypted in the browser with the vendor cipher (`mk22_cipher.js`) before upload |
| MD-UV380/390, DM-1701, MD-9600, MD-2017 | STM32, ROM **USB DFU** (`0483:df11`) | **WebUSB** | Standard DFU class requests (`DFU_DNLOAD`, `DFU_GETSTATUS`, mass erase `0x41`) via `controlTransferOut`; firmware encrypted with the per-model vendor cipher (`stm32_ciphers.js`); wrong model choice leaves the radio in DFU mode |
| Baofeng DM-32 / UV008 (C7000) | Vendor serial bootloader (PTT + SK1 at power on) | **Web Serial**, 115200 baud | Erase command `00 FF` + 128-byte header (`OpenDM32\0` + size) + CRC-16/XMODEM, then 1 KiB blocks: `02`, wait `C`, block index and its complement, data, CRC-16, wait `ACK 06`; `04` reboots. Backup/restore of both SPI flash chips works by uploading microcode to the C7000 boot ROM in 256-byte frames `02 cmd sum 03 payload` |

Other design points worth copying:

- **Same-origin firmware library.** Firmware and language packs are fetched from `/opengd77/dl/` with a JSON manifest (`firmware_manifest.json`). Upstream hosts (GitHub releases) do not send CORS headers, so a page cannot download from them directly; a same-origin mirror solves it.
- **Installable page** (service worker), so it works offline after the first visit.
- **Clear device-mode instructions** per model and a "force" option when the bootloader handshake differs.
- **Browsers:** Chrome, Edge, Opera, Brave on desktop. The page states that Firefox and Safari do not support WebUSB (they also lack Web Serial and WebHID). On Windows, MK22 and STM32 radios need the WinUSB driver (Zadig); the serial DM-32 does not. On Linux: udev rules, stop ModemManager, unbind `cdc_acm`.
- **Licence caveat:** OpenGD77 firmware forbids commercial use; irrelevant for MishMesh but a reminder to check each firmware licence before mirroring.

## What MishMesh can flash from a browser

| Target | Possible from a page? | How | Our status |
|---|---|---|---|
| Raspberry Pi SD card / USB SSD | **No.** Browsers have no access to block devices, and WebUSB blocks the mass-storage class | Page builds the personal image; user writes it with Raspberry Pi Imager or balenaEtcher. After flashing, Chromium can write `provision.json` onto the FAT boot partition (File System Access API) | Done (prototype) |
| Raspberry Pi eMMC (Compute Module) / Pi Zero over USB | Partly, in theory | The BCM boot ROM speaks a simple USB protocol (rpiboot). A page could send a small "flasher" OS over WebUSB that exposes a vendor-class endpoint and writes the image it receives. Mass-storage mode (the usual rpiboot path) is blocked by WebUSB. Needs a custom gadget OS and WinUSB on Windows | Research |
| ESP32 family LoRa boards (Heltec, LilyGO T-Beam, T3S3): RNode, Meshtastic, MeshCore | **Yes** | Web Serial + [esptool-js](https://github.com/espressif/esptool-js) (Apache-2.0), same approach as ESP Web Tools and the Meshtastic web flasher | Done (prototype, vendored esptool-js 0.7.1) |
| RP2040, nRF52840 with UF2 bootloader (RAK4631, Pico) | **Yes** | Board in bootloader mode appears as a USB drive with `INFO_UF2.TXT`; the page copies the `.uf2` file (File System Access API). RP2040 also offers the PICOBOOT vendor interface over WebUSB | Done (copy method; to be tested on hardware) |
| nRF52 without UF2 (serial DFU) | Yes, more work | Web Serial + Nordic serial DFU (SLIP) | Later |
| DMR radios (OpenGD77 family) | Yes | As above; link to grid.radio rather than duplicate | Link only |
| Stock routers | **No** | Router firmware upload needs the router's own web UI or TFTP recovery; MishMesh does not flash stock routers by design ([ADR 0002](../adr/0002-stock-router-as-access-point.md)) | Not planned |
| OpenWrt routers | Not directly | `sysupgrade` through LuCI; a page cannot reach a LAN device without CORS | Not planned |

## Browser support summary

| Feature | Chrome / Edge / Opera (desktop) | Firefox | Safari | Chrome on Android |
|---|---|---|---|---|
| Build and download personal image | Yes (streams to disk) | Yes (in memory, then saved) | Yes (in memory) | Yes |
| Write settings onto a card (folder access) | Yes | No | No | No |
| Web Serial (ESP32) | Yes | No | No | Partly (support for USB serial on Android is recent; to be tested) |
| WebUSB / WebHID | Yes | No | No | WebUSB yes, WebHID no |
| UF2 copy | Yes | No (download the file and drag it) | No (same) | No |
