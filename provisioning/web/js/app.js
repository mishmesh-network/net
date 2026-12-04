// SPDX-License-Identifier: GPL-3.0-or-later
import { STRINGS } from './i18n.js';
import { makePayload } from './provision.js';
import { buildImage, fileSink, blobSink, writeToBootPartition } from './image.js';
import { createDrop, openDrop, parseDropHash } from './drop.js';
import { capabilities, fetchFirmware, flashEsp32, flashUf2, isUf2 } from './flasher.js';

const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];

let lang = 'en';
try { lang = localStorage.getItem('mmn-lang') || (navigator.language || '').slice(0, 2); } catch {}
if (!STRINGS[lang]) lang = 'en';
const t = (k) => STRINGS[lang][k] ?? STRINGS.en[k] ?? k;

let dropPayload = null; // payload loaded from a short link
let images = [];
let firmware = [];

function applyLang() {
  document.documentElement.lang = lang;
  $$('[data-i18n]').forEach((el) => (el.textContent = t(el.dataset.i18n)));
  $$('[data-i18n-html]').forEach((el) => (el.innerHTML = t(el.dataset.i18nHtml)));
  $$('[data-lang]').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.lang === lang)));
  renderCaps();
  renderFirmware();
}

function renderCaps() {
  const c = capabilities();
  const items = [
    ['Web Serial', c.serial], ['WebUSB', c.usb], ['Save to disk', c.saveFile], ['Folder access', c.pickDir], ['HTTPS', c.secure],
  ];
  $('#caps').innerHTML = items.map(([n, ok]) => `<span class="${ok ? '' : 'no'}">${ok ? '✓' : '✗'} ${n}</span>`).join('');
}

function out(html, isErr = false) {
  $('#box-out').innerHTML = isErr ? `<span class="err">${t('err')}: ${html}</span>` : html;
}

function errMsg(e) {
  const key = `err_${e?.message}`;
  return STRINGS.en[key] ? t(key) : String(e?.message || e);
}

function formValues() {
  const f = Object.fromEntries(new FormData($('#box-form')));
  f.keepPassword = !!f.keepPassword;
  f.country = (f.country || '').toUpperCase();
  f.lang = lang;
  return f;
}

async function payload() {
  return dropPayload ?? makePayload(formValues());
}

function updateModeVisibility() {
  const mode = $('#box-form').mode.value;
  $$('[data-show]').forEach((el) => (el.hidden = !el.dataset.show.split(' ').includes(mode)));
}

async function onAction(action, btn) {
  btn.disabled = true;
  try {
    const p = await payload();
    if (action === 'build') {
      const img = images[$('#image-select').value];
      if (!img) return out(t('no_images'), true);
      const name = `${img.name}.img.gz`;
      const sink = capabilities().saveFile ? await fileSink(name) : blobSink(name);
      out(`${t('building')}… 0%`);
      await buildImage({
        partsUrl: img.parts,
        payload: p,
        sink,
        onProgress: (d, tot) => out(`${t('building')}… ${Math.floor((d / tot) * 100)}%`),
      });
      out(t('done_build'));
    } else if (action === 'bootfs') {
      if (!capabilities().pickDir) return out(t('err_unsupported'), true);
      await writeToBootPartition(p);
      out(t('done_bootfs'));
    } else if (action === 'json') {
      const blob = new Blob([JSON.stringify(p, null, 2) + '\n'], { type: 'application/json' });
      const a = Object.assign(document.createElement('a'), { href: URL.createObjectURL(blob), download: 'provision.json' });
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 10_000);
      out(t('done_json'));
    } else if (action === 'link') {
      const d = await createDrop(p, { ttl: 3600 });
      out(`${t('done_link').replace('{t}', new Date(d.expires).toLocaleString(lang))}<br><code>${d.url}</code>`);
    }
  } catch (e) {
    if (e?.name !== 'AbortError') out(errMsg(e), true);
  } finally {
    btn.disabled = false;
  }
}

