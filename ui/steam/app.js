'use strict';

/* ---------- small helpers ---------- */
const $ = (s, r = document) => r.querySelector(s);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);
let T = TEXT.en, LANG = 'en';
const count = (n, forms) => `${n.toLocaleString(LANG)}\u00a0${plural[LANG](n, forms)}`;
const RESERVE = 56 * 2 ** 20; // what the engine leaves free on every drive

function size(b) {
  const u = ['B', 'KB', 'MB', 'GB', 'TB'];
  let i = 0;
  while (b >= 1000 && i < 4) { b /= 1024; i++; }
  const d = i < 3 || b >= 100 ? 0 : b >= 10 ? 1 : 2;
  return b.toLocaleString(LANG, { minimumFractionDigits: 0, maximumFractionDigits: d }) + '\u00a0' + u[i];
}
// Speeds use decimal units, so 1 MB/s is exactly 8 Mb/s. From a thousand on they move up to Gb/s or GB/s.
function speed(bytes) {
  let v = bytes / 1e6 * (S.settings.bytes ? 1 : 8), giga = false, digits = 1;
  if (Math.round(v * 10) / 10 >= 1000) { v /= 1000; giga = true; digits = 2; }
  return v.toLocaleString(LANG, { minimumFractionDigits: giga ? 2 : 1, maximumFractionDigits: digits }) + '\u00a0' + (giga ? 'G' : 'M') + (S.settings.bytes ? 'B/s' : 'b/s');
}
function time(s) {
  if (!isFinite(s) || s < 0) return '—';
  s = Math.round(s);
  const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60);
  if (h) return `${h}\u00a0h ${m}\u00a0min`;
  if (m) return `${m}\u00a0min ${String(s % 60).padStart(2, '0')}\u00a0s`;
  return `${s}\u00a0s`;
}
async function post(url, data = {}) {
  const r = await fetch(url, { method: 'POST', headers: { 'X-CarryOn': '1' }, body: JSON.stringify(data) });
  const j = await r.json().catch(() => null);
  if (!r.ok) { toast(T.err[j?.error] || T.err.other); throw new Error(j?.error || r.status); }
  return j;
}
let toastTimer;
function toast(text) {
  $('#toast').textContent = text;
  $('#toast').classList.add('on');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => $('#toast').classList.remove('on'), 4200);
}
// Answers with false, or with whether the extra box was ticked.
function modal({ title, text = '', check = '', note = '', yes, no, danger }) {
  const d = $('#modal');
  d.innerHTML = `<h2>${esc(title)}</h2>${text ? `<p>${esc(text)}</p>` : ''}${note ? `<p>${esc(note)}</p>` : ''}${check ? `<label class="box-check"><input type="checkbox" checked><span>${esc(check)}</span></label>` : ''}
    <div class="acts"><button class="btn" value="0">${esc(no)}</button><button class="btn ${danger ? 'red' : 'blue'}" value="1">${esc(yes)}</button></div>`;
  return new Promise(done => {
    d.onclick = e => { if (e.target.value !== undefined && e.target.tagName === 'BUTTON') d.close(e.target.value); };
    d.onclose = () => { const v = d.returnValue === '1'; d.returnValue = ''; done(v && { checked: !!$('input', d)?.checked }); };
    d.showModal();
  });
}
const CHECK = '<svg viewBox="0 0 16 16" fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 8.5l3.4 3.4L13 4.8"/></svg>';
const TRASH = '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 4h11M6 4V2.5h4V4M4 4l.7 9.5h6.6L12 4M6.7 6.8v4M9.3 6.8v4"/></svg>';

const REFRESH = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M19.4 14.6A8 8 0 1 1 18 6.7l2.6 2.5"/><path d="M20.8 3.6v5.8H15"/></svg>';

/* ---------- motion ---------- */
const still = matchMedia('(prefers-reduced-motion: reduce)');
const EASE = 'cubic-bezier(.2,.75,.25,1)';
let pageFrom = 1; // side a new page slides in from
const ENTER = {
  page: () => [{ opacity: 0, transform: `translateX(${pageFrom * 34}px)` }, 260],
  side: () => [{ opacity: 0, transform: 'translateX(26px)' }, 260],
  tile: () => [{ opacity: 0, transform: 'translateY(16px) scale(.97)' }, 300],
  card: () => [{ opacity: 0, transform: 'translateX(22px)' }, 280],
  rise: () => [{ opacity: 0, transform: 'translateY(14px)' }, 340],
  art: () => [{ opacity: 0, transform: 'scale(.86)' }, 420],
  menu: () => [{ opacity: 0, transform: 'translateY(-6px)' }, 150],
  fade: () => [{ opacity: 0 }, 900],
  pop: () => [{ opacity: 0, transform: 'scale(.2)' }, 460, 'cubic-bezier(.3,1.7,.5,1)'],
};
function enter(node) {
  if (still.matches || node.nodeType !== 1) return;
  const turn = {};
  for (const e of [...(node.dataset.enter ? [node] : []), ...node.querySelectorAll('[data-enter]')]) {
    const kind = e.dataset.enter, n = turn[kind] = (turn[kind] ?? -1) + 1;
    if (n > 40) continue;
    const [from, duration, easing = EASE] = ENTER[kind]();
    e.animate([from, {}], { duration, easing, delay: Math.min(n * (kind === 'rise' ? 55 : 22), 420) + (kind === 'pop' ? 260 : 0), fill: 'backwards' });
  }
}
// Changes the page into the given HTML while keeping elements that stay, so that transitions,
// focus, typing and scrolling survive an update.
function morph(old, fresh) {
  const wanted = new Set([...fresh.children].map(c => c.dataset.key).filter(Boolean)), keyed = new Map();
  for (const c of [...old.children]) if (c.dataset.key) wanted.has(c.dataset.key) ? keyed.set(c.dataset.key, c) : c.remove();
  let cur = old.firstChild;
  for (const n of [...fresh.childNodes]) {
    const key = n.dataset?.key;
    let m = key ? keyed.get(key) : cur && !cur.dataset?.key ? cur : null;
    if (m && m.nodeName !== n.nodeName) m = null;
    if (!m) { old.insertBefore(n, cur); enter(n); continue; }
    if (m === cur) cur = cur.nextSibling; else old.insertBefore(m, cur);
    patch(m, n);
  }
  while (cur) { const next = cur.nextSibling; cur.remove(); cur = next; }
}
function patch(m, n) {
  if (m.nodeType !== 1) { if (m.data !== n.data) m.data = n.data; return; }
  const live = m.hasAttribute('data-live'); // drawn by script: its size, width and children stay
  for (const a of [...m.attributes]) if (!live && !n.hasAttribute(a.name) && !(m.nodeName === 'IMG' && a.name === 'class')) m.removeAttribute(a.name);
  for (const a of n.attributes) if (m.getAttribute(a.name) !== a.value) m.setAttribute(a.name, a.value);
  if (m.nodeName === 'INPUT' && m !== document.activeElement) m.value = n.value;
  if (m.nodeName === 'OPTION') m.selected = n.hasAttribute('selected');
  if (!live) morph(m, n);
}
function show(html) {
  const t = document.createElement('template');
  t.innerHTML = html;
  morph($('#main'), t.content);
}
// Tiles glide to their new places after sorting or searching.
function glide(change) {
  if (still.matches) return change();
  const was = new Map();
  for (const e of document.querySelectorAll('.tile')) {
    const r = e.getBoundingClientRect();
    if (r.bottom > 0 && r.top < innerHeight) was.set(e, r);
  }
  change();
  for (const [e, a] of was) {
    if (!e.isConnected) continue;
    const b = e.getBoundingClientRect(), x = a.left - b.left, y = a.top - b.top;
    if (x || y) e.animate([{ transform: `translate(${x}px,${y}px)` }, { transform: 'none' }], { duration: 320, easing: EASE });
  }
}

