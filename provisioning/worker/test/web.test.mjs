// SPDX-License-Identifier: AGPL-3.0-or-later
// Tests for the browser modules (they use only web platform APIs that Node 20+ has).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash, randomBytes } from 'node:crypto';
import { gunzipSync, gzipSync } from 'node:zlib';
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { Sha256 } from '../../web/js/sha256.js';
import { makePayload, encodeSlot, decodeSlot, SLOT_OFFSET, SLOT_SIZE } from '../../web/js/provision.js';
import { buildImage } from '../../web/js/image.js';
import { isUf2 } from '../../web/js/flasher.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const tool = path.resolve(here, '../../tools/mmn_image.py');

test('sha256 matches node:crypto for many sizes and chunkings', () => {
  for (const n of [0, 1, 55, 56, 63, 64, 65, 119, 120, 1000, 100000]) {
    const data = randomBytes(n);
    const h = new Sha256();
    for (let i = 0; i < n; i += 37) h.update(data.subarray(i, i + 37));
    assert.equal(h.hex(), createHash('sha256').update(data).digest('hex'), `n=${n}`);
  }
});

test('makePayload validates input', async () => {
  const ok = await makePayload({ routerIp: '192.168.1.1', routerUser: 'admin', routerPassword: 'x', country: 'PL', gatewayMac: 'A4-2B-B0-11-22-33' });
  assert.equal(ok.v, 1);
  assert.match(ok.id, /^[a-z2-7]{26}$/);
  assert.equal(ok.bind.gateway_mac, 'a4:2b:b0:11:22:33');
  assert.equal(ok.mode, undefined);
  await assert.rejects(makePayload({ routerIp: '999.1.1.1', routerUser: 'a' }), /router_ip/);
  await assert.rejects(makePayload({ routerIp: '10.0.0.1' }), /router_credentials/);
  await assert.rejects(makePayload({ mode: 'zerotier', zerotierNetwork: 'xyz' }), /zerotier_network/);
  const zt = await makePayload({ mode: 'zerotier', zerotierNetwork: '8056c2e21c000001', panelPassword: 'long-enough-pw' });
  assert.match(zt.panel.password_hash, /^pbkdf2-sha256\$210000\$/);
  assert.equal(zt.router, undefined);
});

test('JS slot == Python slot layout', () => {
  const p = { v: 1, id: 'k7q2m4x5vbn3h6yt', router: { ip: '192.168.1.1', user: 'admin', password: 'zażółć' } };
  const slot = encodeSlot(p);
  assert.equal(slot.length, SLOT_SIZE);
  assert.deepEqual(decodeSlot(slot), p);
  const dir = mkdtempSync(path.join(tmpdir(), 'mmn-'));
  writeFileSync(path.join(dir, 'p.json'), JSON.stringify(p));
  execFileSync('python3', [tool, 'slot', path.join(dir, 'p.json'), path.join(dir, 'p.slot')]);
  const py = readFileSync(path.join(dir, 'p.slot'));
  assert.deepEqual(decodeSlot(new Uint8Array(py)), p);
});

test('buildImage in the "browser" equals python split + original image', async () => {
  const dir = mkdtempSync(path.join(tmpdir(), 'mmn-'));
  const img = Buffer.alloc(6 * 1024 * 1024);
  img.writeUInt8(0x0c, 446 + 4);
  img.writeUInt32LE(8192, 446 + 8);
  img.writeUInt32LE(2048, 446 + 12);
  img[510] = 0x55; img[511] = 0xaa;
  randomBytes(4096).copy(img, img.length - 4096);
  writeFileSync(path.join(dir, 't.img'), img);
  execFileSync('python3', [tool, 'split', path.join(dir, 't.img'), path.join(dir, 'out'), '--name', 't']);

  const files = { 'http://h/images/t.parts.json': readFileSync(path.join(dir, 'out', 't.parts.json')),
    'http://h/images/t.head.img.gz': readFileSync(path.join(dir, 'out', 't.head.img.gz')),
    'http://h/images/t.tail.img.gz': readFileSync(path.join(dir, 'out', 't.tail.img.gz')) };
  const fakeFetch = async (u) => (files[u] ? new Response(files[u]) : new Response('', { status: 404 }));
  const chunks = [];
  const sink = { write: async (b) => void chunks.push(Buffer.from(b)), close: async () => {} };
  const payload = { v: 1, id: 'k7q2m4x5vbn3h6yt', router: { ip: '192.168.1.1', user: 'admin', password: 'changeme123' } };
  let last = 0;
  await buildImage({ partsUrl: 'http://h/images/t.parts.json', payload, sink, fetchImpl: fakeFetch, onProgress: (d) => (last = d) });
  const gz = Buffer.concat(chunks);
  assert.equal(last, gz.length);
  const out = gunzipSync(gz);
  assert.equal(out.length, img.length);
  assert.ok(out.subarray(0, SLOT_OFFSET).equals(img.subarray(0, SLOT_OFFSET)));
  assert.ok(out.subarray(SLOT_OFFSET + SLOT_SIZE).equals(img.subarray(SLOT_OFFSET + SLOT_SIZE)));
  assert.deepEqual(decodeSlot(new Uint8Array(out.subarray(SLOT_OFFSET, SLOT_OFFSET + SLOT_SIZE))), payload);

  // a tampered tail is rejected
  files['http://h/images/t.tail.img.gz'] = gzipSync(Buffer.from('evil'));
  await assert.rejects(buildImage({ partsUrl: 'http://h/images/t.parts.json', payload, sink, fetchImpl: fakeFetch }), /part_sha256/);
});

test('isUf2', () => {
  const blk = new Uint8Array(512);
  const dv = new DataView(blk.buffer);
  dv.setUint32(0, 0x0a324655, true); dv.setUint32(4, 0x9e5d5157, true); dv.setUint32(508, 0x0ab16f30, true);
  assert.ok(isUf2(blk));
  assert.ok(!isUf2(new Uint8Array(512)));
});