async function loadImages() {
  try {
    const r = await fetch('images/index.json', { cache: 'no-cache' });
    images = (await r.json()).images || [];
  } catch { images = []; }
  const sel = $('#image-select');
  sel.innerHTML = images.length
    ? images.map((im, i) => `<option value="${i}">${im.title} (${im.version})</option>`).join('')
    : `<option value="">—</option>`;
}

async function loadFirmware() {
  try {
    const r = await fetch('firmware/manifest.json', { cache: 'no-cache' });
    firmware = ((await r.json()).firmware || []).filter((f) => f.enabled);
  } catch { firmware = []; }
  renderFirmware();
}

function renderFirmware() {
  const sel = $('#fw-select');
  if (!sel) return;
  const keep = sel.value;
  sel.innerHTML = firmware.map((f, i) => `<option value="${i}">${f.name}</option>`).join('') + `<option value="custom">${t('fw_custom')}</option>`;
  sel.value = keep && [...sel.options].some((o) => o.value === keep) ? keep : sel.options[0].value;
  $('#fw-custom').hidden = sel.value !== 'custom';
}

async function onFlash() {
  const log = $('#fw-log');
  const bar = $('#fw-progress');
  log.hidden = bar.hidden = false;
  log.textContent = '';
  bar.value = 0;
  const say = (s) => { log.textContent += s + '\n'; log.scrollTop = log.scrollHeight; };
  try {
    let files, family;
    if ($('#fw-select').value === 'custom') {
      const file = $('#fw-file').files[0];
      if (!file) return;
      const data = new Uint8Array(await file.arrayBuffer());
      family = isUf2(data) ? 'uf2' : 'esp32';
      files = [{ data, address: Number($('#fw-addr').value) || 0 }];
    } else {
      const entry = firmware[$('#fw-select').value];
      family = entry.family;
      files = [];
      for (const f of entry.files) files.push({ data: await fetchFirmware(f), address: f.address ?? 0 });
    }
    if (family === 'uf2') {
      if (!capabilities().pickDir) throw new Error('unsupported');
      await flashUf2(files[0].data);
      bar.value = 1;
      say('UF2 copied. The board restarts by itself.');
    } else {
      if (!capabilities().serial) throw new Error('unsupported');
      await flashEsp32({ files, eraseAll: $('#fw-erase').checked, log: say, progress: (x) => (bar.value = x) });
    }
  } catch (e) {
    if (e?.name !== 'AbortError' && e?.name !== 'NotFoundError') say(`${t('err')}: ${errMsg(e)}`);
  }
}

async function checkDropLink() {
  const ref = parseDropHash(location.hash);
  if (!ref) return;
  history.replaceState(null, '', location.pathname); // keep the key out of history
  const banner = $('#drop-banner');
  banner.hidden = false;
  try {
    dropPayload = await openDrop(ref);
    banner.textContent = t('drop_ready');
    $$('#box-form fieldset').forEach((f) => (f.disabled = true));
    $('#image-select').closest('fieldset').disabled = false;
  } catch (e) {
    banner.innerHTML = `<span class="err">${errMsg(e)}</span>`;
  }
}

function init() {
  $$('[data-lang]').forEach((b) => b.addEventListener('click', () => {
    lang = b.dataset.lang;
    try { localStorage.setItem('mmn-lang', lang); } catch {}
    applyLang();
  }));
  $$('[data-tab]').forEach((b) => b.addEventListener('click', () => {
    $$('[data-tab]').forEach((x) => x.setAttribute('aria-selected', String(x === b)));
    $$('.tab').forEach((s) => (s.hidden = s.id !== `tab-${b.dataset.tab}`));
  }));
  $('#box-form').mode.addEventListener('change', updateModeVisibility);
  $$('[data-action]').forEach((b) => b.addEventListener('click', () => onAction(b.dataset.action, b)));
  $('#fw-select').addEventListener('change', renderFirmware);
  $('#fw-go').addEventListener('click', onFlash);
  applyLang();
  updateModeVisibility();
  loadImages();
  loadFirmware();
  checkDropLink();
}

init();