const badArt = new Set(); // artwork that isn't there; don't ask again
function art(src, id, name) {
  const h = (parseInt(id, 10) * 47) % 360;
  const bg = `background:linear-gradient(160deg,hsl(${h} 42% 42%),hsl(${(h + 40) % 360} 46% 17%))`;
  return `<span class="art" style="${bg}"><span class="blank">${esc(name)}</span>${badArt.has(src) ? '' : `<img src="${esc(src)}" alt="" loading="lazy" draggable="false">`}`;
}
const cover = (id, name) => art(`api/cover/${id}`, id, name);
const packCover = p => art(`api/package-cover/${p.set}`, p.appid, p.name);
document.addEventListener('load', e => { if (e.target.tagName === 'IMG') e.target.classList.add('on'); }, true);
document.addEventListener('error', e => {
  if (e.target.tagName === 'IMG') { badArt.add(e.target.getAttribute('src')); e.target.remove(); }
}, true);

/* ---------- state ---------- */
const S = {
  tab: 'send', games: [], libraries: [], steam: '', settings: {}, version: '',
  drives: [], packages: [], allDrives: false,
  picked: new Set(), pickedDrives: [], touchedDrives: false, packs: new Set(), touchedPacks: false, library: '',
  query: '', menu: '', job: null, jobView: false, loaded: false,
};
const driveId = d => d.path + '|' + d.serial;
const driveName = d => `${d.label || T.noLabel} (${short(d.path)})`;
const short = p => /^[A-Z]:\\$/i.test(p) ? p.slice(0, 2) : p;
const active = j => !!j && !['done', 'error', 'cancelled'].includes(j.state);

async function loadState() {
  const r = await (await fetch('api/state')).json();
  Object.assign(S, { games: r.games, libraries: r.libraries, steam: r.steam, settings: r.settings, version: r.version, loaded: true });
  LANG = r.settings.lang in LANGUAGES ? r.settings.lang : 'en';
  T = TEXT[LANG];
  document.documentElement.lang = LANG;
  for (const id of [...S.picked]) if (!S.games.some(g => g.appid === id && usable(g))) S.picked.delete(id);
  if (!S.libraries.some(l => l.path === S.library)) {
    S.library = [...S.libraries].sort((a, b) => b.free - a.free)[0]?.path || '';
  }
}
let lastDrives = '';
async function loadDrives(force) {
  const text = await (await fetch('api/drives' + (S.allDrives ? '?all=1' : ''))).text();
  if (text === lastDrives && !force) return;
  lastDrives = text;
  const r = JSON.parse(text);
  S.drives = r.drives; S.packages = r.packages;
  HUB.tell(STORE, { packs: S.packages.length, drives: S.packages.flatMap(p => p.parts.map(x => x.drive)) });
  S.pickedDrives = S.pickedDrives.filter(id => S.drives.some(d => driveId(d) === id));
  if (!S.touchedDrives) { // with one or two sticks plugged in the choice is obvious
    const ext = S.drives.filter(d => d.external);
    S.pickedDrives = ext.length <= 2 ? ext.map(driveId) : [];
  }
  for (const s of [...S.packs]) if (!S.packages.some(p => p.set === s)) S.packs.delete(s);
  if (!S.touchedPacks) S.packs = new Set(S.packages.filter(p => (p.complete || S.packages.length === 1) && !installed(p)).map(p => p.set));
  if (S.jobView) jobDrives(); else render();
}
const usable = g => g.complete && !g.busy;
const installed = p => S.games.find(g => g.appid === p.appid);
async function save(patch) { // sends only what changed: the other page may have changed the rest
  Object.assign(S.settings, patch);
  await post('api/settings', patch);
  HUB.settingsChanged(STORE);
}

/* ---------- frame ---------- */
function frame() {
  modeButton();
  for (const b of document.querySelectorAll('.tabs button')) {
    b.textContent = T[b.dataset.tab];
    b.setAttribute('aria-selected', String(!S.jobView && S.tab === b.dataset.tab));
  }
  $('#lang').textContent = LANGUAGES[LANG];
  langMenu();
  $('#units').title = T.units;
  $('#units').setAttribute('aria-label', T.unitsShort);
  $('#units').setAttribute('aria-checked', String(!!S.settings.bytes));
  $('#folder').title = T.folder;
  $('#folder').textContent = S.steam ? `${S.steam}  ·  ${count(S.games.length, T.games)}  ·  ${count(S.libraries.length, T.libs)}` : '';
  $('#foot-right').textContent = 'CarryOn ' + S.version;
  footJob();
  tabLine();
}
function tabLine() {
  const t = $('.tabs [aria-selected=true]'), l = $('#tab-line');
  l.style.opacity = t ? 1 : 0;
  if (t) { l.style.width = t.offsetWidth + 'px'; l.style.transform = `translateX(${t.offsetLeft}px)`; }
  if (!l.classList.contains('on')) requestAnimationFrame(() => l.classList.add('on')); // no slide on start-up
}
document.fonts?.ready.then(tabLine);
function footJob() {
  const f = $('#foot-job'), j = S.job;
  f.hidden = S.jobView || !j;
  if (j && !S.jobView) f.textContent = `${T.showJob}${active(j) && j.total ? ` · ${pct(j)}%` : ''}`;
}
// Copying and the check after it share one bar.
const share = j => j.state === 'done' ? 1 : !j.total ? 0
  : j.kind === 'verify' ? j.checked / j.total : j.verify ? (j.done + j.checked) / (2 * j.total) : j.done / j.total;
