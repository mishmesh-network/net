// SPDX-License-Identifier: GPL-3.0-or-later
// Short-lived, end-to-end encrypted links for a provisioning payload.
// The key lives only in the URL fragment (#...), which browsers never send to
// the server. The server stores ciphertext, deletes it on the first read and
// after the TTL. Same model as Firefox Send / PrivateBin.

import { b64url, fromB64url } from './provision.js';

export async function createDrop(payload, { ttl = 3600, api = '/api/drop', fetchImpl = fetch, origin } = {}) {
  const raw = crypto.getRandomValues(new Uint8Array(32));
  const key = await crypto.subtle.importKey('raw', raw, 'AES-GCM', false, ['encrypt']);
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const pt = new TextEncoder().encode(JSON.stringify(payload));
  const ct = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv, additionalData: new TextEncoder().encode('mmn-drop-v1') }, key, pt));
  const r = await fetchImpl(api, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ v: 1, iv: b64url(iv), ct: b64url(ct), ttl }),
  });
  if (!r.ok) throw new Error(`drop_http_${r.status}`);
  const { id, expires } = await r.json();
  const base = origin ?? globalThis.location.origin;
  return { id, expires, url: `${base}/#/d/${id}.${b64url(raw)}` };
}

/** Parse "#/d/<id>.<key>" from a URL hash. */
export function parseDropHash(hash) {
  const m = /^#\/d\/([a-z2-7]{26})\.([A-Za-z0-9_-]{43})$/.exec(hash || '');
  return m ? { id: m[1], key: m[2] } : null;
}

export async function openDrop({ id, key }, { api = '/api/drop', fetchImpl = fetch } = {}) {
  const r = await fetchImpl(`${api}/${id}`, { cache: 'no-store' });
  if (r.status === 404 || r.status === 410) throw new Error('drop_gone');
  if (!r.ok) throw new Error(`drop_http_${r.status}`);
  const body = await r.json();
  const k = await crypto.subtle.importKey('raw', fromB64url(key), 'AES-GCM', false, ['decrypt']);
  let pt;
  try {
    pt = await crypto.subtle.decrypt(
      { name: 'AES-GCM', iv: fromB64url(body.iv), additionalData: new TextEncoder().encode('mmn-drop-v1') },
      k,
      fromB64url(body.ct),
    );
  } catch {
    throw new Error('drop_key');
  }
  return JSON.parse(new TextDecoder().decode(pt));
}
