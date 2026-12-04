// SPDX-License-Identifier: AGPL-3.0-or-later
// Minimal R2-compatible bucket on a local directory, for server-node.mjs and tests.
// Implements only what src/index.mjs uses: get (with range), put, delete, list.

import { mkdir, readFile, writeFile, rm, readdir, stat } from 'node:fs/promises';
import { createReadStream } from 'node:fs';
import { Readable } from 'node:stream';
import path from 'node:path';

export class FsBucket {
  constructor(root) {
    this.root = path.resolve(root);
  }

  _path(key) {
    const p = path.resolve(this.root, key);
    if (!p.startsWith(this.root + path.sep)) throw new Error('bad key');
    return p;
  }

  async put(key, value, opts = {}) {
    const p = this._path(key);
    await mkdir(path.dirname(p), { recursive: true });
    await writeFile(p, value, { mode: 0o600 });
    await writeFile(p + '.meta', JSON.stringify({ customMetadata: opts.customMetadata || {} }), { mode: 0o600 });
  }

  async get(key, opts) {
    const p = this._path(key);
    let st;
    try { st = await stat(p); } catch { return null; }
    if (!st.isFile()) return null;
    let meta = {};
    try { meta = JSON.parse(await readFile(p + '.meta', 'utf8')); } catch {}
    const size = st.size;
    let start = 0;
    let end = size - 1;
    if (opts?.range) {
      start = opts.range.offset ?? 0;
      if (opts.range.length != null) end = Math.min(size - 1, start + opts.range.length - 1);
    }
    const etag = `${st.mtimeMs.toString(36)}-${size.toString(36)}`;
    return {
      key, size, etag, httpEtag: `"${etag}"`,
      customMetadata: meta.customMetadata || {},
      range: opts?.range ? { offset: start, length: end - start + 1 } : undefined,
      get body() { return Readable.toWeb(createReadStream(p, { start, end })); },
      text: () => readFile(p, 'utf8'),
      writeHttpMetadata() {},
    };
  }

  async delete(key) {
    const p = this._path(key);
    await rm(p, { force: true });
    await rm(p + '.meta', { force: true });
  }

  async list({ prefix = '' } = {}) {
    const dir = this._path(prefix || '.');
    let names = [];
    try { names = await readdir(dir); } catch {}
    const objects = [];
    for (const n of names) {
      if (n.endsWith('.meta')) continue;
      const key = path.posix.join(prefix, n);
      const o = await this.get(key);
      if (o) objects.push({ key, size: o.size, customMetadata: o.customMetadata });
    }
    return { objects, truncated: false };
  }
}