const pct = j => j.state === 'done' ? 100 : Math.min(99, Math.floor(share(j) * 100));

function render() {
  frame();
  if (S.jobView || !S.loaded) return;
  show(!S.libraries.length
    ? `<div class="content" data-key="none"><div class="empty" data-enter="rise"><h2>${T.noSteam}</h2><p>${T.noSteamHint}</p><button class="btn blue" data-do="folder">${T.choose}</button></div></div>`
    : S.tab === 'send' ? sendView() : receiveView());
}
const empty = (h, p, extra = '') => `<div class="empty" data-key="empty" data-enter="rise"><h2>${h}</h2><p>${p}</p>${extra}</div>`;
const toggle = (key, on, label, hint) => `<button class="switch" role="switch" aria-checked="${on}" data-do="toggle" data-id="${key}" data-key="t-${key}"><span>${label}<small>${hint}</small></span><i></i></button>`;

/* ---------- sorting ---------- */
const ARROW = '<svg class="arrow" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 6l4 4 4-4"/></svg>';
const SORT = { name: null, size: g => g.size, last: g => g.lastPlayed, time: g => g.played };
// An order the launcher has no data for can't be chosen.
const sortable = k => k === 'name' || k === 'size' || S.games.some(g => SORT[k](g) > 0);
const sortBy = () => { const k = S.settings[STORE + 'Sort']; return k in SORT && sortable(k) ? k : 'name'; };
function sortMenu(by) {
  const name = { name: T.sortName, size: T.sortSize, last: T.sortLast, time: T.sortTime };
  const rows = Object.keys(SORT).map(k => `<button role="menuitemradio" tabindex="-1" data-do="sort" data-id="${k}" data-key="s-${k}" aria-checked="${k === by}" ${sortable(k) ? '' : 'aria-disabled="true"'}><span>${name[k]}${sortable(k) ? '' : `<small>${T.sortNoData}</small>`}</span>${k === by ? CHECK : ''}</button>`).join('');
  return `<span class="pick" data-key="pick"><button id="sort" data-do="menu" aria-haspopup="menu" aria-expanded="${S.menu === 'sort'}" aria-label="${T.sort}: ${name[by]}" title="${T.sort}"><span>${name[by]}</span>${ARROW}</button>${S.menu === 'sort' ? `<span class="menu" role="menu" aria-label="${T.sort}" data-key="menu" data-enter="menu">${rows}</span>` : ''}</span>`;
}
// Opens the list of a button ('sort' or 'lang'), or closes the open one with ''.
function setMenu(menu, focus = true) {
  const was = S.menu;
  if (was === menu) return;
  S.menu = menu;
  render();
  if (focus) $(menu ? '.menu [aria-checked=true]' : '#' + was)?.focus({ focusVisible: false });
}
function langMenu() {
  const b = $('#lang'), open = S.menu === 'lang';
  b.title = T.language; b.setAttribute('aria-label', `${T.language}: ${LANGUAGES[LANG]}`); b.setAttribute('aria-expanded', open);
  if (open === !!b.nextElementSibling) return;
  if (!open) return b.nextElementSibling.remove();
  b.insertAdjacentHTML('afterend', `<span class="menu" role="menu" aria-label="${T.language}" data-enter="menu">${Object.entries(LANGUAGES).map(([k, name]) =>
    `<button role="menuitemradio" tabindex="-1" lang="${k}" data-do="lang" data-id="${k}" aria-checked="${k === LANG}"><span>${name}</span>${k === LANG ? CHECK : ''}</button>`).join('')}</span>`);
  enter(b.nextElementSibling);
}
function day(t) {
  const start = d => new Date(d.getFullYear(), d.getMonth(), d.getDate()), at = new Date(t * 1000), now = new Date();
  const ago = Math.round((start(now) - start(at)) / 864e5);
  if (ago <= 0) return T.today;
  if (ago === 1) return T.yesterday;
  return at.toLocaleDateString(LANG, { day: 'numeric', month: 'short', ...(at.getFullYear() === now.getFullYear() ? {} : { year: 'numeric' }) });
}
function hours(s) {
  if (s < 3600) return `${Math.max(1, Math.round(s / 60))}\u00a0min`;
  const h = s / 3600;
  return `${h.toLocaleString(LANG, { maximumFractionDigits: h < 100 ? 1 : 0 })}\u00a0${T.hour}`;
}
// The value the games are sorted by, next to the size.
function playedNote(g, by) {
  if (by === 'last') return ` · ${g.lastPlayed ? day(g.lastPlayed) : T.noPlay}`;
  if (by === 'time') return ` · ${g.played ? hours(g.played) : T.noPlay}`;
  return '';
}

