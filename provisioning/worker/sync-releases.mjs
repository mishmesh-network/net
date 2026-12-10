// SPDX-License-Identifier: AGPL-3.0-or-later
// Copies the web-generator parts of the latest MishMesh OS releases from GitHub
// into $DATA_DIR/images/ and writes images/index.json for the flasher.
// Browsers cannot read GitHub release assets directly (no CORS), so the
// self-hosted flasher serves its own copy.
//
//   DATA_DIR=/data node sync-releases.mjs            # loop, every SYNC_INTERVAL_MIN (default 60)
//   DATA_DIR=/data node sync-releases.mjs --once     # one pass, exit code 1 on error
//
// Env: GITHUB_REPO (default mishmesh-network/net), KEEP_RELEASES (default 3),
// INCLUDE_PRERELEASES (default 1), GITHUB_TOKEN (optional, raises the rate limit).

import { createHash } from 'node:crypto';
import { createWriteStream } from 'node:fs';
import { mkdir, readdir, readFile, rename, rm, stat, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { Readable } from 'node:stream';
import { pipeline } from 'node:stream/promises';

const REPO = process.env.GITHUB_REPO || 'mishmesh-network/net';
const KEEP = Number(process.env.KEEP_RELEASES || 3);
const PRE = (process.env.INCLUDE_PRERELEASES ?? '1') !== '0';
const DATA = path.resolve(process.env.DATA_DIR || '.data');
const DIR = path.join(DATA, 'images');
const API = process.env.GITHUB_API || 'https://api.github.com';
const NAME_RE = /^(mmn?-os-([0-9][0-9A-Za-z.+-]*?)-([a-z][a-z0-9-]*))\.parts\.json$/;
const SAFE_FILE = /^[A-Za-z0-9._+-]+$/;

const log = (...a) => console.log(new Date().toISOString(), ...a);

function headers(extra = {}) {
  const h = { 'user-agent': 'mm-flasher-sync', accept: 'application/vnd.github+json', ...extra };
  if (process.env.GITHUB_TOKEN) h.authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  return h;
}

async function sha256File(p) {
  const h = createHash('sha256');
  const { createReadStream } = await import('node:fs');
  await pipeline(createReadStream(p), h);
  return h.digest('hex');
}

async function exists(p) {
  try { return (await stat(p)).isFile(); } catch { return false; }
}

/** Downloads url to dest (atomically), checking size and sha256 when given. */
async function download(url, dest, want) {
  if (want && (await exists(dest))) {
    const st = await stat(dest);
    if (st.size === want.size) return false; // already have it (verified when it was written)
  }
  const tmp = dest + '.part';
  const r = await fetch(url, { headers: headers({ accept: 'application/octet-stream' }), redirect: 'follow' });
  if (!r.ok || !r.body) throw new Error(`GET ${url}: ${r.status}`);
  await pipeline(Readable.fromWeb(r.body), createWriteStream(tmp, { mode: 0o644 }));
  if (want) {
    const st = await stat(tmp);
    if (st.size !== want.size) throw new Error(`${path.basename(dest)}: size ${st.size}, want ${want.size}`);
    const sum = await sha256File(tmp);
    if (sum !== want.sha256) throw new Error(`${path.basename(dest)}: sha256 mismatch`);
  }
  await rename(tmp, dest);
  return true;
}

// Display names for the web generator; keep in step with image/boards/*.env (BOARD_NAME).
const BOARD_TITLES = {
  'rpi-arm64': 'Raspberry Pi 64-bit',
  'x86-amd64': 'x86-64 PC, laptop, thin client and virtual machine',
  'generic-arm64': 'generic arm64 with UEFI and virtual machine',
  'orangepi-zero3': 'Orange Pi Zero 3, untested',
  'orangepi-zero2w': 'Orange Pi Zero 2W, untested',
  'bananapi-m4zero': 'Banana Pi BPI-M4 Zero, untested',
  'luckfox-pico-max': 'Luckfox Pico Max, experimental',
};

export async function syncOnce() {
  await mkdir(DIR, { recursive: true });
  const r = await fetch(`${API}/repos/${REPO}/releases?per_page=20`, { headers: headers() });
  if (!r.ok) throw new Error(`GitHub releases: ${r.status}`);
  const releases = (await r.json()).filter((rel) => !rel.draft && (PRE || !rel.prerelease));
  const entries = [];
  const keepFiles = new Set(['index.json']);
  for (const rel of releases) {
    if (entries.length >= KEEP) break;
    const assets = new Map(rel.assets.map((a) => [a.name, a]));
    for (const a of rel.assets) {
      const m = NAME_RE.exec(a.name);
      if (!m) continue;
      const [, name, version, board] = m;
      const partsPath = path.join(DIR, a.name);
      await download(a.browser_download_url, partsPath, null);
      const parts = JSON.parse(await readFile(partsPath, 'utf8'));
      for (const key of ['head', 'tail']) {
        const p = parts.parts?.[key] ?? parts[key];
        if (!p || !SAFE_FILE.test(p.file) || !assets.has(p.file)) throw new Error(`${a.name}: missing ${key} part`);
        const changed = await download(assets.get(p.file).browser_download_url, path.join(DIR, p.file), p);
        if (changed) log(`downloaded ${p.file}`);
        keepFiles.add(p.file);
      }
      keepFiles.add(a.name);
      entries.push({
        title: `MishMesh Network OS (${BOARD_TITLES[board] || board})`,
        version,
        name,
        board,
        tag: rel.tag_name,
        prerelease: rel.prerelease,
        published: rel.published_at,
        parts: `images/${a.name}`,
      });
    }
  }
  const index = { format: 'mm-image-index/1', generated: new Date().toISOString(), source: `https://github.com/${REPO}/releases`, images: entries };
  const tmp = path.join(DIR, 'index.json.tmp');
  await writeFile(tmp, JSON.stringify(index, null, 2) + '\n', { mode: 0o644 });
  await rename(tmp, path.join(DIR, 'index.json'));
  // Remove parts of releases that dropped out of the window.
  for (const f of await readdir(DIR)) {
    if (!keepFiles.has(f) && /^mmn?-os-.*\.(img\.gz|parts\.json)(\.part)?$/.test(f)) {
      await rm(path.join(DIR, f), { force: true });
      log(`removed ${f}`);
    }
  }
  log(`index: ${entries.map((e) => e.name).join(', ') || 'no images yet'}`);
  return index;
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const once = process.argv.includes('--once');
  const every = Number(process.env.SYNC_INTERVAL_MIN || 60) * 60 * 1000;
  const run = () => syncOnce().catch((e) => { log(`sync failed: ${e.message}`); if (once) process.exitCode = 1; });
  await run();
  if (!once) setInterval(run, every);
}
