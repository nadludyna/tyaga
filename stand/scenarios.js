// Scenarios: the stand's page used the way people use it, not only the obvious way, and what
// should happen checked. tyagaCheck measures how the page looks; this checks what it does.
//   stand/run.sh (or run-windows.sh)      → prints the page address
//   node stand/scenarios.js <address> [name,name…]   → needs Playwright, like ci.js
// The fake yt-dlp: TINY is a short clip, NEW gives a video a title of its own ("Song 07"),
// FAIL fails, SKIP is a playlist with a private video (stand/README.md).
const { chromium } = require('playwright');
const [url, only] = process.argv.slice(2);
if (!url) { console.error('usage: node stand/scenarios.js <stand address> [scenario,…]'); process.exit(2); }
const sleep = ms => new Promise(r => setTimeout(r, ms));
// Each run's videos are new ones: the stand's folder keeps the last run's files ("already
// there"), and ТЯГА remembers what it looked up. The title is "Song " + R + tag.
const R = Math.random().toString(36).slice(2, 4);
const L = (tag, kind = '') => `https://youtu.be/${kind}NEW${R}${tag}`;
let pg, cur = '';
const fails = [];
function expect(ok, what) { console.log(`  ${ok ? 'ok  ' : 'FAIL'} ${what}`); if (!ok) fails.push(`${cur}: ${what}`); }

const box = () => pg.$eval('#links', b => b.value);
const msg = () => pg.$eval('#msg', m => m.textContent.trim());
const rows = () => pg.$$eval('.job', js => js.map(j => ({ cls: j.className, name: (j.querySelector('.name') || {}).textContent || '', text: j.innerText.replace(/\s+/g, ' ') })));
async function paste(text, wait = 2500) { // as Ctrl+V does it: through the page's own paste handling
  await pg.click('#links');
  await pg.evaluate(t => {
    const b = document.getElementById('links'), dt = new DataTransfer(); dt.setData('text/plain', t);
    if (b.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true }))) { b.value += t; b.dispatchEvent(new Event('input', { bubbles: true })); }
  }, text);
  await sleep(wait);
}
// "As one file" on a playlist's preview, once the preview has looked the playlist up, and
// checked to be on.
async function oneFile() {
  await pg.waitForFunction(() => !/Looking at the link|Смотрю, что за ссылка/.test(document.getElementById('pv').textContent), null, { timeout: 30000 });
  await pg.click('.pv .chip[data-tip="Join into one file with chapters"]');
  await pg.waitForSelector('.pv .chip.on[data-tip="Join into one file with chapters"]', { timeout: 5000 });
}
async function go() { await pg.click('.opts .go'); await sleep(700); }
const busy = () => pg.evaluate(() => [...document.querySelectorAll('.job .lane')].some(l => !l.classList.contains('shut')));
async function idle(ms = 120000) {
  const t0 = Date.now();
  while (Date.now() - t0 < ms) { await sleep(700); if (!(await busy())) { await sleep(1200); if (!(await busy())) return; } }
  expect(false, 'downloads finished within ' + ms / 1000 + ' s');
}
async function clean() { await idle(); await pg.evaluate(() => api('/api/clear', {})); await pg.fill('#links', ''); await pg.evaluate(() => addMsg('')); await sleep(1500); }
// Is the row of the download that's running inside the list's visible part?
const runningInView = () => pg.evaluate(() => {
  const r = document.querySelector('.job.running'), l = document.getElementById('list');
  if (!r) return null;
  const a = r.getBoundingClientRect(), b = l.getBoundingClientRect();
  return a.top >= b.top - 1 && a.bottom <= b.bottom + 1;
});

// A page of ТЯГА's Linux window off Hyprland (os=linux), in a stand-in that acts as Chromium's
// window did on KWin: outerHeight has the asked height at once, innerHeight only once the desktop
// has resized the window (400 ms later), and a title bar of 30 px of the browser's own. It opens
// 653 wide, as ТЯГА's browser window did before it was made as narrow as the options row.
async function kwinPage() {
  const p = await pg.context().newPage();
  await p.addInitScript(() => {
    const w = window.__win = { outer: 600, inner: 570, bar: 30, avail: 756, asks: [], width: 653 };
    Object.defineProperty(window, 'outerHeight', { get: () => w.outer });
    Object.defineProperty(window, 'innerHeight', { get: () => w.inner });
    Object.defineProperty(window, 'outerWidth', { get: () => w.width });
    Object.defineProperty(window, 'innerWidth', { get: () => w.width });
    Object.defineProperty(screen, 'availHeight', { get: () => w.avail });
    window.resizeTo = (x, h) => {
      w.asks.push(h); w.outer = h;
      setTimeout(() => { w.inner = h - w.bar; w.width = x; dispatchEvent(new Event('resize')); }, 400);
    };
  });
  await p.goto(url + '&os=linux&w=1');
  return p;
}