/* ---------- send ---------- */
// Mirrors the engine: a game goes whole onto the fullest drive that can take it, otherwise it
// fills the selected drives one after another.
function plan(games, drives) {
  const room = drives.map(d => Math.max(0, d.free - RESERVE)), used = drives.map(() => 0);
  let missing = 0, parts = 1;
  for (const g of games) {
    const fit = room.map((r, i) => [r, i]).filter(([r]) => r > g.size * 1.00002).sort((a, b) => a[0] - b[0])[0];
    if (fit) { room[fit[1]] -= g.size; used[fit[1]] += g.size; continue; }
    let left = g.size, n = 0;
    for (let i = 0; i < room.length && left > 0; i++) {
      if (room[i] < 32 * 2 ** 20) continue;
      const x = Math.min(room[i], left);
      room[i] -= x; used[i] += x; left -= x; n++;
    }
    missing += left;
    parts = Math.max(parts, n);
  }
  return { used, missing, parts };
}
function sendView() {
  const q = S.query.trim().toLocaleLowerCase(LANG);
  let games = S.games.filter(g => !q || g.name.toLocaleLowerCase(LANG).includes(q));
  const by = sortBy();
  games = [...games].sort((a, b) => (SORT[by] ? SORT[by](b) - SORT[by](a) : 0) || a.name.localeCompare(b.name, LANG));
  const tiles = games.map(g => {
    const note = g.busy ? T.busy : !g.complete ? T.incomplete : g.needUpdate ? T.oldBuild : '';
    return `<button class="tile" data-enter="tile" data-do="game" data-id="${g.appid}" data-key="g-${g.appid}" aria-pressed="${S.picked.has(g.appid)}" ${usable(g) ? '' : 'aria-disabled="true"'} title="${esc(g.name)}">
      ${cover(g.appid, g.name)}<span class="tick">${CHECK}</span></span>
      <span class="name">${esc(g.name)}</span><span class="meta ${note ? 'warn' : ''}">${note || size(g.size) + playedNote(g, by)}</span></button>`;
  }).join('');
  const picked = S.games.filter(g => S.picked.has(g.appid));
  const total = picked.reduce((a, g) => a + g.size, 0);
  const drives = S.pickedDrives.map(id => S.drives.find(d => driveId(d) === id)).filter(Boolean);
  const p = plan(picked, drives);
  const cards = S.drives.map(d => {
    const at = S.pickedDrives.indexOf(driveId(d)), use = at < 0 ? 0 : p.used[at];
    const w = x => (x / d.total * 100).toFixed(2) + '%';
    return `<button class="card" data-enter="card" data-do="drive" data-id="${esc(driveId(d))}" data-key="d-${esc(driveId(d))}" aria-pressed="${at >= 0}">
      <span class="row"><span class="num">${at >= 0 ? at + 1 : ''}</span><span class="name">${esc(driveName(d))}</span></span>
      <span class="cap"><i class="used" style="width:${w(d.total - d.free)}"></i><i class="plan" style="width:${w(use)}"></i></span>
      <span class="meta"><span>${size(d.free)} ${T.free} ${T.of} ${size(d.total)}</span>${use ? `<em>+${size(use)}</em>` : ''}</span></button>`;
  }).join('');
  let hint = '', cls = '';
  if (!picked.length) hint = T.pickGames;
  else if (!drives.length) hint = T.pickDrive;
  else if (p.missing > 0) { hint = T.lacks(size(p.missing)); cls = 'warn'; }
  else { hint = p.parts > 1 ? T.splits(p.parts) : T.fits; cls = 'ok'; }
  return `<section class="content" data-key="send">
    <div class="tools"><input id="q" type="search" placeholder="${T.search}" aria-label="${T.search}" value="${esc(S.query)}" spellcheck="false">
      <button class="quiet round" data-do="refresh" title="${T.refresh}" aria-label="${T.refresh}">${REFRESH}</button>
      <span class="label">${T.sort}</span>${sortMenu(by)}</div>
    <div class="scroll">${tiles ? `<div class="grid" data-key="grid">${tiles}</div>` : S.games.length ? empty(T.noMatch, '') : empty(T.noGames, T.noGamesHint)}</div></section>
  <aside class="side" data-key="side-send" data-enter="side"><div class="side-scroll">
      <section><h2>${T.drives}</h2>${cards || empty(T.noDrives, T.noDrivesHint)}${allLink()}</section>
      <section><h2>${T.options}</h2>${toggle('verify', S.settings.verify, T.verify, T.verifyHint)}${toggle('compress', S.settings.compress, T.compress, T.compressHint)}${toggle('withApp', S.settings.withApp, T.withApp, T.withAppHint)}</section></div>
    <div class="cta"><div class="sum"><span>${T.selected}: ${count(picked.length, T.games)}</span><b>${size(total)}</b></div>
      <p class="hint ${cls}">${hint}</p>
      <button class="big green" data-do="send" data-key="cta" ${picked.length && drives.length ? '' : 'disabled'}>${T.go}</button></div></aside>`;
}
const allLink = () => `<button class="link" data-do="all" data-key="all">${S.allDrives ? T.hideDrives : T.allDrives}</button>`;

/* ---------- receive ---------- */
function receiveView() {
  const rows = S.packages.map(p => {
    const on = S.packs.has(p.set), have = installed(p);
    const chips = [
      ...p.parts.map(x => ({ n: x.n, html: `<span class="chip">${T.part} ${x.n}: ${esc(x.label || T.noLabel)} (${esc(short(x.drive))})</span>` })),
      ...p.missing.map(n => ({ n, html: `<span class="chip miss">${T.part} ${n}: ${T.missing}</span>` })),
    ].sort((a, b) => a.n - b.n).map(c => c.html).join('');
    return `<div class="pack-row" data-key="row-${p.set}" data-enter="rise"><button class="pack" data-do="pack" data-id="${p.set}" data-key="p-${p.set}" aria-pressed="${on}">
      ${packCover(p)}</span>
      <span class="body"><span class="title" style="display:block">${esc(p.name)}</span>
        <span class="meta" style="display:block">${size(p.size)} · ${count(p.files, T.files)}${have ? ` · ${T.here} (${have.buildid === p.buildid ? T.sameBuild : T.otherBuild})` : ''}</span>
        <span class="chips">${p.complete ? `<span class="chip good">${T.ready}</span>` : ''}${chips}</span></span>
      <span class="tick">${CHECK}</span></button>
      <div class="pack-acts"><button class="quiet" data-do="verify" data-id="${p.set}" data-key="v-${p.set}" title="${T.checkTitle}" aria-label="${T.checkTitle}: ${esc(p.name)}">${T.check}</button>
      <button class="trash" data-do="trash" data-id="${p.set}" title="${T.remove}" aria-label="${T.remove}: ${esc(p.name)}">${TRASH}</button></div></div>`;
  }).join('');
  const picked = S.packages.filter(p => S.packs.has(p.set));
  const need = {};
  for (const p of picked) { const l = installed(p)?.library || S.library; need[l] = (need[l] || 0) + p.size; }
  const total = picked.reduce((a, p) => a + p.size, 0);
  const libs = S.libraries.map(l => {
    const w = x => (Math.min(1, x / l.total) * 100).toFixed(2) + '%', n = need[l.path] || 0;
    return `<button class="card" role="radio" data-do="library" data-id="${esc(l.path)}" data-key="l-${esc(l.path)}" aria-checked="${l.path === S.library}" title="${esc(l.path)}">
      <span class="row"><span class="name">${esc(l.path)}</span></span>
      <span class="cap"><i class="used" style="width:${w(l.total - l.free)}"></i><i class="plan" style="width:${w(Math.min(n, l.free))}"></i></span>
      <span class="meta"><span>${size(l.free)} ${T.free} ${T.of} ${size(l.total)}</span>${n ? `<em>+${size(n)}</em>` : ''}</span></button>`;
  }).join('');
  const short_ = Math.max(0, ...S.libraries.map(l => (need[l.path] || 0) + (need[l.path] ? 100 * 2 ** 20 : 0) - l.free));
  let hint = '', cls = '';
  if (!picked.length) hint = S.packages.length ? T.pickPacks : '';
  else if (short_ > 0) { hint = T.noSpace(size(short_)); cls = 'warn'; }
  else if (picked.some(p => !p.complete)) { hint = T.notReady; cls = 'warn'; }
  else { hint = T.fits; cls = 'ok'; }
  return `<section class="content" data-key="receive" data-enter="page"><div class="scroll" style="padding-top:20px;display:flex;flex-direction:column">${rows ? `<div data-key="rows">${rows}</div><div data-key="more">${otherLink()}${S.allDrives ? allLink() : ''}</div>` : empty(T.noPacks, T.noPacksHint, otherLink() + allLink())}</div></section>
  <aside class="side" data-key="side-receive" data-enter="side"><div class="side-scroll">
      <section role="radiogroup" aria-label="${T.target}"><h2>${T.target}</h2>${libs}</section>
      <section><h2>${T.options}</h2>${toggle('restart', S.settings.restart, T.restart, T.restartHint)}${toggle('delete', S.settings.delete, T.del, T.delHint)}</section></div>
    <div class="cta"><div class="sum"><span>${T.selected}: ${count(picked.length, T.games)}</span><b>${size(total)}</b></div>
      <p class="hint ${cls}">${hint}</p>
      <button class="big blue" data-do="receive" data-key="cta" ${picked.length && !(short_ > 0) ? '' : 'disabled'}>${T.install}</button></div></aside>`;
}

