// SPDX-License-Identifier: AGPL-3.0-or-later
// Self-hosted mode: mirror MMN OS image parts from GitHub releases into
// DATA_DIR/images/ and write images/index.json for the flasher page.
// Browsers cannot download release assets directly (no CORS), so the server
// keeps a same-origin copy. Each part is checked against <name>.parts.json.

import { mkdir, readdir, readFile, rename, rm, stat, writeFile } from 'node:fs/promises';
import { createWriteStream } from 'node:fs';
import { createHash } from 'node:crypto';
import path from 'node:path';

const UA = 'mmn-flasher-sync';

async function gh(url, fetchImpl) {
  const headers = { accept: 'application/vnd.github+json', 'user-agent': UA };
  if (process.env.GITHUB_TOKEN) headers.authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  const r = await fetchImpl(url, { headers });
  if (!r.ok) throw new Error(`GET ${url}: ${r.status}`);
  return r.json();
}

async function exists(p) {
  try { await stat(p); return true; } catch { return false; }
}

async function sha256File(p) {
  const h = createHash('sha256');
  h.update(await readFile(p));
  return h.digest('hex');
}

async function download(url, dest, expectSha, fetchImpl) {
  if ((await exists(dest)) && (await sha256File(dest)) === expectSha) return false;
  const r = await fetchImpl(url, { headers: { accept: 'application/octet-stream', 'user-agent': UA } });
  if (!r.ok || !r.body) throw new Error(`download ${url}: ${r.status}`);
  const tmp = `${dest}.part`;
  const h = createHash('sha256');
  const out = createWriteStream(tmp);
  for await (const chunk of r.body) {
    h.update(chunk);
    if (!out.write(chunk)) await new Promise((res) => out.once('drain', res));
  }
  await new Promise((res, rej) => out.end((e) => (e ? rej(e) : res())));
  if (h.digest('hex') !== expectSha) {
    await rm(tmp, { force: true });
    throw new Error(`${path.basename(dest)}: SHA-256 mismatch`);
  }
  await rename(tmp, dest);
  return true;
}

/**
 * Mirror the newest `keep` releases that carry image parts.
 * Returns the index written to images/index.json.
 */
export async function syncImages({
  dataDir,
  repo = 'mishmesh-network/net',
  keep = 2,
  includePrerelease = true,
  api = 'https://api.github.com',
  fetchImpl = fetch,
  log = () => {},
}) {
  const imagesDir = path.join(dataDir, 'images');
  await mkdir(imagesDir, { recursive: true });
  const releases = await gh(`${api}/repos/${repo}/releases?per_page=20`, fetchImpl);
  const entries = [];
  for (const rel of releases) {
    if (rel.draft || (!includePrerelease && rel.prerelease)) continue;
    const partsAssets = rel.assets.filter((a) => a.name.endsWith('.parts.json'));
    for (const pa of partsAssets) {
      if (entries.length >= keep) break;
      const r = await fetchImpl(pa.browser_download_url, { headers: { 'user-agent': UA } });
      if (!r.ok) throw new Error(`parts ${pa.name}: ${r.status}`);
      const manifest = await r.json();
      if (manifest.format !== 'mmn-image-parts/1') continue;
      const dir = path.join(imagesDir, rel.tag_name.replace(/[^A-Za-z0-9._-]/g, '_'));
      await mkdir(dir, { recursive: true });
      for (const key of ['head', 'tail']) {
        const part = manifest.parts[key];
        if (!/^[A-Za-z0-9._-]+$/.test(part.file)) throw new Error('bad part file name');
        const asset = rel.assets.find((a) => a.name === part.file);
        if (!asset) throw new Error(`${rel.tag_name}: asset ${part.file} missing`);
        if (await download(asset.browser_download_url, path.join(dir, part.file), part.sha256, fetchImpl)) {
          log(`downloaded ${rel.tag_name}/${part.file}`);
        }
      }
      await writeFile(path.join(dir, pa.name), JSON.stringify(manifest, null, 2) + '\n');
      const board = /-(rpi-[a-z0-9]+)$/.exec(manifest.name)?.[1] || 'unknown';
      entries.push({
        title: `MMN OS for Raspberry Pi (${board})${rel.prerelease ? ' - pre-release' : ''}`,
        version: rel.tag_name,
        name: manifest.name,
        board,
        parts: `images/${path.basename(dir)}/${pa.name}`,
        published: rel.published_at,
      });
    }
    if (entries.length >= keep) break;
  }
  // drop mirrored releases that fell out of the window
  const keepDirs = new Set(entries.map((e) => e.parts.split('/')[1]));
  for (const d of await readdir(imagesDir, { withFileTypes: true })) {
    if (d.isDirectory() && !keepDirs.has(d.name)) {
      await rm(path.join(imagesDir, d.name), { recursive: true, force: true });
      log(`removed old ${d.name}`);
    }
  }
  const index = { format: 'mmn-image-index/1', updated: new Date().toISOString(), images: entries };
  const tmp = path.join(imagesDir, 'index.json.tmp');
  await writeFile(tmp, JSON.stringify(index, null, 2) + '\n');
  await rename(tmp, path.join(imagesDir, 'index.json'));
  return index;
}
