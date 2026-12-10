// SPDX-License-Identifier: GPL-3.0-or-later
// Device flashers that work from a browser:
//  - ESP32 family (Web Serial + esptool-js): LoRa boards for RNode, Meshtastic,
//    MeshCore and future MishMesh gateway firmware.
//  - UF2 boards (RP2040, nRF52840 with UF2 bootloader): the board shows up as
//    a USB drive; we copy the .uf2 file onto it (File System Access API).
// What a browser cannot do (SD cards, eMMC, router firmware) is documented in
// docs/research/web-flashing.md.

export function capabilities() {
  const n = globalThis.navigator ?? {};
  return {
    serial: 'serial' in n,
    usb: 'usb' in n,
    hid: 'hid' in n,
    saveFile: typeof globalThis.showSaveFilePicker === 'function',
    pickDir: typeof globalThis.showDirectoryPicker === 'function',
    compression: typeof globalThis.CompressionStream === 'function',
    secure: globalThis.isSecureContext === true,
  };
}

/** Load a firmware binary from the same-origin mirror and check its SHA-256. */
export async function fetchFirmware(entry, fetchImpl = fetch) {
  const r = await fetchImpl(entry.url);
  if (!r.ok) throw new Error(`fw_http_${r.status}`);
  const data = new Uint8Array(await r.arrayBuffer());
  if (entry.sha256) {
    const d = new Uint8Array(await crypto.subtle.digest('SHA-256', data));
    const hex = Array.from(d, (b) => b.toString(16).padStart(2, '0')).join('');
    if (hex !== entry.sha256) throw new Error('fw_sha256');
  }
  return data;
}

/**
 * Flash an ESP32-family board.
 * files: [{ data: Uint8Array, address: number }]
 * log: (line) => void ; progress: (fraction 0..1) => void
 */
export async function flashEsp32({ files, eraseAll = false, baudrate = 921600, log = () => {}, progress = () => {} }) {
  const { ESPLoader, Transport } = await import('../vendor/esptool-js-0.7.1.mjs');
  const port = await navigator.serial.requestPort();
  const transport = new Transport(port, false);
  const terminal = { clean() {}, writeLine: log, write: log };
  try {
    const loader = new ESPLoader({ transport, baudrate, terminal });
    const chip = await loader.main();
    log(`Connected: ${chip}`);
    const total = files.reduce((s, f) => s + f.data.length, 0);
    const before = files.map((_, i) => files.slice(0, i).reduce((s, f) => s + f.data.length, 0));
    await loader.writeFlash({
      fileArray: files,
      flashMode: 'keep',
      flashFreq: 'keep',
      flashSize: 'keep',
      eraseAll,
      compress: true,
      reportProgress: (i, written, size) => progress((before[i] + (written / size) * files[i].data.length) / total),
    });
    await loader.after('hard_reset');
    log('Done. The board is restarting.');
    return chip;
  } finally {
    await transport.disconnect().catch(() => {});
  }
}

/** Is this a UF2 file? (magic numbers from the UF2 spec) */
export function isUf2(data) {
  if (data.length < 512 || data.length % 512) return false;
  const dv = new DataView(data.buffer, data.byteOffset);
  return dv.getUint32(0, true) === 0x0a324655 && dv.getUint32(4, true) === 0x9e5d5157 && dv.getUint32(508, true) === 0x0ab16f30;
}

/** Copy a UF2 file to a board in bootloader mode (drive RPI-RP2, *BOOT, ...). */
export async function flashUf2(data, fileName = 'firmware.uf2') {
  if (!isUf2(data)) throw new Error('not_uf2');
  const dir = await window.showDirectoryPicker({ id: 'mm-uf2', mode: 'readwrite' });
  let info = false;
  for await (const name of dir.keys()) if (name.toUpperCase() === 'INFO_UF2.TXT') info = true;
  if (!info) throw new Error('not_uf2_drive');
  const fh = await dir.getFileHandle(fileName, { create: true });
  const w = await fh.createWritable();
  await w.write(data);
  await w.close(); // the board reboots by itself once the last block arrives
}
