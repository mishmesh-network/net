// SPDX-License-Identifier: AGPL-3.0-or-later
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdtemp, readFile, mkdir, writeFile, stat } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { syncImages } from '../src/sync-images.mjs';

const sha = (b) => createHash('sha256').update(b).digest('hex');

function fakeGitHub(tag, { tamper = false } = {}) {
  const head = Buffer.from('HEAD'.repeat(100));
  const tail = Buffer.from('TAIL'.repeat(1000));
  const name = `mmn-os-${tag}-rpi-arm64`;
  const parts = {
    format: 'mmn-image-parts/1', name, image_size: 1,
    slot: { offset: 1048576, size: 65536, magic: 'MMNPROV1' },
    parts: { head: { file: `${name}.head.img.gz`, size: head.length, sha256: sha(head) },
             tail: { file: `${name}.tail.img.gz`, size: tail.length, sha256: sha(tail) } },
  };
  const files = {
    [`https://dl/${name}.parts.json`]: JSON.stringify(parts),
    [`https://dl/${name}.head.img.gz`]: head,
    [`https://dl/${name}.tail.img.gz`]: tamper ? Buffer.from('evil') : tail,
  };
  const release = {
    tag_name: tag, draft: false, prerelease: true, published_at: '2026-12-06T00:00:00Z',
    assets: Object.keys(files).map((u) => ({ name: u.slice('https://dl/'.length), browser_download_url: u })),
  };
  let downloads = 0;
  const fetchImpl = async (url) => {
    if (url.startsWith('https://api.test/repos/')) return Response.json([release, { tag_name: 'v0.0.1', draft: false, prerelease: false, assets: [] }]);
    if (files[url]) { if (!url.endsWith('.json')) downloads++; return new Response(files[url]); }
    return new Response('', { status: 404 });
  };
  return { fetchImpl, downloads: () => downloads, name };
}

test('sync mirrors parts, writes index, skips unchanged, prunes old', async () => {
  const dir = await mkdtemp(path.join(tmpdir(), 'mmn-sync-'));
  await mkdir(path.join(dir, 'images', 'v0.0.0-old'), { recursive: true });
  const g = fakeGitHub('v0.1.0');
  const idx = await syncImages({ dataDir: dir, api: 'https://api.test', fetchImpl: g.fetchImpl });
  assert.equal(idx.images.length, 1);
  assert.equal(idx.images[0].parts, `images/v0.1.0/${g.name}.parts.json`);
  assert.equal(idx.images[0].board, 'rpi-arm64');
  const written = JSON.parse(await readFile(path.join(dir, 'images', 'index.json'), 'utf8'));
  assert.deepEqual(written.images, idx.images);
  assert.equal(g.downloads(), 2);
  await syncImages({ dataDir: dir, api: 'https://api.test', fetchImpl: g.fetchImpl });
  assert.equal(g.downloads(), 2, 'unchanged parts are not downloaded again');
  await assert.rejects(stat(path.join(dir, 'images', 'v0.0.0-old')));
});

test('sync rejects a tampered part', async () => {
  const dir = await mkdtemp(path.join(tmpdir(), 'mmn-sync-'));
  const g = fakeGitHub('v0.1.0', { tamper: true });
  await assert.rejects(syncImages({ dataDir: dir, api: 'https://api.test', fetchImpl: g.fetchImpl }), /SHA-256/);
  await writeFile(path.join(dir, 'x'), '');
});