const S = {
  // Linux without Hyprland (os=linux): the page sizes its browser window itself with resizeTo
  // (kwinPage). A height asked while the window was still resizing took the difference between
  // outerHeight and innerHeight for a bar of the browser's, and the window stayed that much too
  // tall: an empty band under the water.
  // On a small screen the window must stay inside it, with room for the desktop's title bar: KWin
  // maximises a window as tall as the free part of the screen, and then resizeTo does nothing.
  linuxWindow: async () => {
    const p = await kwinPage();
    await p.waitForFunction(() => window.__win.asks.length > 0);
    await sleep(150); // the first resize is on its way: a link makes the page ask again
    await p.fill('#links', L('lw1', 'TINY')); await p.dispatchEvent('#links', 'input');
    await sleep(3500);
    const w = await p.evaluate(() => Object.assign({ fit: lastFit }, window.__win));
    expect(Math.abs(w.inner - w.fit) <= 1, `the window fits the page, no band under it (page ${w.fit} px, window ${w.inner} px; asked ${w.asks.join(', ')})`);
    await p.evaluate(() => { window.__win.avail = 480; window.__win.asks = []; });
    await p.fill('#links', [L('lw1', 'TINY'), L('lw2', 'TINY'), L('lw3', 'TINY')].join('\n')); await p.dispatchEvent('#links', 'input');
    await sleep(3500);
    const s = await p.evaluate(() => window.__win);
    expect(s.asks.length && Math.max(...s.asks) <= s.avail - 80, `on a 480 px screen the window stays inside it with room for a title bar (asked ${s.asks.join(', ')})`);
    await p.close();
  },
  // The browser's window off Hyprland is as wide as the options row (625) and stays so: 653 wide
  // its spare width went into a 35 px gap by the folder button, and a window the user dragged
  // wider slid the sky over the header against the card (the owner, on KDE).
  linuxWidth: async () => {
    const p = await kwinPage();
    await sleep(2000);
    expect(await p.evaluate(() => window.__win.width) === 625, `the window is made as wide as the options row (${await p.evaluate(() => window.__win.width)} px)`);
    await p.evaluate(() => { window.__win.width = 800; dispatchEvent(new Event('resize')); }); // the user drags its edge
    await sleep(1200);
    expect(await p.evaluate(() => window.__win.width) === 625, `dragged wider, it gets its width back (${await p.evaluate(() => window.__win.width)} px)`);
    await p.close();
  },
  // The note over the options on first start ("Getting yt-dlp ready…") goes once the tools are
  // in: the window gives its height back. With the list empty, nothing refitted the window, and
  // it kept the note's height as an empty band under the water (seen on KDE Plasma).
  setupNote: async () => {
    const p = await kwinPage();
    let note = true;
    await p.route('**/api/state', async r => {
      const res = await r.fetch(), s = await res.json();
      s.problem = ''; s.setup = note ? 'Getting yt-dlp ready…' : '';
      r.fulfill({ response: res, json: s });
    });
    await p.reload();
    await p.waitForSelector('#setup:not([hidden])');
    await sleep(2500);
    const before = await p.evaluate(() => window.__win.inner);
    note = false;
    await p.waitForSelector('#setup[hidden]', { state: 'attached' });
    await sleep(2500);
    const w = await p.evaluate(() => Object.assign({ page: Math.ceil(document.querySelector('.card.form').getBoundingClientRect().bottom + mainPad()) }, window.__win));
    expect(Math.abs(w.inner - w.page) <= 1, `with the note gone the window fits the page again (page ${w.page} px, window ${w.inner} px, ${before} px with the note)`);
    await p.close();
  },
  // Download with the list empty: the window grows once, to the list's height. While it was
  // growing, a fit measured the page with the link's preview still under the options and asked
  // 180 px more; on Linux (not transparent) that showed as an empty band for 0.7 s.
  comeIn: async () => {
    const p = await kwinPage();
    await p.evaluate(() => api('/api/clear', {}));
    await sleep(1500);
    await p.fill('#links', L('ci1', 'TINY')); await p.dispatchEvent('#links', 'input');
    await sleep(3500);
    await p.evaluate(() => { window.__win.asks = []; });
    await p.click('.opts .go');
    await sleep(2500);
    const s = await p.evaluate(() => window.__win);
    const last = s.asks[s.asks.length - 1];
    expect(s.asks.length && Math.max(...s.asks) <= last + 1, `the window grows straight to the list's height, never past it (asked ${s.asks.join(', ')})`);
    await p.close();
  },
  // A message from a chat: words around the links, one without https://, a comma after one.
  chat: async () => {
    await paste(`глянь ${L('c1', 'TINY')}, и ещё www.youtube.com/watch?v=TINYNEW${R}c2 огонь`);
    const b = (await box()).trim().split('\n');
    expect(b.length === 2, 'both links found in the text (' + b.length + ')');
    expect(b.every(l => /^https:\/\//.test(l) && !/,$/.test(l)), 'links get https:// and lose the comma');
  },
  // Ctrl+Z takes a paste back, as in any text box, and Ctrl+Y puts it again (the box is
  // rebuilt one link per line on a paste: it mustn't lose its undo). Real Ctrl+V and a real
  // clipboard: a paste event made by a script doesn't go into the browser's undo the same way.
  undo: async () => {
    const A = 'https://youtu.be/TINYua' + R + 'aa', B = 'https://youtu.be/TINYub' + R + 'bb';
    await pg.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: new URL(url).origin });
    const ctrlV = async t => { await pg.evaluate(t => navigator.clipboard.writeText(t), t); await pg.keyboard.press('Control+V'); await sleep(300); };
    const key = async k => { await pg.keyboard.press(k); await sleep(300); };
    await pg.fill('#links', ''); await pg.click('#links'); await ctrlV(A); await ctrlV(B);
    expect((await box()) === A + '\n' + B + '\n', `two links pasted (${JSON.stringify(await box())})`);
    await key('Control+Z');
    expect((await box()) === A + '\n', `Ctrl+Z takes the second paste back (${JSON.stringify(await box())})`);
    expect((await pg.$eval('#goN', e => e.hidden)), 'and Download no longer counts two');
    await key('Control+Y');
    expect((await box()) === A + '\n' + B + '\n', `Ctrl+Y puts it again (${JSON.stringify(await box())})`);
    await pg.fill('#links', ''); await pg.click('#links'); await pg.keyboard.type('глянь '); await ctrlV(A); await key('Control+Z');
    expect((await box()) === 'глянь ', `words typed before a paste come back with Ctrl+Z (${JSON.stringify(await box())})`);
    // Typed after a paste: Ctrl+Z takes the typing back (the browser, a letter or a word at a
    // time), then the paste.
    await pg.fill('#links', ''); await pg.click('#links'); await ctrlV(A); await pg.keyboard.type('xy');
    const seen = [];
    for (let i = 0; i < 4 && (await box()) !== ''; i++) { await key('Control+Z'); seen.push(await box()); }
    expect(seen.includes(A + '\n') && seen[seen.length - 1] === '', `typed after a paste: Ctrl+Z takes the typing back, then the paste (${JSON.stringify(seen)})`);
    // Ctrl+V with the focus outside the box (a click on an empty part of the window): the link
    // lands in the box all the same.
    await pg.fill('#links', ''); await pg.mouse.click(4, 4); await pg.evaluate(() => document.activeElement.blur());
    await ctrlV(B);
    expect((await box()) === B + '\n', `Ctrl+V with the focus elsewhere puts the link in the box (${JSON.stringify(await box())})`);
  },
  // The box's ×: there only while the box has something in it; a click empties the box and the
  // previews go with the links; Ctrl+Z brings them back (the owner: no way to drop links added
  // by mistake but deleting them by hand).
  boxX: async () => {
    const shown = () => pg.$eval('#linksX', b => getComputedStyle(b).opacity === '1' && getComputedStyle(b).pointerEvents !== 'none');
    await pg.fill('#links', ''); await pg.dispatchEvent('#links', 'input'); await sleep(300);
    expect(!(await shown()), 'no × in an empty box');
    const A = L('x1', 'TINY'), B = L('x2', 'TINY');
    await paste(A + '\n' + B, 2500);
    expect(await shown(), 'the × shows once there are links');
    const pvBefore = await pg.$$eval('#pv .pvi', e => e.length);
    const at = await pg.$eval('#links', b => b.getBoundingClientRect().height);
    await pg.click('#linksX'); await sleep(600);
    expect((await box()) === '', `a click empties the box (${JSON.stringify(await box())})`);
    expect(!(await shown()), 'and the × goes');
    expect(pvBefore === 2 && (await pg.$$eval('#pv .pvi', e => e.length)) === 0, `the previews go with the links (${pvBefore} → ${await pg.$$eval('#pv .pvi', e => e.length)})`);
    expect(await pg.$eval('#goN', e => e.hidden), 'Download no longer counts them');
    expect(await pg.evaluate(() => document.activeElement.id === 'links'), 'the box keeps the focus, for the next link');
    await pg.keyboard.press('Control+Z'); await sleep(500);
    expect((await box()).trim().split('\n').length === 2, `Ctrl+Z brings the links back (${JSON.stringify(await box())})`);
    expect(Math.abs((await pg.$eval('#links', b => b.getBoundingClientRect().height)) - at) < 1, 'the box is as tall as before');
    await pg.fill('#links', ''); await pg.dispatchEvent('#links', 'input'); await sleep(300);
  },
  // A link put into the middle of another one, or links stuck together: each its own, whole.
  // Ctrl+V goes through the page's paste handling; a link dragged in with the mouse doesn't
  // (a real drop, through Chromium's own drag and drop); a chat message can have them glued.
  glued: async () => {
    const A = 'https://youtu.be/TINYga' + R + 'aa', B = 'https://www.youtube.com/watch?v=TINYgb' + R + 'bb', C = 'youtu.be/TINYgc' + R + 'cc';
    const want = [A, B].join('\n');
    const caret = async (text, at) => { await pg.fill('#links', text); await pg.$eval('#links', (e, c) => { e.focus(); e.selectionStart = e.selectionEnd = c; }, at); };
    await caret(A, 22); await paste(B, 600);
    expect((await box()).trim() === want, `Ctrl+V into the middle of a link: both whole (${JSON.stringify(await box())})`);
    await caret(A, 22);
    const r = await pg.$eval('#links', e => { const b = e.getBoundingClientRect(); return { x: b.left + 30, y: b.top + 12 }; });
    const cdp = await pg.context().newCDPSession(pg);
    const data = { items: [{ mimeType: 'text/plain', data: B }], dragOperationsMask: 1 };
    for (const type of ['dragEnter', 'dragOver', 'drop']) await cdp.send('Input.dispatchDragEvent', { type, x: r.x, y: r.y, data });
    await sleep(600);
    expect((await box()).trim() === want, `a link dragged into the middle of another: both whole (${JSON.stringify(await box())})`);
    await pg.fill('#links', ''); await paste('вот ' + A + B + C + ' и всё', 600);
    expect((await box()).trim() === [A, B, 'https://' + C].join('\n'), `links glued together in a message: split (${JSON.stringify(await box())})`);
  },
  // Plain words: said that it's not a link; the message goes once the box changes.
  words: async () => {
    await pg.fill('#links', 'привет'); await go();
    expect(/ссылк|link/i.test(await msg()), 'plain words: "not a link" is said');
    await pg.fill('#links', ''); await pg.type('#links', ' '); await sleep(300);
    expect(await msg() === '', 'the message goes when the box changes');
  },
  // The same video written three ways is one link.
  twice: async () => {
    await paste(`${L('t1', 'TINY')}\n${L('t1', 'TINY')}\nhttps://www.youtube.com/watch?v=TINYNEW${R}t1&si=x`);
    expect((await box()).trim().split('\n').length === 1, 'one video pasted three ways is one link');
  },
  // The same link again while it's downloading: not added twice, said so.
  again: async () => {
    await paste(L('ag', 'LONG')); await go(); await sleep(1500);
    await paste(L('ag', 'LONG')); await go();
    expect((await rows()).length === 1, 'not queued a second time');
    expect(/Уже в списке|Already in the list/.test(await msg()), '"already in the list" is said: ' + (await msg()));
    await pg.$$eval('.job .x:not(.off)', xs => xs.forEach(x => x.click()));
  },
  // Drop-downs by keyboard, as Windows menus work: Enter opens one with the focus on what's
  // picked, the arrows move through it, Enter picks and gives the focus back to its button,
  // and Tab out of it closes it (it used to stay open over the preview, the arrows did nothing).
  keys: async () => {
    const was = await pg.evaluate(() => [mode(), format()]);
    await pg.click('#mode button[data-v="audio"]'); await pg.click('#links');
    const at = () => pg.evaluate(() => { const a = document.activeElement; return (a.id || '') + '|' + (a.dataset.v || '') + '|' + !!a.closest('.fly'); });
    const open = () => pg.evaluate(() => !$('fmtFly').hidden && !$('fmtFly').classList.contains('out'));
    await pg.focus('#fmtB'); await pg.keyboard.press('Enter'); await sleep(250);
    expect(await open() && (await at()).endsWith('|true'), 'Enter opens Format with the focus inside: ' + await at());
    const first = await at(); await pg.keyboard.press('ArrowDown'); await sleep(80);
    expect(await at() !== first && (await at()).endsWith('|true'), 'ArrowDown moves to the next item: ' + first + ' → ' + await at());
    await pg.keyboard.press('Enter'); await sleep(250);
    expect(!(await open()) && (await at()).startsWith('fmtB|'), 'Enter picks it, closes, focus back on the button: ' + await at());
    await pg.keyboard.press('Enter'); await sleep(250);
    for (let i = 0; i < 4; i++) { await pg.keyboard.press('Tab'); await sleep(60); }
    await sleep(200);
    expect(!(await open()), 'Tab out of it closes it');
    await pg.evaluate(w => { mode(w[0]); format(w[1]); }, was);
  },
  // Download clicked twice fast (a double-click, Enter twice): the second click comes before
  // the list knows about the first. Still one row (it used to be two or three).
  double: async () => {
    await paste(L('dc', 'LONG')); await pg.dblclick('.opts .go'); await sleep(2500);
    const n = (await rows()).length;
    expect(n === 1, 'a double-click on Download queues it once (' + n + ')');
    await pg.$$eval('.job .x:not(.off)', xs => xs.forEach(x => x.click()));
  },
  // A quality picked by hand stays picked: a video that doesn't go that high shows Best, and the
  // next video is back at what was picked (it used to be saved as Best for good).
  keep: async () => {
    const pick = async (dd, v) => { await pg.click(dd); await pg.click(`.fly:not([hidden]):not(.out) button[data-v="${v}"]`); await sleep(150); };
    const empty = async () => { await pg.fill('#links', ''); await pg.dispatchEvent('#links', 'input'); await sleep(300); };
    const was = await pg.evaluate(() => mode());
    await pg.click('#mode button[data-v="video"]'); await empty();
    await pick('#qualB', '1080');
    await paste(L('kq', 'HD720'));
    expect(/Лучшее|Best/.test(await pg.$eval('#qualT', e => e.textContent)), 'a 720p video shows Best: ' + await pg.$eval('#qualT', e => e.textContent));
    await empty(); await paste(L('kr'));
    const q = await pg.evaluate(() => [quality(), JSON.parse(localStorage.getItem('tyaga')).quality]);
    expect(q[0] === '1080' && q[1] === '1080', 'the next video is at 1080p again, and so is the saved setting: ' + q.join(', '));
    await pick('#qualB', '0'); await empty();
    await pg.click(`#mode button[data-v="${was}"]`);
  },
  // The preview says how big the file will be, and the number follows the switches: the quality,
  // for editing, audio or video, the format, a fragment. A whole playlist isn't looked at deep
  // enough to know: no number rather than a wrong one.
  size: async () => {
    const mb = () => pg.$eval('.pvf', e => { const m = /≈ ([\d.]+) (MB|GB|МБ|ГБ)/.exec(e.textContent); return m ? +m[1] * (/G|Г/.test(m[2]) ? 1024 : 1) : 0; });
    const pick = async (dd, v) => { await pg.click(dd); await pg.click(`.fly:not([hidden]):not(.out) button[data-v="${v}"]`); await sleep(150); };
    const was = await pg.evaluate(() => mode());
    await pg.click('#mode button[data-v="video"]');
    await paste(L('sz'));
    const best = await mb();
    expect(best > 0, 'a size for the video (' + best + ' MB)');
    await pick('#qualB', '720'); const q720 = await mb();
    expect(q720 > 0 && q720 < best, '720p is smaller than the best (' + q720 + ')');
    await pick('#qualB', '2160'); await pg.click('#editB'); await sleep(150);
    expect(await mb() > q720, 'for editing at 4K: still 4K, not H.264 at 1080p (' + await mb() + ')');
    expect(/VP9/.test(await pg.$eval('#editB', b => b.dataset.tip)), 'its hint says it comes in VP9');
    await pg.click('#editB'); await pick('#qualB', '0');
    await pg.click('#mode button[data-v="audio"]'); await pick('#fmtB', 'm4a');
    const m4a = await mb();
    await pick('#fmtB', 'mp3'); const mp3 = await mb();
    expect(m4a > 0 && mp3 > m4a, 'audio: MP3 is bigger than the original (' + m4a + ' → ' + mp3 + ')');
    await pg.evaluate(() => { $('cutFrom').value = '1:40'; optLabels(); }); await sleep(150);
    expect(Math.abs(await mb() - mp3 / 2) < 0.15, 'a fragment of half the video is half the size (' + await mb() + ')');
    await pg.evaluate(() => { $('cutFrom').value = ''; optLabels(); });
    await pick('#fmtB', 'mp3'); // back to the default
    await pg.fill('#links', ''); await paste('https://www.youtube.com/playlist?list=PLxyz');
    expect(!/≈/.test(await pg.$eval('.pvf', e => e.textContent)), 'a whole playlist: no size');
    await pg.fill('#links', ''); await pg.dispatchEvent('#links', 'input');
    await pg.click(`#mode button[data-v="${was}"]`);
  },
  // The tray icon's menu (its own little page): live while it's open, the download it shows
  // (the first of the two running) with its numbers, how far all of it is ("1 из 3"), a line
  // that never goes back, and ✕ cancelling that one: the other goes on, the third starts.
  tray: async () => {
    await paste([L('a1', 'LONG'), L('b1', 'LONG'), L('c1', 'TINY')].join('\n')); await go();
    const m = await pg.context().newPage();
    await m.setViewportSize({ width: 296, height: 300 }); // the menu's window (menuWidth)
    await m.goto(new URL(url).origin + '/menu?t=' + new URL(url).searchParams.get('t'));
    await sleep(7000); // YouTube's pause, then the first bytes
    const st = () => m.evaluate(() => ({ title: nt.textContent, nums: ns.textContent, all: na.hidden ? '' : na.textContent, stop: !stop.hidden, w: parseFloat(nb.style.width) || 0 }));
    let s = await st();
    expect(/из 3/.test(s.all) && s.stop && s.title === `Song ${R}a1`, 'the first of the two running, "1 of 3" and ✕: ' + JSON.stringify(s));
    expect(/МБ|Готовимся|Скачивается|YouTube/.test(s.nums), 'the numbers of the download now: ' + s.nums);
    const ws = []; for (let i = 0; i < 12; i++) { ws.push((await st()).w); await sleep(250); }
    expect(ws.every((w, i) => !i || w >= ws[i - 1]) && ws[ws.length - 1] > ws[0], 'the line only grows, live: ' + ws.map(Math.round).join(' '));
    await m.click('#stop'); await sleep(2500);
    const r = await rows();
    const by = n => (r.find(x => x.name === `Song ${R}${n}`) || {}).cls || '';
    expect(/cancelled/.test(by('a1')), 'the one the menu showed is cancelled in the window too: ' + by('a1'));
    expect(/running/.test(by('b1')), 'the other one goes on: ' + by('b1'));
    expect(/running|done/.test(by('c1')), 'the third one took the free place: ' + by('c1'));
    s = await st();
    expect(s.title === `Song ${R}b1` && s.stop, 'the menu now shows the one still going: ' + JSON.stringify(s));
    await m.close();
    await pg.$$eval('.job .x:not(.off)', xs => xs.forEach(x => x.click()));
  },
  // The tray menu opened again later: its first visible frame says what's going on now, not
  // what was going on when it was last open (it showed "downloading" for a moment, then nothing).
  trayagain: async () => {
    await paste(L('ta', 'TINY')); await go();
    const m = await pg.context().newPage();
    await m.setViewportSize({ width: 296, height: 300 });
    await m.goto(new URL(url).origin + '/menu?t=' + new URL(url).searchParams.get('t'));
    await sleep(3000);
    const was = await m.evaluate(() => nt.textContent);
    await m.evaluate(() => away('hide')); // closed while it downloads
    await idle(); await sleep(500);
    // ТЯГА's answer comes a few frames after the menu shows (on Windows, more while it finishes
    // files); the stand answers at once, so it's held back here (the menu waits up to 250 ms).
    await m.route('**/api/tray', async r => { await sleep(150); r.continue(); });
    const first = await m.evaluate(() => new Promise(done => {
      window.dispatchEvent(new Event('focus')); // opened again
      (function look() {
        if (+getComputedStyle(document.querySelector('.menu')).opacity > 0.05) return done(nt.textContent);
        requestAnimationFrame(look);
      })();
    }));
    expect(/Song/.test(was), 'it was downloading when closed: ' + was);
    expect(!/Song/.test(first), 'opened again, its first frame says what is going on now: ' + first);
    await m.close();
  },
  // Ten links: kept in the order they were pasted, the running one always in sight.
  many: async () => {
    await paste(Array.from({ length: 10 }, (_, i) => L(String(i).padStart(2, '0'), 'TINY')).join('\n'), 5000);
    await go(); await sleep(1500);
    const names = (await rows()).map(r => r.name);
    expect(names[0] === `Song ${R}00` && names[9] === `Song ${R}09`, 'rows in the order pasted: ' + names[0] + ' … ' + names[9]);
    // Out of sight for a moment when the next one starts (the list scrolls to it): fine. Longer: not.
    let seen = 0, outFor = 0, worst = 0, last = Date.now();
    const t0 = Date.now();
    while (Date.now() - t0 < 120000 && await busy()) {
      const v = await runningInView(), now = Date.now();
      if (v === true) { seen++; outFor = 0; } else if (v === false) { outFor += now - last; worst = Math.max(worst, outFor); }
      last = now;
      await sleep(300);
    }
    expect(seen > 0 && worst <= 1500, `the running download stays in sight (out of sight at most ${worst} ms at a time)`);
  },
  // Download pressed while the previews are still looking the links up: the rows come at once,
  // and the links that went to download aren't looked up any more (each look is a yt-dlp run
  // and a request to YouTube, next to the downloads, for nothing).
  early: async () => {
    const ls = Array.from({ length: 10 }, (_, i) => L('e' + i, 'TINY'));
    let t0 = 0, after = 0;
    const count = r => { if (t0 && r.url().includes('/api/inspect')) after++; };
    pg.on('request', count);
    await paste(ls.join('\n'), 300);
    t0 = Date.now(); await pg.click('.opts .go');
    await pg.waitForFunction(n => document.querySelectorAll('.job').length >= n, 10, { timeout: 3000 }).catch(() => {});
    const shown = Date.now() - t0;
    await sleep(6000);
    pg.off('request', count);
    expect((await rows()).length === 10 && shown < 1500 && (await box()) === '', `the 10 rows come at once (${shown} ms), the box is cleared`);
    expect(after === 0, `no link is looked up after it went to download (${after} looked up)`);
    // One of them pasted again: its preview is looked up after all, not stuck on "Looking".
    await paste(ls[9], 300);
    const ok = await pg.waitForFunction(() => !/Смотрю, что за ссылка|Looking at the link/.test(document.getElementById('pv').textContent), null, { timeout: 20000 }).then(() => true, () => false);
    expect(ok, 'a link pasted again after that is looked up, its preview not stuck');
  },
  // Cancel the one that waits, then the one that runs.
  cancel: async () => {
    await paste(`${L('a1', 'LONG')}\n${L('a2', 'LONG')}`); await go(); await sleep(2500);
    const xs = await pg.$$('.job .x:not(.off)');
    if (xs[1]) { await xs[1].click(); await sleep(900); }
    if (xs[0]) { await xs[0].click(); await sleep(1500); }
    const st = (await rows()).map(r => r.cls);
    expect(st.length === 2 && st.every(c => /cancelled/.test(c)), 'both cancelled: ' + st.join(', '));
  },
  // A failure: plain words, the whole error readable (two lines, not cut), Retry there.
  fail: async () => {
    await paste('https://youtu.be/FAILfail001'); await go(); await idle();
    const e = await pg.$eval('.job.error .sub', k => ({ cut: k.scrollHeight > k.clientHeight + 1 || k.scrollWidth > k.clientWidth + 1, t: k.textContent }));
    expect(!e.cut, 'the error is shown whole: ' + e.t);
    expect(!!(await pg.$('.job.error .acts .ibtn')), 'Retry is on the row');
  },
  // A button whose call to ТЯГА fails says so (AGENTS.md: the page shows every failure): it
  // used to do nothing at all, the download went on as if ✕ hadn't been pressed.
  apifail: async () => {
    await paste(L('af', 'LONG')); await go(); await sleep(1500);
    await pg.route('**/api/cancel', r => r.fulfill({ status: 500, body: 'no' }));
    await pg.click('.job .x:not(.off)'); await sleep(800);
    expect(/Не получилось|didn't work/.test(await msg()), 'a failed ✕ is said: ' + await msg());
    await pg.unroute('**/api/cancel');
    await pg.click('.job .x:not(.off)'); await sleep(800);
    expect(await msg() === '' && /cancelled/.test((await rows())[0].cls), 'the next ✕ works and the message goes: ' + (await rows())[0].cls);
  },
  // The error line under a failed row slides open, and closes again on Retry, so the rows below
  // glide instead of jumping (it used to appear in one frame, 17 px at once). Its height is
  // recorded every frame: a jump is a first changed frame that already has 90 % of the way (any
  // transition, even at a low frame rate, starts with a smaller step).
  failslide: async () => {
    const rec = () => pg.evaluate(() => { window.__h = []; cancelAnimationFrame(window.__hr);
      (function f() { const js = document.querySelectorAll('.job .body>.sub'), m = js[js.length - 1]; if (m) window.__h.push(m.hidden ? 0 : m.offsetHeight); window.__hr = requestAnimationFrame(f); })(); });
    const step = () => pg.evaluate(() => {
      // (to the farthest point: a FAIL link fails again a second after Retry, and its line comes back)
      cancelAnimationFrame(window.__hr); const h = window.__h, a = h[0], z = h.reduce((x, v) => Math.abs(v - a) > Math.abs(x - a) ? v : x, a), i = h.findIndex(v => v !== a);
      return { total: z - a, first: i < 0 ? 0 : h[i] - a, frames: h.length };
    });
    await paste(`https://youtu.be/FAIL${R}slide`); await rec(); await go(); await idle();
    let s = await step();
    expect(s.total > 10 && Math.abs(s.first) < 0.9 * Math.abs(s.total), `the error line opens gradually when it fails (first frame ${s.first} of ${s.total} px)`);
    await rec(); await pg.click('.job.error .acts .ibtn'); await sleep(1500);
    s = await step();
    expect(s.total < -10 && Math.abs(s.first) < 0.9 * Math.abs(s.total), `and closes gradually on Retry (first frame ${s.first} of ${s.total} px)`);
    await idle();
  },
  // A playlist with a private video: the rest downloads, the skip is said.
  skip: async () => {
    await paste('https://www.youtube.com/playlist?list=PLSKIPtest', 4000); await go(); await idle(200000);
    const r = await rows();
    expect(r.length === 1 && /done/.test(r[0].cls) && /Пропущено|skipped/i.test(r[0].text), 'done, with the skipped video said');
  },
  // The archive (archive.go): a song renamed by the pencil, its link pasted again, isn't
  // downloaded a second time ("Song (2)"): the row is "Already there" with the renamed file.
  // A playlist with a private video: Retry fetches only that one, the rest stay as they are.
  archive: async () => {
    await paste(L('ar', 'TINY')); await go(); await idle();
    await pg.click('.job [data-tip="Edit title and author"]');
    await pg.keyboard.type('Переименовано'); await pg.keyboard.press('Enter'); await sleep(1500);
    const was = (await pg.evaluate(() => state.jobs[state.jobs.length - 1])).files[0];
    await pg.evaluate(() => api('/api/clear', {})); await sleep(800);
    await paste(L('ar', 'TINY')); await go(); await idle();
    const j = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    expect(j.status === 'done' && j.already && j.files.length === 1 && j.files[0] === was, `pasted again: already there, the renamed file (${j.status}, ${j.files.join(', ')}; was ${was})`);
    expect(/Already there|Уже есть/.test((await rows()).pop().text), 'the row says it was there already');
    await clean();
    await paste('https://www.youtube.com/playlist?list=PLSKIParch' + R, 4000); await go(); await idle(200000);
    const before = await pg.evaluate(() => state.jobs[state.jobs.length - 1].files.slice());
    await pg.click('.job .acts [data-tip="Retry"]'); await sleep(1500); await idle(200000);
    const after = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    expect(after.status === 'done' && after.files.length === before.length && before.every(f => after.files.includes(f)), `Retry: the same ${before.length} files, none again (${after.files.join(', ')})`);
  },
  // A playlist "as one file": its three videos glued into one file named after it, the pieces gone.
  onefile: async () => {
    await paste('https://www.youtube.com/playlist?list=PLonefile' + R, 4000);
    await oneFile(); await go(); await idle(200000);
    const j = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    expect(j.status === 'done' && j.files.length === 1 && /My Wife Is Drink Paint/.test(j.files[0]), `one file, named after the playlist (${j.status}: ${j.files.join(', ')})`);
    // Downloaded as separate files before, into the same folder: they're glued, and they stay.
    await clean();
    await paste('https://www.youtube.com/playlist?list=PLkeep' + R, 4000); await go(); await idle(200000);
    const sep = (await pg.evaluate(() => state.jobs[state.jobs.length - 1])).files.slice();
    await clean();
    await paste('https://www.youtube.com/playlist?list=PLkeep' + R, 4000); await oneFile(); await go(); await idle(200000);
    const k = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    const fs = require('fs'), path = require('path'), out = await pg.evaluate(() => state.out);
    const all = fs.readdirSync(out, { recursive: true }).map(f => path.basename(String(f)));
    const lost = sep.filter(f => !all.includes(f));
    expect(k.status === 'done' && k.files.length === 1 && sep.length === 3 && !lost.length, `separate files from before are glued and kept (${k.files.join(', ')}; lost: ${lost.join(', ') || 'none'})`);
    // With a private video in it: Retry glues it again in the same file's place, no "(2)".
    await clean();
    await paste('https://www.youtube.com/playlist?list=PLSKIPone' + R, 4000);
    await oneFile(); await go(); await idle(200000);
    const a = (await pg.evaluate(() => state.jobs[state.jobs.length - 1])).files[0];
    await pg.click('.job .acts [data-tip="Retry"]'); await sleep(1500); await idle(200000);
    const b = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    expect(b.status === 'done' && b.files.length === 1 && b.files[0] === a, `Retry of one file: the same file (${a} → ${b.files.join(', ')})`);
  },
  // A playlist's videos picked in its list (it opens under the preview): only the ticked ones
  // download, counted among themselves; "As one file" glues only them; none ticked is said and
  // nothing is added; videos added at the playlist's top in the meantime don't change which ones
  // come; a mix (endless) has nothing to pick from.
  picks: async () => {
    const pick = async (link, keep) => {
      await paste(link, 4000);
      await pg.waitForSelector('.pv .chip.pick', { timeout: 30000 });
      const h0 = await pg.evaluate(() => document.querySelector('.pvi').offsetHeight);
      await pg.click('.pv .chip.pick'); await sleep(400);
      expect(await pg.isVisible('.trkp.open .trks'), 'the list opens under the preview');
      await pg.click('.trkp .lnk'); await sleep(200); // all ticked: "Untick all"
      for (const i of keep) await pg.click(`.trkp .trk:nth-child(${i})`);
      await sleep(200);
      const chip = await pg.$eval('.pv .chip.pick .tw>span:not(.ghost)', c => c.textContent);
      expect(chip === `${keep.length} of 31` || chip === `${keep.length} из 31`, `the chip counts the picked ones (${chip})`);
      await pg.click('.pv .chip.pick'); await sleep(400);
      const h1 = await pg.evaluate(() => document.querySelector('.pvi').offsetHeight);
      expect(!(await pg.isVisible('.trkp .trks')) && h1 === h0, `the chip closes it, the preview as it was (${h0} → ${h1})`);
    };
    await pick('https://www.youtube.com/playlist?list=PLMANYTINYa' + R, [2, 3]);
    await go(); await idle(200000);
    let j = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    const names = j.files.map(f => f.split(/[\\/]/).pop());
    expect(j.status === 'done' && j.items === '2-3' && names.length === 2 && /^02 /.test(names[0]) && /^03 /.test(names[1]), `only the picked two, in their places (${j.status}, ${j.items}: ${names.join(', ')})`);
    expect(j.of === 2, `counted among themselves: of ${j.of}`);
    await clean();
    await pick('https://www.youtube.com/playlist?list=PLMANYTINYb' + R, [1, 2]);
    await oneFile(); await go(); await idle(200000);
    j = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    const fs = require('fs'), path = require('path'), out = await pg.evaluate(() => state.out);
    const glued = j.files.length === 1 && fs.readdirSync(out, { recursive: true }).find(f => path.basename(String(f)) === j.files[0]);
    const chapters = glued ? JSON.parse(require('child_process').execFileSync('ffprobe', ['-v', 'error', '-show_chapters', '-of', 'json', path.join(out, String(glued))]).toString()).chapters.length : -1;
    expect(j.status === 'done' && j.files.length === 1 && chapters === 2, `as one file: the picked two glued, 2 chapters (${j.status}, ${chapters})`);
    await clean();
    const before = (await pg.evaluate(() => (state.jobs || []).length));
    await pick('https://www.youtube.com/playlist?list=PLMANYTINYc' + R, []);
    await go(); await sleep(800);
    expect(/Nothing picked in the playlist|В плейлисте ничего не выбрано/.test(await msg()), `none ticked: said (${await msg()})`);
    expect((await pg.evaluate(() => (state.jobs || []).length)) === before && /PLMANYTINYc/.test(await box()), 'nothing added, the link stays in the box');
    await pg.fill('#links', ''); await pg.evaluate(() => addMsg(''));
    await pick('https://www.youtube.com/playlist?list=PLMANYSHIFTTINY' + R, [2, 3]); // two new at the top once looked at
    await go(); await idle(200000);
    j = await pg.evaluate(() => state.jobs[state.jobs.length - 1]);
    const shifted = j.files.map(f => f.split(/[\\/]/).pop());
    expect(j.status === 'done' && j.items === '4-5' && shifted.length === 2 && shifted.every((f, i) => f.endsWith(`Night Drive 0${i + 2}.mp3`)), `found again where they moved (${j.status}, ${j.items}: ${shifted.join(', ')})`);
    await clean();
    await paste('https://www.youtube.com/watch?v=Ab3dEf5Gh7J&list=RDAb3dEf5Gh7J' + R, 4000);
    await pg.waitForFunction(() => !/Looking at the link|Смотрю, что за ссылка/.test(document.getElementById('pv').textContent), null, { timeout: 30000 });
    await pg.click('.pvseg button:last-child'); await sleep(400);
    expect(!(await pg.$('.pv .chip.pick')), 'a mix: nothing to pick from');
    await pg.fill('#links', ''); await sleep(500);
  },
  // Clear finished while something downloads: the running one stays; Undo brings the rest back.
  clear: async () => {
    await paste(L('k1', 'TINY')); await go(); await idle();
    await paste(L('k2', 'LONG')); await go(); await sleep(2500);
    // The note takes the summary's place in the same frame, so it comes in from a third, not
    // from nothing (the header was blank for a frame).
    await pg.evaluate(() => {
      window.__nt = [];
      (function tick() { const n = document.querySelector('#lhead .inote'); if (n) window.__nt.push(+getComputedStyle(n).opacity); if (window.__nt.length < 5) requestAnimationFrame(tick); })();
    });
    await pg.click('#clear'); await sleep(1200);
    const nt = await pg.evaluate(() => window.__nt);
    expect(nt.length && nt[0] >= .3, `the note replaces the header's line without a blank frame (first frame at ${nt[0]})`);
    const r = await rows();
    expect(r.length === 1 && /running/.test(r[0].cls), 'the running download stays');
    await pg.$$eval('.job .x:not(.off)', xs => xs.forEach(x => x.click()));
  },
  // Clear finished with nothing left: the list's words fade, the water and the reeds at the
  // bottom stay put while the empty state takes over (the whole card faded out and the empty
  // state's own water came back a frame later: the owner saw it blink), and the header's buttons
  // don't vanish ahead of the fade.
  clearall: async () => {
    await paste([L('c1', 'TINY'), L('c2', 'TINY'), L('c3', 'TINY')].join('\n')); await go(); await idle();
    await pg.evaluate(() => {
      window.__ca = []; const t0 = performance.now();
      (function tick(now) {
        const c = document.getElementById('jobsCard'), solo = document.body.classList.contains('solo');
        const host = solo ? document.querySelector('.card.form') : c;
        window.__ca.push({ t: now - t0, water: solo || (!c.hidden && +getComputedStyle(c).opacity > .95), bottom: host.getBoundingClientRect().bottom,
          btn: !document.getElementById('clear').hidden, words: !c.hidden ? +getComputedStyle(document.getElementById('lbar')).opacity : 0 });
        if (now - t0 < 1200) requestAnimationFrame(tick);
      })(t0);
    });
    await pg.click('#clear'); await sleep(1600);
    const f = await pg.evaluate(() => window.__ca);
    expect(f.every(x => x.water), `the water stays on screen (${f.filter(x => !x.water).length} frames without it)`);
    let jump = 0; for (let i = 1; i < f.length; i++) jump = Math.max(jump, Math.abs(f[i].bottom - f[i - 1].bottom));
    // It may move (the empty state isn't as tall as the list was), but glides there: one way,
    // over several frames, never most of the way at once.
    let total = Math.abs(f[f.length - 1].bottom - f[0].bottom), back = 0;
    for (let i = 2; i < f.length; i++) if ((f[i].bottom - f[i - 1].bottom) * (f[i - 1].bottom - f[i - 2].bottom) < -0.01) back++;
    expect(total <= 6 || jump <= total / 3, `the card's bottom glides, no jump (${jump.toFixed(1)} of ${total.toFixed(0)} px in one frame)`);
    expect(!back, `the card's bottom moves one way (${back} turns)`);
    const fading = f.filter(x => x.words > .05 && x.words < .95).length;
    expect(fading >= 3, `the list's words fade out over a few frames (${fading})`);
    const gone = f.findIndex(x => !x.btn);
    expect(gone < 0 || f[gone].words < .5, `the header's buttons go with the fade, not before it (words at ${gone < 0 ? '-' : f[gone].words.toFixed(2)})`);
  },
  // Two at a time: three links, two download at once (YouTube's wait before each one hides
  // behind the other's download), the third waits its turn; the header counts them, no number
  // (each row's number is its own fish's); all three finish.
  two: async () => {
    await paste([L('w1'), L('w2'), L('w3')].join('\n')); await go();
    let most = 0, head = '';
    for (let i = 0; i < 40; i++) {
      const n = await pg.$$eval('.job.running', r => r.length);
      if (n > most) { most = n; head = await pg.$eval('#lsum', e => e.textContent); }
      await sleep(250);
    }
    expect(most === 2, `two download at once, never more (${most})`);
    expect(/Скачивается: 2|2 downloading/.test(head), `the header counts them: ${head}`);
    await idle();
    expect((await rows()).filter(r => /done/.test(r.cls)).length === 3, 'all three are done');
  },
  // The fishing line, frame by frame: a short clip (100 % comes in one step), a normal song and
  // a playlist. It never goes back (but for a new track's cast), never lurches (a step that
  // changes by more than a few px from one frame to the next), and the lane folds only once the
  // fish has got to the end and swum off.
  line: async () => {
    await pg.evaluate(() => {
      window.__line = {};
      (function tick() {
        document.querySelectorAll('.job').forEach(row => {
          const st = waveState[row.dataset.id], t = waveTarget[row.dataset.id], lane = row.querySelector('.lane'), cv = row.querySelector('canvas.wave');
          if (!st || !t || !lane) return;
          const n = /(\d+)%/.exec((row.querySelector('.ovr') || {}).textContent || '');
          // Every 8th frame: is the accent colour on the line (the fish, and the line behind it)?
          const all = window.__line[row.dataset.id] || [];
          let orange = null;
          if (cv && cv.width && all.length % 8 === 0) {
            const d = cv.getContext('2d').getImageData(0, 0, cv.width, cv.height).data;
            orange = 0;
            for (let i = 0; i < d.length; i += 4) if (d[i + 3] > 200 && d[i] > 200 && d[i + 1] > 60 && d[i + 1] < 150 && d[i + 2] < 90) orange++;
          }
          (window.__line[row.dataset.id] = all).push({ t: performance.now(), orange, mode: st.mode, v: st.vel, s: st.shown, pos: t.pos || 0, trk: st.trk || 0, of: t.of || 0, list: !!t.list, c: !!st.catchAt, status: t.status, shut: lane.classList.contains('shut'), gone: !!st.gone, w: cv ? cv.clientWidth : 0, n: n ? +n[1] : null, h: (document.querySelector('#lsum .lpct') || {}).textContent });
        });
        requestAnimationFrame(tick);
      })();
    });
    await paste([L('l1', 'TINY'), L('l2'), 'https://www.youtube.com/playlist?list=PL' + R + 'line'].join('\n'), 3500);
    await go(); await idle(200000); await sleep(1500);
    const lines = await pg.evaluate(() => window.__line);
    for (const [id, fr] of Object.entries(lines)) {
      // The number beside it says where the fish is, not where the next round put it: the number
      // came at once and the fish caught up a second later (48 % with the fish at the start).
      let apart = 0, far = 0, head = 0;
      for (const f of fr) {
        if (f.n == null || f.c || f.status !== 'running') continue;
        if (f.h != null && +f.h !== f.n) head++;
        const fish = f.list ? ((f.trk - 1) + f.s / 100) / f.of * 100 : f.s, d = Math.abs(f.n - fish);
        if (d > 1.5) { apart++; far = Math.max(far, d); }
      }
      expect(!apart, `row ${id}: the number is where the fish is (${apart} frames apart, up to ${far.toFixed(0)} %)`);
      expect(!head, `row ${id}: the list's header says the same number (${head} frames apart)`);
      // Orange, not black: the fish is drawn in the accent colour, the line behind it too (a local
      // variable named like the colour hid it, and the fish came out black on the dark card).
      const seen = fr.filter(f => f.orange !== null && f.mode === 'move' && f.status === 'running' && f.s > 10 && !f.c);
      expect(!seen.length || seen.every(f => f.orange > 30), `row ${id}: the fish and its line are orange (${seen.filter(f => f.orange <= 30).length} of ${seen.length} looks without)`);
      let back = 0, lurch = 0, worst = 0;
      for (let i = 2; i < fr.length; i++) {
        const a = fr[i - 2], b = fr[i - 1], c = fr[i];
        if (c.pos !== b.pos || b.c || c.c || c.status !== b.status) continue;
        if (c.s < b.s - 0.05) back++;
        if (b.pos !== a.pos || a.c || b.status !== a.status) continue;
        // A lurch is the fish's own speed jumping, in px a frame (60 a second), between
        // regular frames. Measured by its distance a frame instead, the browser's hiccups showed
        // as lurches: a frame painted 64 ms late, or this sampler running before the fish's
        // drawing in one frame and after it in the next (one step counted twice, then none).
        if ([b.t - a.t, c.t - b.t].some(dt => dt < 10 || dt > 25)) continue;
        const dv = Math.abs(c.v - b.v) / 60 * c.w / 100;
        if (dv > 6) { lurch++; worst = Math.max(worst, dv); }
      }
      const fold = fr.findIndex((f, i) => i > 0 && f.shut && !fr[i - 1].shut);
      const before = fold > 0 ? fr[fold - 1] : null;
      expect(!back, `row ${id}: the line never goes back (${back})`);
      expect(!lurch, `row ${id}: no lurches (${lurch}, worst ${worst.toFixed(1)} px a frame)`);
      if (before && before.status === 'done') expect(before.s >= 99.5 && before.gone, `row ${id}: folds once the fish got to the end and swam off (${before.s.toFixed(1)} %, gone ${before.gone})`);
    }
  },
  // Someone who doesn't wait for the page (docs/ui-principles.md, rule 1c): clicks while something
  // fades out, double-clicks a button that goes away at the first click, clicks during the theme's
  // switch, aims at a row's button while the rows would move.
  impatient: async () => {
    const called = {};
    for (const a of ['reveal', 'copyfile', 'logout']) await pg.route('**/api/' + a, r => { called[a] = (called[a] || 0) + 1; r.fulfill({ body: '{}' }); });
    const mid = async sel => { const b = await (await pg.$(sel)).boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; };
    // Show file clicked just after Clear, on the row that's fading out: nothing opens.
    await paste([L('i1', 'TINY'), L('i2', 'TINY')].join('\n')); await go(); await idle();
    const [sx, sy] = await mid('.job [data-tip="Show file"]');
    await pg.click('#clear'); await sleep(60); await pg.mouse.click(sx, sy); await sleep(500);
    expect(!called.reveal, 'a click on a row that is being cleared does nothing');
    // A double-click on the pencil editor's cross: the second click doesn't copy the file whose
    // Copy button takes the cross's place.
    await clean(); await paste(L('i3', 'TINY')); await go(); await idle();
    await pg.click('.job [data-tip="Edit title and author"]'); await sleep(400);
    const [cx, cy] = await mid('.job .acts .ibtn:last-child');
    await pg.mouse.dblclick(cx, cy); await sleep(500);
    expect(!called.copyfile && !(await pg.$('.job.editing')), 'a double-click on the editor\'s cross only closes the editor');
    // Download clicked while the new theme spreads over the window: it downloads.
    await clean(); await paste(L('i4', 'TINY'), 1500);
    await pg.click('#theme'); await sleep(100); await pg.click('.opts .go', { force: true }); await sleep(1500);
    expect((await rows()).length === 1, 'Download clicked during the theme switch downloads');
    await pg.click('#theme'); await sleep(600);
    // The list on screen, the next link's preview above it: Download takes the preview away and
    // the list moves up smoothly, not by the preview's height in one frame.
    if (!(await rows()).length) { await paste(L('i4b', 'TINY')); await go(); }
    await idle(); await paste(L('i5', 'TINY'));
    await pg.evaluate(() => { window.__ys = []; const t0 = performance.now(); const f = () => { window.__ys.push(document.getElementById('jobsCard').getBoundingClientRect().top); if (performance.now() - t0 < 900) requestAnimationFrame(f); }; f(); });
    await pg.click('.opts .go'); await sleep(1000);
    const ys = await pg.evaluate(() => window.__ys), step = Math.max(...ys.slice(1).map((y, i) => Math.abs(y - ys[i])));
    expect(ys[ys.length - 1] < ys[0] - 40 && step <= 30, `the list moves up smoothly when the preview goes (${Math.round(ys[0])} → ${Math.round(ys[ys.length - 1])} px, at most ${Math.round(step)} px a frame)`);
    // Cancel the running download and aim at the next row's ×: while the pointer moves over the
    // list, the rows stay where they are; once it leaves, the cancelled row's line folds.
    await clean(); await paste([L('i6', 'LONG'), L('i7', 'LONG'), L('i8', 'LONG')].join('\n')); await go();
    await pg.waitForSelector('.job.running', { timeout: 15000 }); await sleep(1500);
    const xy = () => pg.$$eval('.job .x', xs => xs.slice(1).map(x => Math.round(x.getBoundingClientRect().y)).join('/'));
    const y0 = await xy(), [ax, ay] = await mid('.job .x');
    await pg.mouse.click(ax, ay);
    const seen = new Set([y0]);
    for (let i = 0; i < 16; i++) { await pg.mouse.move(ax - 30 + (i % 4) * 12, ay + 60 + (i % 3) * 8, { steps: 3 }); await sleep(200); seen.add(await xy()); }
    expect(seen.size === 1, `the rows under a moving pointer stay put for 3 s after a cancel (× at ${[...seen].join(', ')})`);
    await pg.mouse.move(4, 4); await sleep(2000);
    expect((await xy()) !== y0 || !(await busy()), `once the pointer leaves the list, the cancelled row's line folds (× at ${await xy()})`);
    await pg.evaluate(() => Promise.all(state.jobs.map(j => api('/api/cancel', { id: j.id }))));
    // The logo double-clicked while signed in: the first click asks "click again to sign out", the
    // second one, at once, doesn't sign out. A click a moment later does.
    await pg.evaluate(() => { state.login = { can: true, in: true }; $('acct').click(); $('acct').click(); });
    await sleep(300);
    expect(!called.logout, 'a double-click on the logo doesn\'t sign out');
    await sleep(400); await pg.evaluate(() => { state.login = { can: true, in: true }; $('acct').click(); });
    await sleep(300);
    expect(called.logout === 1, 'a second click a moment later does');
    for (const a of ['reveal', 'copyfile', 'logout']) await pg.unroute('**/api/' + a);
  },
  // The pencil on a finished row: the title and the author typed in go into the file (its tags:
  // TestEditJob) and its name, and the row says them; the row keeps its height while it's edited;
  // Esc changes nothing; a playlist of several files has no pencil; a file that's been moved
  // away is said under the row, which stays open.
  edit: async () => {
    const pen = '.job [data-tip="Edit title and author"]';
    const h = () => pg.$eval('.job', j => j.getBoundingClientRect().height);
    const first = () => pg.evaluate(() => state.jobs[0]);
    await paste(L('ed', 'TINY')); await go(); await idle();
    expect((await pg.$$(pen)).length === 1, 'a finished file has a pencil');
    const h0 = await h(), was = (await rows())[0].name;
    await pg.click(pen); await sleep(400);
    expect(await pg.evaluate(() => document.activeElement.className === 'ed' && document.activeElement.value) === was, 'the pencil opens the title, ready to type over');
    expect(await h() === h0, `the row is as tall while edited (${h0} → ${await h()})`);
    await pg.keyboard.type('Not this'); await pg.keyboard.press('Escape'); await sleep(500);
    expect((await rows())[0].name === was && !(await pg.$('.job.editing')), 'Esc leaves the title as it was');
    // Opening and closing it never leaves the row empty for a moment: what takes the place of the
    // words fades in from a third, not from nothing, and the words don't fade in a second time.
    const low = sel => pg.evaluate(q => Math.min(...[...document.querySelectorAll(q)].filter(e => e.offsetParent).map(e => {
      const a = e.getAnimations()[0];
      if (!a) return +getComputedStyle(e).opacity;
      a.pause(); a.currentTime = 0; const o = +getComputedStyle(e).opacity; a.play(); return o;
    })), sel);
    await pg.click(pen);
    expect(await low('.job input.ed, .job .acts .ibtn') >= .3, 'the fields and their buttons come in from a third, not from nothing (' + await low('.job input.ed, .job .acts .ibtn') + ')');
    await pg.keyboard.press('Escape');
    expect(await low('.job .name, .job .kind, .job .acts .ibtn') >= .3, 'the words and buttons come back from a third');
    await sleep(500);
    expect(await pg.evaluate(() => [...document.querySelectorAll('.job .kind, .job .acts .ibtn')].every(e => !e.getAnimations().length)), 'and they don\'t fade in again after');
    await pg.click(pen);
    await pg.keyboard.type('Моя: песня'); await pg.keyboard.press('Tab'); await pg.keyboard.type('Я'); await pg.keyboard.press('Enter');
    await sleep(1500);
    let r = (await rows())[0], j = await first();
    expect(r.name === 'Моя: песня' && / Я · /.test(r.text) && !(await pg.$('.job.editing')), `the row says the new title and author (${r.text})`);
    expect(/^(Я - )?Моя_ песня\.\w+$/.test(j.files[0]), `the file is named after them (${j.files[0]})`);
    expect(await h() === h0, 'the row is as tall after');
    // The file is moved to another place by hand.
    const fs = require('fs'), path = require('path');
    const out = await pg.evaluate(() => state.out);
    const hit = fs.readdirSync(out, { recursive: true }).find(f => path.basename(String(f)) === j.files[0]);
    expect(!!hit, 'the renamed file is in the downloads folder');
    if (hit) fs.renameSync(path.join(out, String(hit)), path.join(out, 'moved-' + R + path.extname(String(hit))));
    await pg.click(pen); await pg.keyboard.type('Другая'); await pg.keyboard.press('Enter'); await sleep(1200);
    r = (await rows())[0];
    expect(/Файла уже нет на месте/.test(r.text) && !!(await pg.$('.job.editing')), `a file that's gone is said under the row, still open (${r.text})`);
    await pg.keyboard.press('Escape'); await sleep(600);
    r = (await rows())[0];
    expect(r.name === 'Моя: песня' && !/Файла уже нет/.test(r.text), 'Esc takes the note away and keeps the title');
    await clean();
    await paste('https://www.youtube.com/playlist?list=PL' + R + 'ed'); await go(); await idle();
    j = await first();
    expect(j.files.length > 1 && !(await pg.$(pen)), `a playlist of ${j.files.length} files has no pencil`);
  },
};

(async () => {
  const b = await chromium.launch({ executablePath: process.env.CHROME || undefined });
  const ctx = await b.newContext({ viewport: { width: 653, height: 900 }, colorScheme: 'dark' });
  await ctx.addInitScript(() => { try { localStorage.setItem('tyaga-lang', 'ru'); } catch (e) {} });
  pg = await ctx.newPage();
  pg.on('pageerror', e => { fails.push(`${cur}: page error: ${e.message}`); console.log('  FAIL page error: ' + e.message); });
  await pg.goto(url + (url.includes('?') ? '&' : '?') + 'w=1');
  await pg.waitForFunction(() => typeof window.LANG !== 'undefined');
  await sleep(800);
  await clean();
  for (const [name, fn] of Object.entries(S)) {
    if (only && !only.split(',').includes(name)) continue;
    cur = name; console.log(name);
    try { await fn(); } catch (e) { expect(false, 'ran without crashing: ' + e.message.split('\n')[0]); }
    try { await clean(); } catch (e) {}
  }
  await b.close();
  if (fails.length) {
    console.error(`\n${fails.length} failed:\n- ` + fails.join('\n- '));
    // On GitHub: an annotation, readable on the pull request without the log (as ci.js does).
    if (process.env.GITHUB_ACTIONS) console.log('::error title=Scenarios::' + fails.join('\n').replace(/%/g, '%25').replace(/\r/g, '').replace(/\n/g, '%0A'));
    process.exit(1);
  }
  console.log('\nAll scenarios behave.');
})();