/* ---------- transfer ---------- */
let shape = '', history_ = [], lastSample = 0, queue = [], shown = [], tail = '', tickTimer;
function jobRender() {
  const j = S.job;
  if (!j) return;
  // The skeleton is rebuilt only when the stage changes; numbers are updated in place.
  const key = [j.id, j.state, j.canSkip, j.current, j.part, j.drive, j.reason, j.canFree, j.restart, LANG, j.games.map(g => g.state + g.parts.length + g.size).join()].join('|');
  if (key !== shape) { shape = key; jobSkeleton(j); }
  jobNumbers(j);
}
function jobSkeleton(j) {
  const g = j.games[j.current] || { appid: '0', name: '', parts: [] };
  const src = j.kind !== 'send' && g.set ? `api/package-cover/${g.set}` : `api/cover/${g.appid}`;
  const where = j.drive ? `${j.label || T.noLabel} (${short(j.drive)})` : '';
  const ended = !active(j), hold = ['paused', 'needDrive'].includes(j.state);
  const what = {
    preparing: T.preparing, paused: T.paused, finishing: T.finishing, closeSteam: T.finishing, needDrive: T.waiting,
    verifying: `${T.verifying} ${where}${j.part > 1 ? `, ${(T.partIn || T.part.toLocaleLowerCase(LANG))} ${j.part}` : ''}`,
    copying: `${j.kind === 'send' ? T.copyTo : T.copyFrom} ${where}${j.part > 1 || g.parts.length ? `, ${(T.partIn || T.part.toLocaleLowerCase(LANG))} ${j.part}` : ''}`,
    done: `${j.kind === 'verify' ? T.doneCheck : j.kind === 'receive' ? T.doneRecv : j.verified ? T.doneSendOk : T.doneSend} ${T.doneIn} ${time(j.elapsed)}`, error: T.failed, cancelled: T.cancelled,
  }[j.state];
  const many = j.games.length > 1;
  const title = ended && many && j.state !== 'error' ? count(j.games.length, T.games) : g.name;
  const good = j.state === 'done' && !j.verdict?.list.length;
  show(`<section class="job" data-key="job"><div class="backdrop" data-key="b-${g.appid}" data-enter="fade" ${badArt.has(src) ? '' : `style="background-image:url('${esc(src)}')"`}></div><div class="job-in">
    <div class="head" data-key="head" data-enter="rise"><div class="cover" data-key="c-${g.appid}" data-enter="art">${art(src, g.appid, g.name)}</span>${good ? `<span class="badge" data-key="badge" data-enter="pop">${CHECK}</span>` : ''}</div><div class="grow"><p class="what">${esc(what)}</p><h1>${esc(title)}</h1></div>
      <div class="acts">${ended ? `<button class="btn" data-do="dismiss">${T.back}</button>`
        : `${['copying', 'verifying'].includes(j.state) ? `<button class="btn" data-do="pause">${T.pause}</button>` : j.state === 'paused' ? `<button class="btn blue" data-do="resume">${T.resume}</button>` : ''}
           ${j.canSkip ? `<button class="btn" data-do="skip">${T.skipCheck}</button>` : j.state === 'finishing' ? '' : `<button class="btn" data-do="cancel">${T.stop}</button>`}`}</div></div>
    ${j.state === 'error' ? `<div class="ask" data-key="error" data-enter="rise"><p style="margin:0;color:var(--text)">${esc(T.err[j.error] || T.err.other)}</p>${j.detail ? `<p class="detail">${esc(j.detail)}</p>` : ''}</div>` : ''}
    ${j.state === 'cancelled' || j.state === 'error' ? '' : `
    <div class="pct" data-key="pct" data-enter="rise"><b id="n-pct"></b><span id="n-amount"></span></div>
    <div data-key="bar" data-enter="rise" class="bar ${['copying', 'verifying'].includes(j.state) ? 'run ' : ''}${active(j) && j.verify ? 'two ' : ''}${j.verdict?.list.length || hold ? 'hold' : j.state === 'done' ? 'full' : ''}" role="progressbar" aria-valuemin="0" aria-valuemax="100"><i data-key="fill" data-live></i></div>`}
    <div data-key="ask-${j.state}-${j.reason || ''}" data-enter="rise">${ask(j)}</div>
    ${ended || ['needDrive', 'closeSteam'].includes(j.state) ? '' : `<ol class="ticker" id="ticker" data-key="ticker" data-live aria-hidden="true"></ol>
    <dl class="stats" data-key="stats" data-enter="rise"><div><dt>${T.speed}</dt><dd class="now" id="n-speed">—</dd></div><div><dt>${T.peak}</dt><dd id="n-peak">—</dd></div><div><dt>${T.left}</dt><dd id="n-eta">—</dd></div><div><dt>${T.fileCount}</dt><dd id="n-files">—</dd></div></dl>
    <canvas class="graph" id="graph" data-key="graph" data-live data-enter="rise" aria-hidden="true"></canvas>`}
    </div></section>
    ${many ? `<aside class="queue" data-key="queue" data-enter="side"><h2>${count(j.games.length, T.games)}</h2><ul>${j.games.map(x => `<li class="${x.state}">${art(j.kind !== 'send' ? `api/package-cover/${x.set}` : `api/cover/${x.appid}`, x.appid, x.name)}</span><div><p class="t">${esc(x.name)}</p><p class="m">${size(x.size)}${x.state === 'done' ? ` · ${T.copied.toLocaleLowerCase(LANG)}` : x.state === 'bad' ? ` · ${T.bad}` : ''}</p></div></li>`).join('')}</ul></aside>` : ''}`);
  if (!$('#ticker')?.children.length) for (const n of shown.splice(0)) addLine(n, false);
  jobDrives();
}
function ask(j) {
  const g = j.games[j.current];
  if (j.state === 'needDrive' && j.kind === 'send') {
    return `<div class="ask"><h2>${T.needSend}</h2><p>${esc(T.needSendHint(size(j.total - j.done), j.part, g.name))}</p><div class="list" id="pick"></div></div>`;
  }
  if (j.state === 'needDrive') {
    return `<div class="ask"><h2>${T.needRecv(j.part)}</h2><p>${T.needRecvHint}</p>
      ${j.canFree ? `<div class="extra"><div><b>${T.oneStick}</b><p>${T.oneStickHint}</p></div><button class="btn" data-do="free">${T.freeStick}</button></div>` : ''}</div>`;
  }
  if (j.state === 'closeSteam') {
    const [h, p] = j.reason === 'game' ? [T.closeGame, T.closeGameHint] : j.reason === 'manual' ? [T.closeManual, T.closeManualHint] : [T.closing, T.closingHint];
    return `<div class="ask ${j.reason === 'steam' ? 'calm' : ''}"><h2>${h}</h2><p>${p}</p>${j.reason === 'steam' ? '' : `<div class="acts"><button class="btn" data-do="skip">${T.skip}</button></div>`}</div>`;
  }
  if (j.state !== 'done') return '';
  if (j.kind === 'verify') return verdict(j.verdict, j);
  if (j.kind === 'receive') {
    const running = j.restart;
    return `<div class="ask calm"><p style="margin:0;color:var(--text)">${running ? T.recvNoRestart : S.settings.restart ? T.recvNote : T.recvStart}</p>
      ${j.kept ? `<p>${T.keptNote}</p>${j.kept.map(k => `<p class="detail">${esc(k)}</p>`).join('')}` : ''}
      ${running ? `<div class="acts"><button class="btn blue" data-do="restart">${T.restartNow}</button></div>` : ''}</div>`;
  }
  const byDrive = new Map();
  for (const x of j.games) for (const p of x.parts) {
    const k = `${p.label || T.noLabel} (${short(p.drive)})`;
    byDrive.set(k, [...(byDrive.get(k) || []), x.name + (x.parts.length > 1 ? ` (${(T.partIn || T.part.toLocaleLowerCase(LANG))} ${p.n})` : '')]);
  }
  const note = j.verified ? T.sentOk : j.verify ? T.sentUnchecked : '';
  return `${note ? `<p class="where ${j.verified ? 'good' : ''}">${note}</p>` : ''}${j.skipped ? `<div class="ask"><p style="margin:0">${T.skippedNote(j.skipped)}</p></div>` : ''}<div class="where">${[...byDrive].map(([d, n]) => `<div><b>${esc(d)}</b>: ${n.map(esc).join(', ')}</div>`).join('')}</div>
    <div class="ask calm"><h2>${T.nextTitle}</h2><ol class="steps"><li>${byDrive.size > 1 ? T.next1b : T.next1}</li><li>${S.settings.withApp ? T.next2 : T.next2b}</li><li>${T.next3}</li></ol></div>`;
}
function verdict(v, j) {
  const n = count(j.fileTotal, T.files), bad = v.damaged + v.changed + v.missing;
  const list = v.list.length ? `<ul class="diff">${v.list.map(x => `<li><span>${esc(x.path.replaceAll('/', '\\'))}</span><em>${T.why[x.why]}</em></li>`).join('')}${bad > v.list.length ? `<li>${T.andMore(bad - v.list.length)}</li>` : ''}</ul>` : '';
  const extra = v.extra ? `<p>${T.extra(v.extra)}</p>` : '';
  if (v.damaged) return `<div class="ask bad"><h2>${T.damagedTitle}</h2><p>${T.damagedNote(count(v.damaged, T.files))}</p>${list}</div>`;
  if (bad) return `<div class="ask"><h2>${T.changedTitle}</h2><p>${T.changedNote}</p>${list}${extra}</div>`;
  return `<div class="ask calm"><p style="margin:0;color:var(--text)">${v.compared ? T.allSame(n) : T.onlySums(n)}</p>${extra}</div>`;
}
function jobDrives() {
  const box = $('#pick'), j = S.job;
  if (!box || !j) return;
  const need = Math.min(32 * 2 ** 20, j.needLeft || 0) + 24 * 2 ** 20;
  box.innerHTML = S.drives.filter(d => !d.system).map(d => {
    const ok = d.free >= need;
    return `<button class="card" data-do="give" data-id="${esc(d.path)}" ${ok ? '' : 'disabled'}><span class="row"><span class="name">${esc(driveName(d))}</span><span>${ok ? T.use : ''}</span></span>
      <span class="cap"><i class="used" style="width:${((d.total - d.free) / d.total * 100).toFixed(2)}%"></i></span>
      <span class="meta"><span>${size(d.free)} ${T.free}</span>${ok ? '' : `<span>${T.full}</span>`}</span></button>`;
  }).join('') || `<p style="margin:0">${T.noDrives}</p>`;
}
const checking = j => j.kind === 'verify' || j.state === 'verifying' || (j.state === 'paused' && j.verify && j.done >= j.total);
function jobNumbers(j) {
  const put = (id, v) => { const e = $(id); if (e && e.textContent !== v) e.textContent = v; };
  put('#n-pct', pct(j) + '%');
  put('#n-amount', j.state === 'preparing' ? count(j.fileTotal, T.files) : `${active(j) && j.verify ? (checking(j) ? T.phaseCheck : T.phaseCopy) + ': ' : ''}${size(j.state === 'done' ? j.total : checking(j) ? j.checked : j.done)} ${T.of} ${size(j.total)}`);
  const bar = $('.bar');
  if (bar) { bar.firstElementChild.style.width = share(j) * 100 + '%'; bar.setAttribute('aria-valuenow', pct(j)); }
  const moving = ['copying', 'verifying'].includes(j.state);
  put('#n-speed', moving ? speed(j.speed) : '—');
  put('#n-peak', j.peak ? speed(j.peak) : '—');
  put('#n-eta', moving && j.eta ? time(j.eta) : '—');
  put('#n-files', j.fileTotal ? `${(checking(j) ? j.checkedFiles : j.files).toLocaleString(LANG)} / ${j.fileTotal.toLocaleString(LANG)}` : '—');
  feed(j.recent);
  const now = performance.now();
  if (moving && now - lastSample > SAMPLE) { lastSample = now; history_.push(j.speed); if (history_.length > 400) history_.shift(); }
  if (moving) graphRun(); else graph();
}
// File names roll upwards under the bar; the bottom one is being copied now.
function feed(names) {
  let i = names.lastIndexOf(tail);
  for (const n of names.slice(i + 1)) if (n !== tail) { queue.push(n); tail = n; }
  if (queue.length > 5) queue.splice(0, queue.length - 5);
  if (!tickTimer) tickTimer = setInterval(() => {
    if (!queue.length) { clearInterval(tickTimer); tickTimer = null; return; }
    addLine(queue.shift(), true);
  }, 110);
}
function addLine(path, roll) {
  shown = [...shown, path].slice(-5);
  const t = $('#ticker');
  if (!t) return;
  const cut = path.lastIndexOf('/') + 1, li = document.createElement('li');
  li.innerHTML = `<span class="dir">${esc(path.slice(0, cut).replaceAll('/', '\\'))}</span><span class="file">${esc(path.slice(cut))}</span>`;
  if (roll) li.className = 'in';
  t.append(li);
  while (t.children.length > 6) t.firstChild.remove();
  void li.offsetWidth;
  li.className = '';
  [...t.children].reverse().forEach((e, i) => e.style.setProperty('--i', i));
}
const SAMPLE = 480;
let peakNow = 1, graphOn = false;
function graph() {
  const c = $('#graph');
  if (!c) return;
  const r = devicePixelRatio || 1, w = c.clientWidth, h = c.clientHeight;
  if (!w || !h) return;
  if (c.width !== Math.round(w * r) || c.height !== Math.round(h * r)) { c.width = Math.round(w * r); c.height = Math.round(h * r); }
  const x = c.getContext('2d');
  x.setTransform(r, 0, 0, r, 0, 0);
  x.clearRect(0, 0, w, h);
  const step = 7, n = Math.floor(w / step), data = history_.slice(-n - 1);
  const t = still.matches ? 1 : Math.min(1, (performance.now() - lastSample) / SAMPLE), grow = 1 - (1 - t) ** 3;
  const target = Math.max(1, ...data) * 1.08;
  peakNow = still.matches || peakNow === 1 ? target : peakNow + (target - peakNow) * .12; // the scale eases, too
  const shift = data.length > n ? t * step : 0; // once full, the chart scrolls
  x.fillStyle = '#ffffff0d';
  for (const f of [0, .5, 1]) x.fillRect(0, Math.round((h - 1) * f), w, 1);
  data.forEach((v, i) => {
    const last = i === data.length - 1, b = Math.max(2, Math.min(1, v / peakNow) * h * (last ? grow : 1));
    x.fillStyle = last ? '#67c1f5' : '#1a7fcf';
    x.fillRect(i * step - shift, h - b, step - 2, b);
  });
}
// Runs at 30 frames a second, and only while something is being copied and visible.
function graphRun() {
  if (graphOn) return;
  if (still.matches) return graph();
  graphOn = true;
  let last = 0;
  const frame = now => {
    if (!S.jobView || !$('#graph') || !['copying', 'verifying'].includes(S.job?.state)) { graphOn = false; graph(); return; }
    if (now - last > 32) { last = now; graph(); }
    requestAnimationFrame(frame);
  };
  requestAnimationFrame(frame);
}
addEventListener('resize', () => { tabLine(); if (S.jobView) graph(); });

