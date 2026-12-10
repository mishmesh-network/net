// SPDX-License-Identifier: GPL-3.0-or-later
// Builds a personal MishMesh image in the browser: head.gz + gzip(slot) + tail.gz.
// The router password never leaves this page: the server only serves the
// generic, public parts.

import { encodeSlot, gzip } from './provision.js';
import { Sha256 } from './sha256.js';

/** Fetch and sanity-check the parts manifest of one image. */
export async function loadParts(partsUrl, fetchImpl = fetch) {
  const r = await fetchImpl(partsUrl, { cache: 'no-cache' });
  if (!r.ok) throw new Error(`parts_http_${r.status}`);
  const m = await r.json();
  // 'mmn-image-parts/1' is the same format, written by releases up to 0.0.2.
  if (m.format !== 'mm-image-parts/1' && m.format !== 'mmn-image-parts/1') throw new Error('parts_format');
  if (m.slot?.offset !== 1048576 || m.slot?.size !== 65536) throw new Error('parts_slot');
  return { manifest: m, base: new URL('.', new URL(partsUrl, globalThis.location?.href ?? 'http://localhost/')).href };
}

async function pipePart(url, expect, sink, fetchImpl, onBytes) {
  const r = await fetchImpl(url);
  if (!r.ok || !r.body) throw new Error(`part_http_${r.status}`);
  const h = new Sha256();
  const reader = r.body.getReader();
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    h.update(value);
    await sink.write(value);
    onBytes(value.length);
  }
  if (h.hex() !== expect.sha256) throw new Error('part_sha256');
}

/**
 * Write the personal image to sink ({write(Uint8Array), close(), abort()}).
 * onProgress(doneBytes, totalBytes) is called as compressed bytes flow.
 */
export async function buildImage({ partsUrl, payload, sink, onProgress = () => {}, fetchImpl = fetch }) {
  const { manifest, base } = await loadParts(partsUrl, fetchImpl);
  const slotGz = await gzip(encodeSlot(payload));
  const { head, tail } = manifest.parts;
  const total = head.size + slotGz.length + tail.size;
  let done = 0;
  const tick = (n) => onProgress((done += n), total);
  try {
    await pipePart(new URL(head.file, base).href, head, sink, fetchImpl, tick);
    await sink.write(slotGz);
    tick(slotGz.length);
    await pipePart(new URL(tail.file, base).href, tail, sink, fetchImpl, tick);
    await sink.close();
  } catch (e) {
    await sink.abort?.(e);
    throw e;
  }
  return { name: `${manifest.name}-${payload.node?.name || payload.id.slice(0, 6)}.img.gz`, size: total };
}

/** Streams straight to disk (Chromium: File System Access API). */
export async function fileSink(suggestedName) {
  const handle = await window.showSaveFilePicker({
    suggestedName,
    types: [{ description: 'Disk image (gzip)', accept: { 'application/gzip': ['.gz'] } }],
  });
  const w = await handle.createWritable();
  return { write: (b) => w.write(b), close: () => w.close(), abort: () => w.abort() };
}

/** Fallback for Firefox/Safari: collect a Blob (browsers spill large blobs to disk). */
export function blobSink(name) {
  const chunks = [];
  return {
    write: async (b) => void chunks.push(b),
    close: async () => {
      const url = URL.createObjectURL(new Blob(chunks, { type: 'application/gzip' }));
      const a = Object.assign(document.createElement('a'), { href: url, download: name });
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    },
    abort: async () => void (chunks.length = 0),
  };
}

/**
 * Write provision.json onto the FAT boot partition of a freshly flashed card
 * (Chromium only). The user picks the "bootfs" drive in the dialog.
 */
export async function writeToBootPartition(payload) {
  const dir = await window.showDirectoryPicker({ id: 'mm-bootfs', mode: 'readwrite' });
  let looksLikeBoot = false;
  for await (const name of dir.keys()) {
    if (name === 'config.txt' || name === 'cmdline.txt') looksLikeBoot = true;
  }
  if (!looksLikeBoot) throw new Error('not_bootfs');
  const mm = await dir.getDirectoryHandle('mm', { create: true });
  const fh = await mm.getFileHandle('provision.json', { create: true });
  const w = await fh.createWritable();
  await w.write(JSON.stringify(payload, null, 2) + '\n');
  await w.close();
}
