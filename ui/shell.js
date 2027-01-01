'use strict';
// The window shows one of two pages: Steam or Epic. This file switches between them and passes
// along what one has to know about the other. The program always starts with Steam.
history.replaceState(null, '', '/');
const frames = {}, news = { steam: {}, epic: {} };
const other = store => store === 'steam' ? 'epic' : 'steam';
const page = store => frames[store]?.contentWindow.PAGE; // set once the page has loaded

function load(store) {
  const f = frames[store] = document.createElement('iframe');
  f.src = `/${store}/`;
  f.title = store === 'steam' ? 'Steam' : 'Epic Games';
  f.inert = true;
  document.body.append(f);
}

/* ---------- pixels ---------- */
// The new page eats the old one: from the button outwards, square by square, a coloured pixel
// pops up, and where it shrinks again the new page is already there.
const COLOURS = {
  steam: ['#1a9fff', '#67c1f5', '#1a5fd0', '#2a475e', '#c7d5e0'],
  epic: ['#ffffff', '#26bbff', '#3a3a3e', '#101014', '#acacad'],
};
const SPREAD = 620, POP = 150, HOLD = 40; // milliseconds
// Windows reports "reduced motion" when its animation effects are off, which is common on slower
// and tuned PCs. This one plays regardless: it is short, and only ever follows a click.
function eat(frame, store, from) {
  const w = innerWidth, h = innerHeight, side = Math.ceil(Math.max(w / 22, h / 14)), r = devicePixelRatio || 1;
  const reach = Math.hypot(Math.max(from.x, w - from.x), Math.max(from.y, h - from.y));
  const cells = [];
  for (let y = 0; y < h; y += side) for (let x = 0; x < w; x += side) {
    const far = Math.hypot(x + side / 2 - from.x, y + side / 2 - from.y) / reach;
    cells.push({ x, y, at: Math.max(0, far * .8 + Math.random() * .2) * SPREAD, colour: COLOURS[store][Math.floor(Math.random() * 5)] });
  }
  const c = document.createElement('canvas'), g = c.getContext('2d');
  c.width = w * r; c.height = h * r;
  g.scale(r, r);
  document.body.append(c);
  frame.style.clipPath = 'path("M0 0")';
  return new Promise(done => {
    let last, t = 0, eaten = -1;
    const ease = t => 1 - (1 - t) ** 3;
    const tick = now => {
      t += Math.min(50, now - (last ?? now)); // a slow computer shows fewer steps, but never skips it all
      last = now;
      let hole = '', n = 0;
      g.clearRect(0, 0, w, h);
      for (const p of cells) {
        const a = t - p.at;
        if (a > POP) { hole += `M${p.x} ${p.y}h${side}v${side}h${-side}z`; n++; }
        const s = a <= 0 ? 0 : a < POP ? ease(a / POP) : a < POP + HOLD ? 1 : 1 - ease(Math.min(1, (a - POP - HOLD) / POP));
        if (s <= 0) continue;
        const d = Math.ceil(side * s);
        g.fillStyle = p.colour;
        g.fillRect(p.x + (side - d) / 2, p.y + (side - d) / 2, d, d);
      }
      if (n !== eaten) { eaten = n; frame.style.clipPath = n ? `path("${hole}")` : 'path("M0 0")'; }
      if (t < SPREAD + 2 * POP + HOLD) return requestAnimationFrame(tick);
      frame.style.clipPath = '';
      c.remove();
      done();
    };
    requestAnimationFrame(tick);
  });
}

/* ---------- switching ---------- */
let moving = false;
window.shell = {
  open: 'steam',
  async go(store, tab, from = { x: innerWidth / 2, y: 30 }) {
    const was = this.open;
    if (was === store || moving) return;
    moving = true;
    this.open = store;
    const a = frames[was], b = frames[store];
    a.className = 'leaving'; a.inert = true;
    page(store)?.shown(tab);
    b.className = 'on';
    setTimeout(() => window.nativeTheme?.(store), 250);
    await eat(b, store, from);
    a.className = ''; b.inert = false;
    b.contentWindow.focus();
    moving = false;
  },
  // News from one page (its transfer, the packages it sees) for the other one.
  tell(store, what) { Object.assign(news[store], what); page(other(store))?.heard(); },
  about: store => news[other(store)],
  settingsChanged(store) { page(other(store))?.sync(); },
  quit() { window.nativeQuit?.(); },
};
// Called by the window when someone closes it during a transfer.
window.askQuit = async () => {
  const busy = ['steam', 'epic'].find(s => news[s].busy);
  if (!busy) return;
  await shell.go(busy);
  page(busy)?.askQuit();
};
document.addEventListener('contextmenu', e => e.preventDefault());
addEventListener('keydown', e => { if (e.key === 'F5' || (e.ctrlKey && e.key === 'r')) e.preventDefault(); });

load('steam'); load('epic');
frames.steam.className = 'on';
frames.steam.inert = false;
