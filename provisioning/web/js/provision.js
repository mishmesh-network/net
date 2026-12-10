// SPDX-License-Identifier: GPL-3.0-or-later
// Provisioning payload (schema provisioning/schema/provision.v1.json) and the
// 64 KiB slot that carries it inside a MishMesh image. Runs in browsers and Node 20+.

export const SLOT_OFFSET = 1024 * 1024;
export const SLOT_SIZE = 64 * 1024;
export const MAGIC = 'MMNPROV1';

const B32 = 'abcdefghijklmnopqrstuvwxyz234567';

/** Random base32 id, 26 chars = 130 bits. */
export function randomId(len = 26) {
  const bytes = crypto.getRandomValues(new Uint8Array(len));
  let s = '';
  for (const b of bytes) s += B32[b & 31];
  return s;
}

export function b64(bytes) {
  let s = '';
  for (const b of bytes) s += String.fromCharCode(b);
  return btoa(s);
}

export function b64url(bytes) {
  return b64(bytes).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export function fromB64url(s) {
  const bin = atob(s.replace(/-/g, '+').replace(/_/g, '/'));
  return Uint8Array.from(bin, (c) => c.charCodeAt(0));
}

/** pbkdf2-sha256$iter$salt$hash, as stored by the Box panel. */
export async function hashPanelPassword(password, iterations = 210000) {
  const salt = crypto.getRandomValues(new Uint8Array(16));
  const key = await crypto.subtle.importKey('raw', new TextEncoder().encode(password), 'PBKDF2', false, ['deriveBits']);
  const bits = await crypto.subtle.deriveBits({ name: 'PBKDF2', hash: 'SHA-256', salt, iterations }, key, 256);
  return `pbkdf2-sha256$${iterations}$${b64(salt)}$${b64(new Uint8Array(bits))}`;
}

const IPV4 = /^(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}$/;
const MAC = /^([0-9a-fA-F]{2}[:-]){5}[0-9a-fA-F]{2}$/;

/**
 * Build and validate a payload from plain form values.
 * Throws an Error with a user-readable message on invalid input.
 */
export async function makePayload(f, now = new Date()) {
  const mode = f.mode || 'router';
  const hours = Math.min(Math.max(Number(f.validHours) || 168, 1), 720);
  const p = {
    v: 1,
    id: randomId(),
    created: now.toISOString().replace(/\.\d{3}Z$/, 'Z'),
    not_after: new Date(now.getTime() + hours * 3600e3).toISOString().replace(/\.\d{3}Z$/, 'Z'),
  };
  if (mode !== 'router') p.mode = mode;

  const node = {};
  if (f.nodeName) {
    if (!/^[A-Za-z0-9-]{1,32}$/.test(f.nodeName)) throw new Error('node_name');
    node.name = f.nodeName;
  }
  if (f.lang) node.lang = f.lang;
  if (f.roles && f.roles.length) node.roles = [...new Set(f.roles)];
  if (Object.keys(node).length) p.node = node;

  if (mode === 'router' || f.routerIp) {
    if (!IPV4.test(f.routerIp || '')) throw new Error('router_ip');
    if (!f.routerUser && !f.routerPassword) throw new Error('router_credentials');
    p.router = { ip: f.routerIp, user: f.routerUser || '', password: f.routerPassword || '' };
    if (f.routerHttps) p.router.https = true;
    if (f.routerPort) p.router.port = Number(f.routerPort);
    if (f.keepPassword) p.router.keep_password = true;
  }
  if (f.gatewayMac) {
    if (!MAC.test(f.gatewayMac.trim())) throw new Error('gateway_mac');
    p.bind = { gateway_mac: f.gatewayMac.trim().toLowerCase().replace(/-/g, ':') };
  }
  if (f.country) {
    if (!/^[A-Z]{2}$/.test(f.country)) throw new Error('country');
    p.wifi = { country: f.country };
  }
  if (mode === 'zerotier') {
    if (!/^[0-9a-f]{16}$/.test(f.zerotierNetwork || '')) throw new Error('zerotier_network');
    p.remote = { zerotier_network: f.zerotierNetwork };
  }
  if (f.panelPassword) {
    if (f.panelPassword.length < 10) throw new Error('panel_password');
    p.panel = { password_hash: await hashPanelPassword(f.panelPassword) };
  }
  return p;
}

/** Raw 64 KiB slot: magic, u32 LE length, JSON, zero padding. */
export function encodeSlot(payload) {
  const body = new TextEncoder().encode(JSON.stringify(payload));
  if (12 + body.length > SLOT_SIZE) throw new Error('payload_too_large');
  const slot = new Uint8Array(SLOT_SIZE);
  slot.set(new TextEncoder().encode(MAGIC), 0);
  new DataView(slot.buffer).setUint32(8, body.length, true);
  slot.set(body, 12);
  return slot;
}

export function decodeSlot(slot) {
  if (new TextDecoder().decode(slot.subarray(0, 8)) !== MAGIC) return null;
  const n = new DataView(slot.buffer, slot.byteOffset).getUint32(8, true);
  if (n > SLOT_SIZE - 12) throw new Error('slot_length');
  return JSON.parse(new TextDecoder().decode(slot.subarray(12, 12 + n)));
}

/** gzip one buffer with the platform CompressionStream. */
export async function gzip(bytes) {
  const stream = new Blob([bytes]).stream().pipeThrough(new CompressionStream('gzip'));
  return new Uint8Array(await new Response(stream).arrayBuffer());
}
