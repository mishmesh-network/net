// SPDX-License-Identifier: AGPL-3.0-or-later
import { test } from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';
import { createHash } from 'node:crypto';
import { mkdtemp, readFile, readdir, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';

const sha = (b) => createHash('sha256').update(b).digest('hex');

test('sync copies parts of the latest releases and writes index.json', async () => {
  const head = Buffer.from('head-bytes');
  const tail = Buffer.from('tail-bytes-longer');
  const name = 'mmn-os-0.0.2-rpi-arm64';
  const parts = { format: 'mmn-image-parts/1', name, parts: {
    head: { file: `${name}.head.img.gz`, size: head.length, sha256: sha(head) },
    tail: { file: `${name}.tail.img.gz`, size: tail.length, sha256: sha(tail) } } };
  const files = { [`${name}.parts.json`]: Buffer.from(JSON.stringify(parts)), [parts.parts.head.file]: head, [parts.parts.tail.file]: tail, [`${name}.img.xz`]: Buffer.from('x') };
  let base;
  const srv = http.createServer((req, res) => {
    if (req.url.startsWith('/repos/')) {
      res.setHeader('content-type', 'application/json');
      return res.end(JSON.stringify([{ tag_name: 'v0.0.2', draft: false, prerelease: true, published_at: '2026-12-06T00:00:00Z',
        assets: Object.keys(files).map((n) => ({ name: n, browser_download_url: `${base}/dl/${n}` })) }]));
    }
    const f = files[decodeURIComponent(req.url.replace('/dl/', ''))];
    if (!f) return res.writeHead(404).end();
    res.end(f);
  });
  await new Promise((r) => srv.listen(0, '127.0.0.1', r));
  base = `http://127.0.0.1:${srv.address().port}`;
  const data = await mkdtemp(path.join(tmpdir(), 'mmn-sync-'));
  await writeFile(path.join(data, 'stale'), '');
  process.env.GITHUB_API = base;
  process.env.DATA_DIR = data;
  const { syncOnce } = await import('../sync-releases.mjs');
  try {
    const idx = await syncOnce();
    assert.equal(idx.images.length, 1);
    assert.equal(idx.images[0].parts, `images/${name}.parts.json`);
    assert.equal(idx.images[0].version, '0.0.2');
    const dir = await readdir(path.join(data, 'images'));
    assert.deepEqual(dir.sort(), [`${name}.head.img.gz`, `${name}.parts.json`, `${name}.tail.img.gz`, 'index.json'].sort());
    assert.deepEqual(await readFile(path.join(data, 'images', parts.parts.tail.file)), tail);
    // corrupt upstream: sha mismatch must fail and keep the old file
    files[parts.parts.tail.file] = Buffer.from('tail-bytes-LONGER');
    await writeFile(path.join(data, 'images', parts.parts.tail.file), 'short');
    await assert.rejects(syncOnce(), /sha256 mismatch/);
  } finally {
    srv.close();
  }
});