function openJob() { S.jobView = true; shape = ''; frame(); jobRender(); }
function onJob(j) {
  const before = S.job;
  S.job = j;
  HUB.tell(STORE, { busy: active(j), pct: j ? pct(j) : 0 });
  if (j && (!before || before.id !== j.id)) { history_ = []; queue = []; shown = []; tail = ''; lastSample = 0; peakNow = 1; openJob(); return; }
  if (!j) { if (S.jobView) { S.jobView = false; render(); } footJob(); return; }
  if (before && active(before) && !active(j)) {
    if (j.state === 'done' && j.kind === 'send') S.picked.clear(); // keep the choice after a failure
    loadState().then(() => { loadDrives(true); if (S.jobView) { shape = ''; frame(); jobRender(); } });
  }
  if (S.jobView) jobRender(); else footJob();
}
function listen() {
  const es = new EventSource('api/events');
  es.onmessage = e => onJob(JSON.parse(e.data));
}

/* ---------- actions ---------- */
// The program stays on a drive as long as games of either store are there.
const lastOnDrives = p => p.parts.every(x => S.packages.every(q => q.set === p.set || q.parts.every(y => y.drive !== x.drive))
  && !(HUB.about(STORE).drives || []).includes(x.drive));
const toggleIn = (set, v) => { set.has(v) ? set.delete(v) : set.add(v); };
const ACT = {
  game(id, el) { if (el.getAttribute('aria-disabled') === 'true') return toast(el.querySelector('.meta').textContent); toggleIn(S.picked, id); render(); },
  drive(id) {
    S.touchedDrives = true;
    S.pickedDrives = S.pickedDrives.includes(id) ? S.pickedDrives.filter(x => x !== id) : [...S.pickedDrives, id];
    render();
  },
  pack(id) { S.touchedPacks = true; toggleIn(S.packs, id); render(); },
  library(id) { S.library = id; render(); },
  menu: () => setMenu(S.menu === 'sort' ? '' : 'sort'),
  langs: () => setMenu(S.menu === 'lang' ? '' : 'lang'),
  sort(id, el) {
    if (el.getAttribute('aria-disabled') === 'true') return;
    save({ [STORE + 'Sort']: id }).catch(() => {});
    glide(() => setMenu(''));
  },
  lang(id) {
    LANG = id; T = TEXT[id];
    document.documentElement.lang = id;
    save({ lang: id }).catch(() => {});
    shape = '';
    setMenu('');
    if (S.jobView) jobRender();
  },
  toggle(id) { save({ [id]: !S.settings[id] }); render(); },
  all() { S.allDrives = !S.allDrives; return loadDrives(true); }, // hidden disks also lose their selection
  async refresh(_, el) {
    el?.firstElementChild.animate([{ transform: 'none' }, { transform: 'rotate(360deg)' }], { duration: still.matches ? 0 : 650, easing: 'cubic-bezier(.4,.1,.3,1)' });
    badArt.clear(); await loadState(); await loadDrives(true);
  },
  async folder() {
    const { path } = await post('api/pick-folder');
    if (!path) return;
    const old = S.settings.steam, had = S.libraries.length;
    await save({ steam: path });
    await loadState();
    if (S.libraries.length <= had && !S.libraries.some(l => path.toLowerCase().startsWith(l.path.toLowerCase()))) {
      await save({ steam: old }); await loadState(); toast(T.wrongFolder);
    }
    render();
  },
  async send() {
    const drives = S.pickedDrives.map(id => S.drives.find(d => driveId(d) === id)?.path).filter(Boolean);
    await post('api/send', { appids: [...S.picked], drives, compress: S.settings.compress, withApp: S.settings.withApp, verify: S.settings.verify });
  },
  async receive() {
    await post('api/receive', { sets: [...S.packs], library: S.library, restart: S.settings.restart, delete: S.settings.delete });
    if (S.settings.delete) save({ delete: false }).catch(() => {}); // asked for once, not for good
    S.touchedPacks = false;
  },
  other: () => HUB.go(OTHER, 'receive'),
  verify: id => post('api/verify', { set: id }),
  async trash(id) {
    const p = S.packages.find(x => x.set === id);
    const answer = p && await modal({ title: T.removeQ(p.name), text: T.removeNote, check: lastOnDrives(p) ? T.removeApp : '', note: lastOnDrives(p) ? '' : T.keepsApp, yes: T.yesRemove, no: T.cancel, danger: true });
    if (answer) {
      await post('api/package/delete', { set: id, app: answer.checked });
      loadDrives(true);
    }
  },
  pause: () => post('api/job/pause'),
  resume: () => post('api/job/resume'),
  skip: () => post('api/job/skip'),
  async cancel() {
    if (await modal({ title: T.stopQ, text: stopText(), yes: T.yesStop, no: T.keep, danger: true })) post('api/job/cancel');
  },
  give: path => post('api/job/drive', { path }),
  async free() { await post('api/job/free'); toast(T.freed); loadDrives(true); },
  dismiss: () => post('api/job/dismiss'),
  async restart(_, el) { el.disabled = true; await post('api/steam/restart'); },
};
document.addEventListener('click', e => {
  if (S.menu && e.target.closest('.pick') !== $('.menu').parentElement) setMenu('', false);
  const b = e.target.closest('[data-do]');
  if (b && !b.disabled) Promise.resolve(ACT[b.dataset.do](b.dataset.id, b)).catch(() => {});
});
document.addEventListener('input', e => {
  if (e.target.id === 'q') { S.query = e.target.value; glide(render); }
});
addEventListener('blur', () => setMenu('', false));
document.addEventListener('keydown', e => {
  const pick = e.target.closest?.('.pick');
  if (!S.menu) { if (pick && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) { e.preventDefault(); setMenu(pick.querySelector('button').id); } return; }
  if (e.key === 'Escape' || e.key === 'Tab') { if (e.key === 'Escape') e.preventDefault(); return setMenu(''); }
  const rows = [...document.querySelectorAll('.menu button')], at = rows.indexOf(document.activeElement);
  const to = { ArrowDown: at + 1, ArrowUp: at < 0 ? -1 : at - 1, Home: 0, End: -1 }[e.key];
  if (to !== undefined) { e.preventDefault(); rows.at(to % rows.length).focus(); }
});
document.addEventListener('contextmenu', e => e.preventDefault());
document.addEventListener('keydown', e => { if (e.key === 'F5' || (e.ctrlKey && e.key === 'r')) { e.preventDefault(); if (!S.jobView) ACT.refresh(); } });
$('.tabs').addEventListener('click', e => {
  const b = e.target.closest('[data-tab]');
  if (!b) return;
  pageFrom = b.dataset.tab === 'receive' ? 1 : -1;
  S.tab = b.dataset.tab; S.jobView = false;
  render();
  loadState().then(() => loadDrives(true));
});
$('#folder').onclick = () => ACT.folder().catch(() => {});
$('#foot-job').onclick = openJob;
$('#units').onclick = () => {
  save({ bytes: !S.settings.bytes }).catch(() => {});
  frame();
  if (S.jobView && S.job) jobNumbers(S.job);
};
// Called by the window when someone closes it during a transfer.
const stopText = () => S.job?.kind === 'verify' || S.job?.canSkip ? T.stopCheck : S.job?.kind === 'send' ? T.stopSend : T.stopReceive;
async function askQuit() {
  if ($('#modal').open) return;
  if (!await modal({ title: T.quitQ, text: stopText(), yes: T.yesQuit, no: T.keep, danger: true })) return;
  toast(T.quitting);
  await post('api/job/cancel');
  const t = setInterval(() => { if (!active(S.job)) { clearInterval(t); HUB.quit(); } }, 200);
}

/* ---------- the other page ---------- */
const redraw = () => { frame(); shape = ''; if (S.jobView) jobRender(); else render(); };
window.PAGE = {
  askQuit,
  sync: () => loadState().then(redraw).catch(() => {}),
  heard() { if (S.loaded) { modeButton(); if (!S.jobView && S.tab === 'receive') render(); } },
  shown(tab) {
    if (!S.loaded) return;
    if (tab) { S.tab = tab; S.jobView = false; }
    redraw();
    loadState().then(() => loadDrives(true)).catch(() => {});
  },
};

(async () => {
  await loadState();
  render();
  await loadDrives(true);
  if (!S.games.length && S.packages.length) { S.tab = 'receive'; render(); }
  listen();
  let turn = 0; // the page in the background looks at the drives less often
  setInterval(() => { if (visible() || ++turn % 4 === 0) loadDrives().catch(() => {}); }, 1500);
})();
