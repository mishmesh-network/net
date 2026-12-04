// SPDX-License-Identifier: AGPL-3.0-or-later
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, mkdir, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import worker, { handle, sweep } from '../src/index.mjs';
import { FsBucket } from '../src/fsstore.mjs';
import { createDrop, openDrop, parseDropHash } from '../../web/js/drop.js';

async function env() {
  const dir = await mkdtemp(path.join(tmpdir(), 'mmn-'));
  const b = new FsBucket(dir);
  return { DROPS: b, IMAGES: b, dir };
}

// fetch implementation that calls the worker directly
const via = (e, now) => async (url, init) => handle(new Request(new URL(url, 'https://flash.test'), init), e, now ?? Date.now());

const payload = { v: 1, id: 'k7q2m4x5vbn3h6yt', router: { ip: '192.168.1.1', user: 'admin', password: 'changeme123' } };

test('drop: end-to-end encrypted, one-time', async () => {
  const e = await env();
  const d = await createDrop(payload, { fetchImpl: via(e), origin: 'https://flash.test' });
  const ref = parseDropHash(new URL(d.url).hash);
  assert.ok(ref);
  // the server copy must not contain the password in clear text
  const stored = await (await e.DROPS.get(`drops/${ref.id}`)).text();
  assert.ok(!stored.includes('changeme123'));
  assert.ok(!stored.includes(ref.key));
  assert.deepEqual(await openDrop(ref, { fetchImpl: via(e) }), payload);
  await assert.rejects(openDrop(ref, { fetchImpl: via(e) }), /drop_gone/);
});

test('drop: wrong key fails, expiry returns 410 and deletes', async () => {
  const e = await env();
  const d = await createDrop(payload, { fetchImpl: via(e), origin: 'https://x', ttl: 300 });
  const ref = parseDropHash(new URL(d.url).hash);
  const bad = { ...ref, key: 'A'.repeat(43) };
  await assert.rejects(openDrop(bad, { fetchImpl: via(e) }), /drop_key/);
  // that read consumed it
  await assert.rejects(openDrop(ref, { fetchImpl: via(e) }), /drop_gone/);

  const d2 = await createDrop(payload, { fetchImpl: via(e), origin: 'https://x', ttl: 300 });
  const ref2 = parseDropHash(new URL(d2.url).hash);
  const later = Date.now() + 301 * 1000;
  const r = await handle(new Request(`https://x/api/drop/${ref2.id}`), e, later);
  assert.equal(r.status, 410);
  assert.equal(await e.DROPS.get(`drops/${ref2.id}`), null);
});

test('drop: input validation', async () => {
  const e = await env();
  const post = (body, ct = 'application/json') =>
    handle(new Request('https://x/api/drop', { method: 'POST', headers: { 'content-type': ct }, body }), e);
  assert.equal((await post('{}')).status, 400);
  assert.equal((await post('nope')).status, 400);
  assert.equal((await post('{}', 'text/plain')).status, 415);
  assert.equal((await post(JSON.stringify({ v: 1, iv: 'a'.repeat(16), ct: 'b'.repeat(40000) }))).status, 413);
  assert.equal((await post(JSON.stringify({ v: 1, iv: 'a'.repeat(16), ct: '<script>' + 'b'.repeat(30) }))).status, 400);
  assert.equal((await handle(new Request('https://x/api/drop/../../etc'), e)).status, 404);
  assert.equal((await handle(new Request('https://x/api/drop/UPPERCASE'), e)).status, 404);
});

test('sweep removes only expired drops', async () => {
  const e = await env();
  const now = Date.now();
  await e.DROPS.put('drops/aaaaaaaaaaaaaaaaaaaaaaaaaa', '{}', { customMetadata: { expires: String(now - 1) } });
  await e.DROPS.put('drops/bbbbbbbbbbbbbbbbbbbbbbbbbb', '{}', { customMetadata: { expires: String(now + 60000) } });
  assert.equal(await sweep(e, now), 1);
  assert.ok(await e.DROPS.get('drops/bbbbbbbbbbbbbbbbbbbbbbbbbb'));
});

test('images: served with range, drops never exposed, security headers', async () => {
  const e = await env();
  await mkdir(path.join(e.dir, 'images'), { recursive: true });
  await writeFile(path.join(e.dir, 'images', 'x.head.img.gz'), Buffer.from('0123456789'));
  const full = await worker.fetch(new Request('https://x/images/x.head.img.gz'), e);
  assert.equal(full.status, 200);
  assert.equal(await full.text(), '0123456789');
  assert.match(full.headers.get('content-security-policy'), /default-src 'self'/);
  const part = await handle(new Request('https://x/images/x.head.img.gz', { headers: { range: 'bytes=2-4' } }), e);
  assert.equal(part.status, 206);
  assert.equal(await part.text(), '234');
  assert.equal(part.headers.get('content-range'), 'bytes 2-4/10');
  await e.DROPS.put('drops/cccccccccccccccccccccccccc', 'secret', {});
  assert.equal((await handle(new Request('https://x/images/../drops/cccccccccccccccccccccccccc'), e)).status, 404);
});
