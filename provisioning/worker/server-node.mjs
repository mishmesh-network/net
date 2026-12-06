// SPDX-License-Identifier: AGPL-3.0-or-later
// Runs the Worker on Node.js (Docker / Netol Swarm). Storage is a directory.
//   PORT=8080 DATA_DIR=/data WEB_DIR=../web node server-node.mjs
// Put generic image parts in $DATA_DIR/images/ and firmware in $DATA_DIR/fw/.

import http from 'node:http';
import { Readable } from 'node:stream';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import worker, { sweep } from './src/index.mjs';
import { FsBucket } from './src/fsstore.mjs';
import { syncImages } from './src/sync-images.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const PORT = Number(process.env.PORT || 8080);
const DATA = path.resolve(process.env.DATA_DIR || path.join(here, '.data'));
const WEB = path.resolve(process.env.WEB_DIR || path.join(here, '..', 'web'));
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.txt': 'text/plain' };

const ASSETS = {
  async fetch(request) {
    let p = decodeURIComponent(new URL(request.url).pathname);
    if (p.endsWith('/')) p += 'index.html';
    const file = path.resolve(WEB, '.' + p);
    if (!file.startsWith(WEB + path.sep)) return new Response('Not found', { status: 404 });
    try {
      const body = await readFile(file);
      return new Response(body, { headers: { 'content-type': TYPES[path.extname(file)] || 'application/octet-stream', 'cache-control': 'public, max-age=300' } });
    } catch {
      return new Response('Not found', { status: 404 });
    }
  },
};

const bucket = new FsBucket(DATA);
// Same interface as the Cloudflare rate-limit binding: 20 requests per minute per key.
const hits = new Map();
const RATE_LIMITER = {
  async limit({ key }) {
    const now = Date.now();
    const h = hits.get(key);
    if (!h || now - h.start > 60_000) {
      hits.set(key, { start: now, n: 1 });
      return { success: true };
    }
    h.n += 1;
    return { success: h.n <= 20 };
  },
};
setInterval(() => {
  const now = Date.now();
  for (const [k, h] of hits) if (now - h.start > 60_000) hits.delete(k);
}, 60_000).unref();

const env = { DROPS: bucket, IMAGES: bucket, ASSETS, RATE_LIMITER };

http.createServer(async (req, res) => {
  try {
    if (req.url === '/healthz') return void res.writeHead(200, { 'content-type': 'text/plain' }).end('ok\n');
    const host = req.headers.host || 'localhost';
    const body = req.method === 'GET' || req.method === 'HEAD' ? undefined : Readable.toWeb(req);
    const request = new Request(`http://${host}${req.url}`, { method: req.method, headers: req.headers, body, duplex: 'half' });
    const resp = await worker.fetch(request, env);
    res.writeHead(resp.status, Object.fromEntries(resp.headers));
    if (resp.body && req.method !== 'HEAD') Readable.fromWeb(resp.body).pipe(res);
    else res.end();
  } catch {
    res.writeHead(500).end();
  }
}).listen(PORT, () => console.log(`mmn-flasher listening on :${PORT}`)); // no request logging by design

setInterval(() => sweep(env).catch(() => {}), 10 * 60 * 1000).unref();

// Mirror image parts from GitHub releases (SYNC_IMAGES=0 disables it).
if (process.env.SYNC_IMAGES !== '0') {
  const runSync = () =>
    syncImages({
      dataDir: DATA,
      repo: process.env.IMAGE_REPO || 'mishmesh-network/net',
      keep: Number(process.env.IMAGE_KEEP || 2),
      log: (m) => console.log(`sync: ${m}`),
    })
      .then((i) => console.log(`sync: ${i.images.length} image(s) published`))
      .catch((e) => console.error(`sync failed: ${e.message}`));
  runSync();
  setInterval(runSync, Number(process.env.SYNC_INTERVAL_MIN || 60) * 60 * 1000).unref();
}
