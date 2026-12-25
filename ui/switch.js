'use strict';
// The button in the top bar that switches between Steam and Epic Games mode. Both pages use it;
// each styles it like its own launcher.
const STORE = location.pathname.split('/')[1], OTHER = STORE === 'steam' ? 'epic' : 'steam';
const HUB = parent.shell;
const storeName = { steam: 'Steam', epic: 'Epic' };
const visible = () => HUB.open === STORE;

function modeButton() {
  const b = document.querySelector('#mode'), about = HUB.about(STORE);
  if (!b.children.length) {
    const dots = [[0, 0], [5, 0], [10, 0], [0, 5], [5, 5], [10, 5], [0, 10], [5, 10], [10, 10]];
    b.innerHTML = `<svg viewBox="0 0 14 14" fill="currentColor" aria-hidden="true">${dots.map(([x, y]) => `<rect x="${x}" y="${y}" width="4" height="4"/>`).join('')}</svg><span></span><em hidden></em>`;
    b.onclick = () => {
      const r = b.getBoundingClientRect();
      HUB.go(OTHER, null, { x: r.left + r.width / 2, y: r.top + r.height / 2 });
    };
  }
  b.querySelector('span').textContent = T.mode;
  // The transfer on the other page, or how many games for it the drives hold.
  const em = b.querySelector('em');
  em.hidden = !(about.busy || about.packs);
  em.textContent = about.busy ? about.pct + '%' : about.packs || '';
  b.title = em.hidden ? '' : about.busy ? T.otherBusy(storeName[OTHER]) : T.otherPacks(storeName[OTHER], about.packs);
}
const otherLink = () => {
  const n = HUB.about(STORE).packs;
  return n ? `<button class="link" data-do="other" data-key="other">${T.otherPacks(storeName[OTHER], n)}. ${T.otherShow}</button>` : '';
};
