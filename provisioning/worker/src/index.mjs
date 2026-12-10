// SPDX-License-Identifier: AGPL-3.0-or-later
// MishMesh flasher backend. Runs on Cloudflare Workers (R2 + static assets) and, via
// server-node.mjs, in a Docker container on our own servers.
//
// Routes
//   POST /api/drop          store an end-to-end encrypted payload, returns {id, expires}
//   GET  /api/drop/:id      return it once and delete it
//   GET  /images/*          generic image parts (head/tail/parts.json, index.json) from storage
//   GET  /fw/*              mirrored firmware binaries from storage
//   *                       static site (web/)
//
// Privacy: the server never sees a router password or a decryption key. It
// does not log request bodies, and drops are deleted on first read or TTL.

const ID_RE = /^[a-z2-7]{26}$/;
const B64URL_RE = /^[A-Za-z0-9_-]+$/;
const MAX_CT = 16 * 1024; // ciphertext bytes (payload slot is 64 KiB, real payloads are < 2 KiB)
const TTL_MIN = 300;
const TTL_MAX = 24 * 3600;
const TTL_DEFAULT = 3600;
const B32 = 'abcdefghijklmnopqrstuvwxyz234567';

const SECURITY_HEADERS = {
  'content-security-policy':
    "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; " +
    "object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'",
  'referrer-policy': 'no-referrer',
  'x-content-type-options': 'nosniff',
  'permissions-policy': 'serial=(self), usb=(self), hid=(self), camera=(), microphone=(), geolocation=()',
  'cross-origin-opener-policy': 'same-origin',
  'strict-transport-security': 'max-age=31536000',
};

function newId() {
  const b = crypto.getRandomValues(new Uint8Array(26));
  return Array.from(b, (x) => B32[x & 31]).join('');
}

function json(data, status = 200, extra = {}) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store', ...extra },
  });
}

function withSecurity(resp) {
  const r = new Response(resp.body, resp);
  for (const [k, v] of Object.entries(SECURITY_HEADERS)) if (!r.headers.has(k)) r.headers.set(k, v);
  return r;
}

async function rateLimited(env, request, key) {
  if (!env.RATE_LIMITER) return false;
  const ip = request.headers.get('cf-connecting-ip') || request.headers.get('x-real-ip') || 'unknown';
  const { success } = await env.RATE_LIMITER.limit({ key: `${key}:${ip}` });
  return !success;
}

async function postDrop(request, env, now) {
  if (await rateLimited(env, request, 'drop-post')) return json({ error: 'rate_limited' }, 429);
  if (!(request.headers.get('content-type') || '').startsWith('application/json')) return json({ error: 'content_type' }, 415);
  const len = Number(request.headers.get('content-length') || 0);
  if (len > MAX_CT * 2) return json({ error: 'too_large' }, 413);
  const text = await request.text();
  if (text.length > MAX_CT * 2) return json({ error: 'too_large' }, 413);
  let body;
  try { body = JSON.parse(text); } catch { return json({ error: 'bad_json' }, 400); }
  const { v, iv, ct } = body || {};
  if (v !== 1 || typeof iv !== 'string' || typeof ct !== 'string' || iv.length !== 16 ||
      !B64URL_RE.test(iv) || !B64URL_RE.test(ct) || ct.length < 24 || ct.length > (MAX_CT * 4) / 3) {
    return json({ error: 'bad_request' }, 400);
  }
  const ttl = Math.min(Math.max(Number(body.ttl) || TTL_DEFAULT, TTL_MIN), TTL_MAX);
  const id = newId();
  const expires = now + ttl * 1000;
  await env.DROPS.put(`drops/${id}`, JSON.stringify({ v: 1, iv, ct }), {
    customMetadata: { expires: String(expires) },
    httpMetadata: { contentType: 'application/json' },
  });
  return json({ id, expires: new Date(expires).toISOString() }, 201);
}

async function getDrop(id, request, env, now) {
  if (!ID_RE.test(id)) return json({ error: 'not_found' }, 404);
  if (await rateLimited(env, request, 'drop-get')) return json({ error: 'rate_limited' }, 429);
  const key = `drops/${id}`;
  const obj = await env.DROPS.get(key);
  if (!obj) return json({ error: 'not_found' }, 404);
  const text = await obj.text();
  await env.DROPS.delete(key); // one-time: delete before returning
  if (Number(obj.customMetadata?.expires || 0) < now) return json({ error: 'expired' }, 410);
  return new Response(text, {
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}

/** Serve a file from object storage with Range support (for large image parts). */
async function serveObject(request, bucket, key) {
  if (!bucket || key.includes('..') || key.startsWith('/') || key.startsWith('drops/')) return null;
  const range = request.headers.get('range');
  let opts;
  if (range) {
    const m = /^bytes=(\d+)-(\d*)$/.exec(range);
    if (m) opts = { range: m[2] ? { offset: +m[1], length: +m[2] - +m[1] + 1 } : { offset: +m[1] } };
  }
  const obj = await bucket.get(key, opts);
  if (!obj) return null;
  const headers = new Headers();
  obj.writeHttpMetadata?.(headers);
  headers.set('etag', obj.httpEtag || `"${obj.etag}"`);
  headers.set('accept-ranges', 'bytes');
  headers.set('access-control-allow-origin', '*');
  headers.set('cache-control', key.endsWith('.json') ? 'public, max-age=300' : 'public, max-age=31536000, immutable');
  if (!headers.has('content-type')) headers.set('content-type', key.endsWith('.json') ? 'application/json' : 'application/octet-stream');
  if (opts && obj.range) {
    const start = obj.range.offset ?? 0;
    const end = start + (obj.range.length ?? obj.size - start) - 1;
    headers.set('content-range', `bytes ${start}-${end}/${obj.size}`);
    return new Response(obj.body, { status: 206, headers });
  }
  headers.set('content-length', String(obj.size));
  return new Response(obj.body, { headers });
}

export async function handle(request, env, now = Date.now()) {
  const url = new URL(request.url);
  const path = url.pathname;

  if (path === '/api/drop' && request.method === 'POST') return postDrop(request, env, now);
  const m = /^\/api\/drop\/([^/]+)$/.exec(path);
  if (m && request.method === 'GET') return getDrop(m[1], request, env, now);
  if (path.startsWith('/api/')) return json({ error: 'not_found' }, 404);

  if ((request.method === 'GET' || request.method === 'HEAD') && (path.startsWith('/images/') || path.startsWith('/fw/'))) {
    const r = await serveObject(request, env.IMAGES, decodeURIComponent(path.slice(1)));
    if (r) return r;
  }
  if (env.ASSETS) return env.ASSETS.fetch(request);
  return new Response('Not found', { status: 404 });
}

/** Cron: delete expired drops that nobody opened (R2 lifecycle rule is the backstop). */
export async function sweep(env, now = Date.now()) {
  let cursor;
  let removed = 0;
  do {
    const page = await env.DROPS.list({ prefix: 'drops/', cursor, include: ['customMetadata'] });
    for (const o of page.objects) {
      if (Number(o.customMetadata?.expires || 0) < now) {
        await env.DROPS.delete(o.key);
        removed++;
      }
    }
    cursor = page.truncated ? page.cursor : undefined;
  } while (cursor);
  return removed;
}

export default {
  async fetch(request, env) {
    try {
      return withSecurity(await handle(request, env));
    } catch {
      return withSecurity(json({ error: 'internal' }, 500)); // no details, no body logging
    }
  },
  async scheduled(_event, env, ctx) {
    ctx.waitUntil(sweep(env));
  },
};
