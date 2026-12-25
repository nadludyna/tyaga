// Scenarios: the stand's page used the way people use it, not only the obvious way, and what
// should happen checked. tyagaCheck measures how the page looks; this checks what it does.
//   stand/run.sh (or run-windows.sh)      → prints the page address
//   node stand/scenarios.js <address>[,<address>…] [name,name…]   → needs Playwright, like ci.js
// Several stands (each with its own STAND_DIR): the scenarios are shared out among them, that many
// at a time. The fake yt-dlp: TINY is a short clip, LONG takes at least a minute, NEW gives a video
// a title of its own ("Song 07"); the other words for a link are at the top of stand/fake-yt-dlp.
const fs = require('fs'), path = require('path');
const { chromium } = require('playwright');
const [addresses, only] = process.argv.slice(2);
if (!addresses) { console.error('usage: node stand/scenarios.js <stand address>[,<stand address>…] [scenario,…]'); process.exit(2); }
const sleep = ms => new Promise(r => setTimeout(r, ms));
// Each run's videos are new ones: the stand's folder keeps the last run's files ("already
// there"), and ТЯГА remembers what it looked up. The title is "Song " + R + tag.
const R = Math.random().toString(36).slice(2, 4);
// The word (4 letters), NEW, R and a tag of 2 make an id of 11 characters, as YouTube's are.
const L = (tag, kind = 'Song') => { const id = kind + 'NEW' + R + tag; if (id.length !== 11) throw Error('not an id: ' + id); return 'https://youtu.be/' + id; };
const LIST = 'https://www.youtube.com/playlist?list=PL';
const fails = [];

// What a scenario works with: the page and the things a person does on it or sees in it.
function hands(pg, url, log) {
  const t = { pg, url, name: '' };
  t.expect = (ok, what) => { log(`  ${ok ? 'ok  ' : 'FAIL'} ${what}`); if (!ok) fails.push(`${t.name}: ${what}`); };
  // What the page shows.
  t.field = () => pg.$eval('#links', b => b.value);
  t.links = () => pg.evaluate(() => cards.map(c => c.link));
  t.card = (i = 0) => pg.$eval(`.pvi:nth-child(${i + 1})`, e => ({ title: e.querySelector('.pvt').textContent, meta: e.querySelector('.pvm').textContent, time: (e.querySelector('.dur') || {}).textContent || '', chips: [...e.querySelectorAll('.pvc .chip')].map(b => (b.getAttribute('aria-pressed') === 'true' || b.classList.contains('on') ? '✓ ' : '') + b.textContent.trim()) }));
  t.msg = () => pg.$eval('#msg', m => m.textContent.trim());
  t.told = () => pg.$eval('#tip', e => e.classList.contains('on') ? e.textContent : ''); // the bubble where the click was
  t.rows = () => pg.$$eval('#list .job:not(.bye)', js => js.map(j => ({ cls: j.className, name: j.querySelector('.name').textContent, text: j.innerText.replace(/\s+/g, ' '), words: j.querySelector('.nums').textContent, pct: j.querySelector('.pct').textContent })));
  t.jobs = () => pg.evaluate(() => refresh().then(() => state.jobs || []));
  t.last = async () => (await t.jobs()).pop();
  t.head = () => pg.$eval('#lsum', e => e.textContent);
  t.files = () => pg.evaluate(() => state.out).then(out => fs.readdirSync(out, { recursive: true }).map(String).filter(f => fs.statSync(path.join(out, f)).isFile()).map(f => ({ name: path.basename(f), full: path.join(out, f) })));
  // What a person does. Ctrl+V goes through the page's own paste handling.
  t.put = (p, text) => p.evaluate(text => {
    const b = document.getElementById('links'), dt = new DataTransfer(); dt.setData('text/plain', text);
    b.focus();
    if (b.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true }))) { b.setRangeText(text, b.selectionStart, b.selectionEnd, 'end'); b.dispatchEvent(new Event('input', { bubbles: true })); }
  }, text);
  t.looked = () => pg.waitForFunction(() => cards.every(c => !(facts[c.link] || { looking: true }).looking), null, { timeout: 30000 });
  t.paste = async (text, look = true) => { await t.put(pg, text); if (look) await t.looked(); await sleep(400); };
  t.go = async () => { await pg.click('#go', { force: true }); await sleep(700); }; // force: a quiet Download (aria-disabled) can be clicked, and says why it's quiet
  t.mode = m => pg.click(`#mode [data-v="${m}"]`);
  t.pick = async (dd, name) => { await pg.click(dd); await pg.click(`.fly:not([hidden]):not(.out) .mi:has(b:text-is("${name}"))`); await sleep(200); };
  t.menu = async (row, k) => { await pg.click(`${row} .acts [aria-haspopup]`); await pg.click(`#rowMenu [data-k=${k}]`); await sleep(200); };
  // One request answered by the scenario instead of ТЯГА; what's returned puts ТЯГА back.
  t.answer = async (path, give) => {
    const f = async r => { const json = await give(JSON.parse(r.request().postData() || '{}'), r); if (json !== undefined) await r.fulfill({ json }).catch(() => {}); };
    await pg.route('**' + path, f);
    return () => pg.unroute('**' + path, f);
  };
  // ТЯГА's own answer with something changed in it.
  t.state = async change => {
    const f = async r => { try { const res = await r.fetch().catch(() => r.fetch()); await r.fulfill({ response: res, json: Object.assign(await res.json(), change) }); } catch (e) { await r.abort().catch(() => {}); } }; // unanswered, it would hold the page's next look
    await pg.route('**/api/state', f);
    await pg.evaluate(() => refresh());
    return async () => { await pg.unroute('**/api/state', f); await pg.evaluate(() => refresh()); };
  };
  t.busy = () => pg.evaluate(() => (state.jobs || []).some(j => /^(queued|running)$/.test(j.status)) || !!document.querySelector('.job.running'));
  t.idle = async (ms = 120000) => {
    for (const t0 = Date.now(); Date.now() - t0 < ms;) { await sleep(500); if (!(await t.busy())) { await sleep(900); if (!(await t.busy())) return; } }
    t.expect(false, `downloads finished within ${ms / 1000} s`);
  };
  t.until = (what, f, arg, ms = 20000) => pg.waitForFunction(f, arg, { timeout: ms, polling: 50 }).then(() => true, () => { t.expect(false, what + ` (waited ${ms / 1000} s)`); return false; });
  t.stopAll = () => pg.evaluate(() => Promise.all((state.jobs || []).filter(j => /^(queued|running)$/.test(j.status)).map(j => api('/api/cancel', { id: j.id }))));
  t.clean = async () => {
    await t.stopAll(); await t.idle();
    await pg.evaluate(async () => { closeFly(true); closeFound(); $('links').value = ''; setCards([]); say(''); noteAt = null; placeNote(); renderField(); setOpt('mode', 'audio'); setOpt('format', 'mp3'); setOpt('quality', '1080'); await api('/api/clear', {}); await refresh(); });
    await pg.mouse.move(4, 4);
    await sleep(700);
  };
  t.middle = async sel => { const b = await (await pg.$(sel)).boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; };
  t.page = async (query, before) => { const p = await pg.context().newPage(); if (before) await p.addInitScript(before); await p.goto(url + query + '&w=1'); return p; };
  // The tray icon's menu, in a page as large as its window (menuWidth, menuHeight).
  t.tray = async () => { const m = await pg.context().newPage(); await m.setViewportSize({ width: 296, height: 320 }); await m.goto(new URL(url).origin + '/menu?t=' + new URL(url).searchParams.get('t')); return m; };
  return t;
}

// A page of ТЯГА's Linux window off Hyprland (os=linux), in a stand-in that acts as Chromium's
// window did on KWin: outerHeight has the asked height at once, innerHeight only once the desktop
// has resized the window (400 ms later), and a title bar of 30 px of the browser's own.
const kwin = t => t.page('&os=linux', () => {
  const w = window.__win = { outer: 600, inner: 570, bar: 30, avail: 900, asks: [], width: 653 };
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
const fits = p => p.evaluate(() => Object.assign({ page: Math.min(MAX_H, natural()[2]) }, window.__win));

const t0 = async (pg, sel) => { const b = await (await pg.$(sel)).boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; };
const S = {
  // ---- the field ----

  // A message from a chat: words around the links, one without https://, a comma after one, two
  // glued together. Each is a card of its own, and the field stays free for the next one.
  async chat({ pg, paste, links, field, expect }) {
    await paste(`глянь ${L('c1', 'TINY')}, и ещё www.youtube.com/watch?v=TINYNEW${R}c2 огонь`);
    let l = await links();
    expect(l.length === 2 && await field() === '', `both links found in the text, the field empty (${l.join(' ')})`);
    expect(l.every(x => /^https:\/\//.test(x) && !/,$/.test(x)), 'links get https:// and lose the comma');
    await pg.evaluate(() => setCards([]));
    const A = 'https://youtu.be/TINYga' + R + 'aa1', B = 'https://www.youtube.com/watch?v=TINYgb' + R + 'bb1', C = 'youtu.be/TINYgc' + R + 'cc1';
    await paste('вот ' + A + B + C + ' и всё', false);
    l = await links();
    expect(l.join() === [A, B, 'https://' + C].join(), `links glued together in a message: split (${l.join(' ')})`);
  },
  // The same video written three ways is one card; pasted again, its card is shown and it's said.
  async twice({ paste, links, told, expect }) {
    await paste(`${L('t1', 'TINY')}\n${L('t1', 'TINY')}\nhttps://www.youtube.com/watch?v=TINYNEW${R}t1&si=x`);
    expect((await links()).length === 1, 'one video pasted three ways is one card');
    await paste(L('t1', 'TINY'));
    expect((await links()).length === 1 && /Уже добавлено/.test(await told()), `pasted again: "${await told()}"`);
  },
  // Ctrl+Z takes back what was done to the cards, one step at a time, and Ctrl+Y does it again:
  // pastes, a card removed, and the cards that have just gone to download. With words in the field
  // it's the field's own undo. By the key's place: on the Russian layout Z is "я".
  async undo({ pg, paste, links, field, go, stopAll, expect }) {
    const A = L('u1', 'TINY'), B = L('u2', 'TINY');
    await pg.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: new URL(pg.url()).origin });
    const ctrlV = async text => { await pg.evaluate(x => navigator.clipboard.writeText(x), text); await pg.keyboard.press('Control+V'); await sleep(300); };
    const key = async k => { await pg.keyboard.press(k); await sleep(400); };
    await pg.click('#links'); await ctrlV(A); await ctrlV(B);
    expect((await links()).join() === [A, B].join(), 'two links pasted');
    await key('Control+Z');
    expect((await links()).join() === A && await pg.$eval('#goN', e => e.hidden), 'Ctrl+Z takes the second one back, Download no longer counts two');
    await key('Control+Y');
    expect((await links()).join() === [A, B].join(), 'Ctrl+Y puts it again');
    await pg.click('.pvi:first-child .pvx'); await sleep(500);
    expect((await links()).join() === B, 'the × takes its own card');
    await pg.focus('#links');
    await pg.evaluate(() => $('links').dispatchEvent(new KeyboardEvent('keydown', { key: 'я', code: 'KeyZ', ctrlKey: true, bubbles: true, cancelable: true }))); await sleep(400);
    expect((await links()).join() === [A, B].join(), 'Ctrl+Z on the Russian layout brings it back');
    await pg.click('.pvh .lnk'); await sleep(500);
    expect(!(await links()).length, '"Remove all" takes them all');
    await key('Control+Z');
    expect((await links()).length === 2, 'and Ctrl+Z brings them back');
    await pg.keyboard.type('глянь'); await key('Control+Z');
    expect((await links()).length === 2 && (await field()).length < 5, `words in the field: Ctrl+Z is the field's own (${JSON.stringify(await field())})`);
    await pg.fill('#links', '');
    await go(); await sleep(600);
    expect(!(await links()).length, 'Download takes the cards');
    await pg.focus('#links'); await key('Control+Z');
    expect((await links()).length === 2, 'and Ctrl+Z has them again, to download another way');
    await stopAll();
    // Ctrl+V with the focus nowhere (a click on an empty part of the window) is for the field too.
    await pg.evaluate(() => { setCards([]); document.activeElement.blur(); });
    await ctrlV(B);
    expect((await links()).join() === B, 'Ctrl+V with the focus elsewhere adds the link all the same');
  },
  // Ctrl+Z while a card's panel is open: the handles and the ticks go back, and the panel goes on
  // working: what it shows is what goes to download.
  async undoOpen({ pg, paste, answer, middle, expect }) {
    let sent = null;
    const back = await answer('/api/add', b => { sent = b; return { ok: true }; });
    const drag = async (sel, by) => { const [x, y] = await middle(sel); await pg.mouse.move(x, y); await pg.mouse.down(); await pg.mouse.move(x + by, y, { steps: 4 }); await pg.mouse.up(); await sleep(200); };
    const shown = () => pg.$$eval('.times input', i => i.map(x => x.value).join('–'));
    await paste(L('o1', 'TINY'));
    await pg.click('.pvc [data-k=cut]'); await sleep(400);
    const whole = await shown();
    await drag('.tr-h[data-h=a]', 90);
    const cut = await shown();
    await pg.keyboard.press('Control+Z'); await sleep(300);
    expect(cut !== whole && await shown() === whole, `Ctrl+Z puts the handle back (${cut} → ${await shown()})`);
    await drag('.tr-h[data-h=a]', 60);
    const last = await shown();
    await pg.focus('.tr-h[data-h=a]');
    for (let i = 0; i < 3; i++) await pg.keyboard.press('ArrowRight');
    const moved = await shown();
    await pg.keyboard.press('Control+Z'); await sleep(300);
    expect(moved !== last && await shown() === last, `three arrows are one step back (${last} → ${moved} → ${await shown()})`);
    await pg.click('#go'); await sleep(400);
    expect(sent && sent.from && last.startsWith(sent.from), `what the panel shows goes to download (${last}: ${sent && sent.from}–${sent && sent.to})`);
    await pg.evaluate(() => setCards([])); await sleep(300);
    await paste(LIST + 'undo' + R);
    await pg.click('.pvc [data-k=trk]'); await sleep(400);
    const picked = () => pg.$eval('.trkh span', e => e.textContent), chip = () => pg.$eval('.pvc [data-k=trk]', e => e.innerText.trim());
    const all = await picked();
    await pg.click('.trk:nth-child(2)'); await pg.click('.trk:nth-child(3)'); await sleep(100);
    const two = await picked();
    await pg.keyboard.press('Control+Z'); await sleep(300);
    const one = await picked();
    await pg.click('.trk:nth-child(1)'); await sleep(200);
    expect(new Set([all, two, one]).size === 3 && await picked() === two && (await chip()).split(' ')[0] === two.split(' ')[1], `a tick back, and the next one counts (${all} | ${two} | ${one} | ${await picked()}; ${await chip()})`);
    await back();
  },
  // A row that leaves folds up where it was; the ones below slide after it, none of them jumps.
  async rowsSlide({ pg, paste, go, idle, menu, expect }) {
    await paste([L('r1', 'TINY'), L('r2', 'TINY'), L('r3', 'TINY')].join('\n')); await go(); await idle();
    await pg.evaluate(() => {
      window.__f = [];
      const at = () => [...document.querySelectorAll('#list .job')].map(j => [j.getAttribute('aria-label').slice(-2), j.classList.contains('bye'), Math.round(j.getBoundingClientRect().top)]);
      (function look() { __f.push(at()); if (__f.length < 90) requestAnimationFrame(look); })();
    });
    await pg.click('#list .job:nth-child(1) [data-tip="Remove from the list"]'); await sleep(1300);
    const f = await pg.evaluate(() => window.__f), first = f[0][0][0];
    let jump = 0, order = true;
    f.forEach((now, i) => { if (!i) return; now.forEach(([n, , y]) => { const w = f[i - 1].find(x => x[0] === n); if (w) jump = Math.max(jump, Math.abs(w[2] - y)); }); const k = now.findIndex(x => x[1]); if (k > 0) order = false; });
    expect(f[f.length - 1].length === 2 && jump < 45, `the rows below slide up (the longest step between two frames: ${jump} px)`);
    expect(order && f.some(x => x[0] && x[0][1] && x[0][0] === first), 'the removed row leaves from its own place');
  },
  // Cards that stay don't blink when one leaves, a tick in a playlist moves no other control, and a
  // link shared out of a playlist, with a time in it, keeps the window's height as it's looked up.
  async stillCards({ pg, paste, links, looked, expect }) {
    await paste([L('b1', 'TINY'), LIST + 'blink' + R, L('b3', 'TINY')].join('\n'));
    await pg.evaluate(() => { window.__a = []; document.addEventListener('animationstart', e => { if (e.target.closest('.pvi')) __a.push(e.target.className); }); });
    await pg.click('.pvi:nth-child(1) .pvx'); await sleep(600);
    const a = await pg.evaluate(() => window.__a);
    expect((await links()).length === 2 && !a.length, `the cards that stay don't fade in again (${a.join(', ')})`);
    await pg.evaluate(() => setCards([])); await sleep(400);
    await paste(LIST + 'still' + R);
    await pg.click('.pvc [data-k=trk]'); await sleep(500);
    const places = () => pg.$$eval('.pvc .chip,.pvt,.pvx', es => es.map(e => { const r = e.getBoundingClientRect(); return [r.left, r.top, r.width].map(Math.round).join(); }).join(' '));
    const was = await places();
    await pg.click('.trk:nth-child(2)'); await sleep(300);
    expect(await places() === was, 'a tick moves nothing on the card');
    await pg.evaluate(() => setCards([])); await sleep(600);
    for (const w of [653, 440]) {
      await pg.setViewportSize({ width: w, height: 900 });
      await pg.evaluate(() => { window.__h = []; setCards([]); });
      await sleep(400);
      await paste('https://www.youtube.com/watch?v=TINYNEW' + R + (w === 653 ? 'h1' : 'h2') + '&list=PLh' + R + (w === 653 ? '&t=2' : ''), false);
      await sleep(450);
      const before = await pg.evaluate(() => [natural()[2], Object.values(facts).some(f => f.looking)]);
      await looked(); await sleep(500);
      const after = await pg.evaluate(() => natural()[2]);
      expect(after === before[0], `${w} px wide: the card is as tall once it's looked up (${before[0]} → ${after}${before[1] ? '' : ', it was already looked up'})`);
    }
    await pg.setViewportSize({ width: 653, height: 900 });
  },
  // With the keyboard only: whatever a key takes away, the focus goes to its neighbour, never to
  // nowhere (the next Tab would start from the top of the window).
  async keyboard({ pg, paste, go, idle, until, rows, expect }) {
    const at = () => pg.evaluate(() => { const a = document.activeElement; return a === document.body ? '' : (a.getAttribute('aria-label') || a.id || a.className) + '|' + (a.closest('.pvi,.job,.found,.lbar,.fly,.field') || {}).className; });
    const press = async (sel, key = 'Enter') => { await pg.focus(sel); await pg.keyboard.press('Tab'); await pg.focus(sel); await pg.keyboard.press(key); await sleep(700); }; // (Tab: the focus is the keyboard's from here on)
    const lost = []; const mark = async what => { const a = await at(); if (!a) lost.push(what); return a; };
    await pg.keyboard.press('Tab');
    await paste([L('k1', 'TINY'), L('k2', 'TINY'), L('k3', 'TINY')].join('\n'));
    await pg.focus('.pvi:nth-child(1) .pvx'); for (let i = 0; i < 6; i++) { await pg.keyboard.down('Enter'); await sleep(120); } await pg.keyboard.up('Enter'); await sleep(500);
    expect(/pvi/.test(await mark('× on a card')) && await pg.$$eval('.pvi', c => c.length) === 2, `× on a card with Enter held: one card goes, the focus is on the next one's (${await pg.$$eval('.pvi', c => c.length)} left, ${await at()})`);
    await press('.pvi:nth-child(1) .pvcut'); await press('.times input'); expect(/pvi/.test(await mark('Enter in a time')), 'after Enter in a time: ' + await at());
    await pg.evaluate(() => setCards([])); await sleep(400);
    await paste('https://www.youtube.com/watch?v=TINYNEW' + R + 'k4&list=PLk' + R);
    await press('.pvseg .chip:last-child'); expect(/pvi/.test(await mark('Whole playlist')), 'after Whole playlist: ' + await at());
    await press('.pvc [data-k=trk]'); await pg.focus('.trk:nth-child(2)'); await pg.keyboard.press('Escape'); await sleep(600);
    expect(/pvi/.test(await mark('Esc in a panel')), 'after Esc in a panel: ' + await at());
    await pg.evaluate(() => setCards([])); await sleep(400);
    await pg.fill('#links', 'night drive'); await pg.keyboard.press('Enter'); await until('the results come', () => document.querySelectorAll('.hitb').length > 1);
    await pg.keyboard.press('ArrowDown'); expect(await pg.evaluate(() => document.activeElement === document.querySelector('.hitb')), 'Down goes from the field to the results');
    await pg.keyboard.press('Enter'); await sleep(700); expect(!!await mark('a result'), 'after a result: ' + await at());
    await pg.evaluate(() => { setCards([]); $('links').value = ''; renderField(); }); await sleep(400);
    await paste([L('k5', 'LONG'), L('k6', 'TINY'), L('k7', 'TINY')].join('\n')); await go();
    await until('the first one downloads', () => document.querySelector('.job.running'));
    await press('.job:nth-child(3) .acts button'); expect(/job/.test(await mark('× on a queued row')), 'after × on a queued row: ' + await at());
    await press('.job.running .acts button');
    await until('it stops', () => document.querySelector('.job.stopped .acts:not(.soon) button')); await sleep(1200);
    expect(/Докачать.*job/.test(await mark('Stop')), 'after Stop: ' + await at());
    await idle();
    await press('.job.done [aria-haspopup]'); expect(await pg.evaluate(() => !!document.activeElement.closest('#rowMenu')), 'Enter opens the row menu with the focus in it: ' + await at());
    await pg.keyboard.press('Escape'); await sleep(200);
    await press('.job.done [data-tip="Remove from the list"]'); await sleep(200);
    expect(!!await mark('Remove from the list'), 'after Remove from the list: ' + await at());
    await press('#clear'); expect(!!await mark('Clear'), 'after Clear: ' + await at());
    await pg.focus('.inote button').catch(() => {}); await pg.keyboard.press('Enter'); await sleep(900); expect(!!await mark('Undo'), 'after Undo: ' + await at());
    expect(!lost.length, `the focus is never lost (${lost.join(', ')})`);
  },
  // Enter pressed a moment too long does one thing: its repeats added the link, downloaded it before its
  // card was seen, and then said that there was no link.
  async held({ pg, links, rows, told, until, expect }) {
    const hold = async () => { await pg.keyboard.down('Enter'); await sleep(450); for (let i = 0; i < 8; i++) { await pg.keyboard.down('Enter'); await sleep(35); } await pg.keyboard.up('Enter'); await sleep(700); };
    await pg.click('#links'); await pg.keyboard.type(L('h1', 'TINY')); await hold();
    expect((await links()).length === 1 && !(await rows()).length && !(await told()), `on a link typed by hand: its card, nothing more (${(await links()).length} cards, ${(await rows()).length} rows, "${await told()}")`);
    await pg.keyboard.press('Enter'); await sleep(700);
    expect(!(await links()).length && (await rows()).length === 1, 'the next Enter downloads it');
    await pg.keyboard.type('night drive'); await pg.keyboard.press('Enter'); await until('the results come', () => document.querySelectorAll('.hitb').length > 1);
    await pg.keyboard.press('ArrowDown'); await hold();
    expect((await links()).length === 1 && (await rows()).length === 1, `on a result: its card, nothing more (${(await links()).length} cards, ${(await rows()).length} rows)`);
  },
  // What a screen reader hears and finds: the search and what was cleared are said, a menu says
  // what's picked in it, every button is named by what it acts on.
  async reader({ pg, paste, go, idle, until, mode, expect }) {
    await pg.evaluate(() => { window.__said = []; new MutationObserver(() => __said.push($('live').textContent)).observe($('live'), { childList: true, characterData: true, subtree: true }); });
    const said = () => pg.evaluate(() => window.__said.splice(0).filter(Boolean).join(' | '));
    await pg.fill('#links', 'night drive ' + R); await pg.keyboard.press('Enter'); await until('the results come', () => document.querySelectorAll('.hitb').length > 1); await sleep(200);
    const s = await said();
    expect(/Ищу/.test(s) && /Нашлось/.test(s), 'the search is said: ' + s);
    const plus = await pg.$$eval('.hit .add', b => b.map(x => x.getAttribute('aria-label')));
    expect(new Set(plus).size === plus.length, 'each + is named by its video: ' + plus.slice(0, 2).join(' | '));
    await pg.evaluate(() => { closeFound(); $('links').value = ''; renderField(); });
    await mode('video'); await pg.click('#qualB'); await sleep(200);
    const q = await pg.$$eval('#qualFly .mi', b => b.map(x => x.getAttribute('role') + ' ' + x.getAttribute('aria-checked')));
    expect(q.filter(x => x === 'menuitemradio true').length === 1 && q.every(x => /^menuitemradio/.test(x)), 'the quality list says which one is picked');
    await pg.keyboard.press('Escape'); await mode('audio');
    await paste(L('w1', 'TINY'));
    await pg.click('.pvc [data-k=cut]'); await sleep(300);
    await pg.focus('.tr-h[data-h=a]'); await pg.keyboard.press('ArrowRight'); await sleep(200);
    expect(/^Фрагмент/.test(await pg.$eval('.pvc [data-k=cut]', b => b.getAttribute('aria-label') || '')), 'a picked part is still called a fragment: ' + await pg.$eval('.pvc [data-k=cut]', b => b.getAttribute('aria-label')));
    expect(await pg.$eval('.chipx', x => x.tagName === 'BUTTON' && x.tabIndex === 0), 'its × is a button of its own');
    await pg.click('.chipx'); await sleep(200);
    await said(); await paste('https://youtu.be/PRIV' + R + 'abcde');
    const no = await said();
    expect(/: Это закрытое видео\.$/.test(no), 'a pasted video that can\'t be downloaded is said: ' + no);
    await go(); await idle(); await pg.evaluate(() => setCards([])); await said();
    expect(await pg.getByRole('img', { name: 'Готово' }).count() === 1, 'the tick on a finished row has a name that is read out');
    await pg.click('#clear'); await sleep(600);
    const c = await said();
    expect(/Убрано: 1/.test(c), 'what was cleared is said: ' + c);
    await pg.hover('.inote button'); await sleep(7600);
    expect(await pg.$('.inote:not(.out) button') !== null, 'with the pointer on Undo it stays');
    await sleep(7200); // ТЯГА has forgotten what was cleared 15 s after
    expect(await pg.$('.inote:not(.out)') === null, "Undo is gone before it's too late for it");
    await pg.mouse.move(4, 4);
    await paste(LIST + 'reader' + R); await pg.click('.pvc [data-k=trk]'); await sleep(300);
    expect(await pg.$$eval('.trk', b => b.filter(x => x.tabIndex === 0).length) === 1, 'the playlist is one Tab stop');
  },
  // A link that isn't added leaves the field empty, and the buttons say so at once.
  async stale({ pg, paste, expect }) {
    await paste(L('s1', 'TINY'));
    const after = async text => { await pg.fill('#links', text); await pg.keyboard.press('Enter'); await sleep(60); return pg.evaluate(() => [$('links').value, $('fieldT').textContent, $('goN').hidden, going()].join('|')); };
    const a = await after('https://youtu.be/abc'), b = await after(L('s1', 'TINY'));
    expect(a === '|Вставить|true|1', 'a cut link: ' + a);
    expect(b === '|Вставить|true|1', 'the same link again: ' + b);
  },
  // Several links pasted and Download pressed before they've been looked at: the one that isn't a
  // video stays on its card, with the reason; all the others go.
  async oneBad({ pg, paste, go, links, rows, card, stopAll, expect }) {
    const good = ['1', '2', '3', '4', '6', '7'].map(n => L('b' + n, 'TINY'));
    await paste([...good.slice(0, 4), 'https://www.youtube.com/feed/trending', ...good.slice(4)].join('\n'), false);
    await go(); await sleep(1500);
    const l = await links(), c = l.length ? await card() : { meta: '' };
    expect((await rows()).length === 6, `every video goes to download (${(await rows()).length} of 6)`);
    expect(l.length === 1 && /trending/.test(l[0]) && await pg.$eval('.pvm', e => e.classList.contains('bad')) && !/Смотрю/.test(c.meta), `the other one stays and says why: ${l.join(' ')}: ${c.meta}`);
    await stopAll();
  },
  // Titles are asked for one at a time: ten at once took every connection the page has to ТЯГА, and
  // the window and Download waited for YouTube.
  async slowTitles({ pg, paste, answer, expect }) {
    let on = 0, most = 0, asked = 0;
    const back = await answer('/api/peek', async () => { on++; asked++; most = Math.max(most, on); await sleep(300); on--; return { title: 'T' + asked, channel: 'C' }; });
    await paste([...'0123456789'].map(n => L('p' + n, 'TINY')).join('\n'), false);
    await sleep(1500);
    expect(asked > 1 && most === 1, `at most one at a time (${most}, asked ${asked})`);
    await back();
  },
  // The page goes on asking ТЯГА whatever one answer did to it, and an old answer never replaces a
  // newer one.
  async goesOn({ pg, paste, go, idle, rows, answer, expect }) {
    await paste(L('g1', 'TINY')); await go(); await idle();
    await pg.evaluate(() => { const real = renderFirst; let n = 0; renderFirst = () => { if (!n++) throw Error('once'); renderFirst = real; real(); }; });
    let asked = 0; pg.on('request', r => { if (r.url().includes('/api/state')) asked++; });
    await sleep(5000);
    expect(asked >= 2, `it asks again after an answer it couldn't show (${asked} times in 5 s)`);
    // The first answer is held back 900 ms, with one row; the second one comes at once.
    let n = 0;
    await pg.route('**/api/state', async r => { const k = ++n; const x = await r.fetch().catch(() => null); if (!x) return r.abort().catch(() => {}); const j = await x.json(); if (k === 1) { j.jobs[0].status = 'error'; j.jobs[0].error = 'This video is private.'; await sleep(900); } await r.fulfill({ response: x, json: j }).catch(() => {}); });
    await pg.evaluate(() => { refresh(); setTimeout(refresh, 150); });
    await sleep(400); const a = (await rows())[0].cls; await sleep(800); const b = (await rows())[0].cls;
    expect(/done/.test(a) && /done/.test(b), `an old answer is left out (${a} → ${b})`);
  },
  // Signed in to YouTube: a card that asked for it is looked at again and says so at once. It went on
  // asking until the answer came.
  async signedIn({ pg, paste, card, state, answer, looked, expect }) {
    let go = false;
    const login = { can: true, in: false, via: 'Firefox', msg: '' }, off = await state({ login });
    await paste('https://youtu.be/ADULTNEW' + R + '1'); const a = await card();
    const back = await answer('/api/inspect', async (b, r) => { while (!go) await sleep(50); await r.continue(); });
    login.in = true; await pg.evaluate(() => refresh()); await sleep(500);
    const b = await card();
    expect(a.chips.some(x => /Войти/.test(x)) && !b.chips.some(x => /Войти/.test(x)) && /смотрю/i.test(b.meta), `it asked to sign in, now it's looked at (${a.chips.join(' | ')} → ${b.chips.join(' | ')}; ${b.meta})`);
    go = true; await looked(); await back(); await off();
  },
  // Whatever goes wrong with a click is said, and stays said until something else happens.
  async saysWhy({ pg, paste, answer, state, go, idle, menu, links, rows, msg, told, expect }) {
    await paste(L('y1', 'TINY')); await go(); await idle();
    let back = await answer('/api/add', (b, r) => { r.fulfill({ status: 500, body: 'no' }); });
    await paste(L('y2', 'TINY')); await go(); await sleep(2600);
    expect(/Не вышло|Не получилось/.test(await msg()), 'ТЯГА answers with an error: ' + await msg());
    await back();
    back = await answer('/api/add', async () => ({ there: (await pg.evaluate(() => state.jobs[0].id)) }));
    await pg.evaluate(() => { setCards([]); say(''); }); await sleep(300);
    await menu('#list .job:nth-child(1)', 'video'); await sleep(300);
    expect(/Уже скачано/.test(await told()) && await pg.$('.job.here') !== null, 'Also as video, and it is there already: ' + await told());
    await back(); await sleep(2500);
    back = await answer('/api/add', () => ({ ok: true }));
    await paste(L('y3', 'TINY')); await pg.fill('#links', 'https://youtu.be/bbbbb');
    const n = await pg.$eval('#go', e => e.textContent.trim());
    await go(); await sleep(900);
    expect(!/2/.test(n) && /обрезана|оборвана|не вся/i.test(await msg() + await told()), `a cut link beside a card: it doesn't count (${n}) and it's said (${await msg()}${await told()})`);
    await back();
    await pg.evaluate(() => { setCards([]); say(''); $('links').value = ''; renderField(); });
    let off = await state({ picked: true, outName: 'Films', canPick: true });
    back = await answer('/api/std', () => ({ error: "Couldn't do it" }));
    await pg.click('#dest'); await pg.click('#std'); await sleep(500);
    expect(!/Снова|обратно/i.test(await pg.evaluate(() => (document.querySelector('.inote') || {}).textContent || '')), 'the folder is not said to be back when it is not');
    await back(); await off();
    off = await state({ login: { can: true, in: false, msg: "Couldn't open the sign-in window." } }); await sleep(300);
    back = await answer('/api/login', () => ({ ok: true }));
    await pg.evaluate(() => signIn()); await sleep(900);
    expect(!!await msg(), 'a sign-in that fails the same way again says so again: ' + await msg());
    await back(); await off();
    off = await state({ jobs: [{ id: 901, url: L('y5'), title: 'Mix', status: 'running', mode: 'audio', format: 'mp3', progress: 10, size: '1 MB of 5 MB', speed: '1 MB/s', files: [], log: [], note: 'A YouTube Mix never ends, so only the first 25 videos.' }, { id: 902, url: L('y6'), title: 'Mix', status: 'done', mode: 'audio', format: 'mp3', files: ['a.mp3'], log: [], note: 'A YouTube Mix never ends, so only the first 25 videos.' }] });
    await sleep(300);
    expect(await pg.$eval('#list .job:nth-child(2)', e => !e.querySelector('.nums .bad')), 'a note on a finished row is not red');
    await off();
  },
  // A video's own link first, then the same video's link out of a playlist: the playlist is offered.
  async sameWithList({ paste, links, card, expect }) {
    await paste(L('q1', 'TINY')); await paste(`https://www.youtube.com/watch?v=TINYNEW${R}q1&list=PLq${R}`);
    const c = await card();
    expect((await links()).length === 1 && c.chips.some(x => /^Плейлист/.test(x)), 'one card, with its playlist to choose: ' + c.chips.join(' | '));
  },
  // The Fragment opened before the video has been looked at gets its chapters when they come; a card
  // that couldn't be looked at lets ТЯГА find out what suits the video.
  async lateFacts({ pg, paste, answer, expect }) {
    const id = 'CHAPNEW' + R + 'l1';
    const hits = await answer('/api/search', () => ({ hits: [{ id, title: 'Album', channel: 'Band', dur: 601, views: 5 }] }));
    const back = await answer('/api/inspect', async () => { await sleep(1800); return { kind: 'video', id, title: 'Album', channel: 'Band', duration: 600, chapters: 3, music: true, ads: 0, parts: [{ title: 'One', start: 0, end: 200 }, { title: 'Two', start: 200, end: 400 }, { title: 'Three', start: 400, end: 600 }] }; });
    await pg.fill('#links', 'album ' + R); await pg.keyboard.press('Enter'); await pg.waitForSelector('.hitb'); await pg.click('.hitb'); await sleep(300);
    await pg.click('.pvc [data-k=cut]'); await sleep(300);
    const before = await pg.$$eval('.chap', c => c.length); await sleep(2300);
    expect(before === 0 && await pg.$$eval('.chap', c => c.length) === 3, 'the chapters come into the open panel');
    await back(); await hits();
    await pg.evaluate(() => setCards([])); await sleep(300);
    const f = await answer('/api/inspect', () => ({ error: "couldn't look it up" }));
    let sent = null; const add = await answer('/api/add', b => { sent = b; return { ok: true }; });
    await paste(L('l2', 'TINY')); await pg.click('#go'); await sleep(400);
    expect(sent && sent.auto === true, 'not looked at: ТЯГА decides (auto: ' + (sent && sent.auto) + ')');
    await f(); await add();
  },

  // The options that are on a card before it's looked at stay where they are once it has been:
  // "Without ads" came right where "As one file" was, or Fragment, and took its click.
  async optionsStay({ pg, paste, looked, answer, expect }) {
    const chips = () => pg.$$eval('.pvc .chip', c => c.map(b => { const r = b.getBoundingClientRect(); return b.textContent.trim() + ' @' + Math.round(r.left) + ',' + Math.round(r.top); }));
    const off = await answer('/api/inspect', async (b, r) => { await sleep(800); await r.continue(); });
    for (const link of [LIST + 'MANYos' + R, `https://www.youtube.com/watch?v=TINYNEW${R}os&list=PLos${R}`, 'https://youtu.be/CHAPSPON' + R + '1']) {
      await paste(link, false);
      const was = await chips();
      await looked(); await sleep(500);
      const now = await chips();
      expect(now.length > was.length && was.every(x => now.includes(x)), `the options before the look (${was.join(' | ') || 'none'}) keep their places: ${now.join(' | ')}`);
      await pg.evaluate(() => setCards([])); await sleep(300);
    }
    await off();
  },

  // Changing a playlist's options never resizes the window, and the list of its videos stays under the
  // pointer: "Untick all" took the card's line away, and every row jumped 18 px up.
  async pickSize({ pg, paste, card, expect }) {
    const tall = () => pg.evaluate(() => natural()[2]), rowAt = () => pg.$eval('.trk', e => Math.round(e.getBoundingClientRect().top));
    await pg.setViewportSize({ width: 643, height: 900 }); // what the page gets on Windows
    await paste(`https://www.youtube.com/watch?v=Kl9mNo1Pq3R&list=PLMANYps${R}`);
    const h = [await tall()];
    await pg.click('.pvseg .chip:last-child'); await sleep(500); h.push(await tall());
    expect(h[0] === h[1], `this video → the playlist: ${h.join(' → ')} px`);
    await pg.click('[data-k=trk]'); await sleep(500);
    const was = await rowAt(); h.push(await tall());
    await pg.click('.trkh .lnk'); await sleep(500); h.push(await tall());
    expect(await rowAt() === was && h[2] === h[3], `"Untick all" moves nothing (row at ${was} → ${await rowAt()} px, window ${h[2]} → ${h[3]} px): ${(await card()).meta}`);
    // The same playlist by itself, in a narrow window: its three options are one row, as before the look.
    await pg.evaluate(() => setCards([])); await pg.setViewportSize({ width: 440, height: 900 }); await sleep(300);
    const empty = await tall();
    await paste(LIST + 'MANYps' + R); await sleep(400);
    expect(await tall() === empty, `narrow: a playlist changes no height (${empty} → ${await tall()} px)`);
    await pg.setViewportSize({ width: 653, height: 900 });
  },

  // One panel closes as another opens in one move, and a new search after "Nothing found" grows in
  // one move too: no frame where the surface jumps.
  async oneMove({ pg, paste, answer, expect }) {
    const film = () => pg.evaluate(() => { window.__w = []; const t = performance.now(); (function f() { __w.push($('win').offsetHeight); if (performance.now() - t < 900) requestAnimationFrame(f); })(); });
    const steps = async () => { const h = await pg.evaluate(() => window.__w); return [Math.max(...h.slice(1).map((x, i) => Math.abs(x - h[i]))), Math.min(...h), h[0], h[h.length - 1]]; };
    await paste([L('v1', 'TINY'), L('v2', 'TINY')].join('\n'));
    await pg.click('.pvi:nth-child(1) .pvcut'); await sleep(600);
    await film(); await pg.click('.pvi:nth-child(2) .pvcut'); await sleep(1100);
    let s = await steps();
    expect(s[1] >= Math.min(s[2], s[3]) - 2, `another card's panel: the surface doesn't dip (${s[2]} → ${s[1]} → ${s[3]})`);
    await pg.evaluate(() => setCards([])); await sleep(500);
    const back = await answer('/api/search', async b => { await sleep(700); return { hits: /none/.test(b.text) ? [] : [1, 2, 3, 4, 5, 6, 7].map(n => ({ id: 'HITNEW' + R + 'xx' + n, title: 'Hit ' + n, channel: 'C', dur: 60, views: n })) }; });
    await pg.fill('#links', 'none ' + R); await pg.keyboard.press('Enter'); await sleep(1600);
    await film(); await pg.fill('#links', 'some ' + R); await pg.keyboard.press('Enter'); await sleep(1200);
    s = await steps();
    expect(s[3] > s[2] + 60 && s[0] < 90, `a search after "Nothing found" opens smoothly (${s[2]} → ${s[3]}, at most ${s[0]} px a frame)`);
    await back();
  },
  // The field's × is a step too: Ctrl+Z brings the words back before it touches the cards.
  async fieldUndo({ pg, paste, links, field, expect }) {
    await paste(L('z1', 'TINY')); await pg.fill('#links', 'some words'); await pg.click('#linksX'); await pg.keyboard.press('Control+Z'); await sleep(300);
    expect(await field() === 'some words' && (await links()).length === 1, `the words are back, the card stays (${await field()}, ${(await links()).length})`);
  },
  // Copied from the row's menu by a right click: said beside the title, which stays a title.
  async copyByMenu({ pg, paste, go, idle, rows, told, expect }) {
    await pg.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: new URL(pg.url()).origin });
    await paste(L('m1', 'TINY')); await go(); await idle();
    const was = (await rows())[0].name;
    await pg.click('.job .name', { button: 'right' }); await pg.click('#rowMenu [data-k=link]'); await sleep(300);
    expect(was && (await rows())[0].name === was && await pg.$eval('.job .name', e => !e.querySelector('svg')), `the title stays (${(await rows())[0].name})`);
    expect(/Скопировано/.test(await told()), 'and it is said: ' + await told());
  },
  // Everything on the page follows the language, what was said before the switch too.
  async switchLanguage({ pg, state, answer, msg, expect }) {
    const back = await answer('/api/open', () => ({ error: "The downloads folder isn't there: plug the drive in or pick another one." }));
    await pg.click('#dest'); await pg.click('#open'); await sleep(400);
    const ru = await msg();
    const off = await state({ jobs: [{ id: 911, url: L('n1'), title: 'A', status: 'queued', mode: 'audio', format: 'mp3', files: [], log: [] }] });
    await pg.click('#lchev'); await sleep(500);
    await pg.click('#lang'); await sleep(500);
    const en = await msg(), chev = await pg.$eval('#lchev', b => b.getAttribute('aria-label'));
    expect(ru && en && ru !== en && !/[а-яё]/i.test(en.replace(/ТЯГА/g, '')), `the message: ${ru} → ${en}`);
    expect(chev === 'Show the list', "the folded list's arrow: " + chev);
    await pg.click('#lang'); await sleep(300); await pg.click('#lchev'); await back(); await off();
  },
  // The Paste button. A link becomes a card. Words go into the field and the button turns into
  // Find under the pointer: the second click of a double-click must not send them to YouTube.
  // Something else (a page of text, nothing) is said and left alone.
  async pasteButton({ pg, answer, links, field, told, looked, expect }) {
    let clip = L('p1', 'TINY'), asked = 0;
    const a = await answer('/api/clip', () => ({ text: clip, ok: clip !== null })), b = await answer('/api/search', () => { asked++; return { hits: [], error: '' }; });
    const label = () => pg.$eval('#fieldT', e => e.textContent);
    expect(await label() === 'Вставить' && await pg.$eval('#fieldB', e => e.classList.contains('solid')), 'the empty window: Paste is the next step');
    await pg.click('#fieldB'); await sleep(300);
    expect((await links()).join() === clip && !(await pg.$eval('#fieldB', e => e.classList.contains('solid'))) && await pg.$eval('#go', e => e.classList.contains('solid')), 'a link: its card, and Download is the next step now');
    await looked();
    await pg.evaluate(() => setCards([])); await sleep(400);
    await pg.dblclick('#fieldB', { delay: 60 }); await sleep(300);
    expect((await links()).join() === clip && !(await told()), `a double-click on Paste pastes once (${(await links()).length} card, "${await told()}")`);
    await looked();
    clip = 'daft punk digital love';
    await pg.dblclick('#fieldB'); await sleep(500);
    expect(await field() === clip && await label() === 'Найти' && !asked, `words: in the field, a double-click doesn't search yet (${asked} searches)`);
    await pg.click('#fieldB'); await sleep(500);
    expect(asked === 1, 'a click on Find does');
    await pg.keyboard.press('Escape'); await pg.fill('#links', '');
    clip = 'первая строка\nвторая строка без ссылки'; await pg.click('#fieldB'); await sleep(200);
    expect(await field() === '' && /нет ссылки/.test(await told()), `several lines without a link: said (${await told()})`);
    clip = ''; await pg.click('#fieldB'); await sleep(200);
    expect(/Сначала скопируй ссылку/.test(await told()), `nothing copied: said what to do (${await told()})`);
    clip = null; // ТЯГА can't read it (Linux without a tool for it): the browser is asked
    await pg.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: new URL(pg.url()).origin });
    await pg.evaluate(x => navigator.clipboard.writeText(x), L('p2', 'TINY')); await pg.click('#fieldB'); await sleep(400);
    expect((await links()).length === 2, 'where ТЯГА can\'t read the clipboard, the page does');
    await a(); await b();
  },
  // A link dragged from the browser onto any part of the window (a real drag and drop, through
  // Chromium's own); a file has no link in it and changes nothing.
  async drag({ pg, links, expect }) {
    const cdp = await pg.context().newCDPSession(pg), A = L('d1', 'TINY');
    const drop = async (item, x, y) => { for (const type of ['dragEnter', 'dragOver', 'drop']) await cdp.send('Input.dispatchDragEvent', { type, x, y, data: { items: item, dragOperationsMask: 1 } }); await sleep(600); };
    await drop([{ mimeType: 'text/uri-list', data: A }, { mimeType: 'text/plain', data: A }], 300, 320);
    expect((await links()).join() === A, `a link dropped on the water is a card (${(await links()).join()})`);
    await drop([{ mimeType: 'text/uri-list', data: L('d2', 'TINY') }], 300, 90);
    expect((await links()).length === 2, 'and on the field too');
    expect(!(await pg.$('body.drop')), 'the window is no longer lit up for it');
  },
  // Words: looked for on YouTube, once asked to (nothing goes out while they are being typed). A
  // click on a result takes that one; + takes it and keeps the list open.
  async search({ pg, field, links, looked, card, rows, go, idle, expect }) {
    let asked = 0;
    const count = r => { if (r.url().includes('/api/search')) asked++; };
    pg.on('request', count);
    await pg.click('#links'); await pg.keyboard.type('digital love', { delay: 30 }); await sleep(500);
    expect(!asked, 'nothing is sent while the words are typed');
    await pg.keyboard.press('Enter');
    await pg.waitForSelector('.hit.ghost', { timeout: 3000 }).then(() => expect(true, 'the results\' places are there at once'), () => expect(false, 'the results\' places are there at once'));
    await pg.waitForSelector('.hit:not(.ghost)', { timeout: 20000 });
    const names = await pg.$$eval('.hn', h => h.map(x => x.textContent));
    expect(names.length > 5 && !names.some(n => /radio/.test(n)), `found ${names.length}, the stream on air left out`);
    await pg.click('.hit:nth-child(2) .add'); await pg.click('.hit:nth-child(4) .add'); await sleep(200);
    expect((await links()).length === 2 && await pg.isVisible('.hits') && await pg.$eval('#goN', e => e.textContent) === '2', '+ takes two and keeps the list open, Download counts them');
    await pg.click('.hit:nth-child(4) .add'); await sleep(200);
    expect((await links()).length === 1, 'the tick lets go of one');
    await pg.click('.hit:nth-child(3) .hitb'); await sleep(700);
    expect(!(await pg.isVisible('.hits')) && (await links()).length === 2 && await field() === '', 'a click on a result takes it and closes the list');
    expect((await card(1)).title === names[2], `its card has the title at once (${(await card(1)).title})`);
    await looked();
    // The same words again: the answer is still there. Esc closes the results, the words stay.
    await pg.fill('#links', 'digital love'); await pg.keyboard.press('Enter'); await sleep(500);
    expect(asked === 1 && await pg.isVisible('.hit:not(.ghost)'), `the last search opens again at once (${asked} searches)`);
    await pg.keyboard.press('Escape'); await sleep(500);
    expect(!(await pg.isVisible('.hits')) && await field() === 'digital love' && (await links()).length === 2, 'Esc closes the results; the words and the cards stay');
    await pg.fill('#links', 'NOTHING at all'); await pg.keyboard.press('Enter');
    await pg.waitForSelector('.nohit', { timeout: 20000 });
    expect(/Ничего не нашлось/.test(await pg.$eval('.nohit', e => e.textContent)), 'nothing found: said');
    await pg.fill('#links', 'FAIL'); await pg.keyboard.press('Enter');
    await pg.waitForFunction(() => /Поиск не удался/.test(($('found').querySelector('.nohit') || {}).textContent || ''), null, { timeout: 20000 });
    const n = asked; await pg.click('.nohit .pill'); await sleep(300);
    expect(asked === n + 1, `without internet: said, "Try again" asks again (${await pg.$eval('.found', e => e.innerText.replace(/\s+/g, ' '))})`);
    pg.off('request', count);
    await pg.keyboard.press('Escape'); await pg.fill('#links', '');
    // Download with the words of a search still open downloads what was chosen, not the words.
    await pg.evaluate(() => setCards([])); await pg.fill('#links', 'digital love'); await go();
    await pg.waitForSelector('.hit:not(.ghost)', { timeout: 20000 });
    expect(true, 'Download with nothing but words looks for them');
    await pg.click('.hit:nth-child(1) .add'); await sleep(200); await go(); await sleep(500);
    expect((await rows()).length === 1 && !(await pg.isVisible('.hits')) && await field() === '', 'then it downloads the chosen one and the search is over');
    await idle();
  },

  // Words that were searched for in vain, then a link pasted instead: the next step is Download, for
  // the button and for Enter. The words stayed, Find was the orange button and Enter searched again.
  async wordsThenLink({ pg, paste, field, links, rows, expect }) {
    await pg.click('#links'); await pg.keyboard.type('FAIL песня'); await pg.keyboard.press('Enter');
    await pg.waitForSelector('.nohit', { timeout: 20000 });
    await paste(L('wl', 'TINY'));
    const solid = () => pg.$$eval('.pill.solid', b => b.filter(x => x.offsetParent).map(x => x.id).join());
    expect(await field() === '' && await solid() === 'go', `the words are gone, the orange button is Download (${await field()}, ${await solid()})`);
    await pg.keyboard.press('Control+Z'); await sleep(400);
    expect(!(await links()).length && await field() === 'FAIL песня', `Ctrl+Z: the card goes, the words are back (${await field()})`);
    await paste(L('wl', 'TINY')); await pg.click('#links'); await pg.keyboard.press('Enter'); await sleep(900);
    expect((await rows()).length === 1 && !(await pg.isVisible('.nohit')), `Enter downloads it (${(await rows()).length} in the list)`);
  },

  // ---- what's about to be downloaded ----

  // A link cut short, a page of YouTube that isn't a video, a stream on air: said at once and in
  // plain words, before Download, which leaves them out and says why when there's nothing else.
  async cannot({ pg, paste, links, msg, told, card, rows, go, expect }) {
    await paste('https://youtu.be/abc');
    expect(!(await links()).length && /обрезана/.test(await msg()), `a link cut short: ${await msg()}`);
    await paste('https://www.youtube.com/watch?v=LIVE' + R + '00001');
    const c = await card();
    expect(/эфир/i.test(c.meta), `a stream on air: ${c.meta}`);
    expect(!(await pg.$eval('#go', e => e.classList.contains('solid'))), 'Download isn\'t the next step');
    await go();
    expect(!(await rows()).length && /эфир/i.test(await told()), `a click on it says why (${await told()})`);
    await paste(L('cn', 'TINY')); await go(); await sleep(400);
    expect((await rows()).length === 1 && (await links()).length === 1, 'with another link: that one downloads, the stream stays above');
    await pg.evaluate(() => setCards([]));
    await paste('https://www.youtube.com/watch?v=PRIV' + R + '00001');
    expect(/закрытое видео/.test((await card()).meta), `a private video: ${(await card()).meta}`);
    await pg.evaluate(() => setCards([]));
    await paste(LIST + 'NOLIST' + R);
    const l = await card();
    expect(/плейлист закрыт или удалён/.test(l.meta) && !l.chips.length && !(await pg.$eval('#go', e => e.classList.contains('solid'))), `a playlist that isn't there: said, nothing to choose, no Download (${l.meta} | ${l.chips.join(', ')})`);
    await pg.evaluate(() => setCards([]));
    await paste('https://www.youtube.com/@somebody/community');
    const p = await card();
    expect(/страница YouTube, а не видео/.test(p.meta) && !p.chips.length, `a channel's page with no videos on it: the same (${p.meta} | ${p.chips.join(', ')})`);
    await pg.evaluate(() => setCards([]));
    await paste(LIST + 'FAIL' + R);
    expect(/^Подробностей нет, но скачать можно попробовать$/.test((await card()).meta), `a playlist that couldn't be looked at: said too, as of a video (${(await card()).meta})`);
  },
  // A time that can't be: past the end is the end, a start after the end takes the video to its end,
  // and what can't be anything leaves the time that was there. "50:00" on a 43-minute album came
  // out as 0:50, its first two digits.
  async typed({ pg, paste, card, expect }) {
    await paste('https://www.youtube.com/watch?v=CHAP' + R + 'typ01');
    await pg.click('.pvi [data-k=cut]'); await sleep(300);
    const type = async (i, t) => { await pg.click(`.times input >> nth=${i}`); await pg.keyboard.type(t, { delay: 30 }); await pg.keyboard.press('Tab'); await sleep(200); };
    const now = () => pg.evaluate(() => [cards[0].p.from || 0, cards[0].p.to || 0].join('-') + ' ' + [...document.querySelectorAll('.times input')].map(i => i.value).join('–'));
    await type(0, '3:00'); await type(1, '50:00');
    expect(await now() === '180-0 3:00–43:00', `past the end: the end (${await now()})`);
    await type(1, '7:41'); await type(0, '10:00');
    expect(await now() === '600-0 10:00–43:00', `a start after the end: from there to the video's end (${await now()})`);
    await type(1, '12:00'); await type(1, '5:00');
    expect(await now() === '600-720 10:00–12:00', `an end before the start: what was there stays (${await now()})`);
    await type(0, '1:2:3:4');
    expect(await now() === '600-720 10:00–12:00', `not a time: the same (${await now()})`);
  },
  // A video with both ads and talking marked: from the sound both are cut, and the chip counts both.
  // It said 0:20 for a file 2:00 shorter.
  async talking({ pg, paste, card, mode, answer, expect }) {
    const back = await answer('/api/inspect', async (b, r) => { const f = await (await r.fetch()).json(); return Object.assign(f, { ads: 1, adsSec: 20, offtopic: 100 }); });
    const chip = async () => [(await card()).chips.find(x => /Без рекламы/.test(x)), await pg.$eval('.pvc .chip:has(span:text("Без рекламы"))', b => T(b.dataset.tip))];
    await mode('audio'); await paste(L('tk', 'Song'));
    const [a, tip] = await chip();
    expect(/−2:00$/.test(a) && /рекламу \(0:20\) и разговоры \(1:40\)/.test(tip), `as audio: ${a} (${tip})`);
    await mode('video'); await sleep(300);
    const [v, vtip] = await chip();
    expect(/−0:20$/.test(v) && !/разговоры/.test(vtip), `as video: ${v} (${vtip})`);
    await back();
  },
  // The talking in a music video goes however short it is (12 s of an intro stayed: under 20 it wasn't
  // even offered), and when SponsorBlock was silent at the look (yt-dlp asks it again): the card says so.
  // The sound made of a downloaded video keeps what the video was made to keep, also after a reload.
  async intro({ pg, paste, card, mode, answer, expect }) {
    const facts = async more => answer('/api/inspect', async (b, r) => Object.assign(await (await r.fetch()).json(), more));
    const sent = () => pg.evaluate(() => options(cards[0]).sponsors), chips = async () => (await card()).chips;
    const fresh = async tag => { await pg.evaluate(() => setCards([])); await paste(L(tag, 'Song')); };
    await mode('audio');
    let back = await facts({ ads: 0, adsSec: 0, offtopic: 12 });
    await fresh('i1');
    expect((await chips()).some(x => /Только музыка, −0:12/.test(x)) && await sent(), `12 s of an intro are cut, and it says so (${(await chips()).join(' | ')}; cut: ${await sent()})`);
    await back(); back = await facts({ ads: -1, adsSec: 0, offtopic: 0 });
    await fresh('i2');
    expect((await chips()).some(x => /Без рекламы$/.test(x)) && await sent(), `SponsorBlock was silent: cut if there is any, no time promised (${(await chips()).join(' | ')}; cut: ${await sent()})`);
    await pg.click('.pvc .chip:has(span:text("Без рекламы"))'); await sleep(200);
    expect(await sent() === false, `and it can be turned off (cut: ${await sent()})`);
    // Pasted again, it's asked about again: Download takes what was picked on the card meanwhile. (It took
    // the whole playlist.)
    await back(); let slow = 0;
    back = await answer('/api/inspect', async (b, r) => { const f = await (await r.fetch()).json(); await sleep(slow); return Object.assign(f, { ads: slow ? 1 : -1, adsSec: slow ? 20 : 0, offtopic: 0 }); });
    const list = `https://www.youtube.com/watch?v=TINYNEW${R}i5&list=PLi5${R}`, takes = () => pg.evaluate(() => { const o = options(cards[0]); return `${o.playlist} ${o.items} ${o.picked.length} ${o.auto}`; });
    await pg.evaluate(() => setCards([])); await paste(list);
    await pg.evaluate(() => { cards[0].p.whole = true; cards[0].p.off = [2]; changed(); });
    const picked = await takes(); slow = 1500;
    await paste(list, false);
    expect(/^true 1,3\S* [1-9]\d* false$/.test(picked) && await takes() === picked, `pasted again: the picked videos stay picked (${picked}; ${await takes()})`);
    await sleep(1800);
    expect(await takes() === picked && await pg.evaluate(() => facts[cards[0].link].ads) === 1, `and the answer comes to the card (${await takes()})`);
    await back(); back = await facts({ ads: 0, adsSec: 0, offtopic: 0 });
    await mode('video'); await fresh('i3');
    expect((await chips()).length === 1 && await sent(), `nothing to cut: no switch, and not "turned off" (${(await chips()).join(' | ')}; cut: ${await sent()})`);
    await back();
    const asked = [];
    back = await answer('/api/add', b => { asked.push(b.mode + ' ' + b.sponsors); return { ids: [] }; });
    for (const sponsors of [true, false]) { await pg.evaluate(j => other({ name: '', j }), { url: L('i4', 'Song'), mode: 'video', sponsors }); await sleep(200); }
    expect(asked.join() === 'audio true,audio false', `the sound of a video: cut, unless that was turned off for the video (${asked.join()})`);
    await back();
  },
  // Times typed before the look at the video is over are fitted to its length when that comes. The card
  // said "5:00–3:20" and a length under zero, a handle was outside the window, and Download sent them.
  async lateTimes({ pg, paste, card, looked, answer, told, expect }) {
    let go = false;
    const back = await answer('/api/inspect', async (b, r) => { while (!go) await sleep(50); await r.continue(); });
    const type = async (i, t) => { await pg.click(`.times input >> nth=${i}`); await pg.keyboard.type(t, { delay: 20 }); };
    const open = async tag => { go = false; await pg.evaluate(() => setCards([])); await paste(L(tag), false); await pg.click('[data-k=cut]'); await sleep(400); };
    const now = () => pg.evaluate(() => [cards[0].p.from || 0, cards[0].p.to || 0].join('-') + ' ' + [...document.querySelectorAll('.times input')].map(i => i.value).join('–'));
    const inside = () => pg.$$eval('.tr-h', hs => hs.every(h => { const r = h.getBoundingClientRect(), t = h.parentNode.getBoundingClientRect(); return r.right > t.left - 1 && r.left < t.right + 1; }));
    await open('x1'); await type(0, '1:00'); await type(1, '10:00'); await pg.keyboard.press('Tab'); await pg.evaluate(() => document.activeElement.blur());
    go = true; await looked(); await sleep(700);
    let c = await card();
    expect(await now() === '60-0 1:00–3:20' && c.time === '2:20' && await inside(), `an end past the video's end is its end (${await now()}, ${c.time}, ${c.chips[0]})`);
    await open('x2'); await type(0, '5:00');
    go = true; await looked(); await sleep(300);
    c = await card();
    const red = await pg.$eval('.times input', e => e.value === '5:00' && e.classList.contains('bad'));
    expect(red && c.time === '3:20' && /всего 3:20/.test(await told()), `a start past its end isn't taken: the field is red and it's said (${await now()}, ${c.time}; ${await told()})`);
    await pg.keyboard.press('Tab'); await sleep(700);
    expect(await now() === '0-0 0:00–3:20' && await inside(), `then it's the whole video (${await now()})`);
    await back();
  },
  // Download with nothing to download says what to do first, and the field is ready for it.
  async nothing({ pg, told, go, expect }) {
    await pg.evaluate(() => document.activeElement.blur());
    await go();
    expect(/Сначала вставь ссылку/.test(await told()) && await pg.evaluate(() => document.activeElement.id === 'links'), `said: ${await told()}`);
  },
  // An album's chapters are tracks, a lecture's are chapters: the option says which it is.
  async chapters({ paste, card, answer, expect }) {
    await paste('https://youtu.be/CHAP' + R + '00ch1');
    const album = (await card()).chips.find(x => /Разбить/.test(x));
    const off = await answer('/api/inspect', async (b, r) => { const res = await r.fetch(); await r.fulfill({ json: Object.assign(await res.json(), { music: false }) }); });
    await paste('https://youtu.be/CHAP' + R + '00ch2');
    const talk = (await card(1)).chips.find(x => /Разбить/.test(x));
    await off();
    expect(/^✓ Разбить на 10 треков$/.test(album) && talk === 'Разбить на 10 глав', `an album: ${album}; a lecture: ${talk}`);
  },
  // YouTube's Share with "Start at": offered as a question, because a button's word is what's set.
  async fromTime({ pg, paste, card, expect }) {
    await paste('https://youtu.be/TINYNEW' + R + 'ft?t=90');
    let c = await card();
    expect(c.chips.includes('Только с 1:30?') && c.time === '3:20', `a link with a time in it: the whole video, and the piece as a question (${c.chips.join(' | ')}, ${c.time})`);
    await pg.click('[data-k=cut]'); await sleep(500);
    c = await card();
    expect(c.chips.some(x => /1:30–3:20/.test(x)) && c.time === '1:50', `clicked, it's set (${c.chips.join(' | ')}, ${c.time})`);
  },
  // A piece of a video, on its own card: times typed the short way, a wrong one put right, the
  // slider, a chapter in one click. Its length and size follow, the other card stays whole.
  async fragment({ pg, paste, card, rows, go, idle, last, files, mode, expect }) {
    await mode('audio');
    await paste(L('f1'));
    const whole = await card(), mb = m => parseFloat((/≈ ([\d,]+)/.exec(m) || [0, '0'])[1].replace(',', '.'));
    await pg.click('[data-k=cut]'); await sleep(500);
    const at = async () => [await pg.$eval('.times input:first-child', e => e.value), await pg.$eval('.times input:last-child', e => e.value)].join('–');
    expect(await at() === '0:00–3:20', `it opens at the whole of it (${await at()})`);
    await pg.click('.times input:first-child'); await pg.keyboard.type('130'); await pg.keyboard.press('Tab');
    expect(/^1:30–/.test(await at()), `"130" is 1:30 (${await at()})`);
    await pg.fill('.times input:last-child', '1:10'); await sleep(100);
    const red = await pg.$eval('.times input:last-child', e => e.classList.contains('bad'));
    await pg.keyboard.press('Enter'); await sleep(500);
    let c = await card();
    expect(red && c.chips.some(x => /1:30–3:20/.test(x)), `an end before the start is red, and isn't taken (${c.chips.join(' | ')})`);
    expect(c.time === '1:50' && Math.abs(mb(c.meta) - mb(whole.meta) * 110 / 200) < .3, `the card says how long and big the piece is (${c.time}, ${c.meta}; whole ${whole.time}, ${whole.meta})`);
    await paste(L('f2'));
    expect((await card(1)).time === '3:20', 'the next card is whole: the piece was the first one\'s');
    await pg.evaluate(() => setCards(cards.slice(0, 1))); await sleep(400);
    await pg.click('.chipx'); await sleep(400);
    expect((await card()).time === '3:20', 'the × on the piece: the whole video again');
    // The slider, by its handle and by the arrows.
    await pg.click('[data-k=cut]'); await sleep(500);
    const h = await (await pg.$('.tr-h[data-h=z]')).boundingBox(), tr = await (await pg.$('.tr-track')).boundingBox();
    await pg.mouse.move(h.x + h.width / 2, h.y + h.height / 2); await pg.mouse.down(); await pg.mouse.move(tr.x + tr.width / 2, h.y + 5, { steps: 8 }); await pg.mouse.up(); await sleep(150);
    expect(/–1:(39|40|41)$/.test(await at()), `the right handle dragged to the middle (${await at()})`);
    const z = await at(); await pg.keyboard.press('ArrowRight'); await sleep(100);
    expect(await at() !== z, `then an arrow moves it by a second (${z} → ${await at()})`);
    // A piece of a video with ads is taken as it is: its card doesn't offer to cut them out, and says so to ТЯГА.
    await pg.evaluate(() => setCards([])); await paste('https://youtu.be/SPONNEW' + R + 'f3');
    const offered = (await card()).chips.some(x => /Без рекламы/.test(x));
    await pg.evaluate(() => setPart(cards[0], 100, 160, true)); await sleep(300);
    c = await card();
    const cut = await pg.evaluate(() => options(cards[0]).sponsors);
    expect(offered && !c.chips.some(x => /Без рекламы/.test(x)) && c.time === '1:00' && cut === false, `a piece keeps its ads (${c.chips.join(' | ')}; ${c.time}; cut: ${cut})`);
    // Two pieces of one video are two downloads and two files, each named after its chapter.
    const album = 'https://www.youtube.com/watch?v=CHAP' + R + '00001';
    for (const name of ['Us and Them', 'Money']) {
      await pg.evaluate(() => setCards([])); await paste(album);
      await pg.click('[data-k=cut]'); await sleep(500);
      await pg.click(`.chap:has(.cn:text-is("${name}"))`); await sleep(500);
      expect((await card()).chips.some(x => x.includes(name)), `the chapter picked is on the card by its name (${(await card()).chips.join(' | ')})`);
      await go();
    }
    expect((await rows()).length === 2, 'two chapters of one album: two rows');
    await idle();
    const got = await pg.evaluate(() => state.jobs.map(j => j.files.map(f => f.split(/[\\/]/).pop())[0]));
    expect(got.length === 2 && got[0] !== got[1] && /Us and Them/.test(got[0]) && /Money/.test(got[1]), `two files, named after their chapters (${got.join(' | ')})`);
    void last; void files;
  },
  // A quality picked by hand stays picked: a video that doesn't go that high shows the best it
  // has, and the next video is back at what was picked.
  async keep({ pg, paste, pick, mode, expect }) {
    const q = () => pg.$eval('#qualT', e => e.textContent);
    await mode('video');
    await pick('#qualB', '1080p');
    await paste('https://youtu.be/HD720NE' + R + 'kq');
    expect(await q() === '720p', `a 720p video: its button says ${await q()}`);
    await pg.click('#qualB'); await sleep(150);
    const L2 = await pg.$$eval('#quality b', b => b.map(x => x.textContent));
    expect(L2[0] === 'Лучшее, 720p' && !L2.includes('720p') && !L2.includes('1080p'), `the list has only what there is, the best once (${L2.join(', ')})`);
    await pg.keyboard.press('Escape');
    await pg.evaluate(() => setCards([])); await paste(L('kr'));
    expect(await q() === '1080p' && await pg.evaluate(() => JSON.parse(localStorage.getItem('tyaga')).quality) === '1080', `the next video is at 1080p again, and so is the saved setting (${await q()})`);
  },
  // The card says how big the file will be, and the number follows the choices; the list of
  // qualities says it for each. A whole playlist isn't looked at deep enough to know: no number
  // rather than a wrong one.
  async size({ pg, paste, card, pick, mode, expect }) {
    const mb = s => { const m = /≈? ?([\d,.]+) (МБ|ГБ)/.exec(s); return m ? parseFloat(m[1].replace(',', '.')) * (m[2] === 'ГБ' ? 1024 : 1) : 0; }, now = async () => mb((await card()).meta);
    await mode('video'); await paste(L('sz'));
    const hd = await now();
    await pick('#qualB', '720p'); const q720 = await now();
    await pg.click('#qualB'); await sleep(150);
    const list = await pg.$$eval('#quality .mi', b => b.map(x => [x.querySelector('b').textContent, x.querySelector('small').textContent]));
    await pg.keyboard.press('Escape');
    expect(hd > q720 && q720 > 0, `720p is smaller than 1080p (${q720}, ${hd} MB)`);
    expect(list.length > 4 && list.every((x, i) => !i || mb(x[1]) <= mb(list[i - 1][1])), `each quality says its size, from the biggest (${list.map(x => x.join(' ')).join(', ')})`);
    await mode('audio'); await pick('#fmtB', 'M4A'); const m4a = await now();
    await pick('#fmtB', 'MP3'); const mp3 = await now();
    expect(m4a > 0 && mp3 > m4a, `MP3 is bigger than YouTube's own sound (${m4a} → ${mp3})`);
    await pg.evaluate(() => setCards([])); await paste(LIST + 'xyz');
    expect(!/≈/.test((await card()).meta), `a whole playlist: no size (${(await card()).meta})`);
  },
  // Drop-downs by keyboard, as Windows menus work: Enter opens one with the focus on what's
  // picked, the arrows move through it, Enter picks and gives the focus back to its button,
  // and Tab out of it closes it.
  async keys({ pg, expect }) {
    const at = () => pg.evaluate(() => { const a = document.activeElement; return (a.id || a.textContent.slice(0, 12)) + '|' + !!a.closest('.fly'); });
    const open = () => pg.evaluate(() => !$('fmtFly').hidden && !$('fmtFly').classList.contains('out'));
    await pg.focus('#fmtB'); await pg.keyboard.press('Enter'); await sleep(250);
    expect(await open() && (await at()).endsWith('|true'), 'Enter opens Format with the focus inside: ' + await at());
    const first = await at(); await pg.keyboard.press('ArrowDown'); await sleep(80);
    expect(await at() !== first && (await at()).endsWith('|true'), 'ArrowDown moves to the next item: ' + first + ' → ' + await at());
    await pg.keyboard.press('Enter'); await sleep(250);
    expect(!(await open()) && (await at()).startsWith('fmtB|') && await pg.evaluate(() => opt.format) === 'm4a', 'Enter picks it, closes, focus back on the button: ' + await at());
    await pg.keyboard.press('Enter'); await sleep(250);
    for (let i = 0; i < 4; i++) { await pg.keyboard.press('Tab'); await sleep(60); }
    await sleep(200);
    expect(!(await open()), 'Tab out of it closes it');
    // Typing anywhere goes to the field; Esc closes what's open.
    await pg.evaluate(() => document.activeElement.blur()); await pg.keyboard.type('ab');
    expect(await pg.$eval('#links', e => e.value) === 'ab', 'typing with nothing chosen goes to the field');
  },

  // ---- downloading ----

  // Download clicked twice fast (a double-click): the second click comes before the list knows
  // about the first. Still one row.
  async double({ pg, paste, rows, expect }) {
    await paste(L('dc', 'LONG')); await pg.dblclick('#go'); await sleep(2500);
    const n = (await rows()).length;
    expect(n === 1, 'a double-click on Download queues it once (' + n + ')');
  },
  // The same link again while it's downloading isn't added twice, and it's said; in another format
  // it's another download.
  async again({ pg, paste, pick, mode, rows, told, go, until, expect }) {
    await paste(L('ag', 'LONG')); await go(); await sleep(1500);
    await paste(L('ag', 'LONG')); await go();
    expect((await rows()).length === 1 && /Уже в списке/.test(await told()), `not queued a second time: ${await told()}`);
    await paste(L('ag', 'LONG')); await pick('#fmtB', 'M4A'); await go();
    expect((await rows()).length === 2, 'as M4A it\'s another file: another row');
    // With the ads kept it's another file too: it was refused, and the choice was lost with the card.
    const spon = 'https://youtu.be/LONGSPON' + R.slice(-1) + 'ag', ads = () => pg.click('.pvc .chip >> text=/рекламы|музыка/');
    await paste(spon); await go(); await sleep(500);
    await paste('https://www.youtube.com/watch?v=' + spon.slice(-11), false); await go(); await sleep(500);
    expect((await rows()).length === 3 && /Уже в списке/.test(await told()), `written the other way, and before it's looked at: the same (${(await rows()).length} rows, ${await told()})`);
    await paste(spon); await ads(); await go(); await sleep(500);
    expect((await rows()).length === 4, `with its ads: another row (${(await rows()).length}, ${await told()})`);
    const channel = 'https://www.youtube.com/@LONG' + R;
    await paste(channel); await go(); await sleep(500); await paste(channel); await go(); await sleep(500);
    expect((await rows()).length === 5 && /Уже в списке/.test(await told()), `a channel twice: one row (${(await rows()).length}, ${await told()})`);
    // A stopped one goes on when it's asked for as it was; asked for otherwise, it stays stopped.
    const id = await pg.evaluate(() => state.jobs[0].id), one = () => pg.evaluate(id => state.jobs.filter(j => j.id === id)[0].status, id);
    await pg.evaluate(id => api('/api/cancel', { id }), id); await until('it is stopped', () => state.jobs[0].stopped);
    await paste(L('ag', 'LONG')); await mode('video'); await go(); await sleep(600);
    expect((await rows()).length === 6 && await one() === 'cancelled', `stopped, and asked for as video: another row (${(await rows()).length}, ${await one()})`);
    await paste(L('ag', 'LONG')); await mode('audio'); await pick('#fmtB', 'MP3'); await go(); await sleep(600);
    expect((await rows()).length === 6 && /queued|running/.test(await one()), `asked for as it was: it goes on (${(await rows()).length}, ${await one()})`);
  },
  // Download pressed while the cards are still being looked up: the rows come at once, and what
  // went to download isn't looked up any more (each look is a yt-dlp run and a request to YouTube,
  // next to the downloads, for nothing).
  async early({ pg, paste, rows, links, looked, expect }) {
    const ls = Array.from({ length: 10 }, (_, i) => L('e' + i, 'TINY'));
    let t0 = 0, after = 0;
    const count = r => { if (t0 && r.url().includes('/api/inspect')) after++; };
    pg.on('request', count);
    await paste(ls.join('\n'), false);
    t0 = Date.now(); await pg.click('#go');
    await pg.waitForFunction(() => document.querySelectorAll('#list .job').length >= 10, null, { timeout: 3000 }).catch(() => {});
    const shown = Date.now() - t0;
    await sleep(6000);
    pg.off('request', count);
    expect((await rows()).length === 10 && shown < 1500 && !(await links()).length, `the 10 rows come at once (${shown} ms), the cards are gone`);
    expect(!after, `no link is looked up after it went to download (${after} looked up)`);
    // One of them pasted again: its card is looked up after all, not stuck on "Looking".
    await paste(ls[9], false);
    expect(await looked().then(() => true, () => false), 'a link pasted again after that is looked up');
  },
  // Cards removed while they're being looked at don't hold the next link: it waited for their answers.
  // Added back, they are looked at after all.
  async removed({ pg, paste, card, looked, answer, expect }) {
    const slow = [1, 2, 3, 4].map(i => L('g' + i, 'TINY')), asked = [];
    const back = await answer('/api/inspect', async (b, r) => { asked.push(b.text); if (slow.includes(b.text) && asked.filter(x => x === b.text).length < 2) await sleep(9000); await r.continue().catch(() => {}); });
    await paste(slow.join('\n'), false); await sleep(500);
    await pg.evaluate(() => { step(); setCards([]); }); await sleep(300);
    const t0 = Date.now(); await paste(L('g5', 'TINY'), false); await looked();
    expect(Date.now() - t0 < 4000 && (await card()).time === '3:20', `a link pasted after four were removed is looked at at once (${((Date.now() - t0) / 1000).toFixed(1)} s)`);
    await pg.evaluate(ls => addLinks(ls), slow.slice(0, 2)); await looked();
    expect((await card(1)).time === '3:20' && (await card(2)).time === '3:20', 'two of them added again: looked at');
    await back();
  },
  // An album uploaded as one video, Download pressed before ТЯГА knew it was one: it comes in
  // tracks all the same. What comes out mustn't depend on how fast the click was.
  async quick({ paste, go, idle, last, rows, expect }) {
    await paste('https://www.youtube.com/watch?v=CHAP' + R + '00qk1', false); await go(); await idle(180000);
    const j = await last();
    expect(j.status === 'done' && j.split && j.files.length === 10, `an album downloaded in a hurry is split into its 10 tracks (${j.status}, ${j.files.length} files; "${(await rows())[0].text}")`);
  },
  // YouTube names a video and then asks to sign in: what the card already showed stays. The title
  // and the picture used to give way to the bare link.
  async known({ pg, paste, card, answer, expect }) {
    const back = await answer('/api/peek', () => ({ title: 'But what is a neural network?', channel: '3Blue1Brown' }));
    await paste('https://youtu.be/SIGN' + R + 'kn001');
    const c = await card(), src = await pg.$eval('.pvp img', i => i.src).catch(() => 'none');
    expect(c.title === 'But what is a neural network?', `its title stays (${c.title}; ${c.meta})`);
    expect(src.includes('SIGN' + R + 'kn001'), `and its picture (${src})`);
    await back();
  },
  // The next link pasted while Download is still being answered (ten links are ten requests): its
  // card stays. It used to leave with the ones that went to download.
  async next({ pg, paste, go, idle, links, rows, expect }) {
    const slow = async r => { await sleep(1200); await r.continue().catch(() => {}); };
    await pg.route('**/api/add', slow);
    await paste(L('n1')); await go();
    await paste(L('n2'), false); await sleep(2200);
    await pg.unroute('**/api/add', slow);
    expect((await links()).join() === L('n2') && (await rows()).length === 1, `the first one downloads, the next one's card stays (${(await links()).join() || 'no card'}; ${(await rows()).length} row)`);
    await idle();
  },
  // ТЯГА stops answering without closing the connection (it hangs, or the computer is out of
  // memory): said on the page, which kept the last picture for ever; and it goes once ТЯГА is back.
  async silent({ pg, until, msg, expect }) {
    const hang = () => {};
    await pg.route('**/api/state', hang);
    await until('it is said', () => document.getElementById('msg').textContent !== '');
    expect(/не отвечает/.test(await msg()), `ТЯГА answers nothing: ${await msg() || 'nothing is said'}`);
    await pg.unroute('**/api/state', hang);
    await until('it goes', () => document.getElementById('msg').textContent === '');
    expect(await msg() === '', 'it answers again: the line goes by itself');
  },
  // Two at a time: three links, two download at once (YouTube's wait before each one hides behind
  // the other's download), the third waits its turn; the header counts them.
  async two({ pg, paste, go, idle, head, rows, expect }) {
    await paste([L('w1'), L('w2'), L('w3')].join('\n')); await go();
    let most = 0, said = '';
    for (let i = 0; i < 40; i++) {
      const n = await pg.evaluate(() => state.jobs.filter(j => j.status === 'running').length);
      if (n > most) { most = n; said = await head(); }
      await sleep(250);
    }
    expect(most === 2, `two download at once, never more (${most})`);
    expect(/^Скачиваю: 2 · в очереди: 1/.test(said), `the header counts them: ${said}`);
    await idle();
    expect((await rows()).filter(r => /done/.test(r.cls)).length === 3, 'all three are done');
  },
  // Ten links: kept in the order they were pasted, the running one always in sight.
  async many({ pg, paste, go, busy, rows, expect }) {
    await paste(Array.from({ length: 10 }, (_, i) => L(String(i).padStart(2, '0'), 'TINY')).join('\n'));
    await go(); await sleep(1500);
    const names = (await rows()).map(r => r.name);
    expect(names[0] === `Song ${R}00` && names[9] === `Song ${R}09`, 'rows in the order pasted: ' + names[0] + ' … ' + names[9]);
    // Out of sight for a moment when the next one starts (the list scrolls to it): fine. Longer: not.
    const inView = () => pg.evaluate(() => {
      const j = state.jobs.find(x => x.status === 'running'), r = j && rows[j.id] && rows[j.id].row, l = $('list');
      if (!r) return null;
      const a = r.getBoundingClientRect(), b = l.getBoundingClientRect();
      return a.top >= b.top - 1 && a.bottom <= b.bottom + 1;
    });
    let seen = 0, outFor = 0, worst = 0, last = Date.now();
    for (const t0 = Date.now(); Date.now() - t0 < 120000 && await busy();) {
      const v = await inView(), now = Date.now();
      if (v === true) { seen++; outFor = 0; } else if (v === false) { outFor += now - last; worst = Math.max(worst, outFor); }
      last = now;
      await sleep(300);
    }
    expect(seen > 0 && worst <= 1500, `the running download stays in sight (out of sight at most ${worst} ms at a time)`);
  },
  // The ✕ on one that waits takes it off the list, with a way back. On one that runs it stops it:
  // the row says how far it got, and Resume goes on from there instead of from the start.
  async stop({ pg, paste, go, rows, until, jobs, expect }) {
    await paste([L('s1', 'LONG'), L('s2', 'LONG'), L('s3', 'LONG')].join('\n')); await go();
    await until('the first one downloads', () => state.jobs[0] && state.jobs[0].progress > 4, null, 40000);
    await pg.click('.job:nth-child(3) .stop'); await sleep(700);
    expect((await rows()).length === 2 && await pg.isVisible('.inote .pill'), 'the ✕ on a waiting one takes it off the list');
    await pg.click('.inote .pill'); await sleep(900);
    expect((await rows()).length === 3, 'Undo brings it back');
    await pg.click('.job:nth-child(1) .stop');
    await until('it stops', () => state.jobs[0].stopped && !document.querySelector('.job:first-child.running'));
    const at = (await jobs())[0].progress, r = (await rows())[0];
    expect(/^Остановлено на \d+%/.test(r.words) && /Докачать/.test(r.text), `the row says how far it got, and the way on (${r.text})`);
    await pg.click('.job:nth-child(2) .stop'); await pg.click('.job:nth-child(1) .acts .pill');
    await until('it downloads again', () => state.jobs[0].status === 'running' && state.jobs[0].speed, null, 40000);
    const on = (await jobs())[0].progress;
    expect(on >= at - 1, `Resume goes on from where it was (${at.toFixed(1)} → ${on.toFixed(1)} %)`);
  },
  // Stop all and Resume all: one button over the list, its word by what there is to do.
  async stopall({ pg, paste, go, rows, until, expect }) {
    const word = () => pg.$eval('#allB', b => b.hidden ? '' : b.textContent);
    await paste([L('q1', 'LONG'), L('q2', 'LONG'), L('q3', 'LONG')].join('\n')); await go();
    await until('they download', () => state.jobs.filter(j => j.status === 'running').length === 2, null, 30000);
    expect(await word() === 'Остановить все', `with a queue: "${await word()}"`);
    await pg.click('#allB');
    await until('everything stops', () => state.jobs.every(j => j.stopped));
    await sleep(1800);
    expect((await rows()).length === 3 && await word() === 'Докачать все', `the rows stay, and the button is "${await word()}"`);
    await pg.click('#allB'); await sleep(1500);
    expect(await pg.evaluate(() => state.jobs.filter(j => /^(running|queued)$/.test(j.status)).length) === 3, 'which starts all of them again');
  },
  // The list's header, whatever is in it: its parts stand apart ("4 stopped 6 done" ran together).
  async headParts({ state, head, expect }) {
    const kinds = { running: { status: 'running', progress: 40 }, queued: { status: 'queued' }, stopped: { status: 'cancelled', stopped: true }, done: { status: 'done', files: ['/x/a.mp3'] }, error: { status: 'error', error: 'This video is private.' } };
    const said = [];
    for (const list of ['stopped done', 'error stopped done', 'running queued done', 'queued stopped', 'done']) {
      const off = await state({ jobs: list.split(' ').map((k, i) => Object.assign({ id: 900 + i, url: 'https://youtu.be/HEADpart00' + i, title: k, mode: 'audio', format: 'mp3', files: [], log: [] }, kinds[k])) });
      await sleep(300);
      said.push([list, await head()]);
      await off();
    }
    const bad = said.filter(([list, words]) => words.split(' · ').length !== list.split(' ').length);
    expect(!bad.length, `a dot between them: ${said.map(x => x[1]).join(' / ')}`);
  },
  // What a row says of itself, whole in a narrow window too.
  async rowWords({ pg, state, expect }) {
    await pg.setViewportSize({ width: 440, height: 900 });
    const job = (id, more) => Object.assign({ id, url: 'https://youtu.be/ROWwords00' + id, title: 'Song ' + id, status: 'done', mode: 'audio', format: 'mp3', files: ['/x/a.mp3'], log: [] }, more);
    const off = await state({ jobs: [job(1, { from: '1:30' }), job(2, { from: '1:30', to: '3:20' }), job(3, { status: 'running', wait: 5, progress: 12, files: [] }), job(4, { status: 'error', files: [], error: "There's no space left on the disk. Free some up." })] });
    await pg.waitForSelector('.job'); await sleep(300);
    const said = await pg.$$eval('.job .nums', l => l.map(e => ({ t: e.textContent, cut: e.scrollWidth > e.clientWidth + 1 || e.scrollHeight > e.clientHeight + 1 })));
    expect(/(^| )с 1:30( |$)/.test(said[0].t) && /1:30–3:20/.test(said[1].t), `a piece with no end, and one with: ${said.map(x => x.t).join(' / ')}`);
    expect(/^YouTube просит подождать/.test(said[2].t) && !said[2].cut, `YouTube's pause, the word that explains it isn't cut off: ${said[2].t}${said[2].cut ? ' (cut)' : ''}`);
    expect(/Освободи/.test(said[3].t) && !said[3].cut, `a full disk, and what to do: ${said[3].t}`);
    await off(); await pg.setViewportSize({ width: 653, height: 900 });
  },
  // A failure: plain words, all of them readable, Retry in words, the details in the row's menu.
  async fail({ pg, paste, go, idle, rows, menu, head, expect }) {
    await pg.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: new URL(pg.url()).origin });
    await paste('https://youtu.be/FAILfail001'); await go(); await idle();
    const e = await pg.$eval('.job.bad .nums', k => ({ cut: k.scrollHeight > k.clientHeight + 1 || k.scrollWidth > k.clientWidth + 1, t: k.textContent }));
    expect(!e.cut && !/[a-z]{4}/i.test(e.t.replace(/YouTube/g, '')) && !/403/.test(e.t), 'the reason is whole and in plain words: ' + e.t);
    expect(/Повторить/.test((await rows())[0].text) && /Не скачалось: 1/.test(await head()), `Retry has its word, the header says it (${await head()})`);
    await pg.click('.job.bad .acts [aria-haspopup]');
    const as = await pg.$eval('#rowMenu [data-k=video],#rowMenu [data-k=audio]', b => b.textContent);
    expect(/^Скачать как /.test(as), `nothing was downloaded, so the menu doesn't say "also": ${as}`);
    await pg.keyboard.press('Escape');
    await menu('.job.bad', 'note');
    const copied = await pg.evaluate(() => navigator.clipboard.readText());
    expect(/403/.test(copied) && /youtu\.be\/FAILfail001/.test(copied), 'the details, for whoever helps, are in "Copy the error"');
  },
  // YouTube refuses now and then (403): ТЯГА tries again by itself, twice, and says so meanwhile.
  async refused({ pg, paste, go, idle, last, expect }) {
    await paste('https://youtu.be/REF2NEW' + R + 'r1'); await go();
    const seen = await pg.evaluate(async () => { // every change of the row's words until it's over
      const said = [], nums = document.querySelector('#list .job .nums');
      const eye = new MutationObserver(() => { if (said.at(-1) !== nums.textContent) said.push(nums.textContent); });
      eye.observe(nums, { childList: true, characterData: true, subtree: true });
      for (let i = 0; i < 600 && (!state.jobs.length || /^(queued|running)$/.test(state.jobs[0].status)); i++) await new Promise(r => setTimeout(r, 100));
      eye.disconnect(); return said;
    });
    await idle();
    const j = await last();
    expect(j.status === 'done', `refused twice, it's done without a click (${j.status} ${j.error || ''})`);
    expect(seen.some(s => /отказал/.test(s)), 'and the row said it would try again: ' + (seen.find(s => /отказал/.test(s)) || seen.join(' | ')));
  },
  // A row keeps its height in every state, and the rows under it their place: it used to grow by a
  // line for an error, and everything below moved.
  async rowsStill({ pg, paste, go, idle, expect }) {
    await paste(['https://youtu.be/FAIL' + R + 'still', L('rs', 'TINY')].join('\n'));
    await pg.evaluate(() => { window.__h = new Set(); window.__y = new Set(); (function f() { document.querySelectorAll('#list .job:not(.grow)').forEach((r, i) => { __h.add(Math.round(r.offsetHeight)); if (i === 1 && !moving) __y.add(Math.round(r.offsetTop - $('list').offsetTop)); }); window.__hr = requestAnimationFrame(f); })(); });
    await go(); await idle();
    await pg.click('.job.bad .acts .pill'); await sleep(900); await idle();
    const [h, y] = await pg.evaluate(() => { cancelAnimationFrame(__hr); return [[...__h], [...__y]]; });
    expect(h.length === 1 && y.length === 1, `queued, downloading, failed, tried again, done: always as tall (${h.join(', ')} px), the next row in its place (${y.join(', ')})`);
  },
  // A button whose call to ТЯГА fails says so (AGENTS.md: the page shows every failure).
  async apifail({ pg, paste, go, msg, rows, until, expect }) {
    await paste(L('af', 'LONG')); await go(); await until('it runs', () => state.jobs[0] && state.jobs[0].status === 'running');
    await pg.route('**/api/cancel', r => r.fulfill({ status: 500, body: 'no' }));
    await pg.click('.job .stop'); await sleep(600);
    expect(/Не получилось/.test(await msg()), 'a failed ✕ is said: ' + await msg());
    await pg.unroute('**/api/cancel');
    await pg.click('.job .stop'); await until('it stops', () => !document.querySelector('.job.running'));
    expect(await msg() === '', `the next ✕ works and the message goes (${(await rows())[0].words})`);
  },

  // ---- playlists and files ----

  // A playlist with a private video: the rest downloads, the skip is said on the row, whole in its
  // hint. The row is called what the playlist is, all the way.
  async skip({ pg, paste, go, idle, rows, expect }) {
    await paste(LIST + 'SKIPtest'); await go();
    const names = new Set();
    for (let i = 0; i < 30; i++) { names.add((await rows())[0].name); await sleep(200); }
    await idle(200000);
    const r = await rows();
    names.add(r[0].name);
    expect(r.length === 1 && /done/.test(r[0].cls) && /пропущено: 1/.test(r[0].words), `done, with the skipped video said (${r[0].words})`);
    expect(names.size === 1 && /^My Wife Is Drink Paint/.test([...names][0]), `one name from start to end: ${[...names].join(' | ')}`);
    expect(/Пропущено: 1/.test(await pg.$eval('.job .nums', e => e.dataset.tip && T(e.dataset.tip) || '')), 'the hint has the whole of it');
  },
  // The archive (archive.go): a song renamed on its row, its link pasted again, isn't downloaded a
  // second time ("Song (2)"): the row is "Already there" with the renamed file. A playlist with a
  // private video: Retry fetches only that one, the rest stay as they are.
  async archive({ pg, paste, go, idle, last, rows, clean, expect }) {
    await paste(L('ar', 'TINY')); await go(); await idle();
    await pg.click('.job .pen'); await pg.keyboard.type('Переименовано'); await pg.keyboard.press('Enter'); await sleep(1500);
    const was = (await last()).files[0];
    await pg.evaluate(() => api('/api/clear', {})); await sleep(800);
    await paste(L('ar', 'TINY')); await go(); await idle();
    const j = await last();
    expect(j.status === 'done' && j.already && j.files.length === 1 && j.files[0] === was, `pasted again: already there, the renamed file (${j.status}, ${j.files.join(', ')}; was ${was})`);
    expect(/Уже скачано/.test((await rows()).pop().words), 'the row says it was there already');
    await clean();
    await paste(LIST + 'SKIParch' + R); await go(); await idle(200000);
    const before = (await last()).files.slice();
    await pg.click('.job .acts [data-tip="Retry"]'); await sleep(1500); await idle(200000);
    const after = await last();
    expect(after.status === 'done' && after.files.length === before.length && before.every(f => after.files.includes(f)), `Retry: the same ${before.length} files, none again (${after.files.join(', ')})`);
  },
  // The same video once more in another quality, and another video with the same title: a file of
  // their own each. (Both used to say "Already there" and point to the first file.)
  async another({ pg, paste, go, idle, last, mode, pick, clean, expect }) {
    await mode('video'); await pick('#qualB', '1080p');
    await paste(L('aq', 'TINY')); await go(); await idle();
    const hd = await last();
    await paste(L('aq', 'TINY')); await pick('#qualB', '480p'); await go(); await idle();
    const sd = await last();
    expect(sd.id !== hd.id && !sd.already && sd.files[0] && sd.files[0] !== hd.files[0], `at 480p it's a file of its own (${hd.files[0]} | ${sd.files[0]})`);
    await clean();
    for (const id of ['TINYsame' + R + '1', 'TINYsame' + R + '2']) { await paste('https://youtu.be/' + id); await go(); await idle(); }
    const two = await pg.evaluate(() => state.jobs.map(j => [j.title, j.files[0], j.already]));
    expect(two.length === 2 && two[0][0] === two[1][0] && two[0][1] !== two[1][1] && !two[1][2], `two videos called the same are two files (${two.map(x => x[1]).join(' | ')})`);
  },
  // "Also as audio" on the video of an album: split into its tracks, as from a card. It came as one long file.
  async alsoAudio({ paste, go, idle, last, mode, menu, expect }) {
    await mode('video'); await paste('https://www.youtube.com/watch?v=TINYCHAP' + R + '1'); await go(); await idle();
    await menu('.job', 'audio'); await sleep(900); await idle();
    const j = await last();
    expect(j.mode === 'audio' && j.status === 'done' && j.split && j.files.length === 10, `10 tracks (${j.mode}, ${j.status}, ${j.files.length} files)`);
  },
  // A playlist "as one file": its three videos glued into one file named after it, the pieces gone.
  async onefile({ pg, paste, go, idle, last, files, clean, expect }) {
    const one = async () => { await pg.click('.chip:has(span:text-is("Одним файлом"))'); await pg.waitForSelector('.chip.on:has(span:text-is("Одним файлом"))', { timeout: 5000 }); };
    await paste(LIST + 'onefile' + R); await one(); await go(); await idle(200000);
    const j = await last();
    expect(j.status === 'done' && j.files.length === 1 && /My Wife Is Drink Paint/.test(j.files[0]), `one file, named after the playlist (${j.status}: ${j.files.join(', ')})`);
    // Downloaded as separate files before, into the same folder: they're glued, and they stay.
    await clean();
    await paste(LIST + 'keep' + R); await go(); await idle(200000);
    const sep = (await last()).files.slice();
    await clean();
    await paste(LIST + 'keep' + R); await one(); await go(); await idle(200000);
    const k = await last(), all = (await files()).map(f => f.name), lost = sep.filter(f => !all.includes(f));
    expect(k.status === 'done' && k.files.length === 1 && sep.length === 3 && !lost.length, `separate files from before are glued and kept (${k.files.join(', ')}; lost: ${lost.join(', ') || 'none'})`);
    // With a private video in it: Retry glues it again in the same file's place, no "(2)".
    await clean();
    await paste(LIST + 'SKIPone' + R); await one(); await go(); await idle(200000);
    const a = (await last()).files[0];
    await pg.click('.job .acts [data-tip="Retry"]'); await sleep(1500); await idle(200000);
    const b = await last();
    expect(b.status === 'done' && b.files.length === 1 && b.files[0] === a, `Retry of one file: the same file (${a} → ${b.files.join(', ')})`);
  },
  // A playlist's videos picked in its list: only the ticked ones download, counted among
  // themselves; "As one file" glues only them; none ticked is said and nothing is added; videos
  // added at the playlist's top in the meantime don't change which ones come; a mix (endless) has
  // nothing to pick from.
  async picks({ pg, paste, go, idle, last, files, told, links, clean, rows, expect }) {
    const choose = async (link, keep) => {
      await paste(link);
      await pg.click('[data-k=trk]'); await sleep(500);
      expect(await pg.isVisible('.trks'), 'the list opens inside the card');
      await pg.click('.trkh .lnk'); await sleep(200); // all ticked: "Untick all"
      for (const i of keep) await pg.click(`.trk:nth-child(${i})`);
      await sleep(200);
      expect(await pg.$eval('[data-k=trk]', c => c.textContent.trim()) === `${keep.length} из 30`, `the chip counts the picked ones (${await pg.$eval('[data-k=trk]', c => c.textContent.trim())})`);
      await pg.click('[data-k=trk]'); await sleep(500);
      expect(!(await pg.isVisible('.trks')), 'the chip closes it');
    };
    const base = j => j.files.map(f => f.split(/[\\/]/).pop());
    await choose(LIST + 'MANYTINYa' + R, [2, 3]); await go(); await idle(200000);
    let j = await last();
    expect(j.status === 'done' && j.items === '2-3' && base(j).length === 2 && /^002 /.test(base(j)[0]) && /^003 /.test(base(j)[1]), `only the picked two, in their places (${j.status}, ${j.items}: ${base(j).join(', ')})`);
    expect(j.of === 2, `counted among themselves: of ${j.of}`);
    await clean();
    await choose(LIST + 'MANYTINYb' + R, [1, 2]); await pg.click('.chip:has(span:text-is("Одним файлом"))'); await go(); await idle(200000);
    j = await last();
    const glued = (await files()).find(f => f.name === base(j)[0]);
    const chapters = glued ? JSON.parse(require('child_process').execFileSync('ffprobe', ['-v', 'error', '-show_chapters', '-of', 'json', glued.full]).toString()).chapters.length : -1;
    expect(j.status === 'done' && j.files.length === 1 && chapters === 2, `as one file: the picked two glued, 2 chapters (${j.status}, ${chapters})`);
    await clean();
    await choose(LIST + 'MANYTINYc' + R, []); await go();
    expect(/В плейлисте ничего не выбрано/.test(await told()), `none ticked: said (${await told()})`);
    expect(!(await rows()).length && (await links()).length === 1, 'nothing added, the card stays');
    await pg.evaluate(() => setCards([]));
    await choose(LIST + 'MANYSHIFTTINY' + R, [2, 3]); // two new at the top once looked at
    await go(); await idle(200000);
    j = await last();
    expect(j.status === 'done' && j.items === '4-5' && base(j).length === 2 && base(j).every((f, i) => f.endsWith(`Night Drive 0${i + 2}.mp3`)), `found again where they moved (${j.status}, ${j.items}: ${base(j).join(', ')})`);
    await clean();
    await paste('https://www.youtube.com/watch?v=Ab3dEf5Gh7J&list=RDAb3dEf5Gh7J' + R);
    await pg.click('.pvseg .chip:last-child'); await sleep(500);
    expect(!(await pg.$('[data-k=trk]')), 'a mix: nothing to pick from');
  },
  // A playlist with one video in it: nothing to pick, nothing to glue into one file.
  async single({ pg, paste, card, answer, expect }) {
    const back = await answer('/api/inspect', async (b, r) => { const f = await (await r.fetch()).json(); delete f.entries; return Object.assign(f, { listCount: 1 }); });
    await paste(LIST + 'single' + R);
    const c = await card();
    expect(c.chips.length && !c.chips.some(x => /Одним файлом/.test(x)), `"As one file" isn't offered (${c.title}, ${c.meta}: ${c.chips.join(' | ')})`);
    await back();
  },
  // A video inside a playlist: only this video unless the whole playlist is asked for. When neither
  // can be looked up, the page still says it in words ("undefined" stood on such a card).
  async inlist({ pg, paste, card, rows, go, idle, expect }) {
    await paste(`https://www.youtube.com/watch?v=TINYNEW${R}il&list=PLinlist`);
    let c = await card();
    expect(c.chips[0] === '✓ Это видео' && /^Плейлист, \d+/.test(c.chips[1]), `both offered, only this video by default (${c.chips.join(' | ')})`);
    await go(); await idle();
    expect((await rows()).length === 1 && await pg.evaluate(() => state.jobs[0].files.length) === 1, 'one video, one file');
    await paste(`https://www.youtube.com/watch?v=FAILab${R}il1&list=PLFAILinlist`);
    c = await card();
    expect(!/undefined|NaN|null/.test(JSON.stringify(c)), `nothing known about it: ${c.title}, ${c.meta}`);
    // It may not download either: the line promises nothing, starts as a sentence, and is on the card
    // whole at any width; in a list of cards the short of it is, the rest is in the hint.
    const cut = () => pg.$$eval('.pvm', l => l.some(e => e.scrollWidth > e.clientWidth + 1 || e.scrollHeight > e.clientHeight + 1));
    await pg.setViewportSize({ width: 440, height: 900 }); await sleep(300);
    expect(c.meta === 'Подробностей нет, но скачать можно попробовать' && !(await cut()), `said whole in a narrow window: ${c.meta}`);
    await paste(L('nd', 'TINY')); c = await card();
    expect(c.meta === 'Подробностей нет' && !(await cut()) && /попробовать/.test(await pg.$eval('.pvm', e => T(e.dataset.tip || ''))), `one of several: ${c.meta}`);
    await pg.setViewportSize({ width: 653, height: 900 });
  },

  // A private video in a playlist isn't ticked and isn't counted: the card says how many there are.
  async gonePicks({ pg, paste, card, expect }) {
    await paste(`https://www.youtube.com/playlist?list=PL${R}MANYgone`);
    let c = await card();
    expect(/^30 треков, 1 недоступен/.test(c.meta), `on the card: ${c.meta}`);
    await pg.click('.pvi [data-k=trk]'); await sleep(400);
    expect(await pg.$eval('.trk >> nth=6', b => b.disabled && b.getAttribute('aria-checked')) === 'false', 'it has no tick');
    expect(/30 из 30/.test(await pg.$eval('.trkh', e => e.textContent)), await pg.$eval('.trkh', e => e.textContent));
    await pg.click('.trkh .lnk'); await sleep(200);
    await pg.click('.trk >> nth=1'); await sleep(200);
    expect(/^1 трек · /.test((await card()).meta), `one picked: nothing about those that can't be (${(await card()).meta})`);
    await pg.click('.trk >> nth=1');
    await pg.evaluate(() => document.querySelectorAll('.trk:not(:disabled)').forEach(b => b.click())); await sleep(300);
    c = await card();
    expect(c.chips[0] === 'Все треки' && await pg.evaluate(() => options(cards[0]).items) === '', `all of them ticked by hand is all of them (${c.chips.join(' | ')})`);
    await pg.evaluate(() => setCards([])); await paste(`https://www.youtube.com/watch?v=TINYNEW${R}gp&list=PL${R}MANYgone`);
    c = await card();
    expect(c.chips[1] === 'Плейлист, 30', `the choice names as many as there are to download (${c.chips.join(' | ')})`);
  },
  // A mix never ends: the card says how many of it are taken. It used to offer "Whole playlist, 1710"
  // after half a minute and then download 25. And a channel so big that nobody says how big.
  async endless({ pg, paste, card, expect }) {
    await paste(`https://www.youtube.com/watch?v=TINYNEW${R}mx&list=RDmix`);
    let c = await card();
    expect(c.chips[0] === '✓ Это видео' && c.chips[1] === 'Первые 25 из микса', `what's offered of a mix: ${c.chips.join(' | ')}`);
    await pg.evaluate(() => [...document.querySelectorAll('.pvseg .chip')][1].click()); await sleep(300);
    c = await card();
    expect(/^Первые 25 треков микса$/.test(c.meta), `taken: ${c.meta}`);
    await pg.evaluate(() => setCards([]));
    await paste(`https://www.youtube.com/@HUGE${R}`);
    c = await card();
    expect(/^500\+ треков/.test(c.meta) && c.chips.every(x => !/undefined|NaN/.test(x)), `a big channel: ${c.meta} (${c.chips.join(' | ')})`);
    expect(c.title === 'HUGE' && await pg.$eval('.pvp', e => !!e.querySelector('img')), `called what the channel is, with its first video's picture: ${c.title}`);
  },

  // The row starts with the picture the card had, and with several waiting they can be told apart.
  async picture({ pg, paste, go, stopAll, expect }) {
    await paste([L('p1', 'LONG'), L('p2', 'LONG'), L('p3', 'LONG'), L('p4', 'LONG')].join('\n')); await go();
    const src = await pg.$$eval('.job .side img', im => im.map(i => i.src));
    expect(['p1', 'p2', 'p3', 'p4'].every(x => src.some(s => s.includes('LONGNEW' + R + x))), `each row has its video's picture (${src.length})`);
    await stopAll();
  },
  // A hint is for a pointer that came to rest on something, not for what appeared under it: the "+"
  // turned into a tick said "Not this one" half a second after it was clicked.
  async stillMouse({ pg, told, expect }) {
    await pg.fill('#links', 'digital love'); await pg.keyboard.press('Enter');
    await pg.waitForSelector('.hit .add', { timeout: 20000 }); await sleep(400);
    await pg.mouse.move(...await t0(pg, '.hit:nth-child(2) .add')); await pg.mouse.down(); await pg.mouse.up();
    await sleep(900);
    expect(await told() === '', `nothing said after the click (${await told()})`);
    const [x, y] = await t0(pg, '.hit:nth-child(2) .add');
    await pg.mouse.move(x + 3, y + 3); await sleep(800);
    expect(await told() !== '', `moved: its hint (${await told()})`);
  },

  // ---- done ----

  // A finished row: a click on its picture plays the file, so does a double-click on the row; the
  // folder button shows it; its menu copies the link and downloads it the other way; its ✕ takes it
  // off the list, with a way back. In a narrow window the ✕ is in the menu.
  async row({ pg, paste, go, idle, menu, rows, told, last, answer, expect }) {
    const played = [], shown = [];
    const a = await answer('/api/play', b => { played.push(b); return { ok: true }; }), b = await answer('/api/reveal', x => { shown.push(x); return { ok: true }; });
    await pg.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: new URL(pg.url()).origin });
    await paste(L('rw', 'TINY')); await go(); await idle();
    const id = (await last()).id;
    await pg.click('.job .side'); await sleep(200);
    expect(played.length === 1 && played[0].id === id && played[0].n === 0, 'a click on the picture plays it');
    await pg.dblclick('.job .name'); await sleep(200);
    expect(played.length === 2, 'and so does a double-click on the row');
    await pg.click('.job [data-tip="Show in the folder"]'); await sleep(200);
    expect(shown.length === 1 && shown[0].id === id, 'the folder button shows it in its folder');
    await menu('.job', 'link'); await sleep(200);
    expect(await pg.evaluate(() => navigator.clipboard.readText()) === L('rw', 'TINY') && /Скопировано/.test(await told()), 'the menu copies the link, and says so');
    await pg.click('.job .name', { button: 'right' }); await sleep(200);
    expect(await pg.isVisible('#rowMenu'), 'a right click opens the same menu');
    await pg.keyboard.press('Escape'); await sleep(200);
    await menu('.job', 'video'); await sleep(900);
    const two = await rows();
    expect(two.length === 2 && await pg.evaluate(() => state.jobs[1].mode) === 'video', '"Also as video" adds the video');
    await idle();
    const cross = '.job:nth-child(1) [data-tip="Remove from the list"]', back = async how => {
      expect((await rows()).length === 1 && /Убрано/.test(await pg.$eval('.inote', e => e.textContent)), `removed from the list ${how}, and said`);
      await pg.click('.inote .pill'); await sleep(900);
      expect((await rows()).length === 2 && (await rows())[0].name === two[0].name, 'Undo puts it back in its place');
    };
    await pg.click('.job:nth-child(1) .acts [aria-haspopup]'); await sleep(200);
    expect(!(await pg.$('#rowMenu [data-k=x]')), 'the menu does not repeat the ✕ on the row');
    await pg.keyboard.press('Escape'); await sleep(200);
    await pg.dblclick(cross); await sleep(900); // (the row under it slides to the pointer: it stays)
    await back('by a double-click on its ✕');
    await pg.setViewportSize({ width: 440, height: 900 }); await sleep(300);
    expect(await pg.isHidden(cross), 'a narrow window has no ✕ on the row');
    await menu('.job:nth-child(1)', 'x'); await sleep(700);
    await back('by the menu');
    await pg.setViewportSize({ width: 653, height: 900 });
    await a(); await b();
  },
  // The file moved or deleted by hand: the row says so instead of doing nothing, and offers to
  // download it again.
  async gone({ pg, paste, go, idle, rows, last, files, until, expect }) {
    await paste(L('gn', 'TINY')); await go(); await idle();
    const j = await last(), f = (await files()).find(x => x.name === j.files[0].split(/[\\/]/).pop());
    fs.unlinkSync(f.full);
    await pg.click('.job [data-tip="Show in the folder"]');
    await until('the row notices', () => state.jobs[0].gone);
    await sleep(400);
    expect(/Файл перенесли или удалили/.test((await rows())[0].words) && /Скачать ещё раз/.test((await rows())[0].text), `the row says it (${(await rows())[0].text})`);
    await pg.click('.job .acts .pill'); await sleep(700); await idle();
    expect((await last()).status === 'done' && fs.existsSync(f.full) && /МБ/.test((await rows())[0].words), `"Download again" does (${(await rows())[0].words})`);
  },
  // The pencil: the title and the author typed in go into the file (its tags: TestEditJob) and its
  // name, and the row says them; the row keeps its height; Esc changes nothing; a playlist of
  // several files has no pencil; a file that's been moved away is said on the row, still open.
  async edit({ pg, paste, go, idle, rows, jobs, files, clean, expect }) {
    const h = () => pg.$eval('.job', j => j.getBoundingClientRect().height), first = async () => (await jobs())[0];
    await paste(L('ed', 'TINY')); await go(); await idle();
    const h0 = await h(), was = (await rows())[0].name;
    await pg.click('.job .pen'); await sleep(400);
    expect(await pg.evaluate(() => document.activeElement.matches('input.ed.t') && document.activeElement.value) === was, 'the pencil opens the title, ready to type over');
    expect(await h() === h0, `the row is as tall while edited (${h0} → ${await h()})`);
    await pg.keyboard.type('Not this'); await pg.keyboard.press('Escape'); await sleep(500);
    expect((await rows())[0].name === was && !(await pg.$('.job.editing')), 'Esc leaves the title as it was');
    await pg.click('.job .pen');
    await pg.keyboard.type('Моя: песня'); await pg.keyboard.press('Tab'); await pg.keyboard.type('Я'); await pg.keyboard.press('Enter');
    await sleep(1500);
    let r = (await rows())[0], j = await first();
    expect(r.name === 'Моя: песня' && /^Я · /.test(r.words) && !(await pg.$('.job.editing')), `the row says the new title and author (${r.text})`);
    expect(/^(Я - )?Моя_ песня\.\w+$/.test(j.files[0]), `the file is named after them (${j.files[0]})`);
    expect(await h() === h0, 'the row is as tall after');
    // The author emptied goes from the row too.
    await pg.click('.job .pen'); await pg.keyboard.press('Tab'); await pg.keyboard.press('Control+A'); await pg.keyboard.press('Delete'); await pg.keyboard.press('Enter'); await sleep(1500);
    expect(!/Я ·/.test((await rows())[0].words), `the author emptied is gone from the row (${(await rows())[0].words})`);
    // The file is moved to another place by hand.
    j = await first();
    const hit = (await files()).find(f => f.name === j.files[0].split(/[\\/]/).pop());
    expect(!!hit, 'the renamed file is in the downloads folder');
    if (hit) fs.renameSync(hit.full, path.join(path.dirname(hit.full), 'moved-' + R + path.extname(hit.full)));
    await pg.click('.job .pen'); await pg.keyboard.type('Другая'); await pg.keyboard.press('Enter'); await sleep(1200);
    r = (await rows())[0];
    expect(/Файла уже нет на месте/.test(r.text) && !!(await pg.$('.job.editing')), `a file that's gone is said on the row, still open (${r.text})`);
    await pg.keyboard.press('Escape'); await sleep(600);
    await clean();
    await paste(LIST + R + 'ed'); await go(); await idle();
    j = await first();
    expect(j.files.length > 1 && !(await pg.$('.job .pen')), `a playlist of ${j.files.length} files has no pencil`);
  },
  // Clear finished while something downloads: the running one stays; Undo brings the rest back.
  async clear({ pg, paste, go, idle, rows, until, expect }) {
    await paste(L('k1', 'TINY')); await go(); await idle();
    await paste(L('k2', 'LONG')); await go(); await until('it runs', () => (state.jobs[1] || {}).status === 'running');
    await pg.click('#clear'); await sleep(900);
    let r = await rows();
    expect(r.length === 1 && /running/.test(r[0].cls), 'the running download stays');
    expect(/Убрано: 1\. Файлы на месте/.test(await pg.$eval('.inote', e => e.textContent)), 'said where the counts are, with the files safe');
    await pg.click('.inote .pill'); await sleep(900);
    r = await rows();
    expect(r.length === 2 && r[0].name === `Song ${R}k1`, 'Undo brings the finished one back, in its place');
    // Undo stays under the pointer (or with the focus on it) for as long as it works, not longer: it did nothing then.
    const there = () => pg.isVisible('.inote:not(.out) .pill');
    await pg.focus('#clear'); await pg.keyboard.press('Tab'); await pg.focus('#clear'); await pg.keyboard.press('Enter'); await sleep(600);
    await pg.hover('.inote .pill'); await pg.focus('.inote .pill'); await sleep(11000);
    const late = await there(); await sleep(3400);
    expect(late && !(await there()), `Undo with the pointer on it: there after 11 s, gone before ТЯГА forgets (${late}, ${await there()})`);
    expect(await pg.evaluate(() => document.activeElement !== document.body), 'and the focus isn\'t lost with it');
  },
  // Undo after Clear: the empty window's words and the rows change places by fading, as in the other
  // direction. The words were gone in one frame and the rows there in the same one.
  async undoFades({ pg, paste, go, idle, expect }) {
    await paste(L('uf', 'TINY')); await go(); await idle(); await sleep(1500);
    await pg.click('#clear'); await pg.waitForSelector('#emptyNote .pill'); await sleep(700);
    const film = await pg.evaluate(() => new Promise(done => {
      const seen = e => { let o = e && getComputedStyle(e).visibility !== 'hidden' && e.getClientRects().length ? 1 : 0; for (; o && e && e.nodeType === 1; e = e.parentElement) o *= +getComputedStyle(e).opacity; return Math.round(o * 100) / 100; };
      const out = [], t0 = performance.now(), f = () => { out.push([seen(document.querySelector('#empty h2')), seen(document.querySelector('#jobsCard .job'))]); if (performance.now() - t0 < 600) requestAnimationFrame(f); else done(out); };
      document.querySelector('#emptyNote .pill').click(); f();
    }));
    const jump = n => film.reduce((m, x, i) => i ? Math.max(m, Math.abs(x[n] - film[i - 1][n])) : 0, 0);
    expect(film[film.length - 1].join() === '0,1' && jump(0) < .7 && jump(1) < .7, `they fade (the words ${film.map(x => x[0]).filter((x, i, a) => x !== a[i - 1]).join(' ')}; the row ${film.map(x => x[1]).filter((x, i, a) => x !== a[i - 1]).join(' ')})`);
  },
  // "Clear finished" takes the finished ones: what failed or was stopped keeps its row, its Retry and
  // its part of the file. With nothing finished it takes those, and says so.
  async clearkeeps({ pg, paste, go, idle, rows, until, last, expect }) {
    await paste([L('m1', 'TINY'), L('m2', 'FAIL')].join('\n')); await go(); await idle();
    await paste(L('m3', 'LONG')); await go(); await until('it runs', () => (state.jobs[2] || {}).progress > 1);
    await pg.click('.job.running .ibtn.stop'); await idle();
    const tip = () => pg.$eval('#clear', b => T(b.dataset.tip));
    expect(/готовые/.test(await tip()), `its hint: ${await tip()}`);
    await pg.click('#clear'); await sleep(900);
    let r = await rows();
    expect(r.length === 2 && /bad/.test(r[0].cls) && /stopped/.test(r[1].cls), `the failed and the stopped one stay (${r.map(x => x.cls).join(' | ')})`);
    expect(!/готовые/.test(await tip()), `now it's for those: ${await tip()}`);
    await pg.click('#clear'); await sleep(900);
    expect(!(await rows()).length && await pg.isVisible('#emptyNote .pill'), 'they go too, with a way back');
    await pg.click('#emptyNote .pill'); await sleep(900);
    r = await rows();
    expect(r.length === 2 && /Докачать/.test(r[1].text), 'and come back as they were');
  },
  // Clear with nothing left: the waterline goes back to where it is in the empty window, in one
  // smooth move; the water is never gone, not for a frame.
  async clearall({ pg, paste, go, idle, expect }) {
    await paste([L('c1', 'TINY'), L('c2', 'TINY'), L('c3', 'TINY')].join('\n')); await go(); await idle();
    await pg.evaluate(() => {
      window.__ca = []; const t0 = performance.now();
      (function tick(now) {
        const d = $('deep').getBoundingClientRect(), w = $('win').getBoundingClientRect();
        window.__ca.push({ t: now - t0, water: d.height > 40 && Math.abs(w.bottom - d.bottom) < 1.5, bottom: w.bottom });
        if (now - t0 < 1200) requestAnimationFrame(tick);
      })(t0);
    });
    await pg.click('#clear'); await sleep(1600);
    const f = await pg.evaluate(() => window.__ca);
    expect(f.every(x => x.water), `the water stays on screen (${f.filter(x => !x.water).length} frames without it)`);
    let jump = 0, back = 0; const total = Math.abs(f[f.length - 1].bottom - f[0].bottom);
    // (a frame that a busy machine left out makes the next step twice as long: counted per 60th of a second)
    for (let i = 1; i < f.length; i++) jump = Math.max(jump, Math.abs(f[i].bottom - f[i - 1].bottom) / Math.max(1, (f[i].t - f[i - 1].t) / 16.7));
    for (let i = 2; i < f.length; i++) if ((f[i].bottom - f[i - 1].bottom) * (f[i - 1].bottom - f[i - 2].bottom) < -0.01) back++;
    expect(total <= 6 || jump <= total / 3, `the surface's bottom glides, no jump (${jump.toFixed(1)} of ${total.toFixed(0)} px in one frame)`);
    expect(!back, `one way (${back} turns)`);
    expect(await pg.isVisible('#empty h2') && await pg.isVisible('#emptyNote .pill'), 'the empty window says what was done, with a way back');
  },

  // ---- the first start ----

  // ТЯГА fetches its tools: the empty water says how far it is; links can be pasted already and
  // download by themselves; what went wrong is said there with a way to try again.
  async firstStart({ pg, state, answer, paste, links, card, looked, go, rows, expect }) {
    let ready = false, tries = 0;
    const real = { ready: false, problem: '', setup: { busy: true, pct: 34, first: true, retry: false, got: 38e6, size: 117e6 } };
    const s = await state(real), t = await answer('/api/setup', () => { tries++; return { ok: true }; });
    const insp = await answer('/api/inspect', async (b, r) => { if (!ready) return { error: 'not ready' }; await r.continue(); });
    await sleep(600);
    const text = () => pg.$eval('#first', e => e.innerText.replace(/\s+/g, ' '));
    expect(/Готовлю снасти 34%/.test(await text()) && /36 из 112 МБ/.test(await text()), `said in the empty window: ${await text()}`);
    Object.assign(real, { setup: { busy: true, pct: 100, unpack: 40, first: true, retry: false, got: 117e6, size: 117e6 } });
    await pg.evaluate(() => refresh()); await sleep(300);
    expect(/Распаковываю 40%/.test(await text()) && !/Докачиваю/.test(await text()), `everything has come: ${await text()}`);
    Object.assign(real, { setup: { busy: false, pct: 0, first: true, retry: true }, problem: "Couldn't download what ТЯГА needs to work. Check your internet connection." });
    await pg.evaluate(() => refresh()); await sleep(500);
    expect(/Нужные программы не скачались/.test(await text()) && await pg.isVisible('#firstB'), `without internet: ${await text()}`);
    await pg.click('#firstB'); await sleep(200);
    expect(tries === 1, '"Try again" does');
    Object.assign(real, { setup: { busy: true, pct: 71, first: true, retry: false, got: 83e6, size: 117e6 }, problem: '' });
    await pg.evaluate(() => refresh());
    await sleep(400);
    const tall = () => pg.evaluate(() => natural()[2]), empty = await tall();
    await paste(L('fs', 'TINY'), false); await sleep(600);
    expect(await tall() === empty && await pg.isVisible('#firstPc'), `the first card changes no height, how far it is stays on screen (${empty} → ${await tall()} px)`);
    expect((await links()).length === 1 && /чуть позже/i.test((await card()).meta), `a link pasted meanwhile: its card is there (${(await card()).title}, ${(await card()).meta})`);
    await paste(LIST + 'fs' + R, false); await sleep(400);
    expect(/чуть позже/i.test((await card(1)).meta), `a playlist's card doesn't say it's being looked at either (${(await card(1)).meta})`);
    await pg.evaluate(() => setCards(cards.slice(0, 1))); await sleep(400);
    await pg.fill('#links', 'digital love'); await pg.keyboard.press('Enter'); await sleep(500);
    await pg.keyboard.press('Escape'); await pg.fill('#links', '');
    ready = true; await s(); await insp(); await t();
    await looked();
    expect((await card()).time === '3:20' && await pg.isHidden('#first'), 'once it\'s ready the card is looked up by itself');
    await go();
    expect((await rows()).length === 1, 'and Download works');
  },

  // The first start fails with a link already there (the page itself invites to paste one): why and
  // "Try again" stay on the screen, over the card's water and in the list's header.
  async firstFails({ pg, state, answer, paste, head, rows, expect }) {
    let tries = 0;
    const real = { ready: false, problem: 'Check your internet connection.', setup: { busy: false, pct: 0, first: true, retry: true } };
    const s = await state(real), t = await answer('/api/setup', () => { tries++; return { ok: true }; }), i = await answer('/api/inspect', () => ({ error: 'not ready' }));
    await paste(L('ff', 'TINY'), false); await sleep(700);
    expect(await pg.isVisible('#firstB') && await pg.isVisible('#firstP') && /интернет/.test(await pg.innerText('#first')), `under a card: ${(await pg.innerText('#first')).replace(/\s+/g, ' ')}`);
    const why = real.problem; // a computer nobody makes ffmpeg for
    Object.assign(real, { problem: "There's no ready-made ffmpeg for this computer. Install it, and ТЯГА will find it." }); real.setup.retry = false;
    await pg.evaluate(() => refresh()); await sleep(400);
    expect(await pg.innerText('#firstP') === 'Для этого компьютера нет готового ffmpeg. Установи его, и ТЯГА его найдёт.' && !(await pg.isVisible('#firstB')), `no ffmpeg for this computer: ${await pg.innerText('#firstP')}`);
    real.problem = why; real.setup.retry = true;
    real.jobs = [{ id: 1, url: L('ff', 'TINY'), status: 'queued', mode: 'audio', format: 'mp3', files: [], log: [] }];
    await pg.evaluate(() => { setCards([]); return refresh(); }); await sleep(500);
    expect(/не скачались/i.test(await head()) && await pg.isVisible('#allB'), `in the list's header: ${await head()}, ${await pg.$eval('#allB', b => b.innerText)}`);
    expect(/интернет/.test((await rows())[0].text), `on the row that waits: ${(await rows())[0].text}`);
    real.problem = "GitHub doesn't answer from this network, and ТЯГА's tools are there. Try another network or a VPN.";
    await pg.evaluate(() => refresh()); await sleep(300);
    expect(await pg.$eval('.job .nums', e => /VPN/.test(e.textContent) && e.scrollHeight <= e.clientHeight + 1 && e.scrollWidth <= e.clientWidth + 1), 'a long reason is on the row whole, with what to do');
    await pg.click('#allB'); await sleep(200);
    expect(tries === 1, '"Try again" there does');
    Object.assign(real, { problem: '', setup: { busy: true, pct: 100, unpack: 40, first: true, got: 117e6, size: 117e6 } });
    await pg.evaluate(() => refresh()); await sleep(300);
    expect(/^Распаковываю · 40%/.test(await head()), `unpacking isn't the same step again: ${await head()}`);
    await s(); await t(); await i();
  },

  // ---- the window ----

  // Linux without Hyprland (os=linux): the page sizes its browser window itself with resizeTo
  // (kwin). A height asked while the window was still resizing took the difference between
  // outerHeight and innerHeight for a bar of the browser's, and the window stayed that much too
  // tall. On a small screen the window must stay inside it, with room for the desktop's title bar:
  // KWin maximises a window as tall as the free part of the screen, and then resizeTo does nothing.
  async linuxWindow({ put, expect, ...t }) {
    const p = await kwin(t);
    await p.waitForFunction(() => window.__win.asks.length > 0);
    await sleep(150); // the first resize is on its way: a link makes the page ask again
    await put(p, [L('l1', 'TINY'), L('l2', 'TINY')].join('\n'));
    await sleep(3500);
    const w = await fits(p);
    expect(Math.abs(w.inner - w.page) <= 1, `the window fits the page (page ${w.page} px, window ${w.inner} px; asked ${w.asks.join(', ')})`);
    await p.evaluate(() => { window.__win.avail = 480; window.__win.asks = []; });
    await put(p, [L('l3', 'TINY'), L('l4', 'TINY'), L('l5', 'TINY')].join('\n'));
    await sleep(3500);
    const s = await fits(p);
    expect(s.asks.length && Math.max(...s.asks) <= s.avail - 80, `on a 480 px screen the window stays inside it with room for a title bar (asked ${s.asks.join(', ')})`);
    await p.close();
  },
  // The browser's window off Hyprland is as wide as the page and stays so: dragged wider, the
  // surface ended in the middle of it.
  async linuxWidth({ expect, ...t }) {
    const p = await kwin(t), width = () => p.evaluate(() => window.__win.width);
    await sleep(2000);
    expect(await width() === 625, `the window is made as wide as the page (${await width()} px)`);
    await p.evaluate(() => { window.__win.width = 800; dispatchEvent(new Event('resize')); }); // the user drags its edge
    await sleep(1200);
    expect(await width() === 625, `dragged wider, it gets its width back (${await width()} px)`);
    await p.close();
  },
  // The strip that says the first start failed, under a card: once it's gone, the window gives its
  // height back.
  async setupNote({ put, expect, ...t }) {
    const p = await kwin(t);
    let on = true;
    await p.route('**/api/state', async r => {
      try { const res = await r.fetch().catch(() => r.fetch()), s = await res.json(); if (on) Object.assign(s, { ready: false, problem: 'Check your internet connection.', setup: { busy: false, pct: 0, first: true, retry: true } }); await r.fulfill({ response: res, json: s }); } catch (e) { await r.abort().catch(() => {}); }
    });
    await p.reload();
    await put(p, L('sn', 'TINY'));
    await sleep(3000);
    const a = await fits(p);
    on = false;
    await p.waitForSelector('#first', { state: 'hidden', timeout: 10000 });
    await sleep(3000);
    const b = await fits(p);
    expect(a.inner > b.inner + 10 && Math.abs(b.inner - b.page) <= 1, `with it gone the window fits the page again (page ${b.page} px, window ${b.inner} px, ${a.inner} px with it)`);
    await p.close();
  },
  // Download: the window goes straight to the height it ends at. While it was growing, a fit
  // measured the page with the cards still there and asked 180 px more; on Linux (not
  // transparent) that showed as an empty band for 0.7 s.
  async comeIn({ put, expect, ...t }) {
    const p = await kwin(t);
    await put(p, [L('n1', 'TINY'), L('n2', 'TINY'), L('n3', 'TINY')].join('\n'));
    await sleep(3500);
    const before = (await fits(p)).inner;
    await p.evaluate(() => { window.__win.asks = []; });
    await p.click('#go');
    await sleep(2500);
    const w = await fits(p), lo = Math.min(before, w.inner) + w.bar - 1, hi = Math.max(before, w.inner) + w.bar + 1;
    expect(w.asks.every(h => h >= lo && h <= hi) && Math.abs(w.inner - w.page) <= 1, `never past where it was or where it goes (${before} → ${w.inner} px; asked ${w.asks.join(', ') || 'nothing'})`);
    await p.close();
  },
  // The first things a person does: a link, Download, done. The window keeps its size all the way,
  // and so does everything in it that isn't about the download.
  async calm({ pg, paste, go, idle, expect }) {
    const asks = [], on = r => { if (r.url().includes('/api/window') && /"height"/.test(r.postData() || '')) asks.push(JSON.parse(r.postData()).n); };
    await pg.setViewportSize({ width: 653, height: 408 }); await sleep(500);
    const at = () => pg.evaluate(() => ['header', '#panel', '#win'].map(s => { const r = document.querySelector(s).getBoundingClientRect(); return [r.top, r.height].map(Math.round).join('+'); }).join(' '));
    const a = await at();
    pg.on('request', on);
    await paste(L('cm', 'TINY')); const b = await at();
    await go(); await sleep(600); const c = await at();
    await idle(); const d = await at();
    pg.off('request', on);
    expect(a === b && b === c && c === d, `empty, one link, downloading, done: the same window (${[a, b, c, d].join(' | ')})`);
    expect(asks.every(n => n === 408), `no other height asked for (${asks.join(', ') || 'none asked'})`);
    await pg.setViewportSize({ width: 653, height: 900 });
  },
  // The fishing line, frame by frame: a short clip (100 % comes in one step), a normal song and
  // a playlist. It never goes back, never lurches (a step that changes by more than a few px from
  // one frame to the next), and the lane closes only once the fish has got to the end and swum off.
  async line({ pg, paste, go, idle, expect }) {
    await pg.evaluate(() => {
      window.__line = {};
      (function tick() {
        document.querySelectorAll('#list .job').forEach(row => {
          const id = row.dataset.id, st = waveState[id], t = waveTarget[id], cv = row.querySelector('canvas.wave');
          if (!st || !t) return;
          const all = window.__line[id] || [], n = /(\d+)%/.exec(row.querySelector('.pct').textContent || '');
          // Every 8th frame: is the accent colour on the line (the fish, and the line behind it)?
          let orange = null;
          if (cv.width && all.length % 8 === 0 && row.classList.contains('running')) {
            const d = cv.getContext('2d').getImageData(0, 0, cv.width, cv.height).data;
            orange = 0;
            for (let i = 0; i < d.length; i += 4) if (d[i + 3] > 200 && d[i] > 200 && d[i + 1] > 60 && d[i + 1] < 170 && d[i + 2] < 110) orange++;
          }
          (window.__line[id] = all).push({ t: performance.now(), orange, mode: st.mode, v: st.vel, s: st.shown, status: t.status, open: row.classList.contains('running'), gone: !!st.gone, w: cv.clientWidth, n: n ? +n[1] : null, list: !!t.list });
        });
        window.__lr = requestAnimationFrame(tick);
      })();
    });
    await paste([L('l1', 'TINY'), L('l2'), LIST + R + 'line'].join('\n'));
    await go(); await idle(200000); await sleep(1500);
    const lines = await pg.evaluate(() => { cancelAnimationFrame(window.__lr); return window.__line; });
    const tracks = await pg.evaluate(() => Object.fromEntries(state.jobs.map(j => [j.id, j.of || 1])));
    expect(Object.keys(lines).length === 3, 'three lines');
    for (const [id, fr] of Object.entries(lines)) {
      // The number beside it says where the fish is, not where the next round will put it.
      let apart = 0, far = 0;
      for (const f of fr) if (f.n != null && f.status === 'running') { const d = Math.abs(f.n - f.s); if (d > 1.5) { apart++; far = Math.max(far, d); } }
      expect(!apart, `row ${id}: the number is where the fish is (${apart} frames apart, up to ${far.toFixed(0)} %)`);
      const seen = fr.filter(f => f.orange !== null && f.mode === 'move' && f.status === 'running' && f.s > 10);
      expect(!seen.length || seen.every(f => f.orange > 30), `row ${id}: the fish and its line are orange (${seen.filter(f => f.orange <= 30).length} of ${seen.length} looks without)`);
      let back = 0, casts = 0, lurch = 0, worst = 0;
      for (let i = 2; i < fr.length; i++) {
        const a = fr[i - 2], b = fr[i - 1], c = fr[i];
        if (c.status !== b.status) continue;
        // A playlist's line is cast anew for each of its tracks, once the fish swam off the last one.
        if (c.list && b.s > 99 && c.s < 1) { casts++; continue; }
        if (c.s < b.s - 0.05) back++;
        if (b.status !== a.status) continue;
        // A lurch is the fish's own speed jumping, in px a frame (60 a second), between
        // regular frames. Measured by its distance a frame instead, the browser's hiccups showed
        // as lurches: a frame painted 64 ms late, or this sampler running before the fish's
        // drawing in one frame and after it in the next (one step counted twice, then none).
        if ([b.t - a.t, c.t - b.t].some(dt => dt < 10 || dt > 25)) continue;
        const dv = Math.abs(c.v - b.v) / 60 * c.w / 100;
        if (dv > 6) { lurch++; worst = Math.max(worst, dv); }
      }
      const end = fr.findIndex((f, i) => i > 0 && !f.open && fr[i - 1].open), before = end > 0 ? fr[end - 1] : null;
      expect(!back, `row ${id}: the line never goes back (${back})`);
      if (tracks[id] > 1) expect(casts === tracks[id] - 1, `row ${id}: a playlist of ${tracks[id]}: cast again for each next track (${casts})`);
      expect(!lurch, `row ${id}: no lurches (${lurch}, worst ${worst.toFixed(1)} px a frame)`);
      if (before && before.status === 'done') expect(before.s >= 99.5 && before.gone, `row ${id}: closes once the fish got to the end and swam off (${before.s.toFixed(1)} %, gone ${before.gone})`);
    }
  },
  // Someone who doesn't wait for the page (docs/ui-principles.md, rule 1c): clicks while something
  // fades out, double-clicks a button that goes away at the first click, clicks during the theme's
  // switch, aims at a row's button while the rows would move.
  async impatient({ pg, answer, paste, go, idle, clean, rows, middle, busy, expect }) {
    const called = {}, off = [];
    for (const a of ['reveal', 'copyfile']) off.push(await answer('/api/' + a, () => { called[a] = (called[a] || 0) + 1; return { ok: true, n: 1 }; }));
    // The folder button clicked just after Clear, on the row that's fading out: nothing opens.
    await paste([L('i1', 'TINY'), L('i2', 'TINY')].join('\n')); await go(); await idle();
    const [sx, sy] = await middle('.job [data-tip="Show in the folder"]');
    await pg.click('#clear'); await sleep(60); await pg.mouse.click(sx, sy); await sleep(500);
    expect(!called.reveal, 'a click on a row that is being cleared does nothing');
    // A double-click on the editor's cross: the second click doesn't press the button that takes
    // the cross's place.
    await clean(); await paste(L('i3', 'TINY')); await go(); await idle();
    await pg.click('.job .pen'); await sleep(400);
    const [cx, cy] = await middle('.job .acts .ibtn:last-child');
    await pg.mouse.dblclick(cx, cy); await sleep(500);
    expect(!called.copyfile && !called.reveal && !(await pg.$('.job.editing')) && await pg.isHidden('#rowMenu'), 'a double-click on the editor\'s cross only closes the editor');
    // Download clicked while the new theme spreads over the window: it downloads.
    await clean(); await paste(L('i4', 'TINY'));
    await pg.click('#theme'); await sleep(100); await pg.click('#go', { force: true }); await sleep(1500);
    expect((await rows()).length === 1, 'Download clicked during the theme switch downloads');
    await pg.click('#theme'); await sleep(600);
    // A card above the list goes to download: the waterline moves up smoothly, not by the card's
    // height in one frame.
    await idle(); await paste(L('i5', 'TINY'));
    await pg.evaluate(() => { window.__ys = []; window.__ts = []; const t0 = performance.now(); const f = () => { window.__ys.push($('deep').getBoundingClientRect().top); window.__ts.push(performance.now()); if (performance.now() - t0 < 900) requestAnimationFrame(f); }; f(); });
    await pg.click('#go'); await sleep(1000);
    // (per frame of 1/60 s: on a busy machine frames are dropped, and one step is then two or three frames long)
    const [ys, ts] = await pg.evaluate(() => [window.__ys, window.__ts]), step = Math.max(...ys.slice(1).map((y, i) => Math.abs(y - ys[i]) / Math.max(1, (ts[i + 1] - ts[i]) / 16.7)));
    expect(ys[ys.length - 1] < ys[0] - 40 && step <= 40, `the waterline moves up smoothly (${Math.round(ys[0])} → ${Math.round(ys[ys.length - 1])} px, at most ${Math.round(step)} px a frame)`);
    // The ✕ on the running one, then aiming at the next row's: the rows stay where they are.
    await clean(); await paste([L('i6', 'LONG'), L('i7', 'LONG'), L('i8', 'LONG')].join('\n')); await go();
    await pg.waitForSelector('.job.running', { timeout: 15000 }); await sleep(1500);
    const at = () => pg.$$eval('.job', js => js.map(x => Math.round(x.getBoundingClientRect().y)).join('/'));
    const y0 = await at(), [ax, ay] = await middle('.job .stop');
    await pg.mouse.click(ax, ay);
    const seen = new Set([y0]);
    for (let i = 0; i < 16; i++) { await pg.mouse.move(ax - 30 + (i % 4) * 12, ay + 60 + (i % 3) * 8, { steps: 3 }); await sleep(200); seen.add(await at()); }
    expect(seen.size === 1, `the rows stay put after a ✕ (at ${[...seen].join(', ')})`);
    // Once more where Stop was, when the row has its other buttons already: it stays in the list.
    await pg.mouse.click(ax, ay); await sleep(500);
    expect((await rows()).length === 3, 'a second click where Stop was does not take the row off the list');
    await pg.keyboard.press('Escape');
    void busy;
    for (const f of off) await f();
  },
  // The window's words in the other language, and back: nothing is left in the first one, and
  // ТЯГА is told (the tray and its notices follow).
  async language({ pg, answer, paste, go, idle, expect }) {
    const told = [], a = await answer('/api/lang', b => { told.push(b.text); return { ok: true }; });
    await paste(L('la', 'TINY')); await go(); await idle(); await paste(L('lb'));
    const words = () => pg.evaluate(() => { const own = [...document.querySelectorAll('.name,.nums,.pvt,.pvm,h1')]; return [...document.querySelectorAll('button,p,h2,span')].filter(e => e.offsetParent && !e.children.length && !own.some(o => o.contains(e))).map(e => e.textContent.trim()).filter(Boolean).join(' '); });
    await pg.click('#lang'); await sleep(500);
    const en = await words();
    expect(!/[а-яё]/i.test(en.replace(/ТЯГА/g, '')), `in English: ${en}`);
    await pg.click('#lang'); await sleep(500);
    expect(!/[a-z]{4}/i.test((await words()).replace(/YouTube/g, '')), `and in Russian again: ${await words()}`);
    expect(told.join() === 'en,ru', `ТЯГА knows the language (${told.join()})`);
    await a();
  },

  // ---- the tray ----

  // The tray icon's menu (its own little page): what it shows is live and its line never goes
  // back; Stop stops everything and stays where it was as Resume, which goes on. Quit asks first,
  // and a double-click on it doesn't answer the question.
  async tray({ pg, paste, go, tray, until, stopAll, expect }) {
    await paste([L('a1', 'LONG'), L('b1', 'LONG'), L('c1', 'TINY')].join('\n')); await go();
    await until('they download', () => state.jobs.filter(j => j.status === 'running' && j.progress > 1).length === 2, null, 40000);
    const m = await tray(), said = () => m.$eval('.menu', e => e.innerText.replace(/\s+/g, ' '));
    await sleep(1200);
    expect(/Скачиваю|Song/.test(await said()) && await m.isVisible('#stop'), `what's going on, and Stop: ${await said()}`);
    const ws = []; for (let i = 0; i < 12; i++) { ws.push(parseFloat(await m.$eval('#np', e => e.textContent)) || 0); await sleep(250); }
    expect(ws.every((w, i) => !i || w >= ws[i - 1]), 'the percent only grows, live: ' + ws.join(' '));
    const y = () => m.$eval('#stop', e => Math.round(e.getBoundingClientRect().top)), y0 = await y();
    await m.click('#stop'); await until('everything stops', () => state.jobs.every(j => j.stopped));
    await sleep(900);
    expect(/Докачать/.test(await m.$eval('#stop', e => e.textContent)) && await y() === y0, `the same button goes on: ${await m.$eval('#stop', e => e.textContent.trim())}`);
    await m.click('#stop'); await until('they go on', () => state.jobs.some(j => j.status === 'running'));
    const quit = []; await m.route('**/api/tray', r => { if (r.request().postDataJSON().text !== 'quit') return r.fallback(); quit.push(1); r.fulfill({ json: { ok: true } }); });
    await m.dblclick('#quit'); await sleep(300);
    expect(!quit.length && await m.isVisible('#ask'), 'a double-click on Quit only asks');
    await sleep(500); await m.click('#quit2'); await sleep(300);
    expect(quit.length === 1, 'and the answer quits');
    await m.close(); await stopAll();
  },
  // The tray menu says only what it knows: a question that failed changes nothing it shows, a
  // download that failed isn't "everything is downloaded", and the time left is the window's.
  async traysays({ tray, expect }) {
    const m = await tray(), said = () => m.$eval('#now', e => e.innerText.replace(/\s+/g, ' ')), a = { busy: 1, running: 1, ready: true, setup: {}, title: 'Song', progress: 40, count: 1, size: '4 MB of 10 MB', speed: '1 MB/s', eta: '03:20', all: 40, n: 1, of: 1, stopped: 0, failed: 0, std: true, canPick: true };
    let bad = false, asked = 0;
    await m.route('**/api/tray', r => { asked++; if (bad) r.fulfill({ status: 500, body: 'no' }); else r.fulfill({ json: a }); });
    const again = () => m.evaluate(() => { away('x'); shownAt = 0; fresh(); });
    await again(); await sleep(900);
    expect(/ещё 3:20/.test(await said()), 'the time left as in the window: ' + await said());
    bad = true; const n = asked; await sleep(1700);
    expect(/Song/.test(await said()) && asked >= n + 2, `no answer: it says what it said and asks again (${await said()}, ${asked - n} times)`);
    bad = false; Object.assign(a, { busy: 0, running: 0, title: '', failed: 1, all: 0 }); await sleep(900);
    expect(/Не скачалось: 1/.test(await said()) && !/%/.test(await said()), 'it failed: ' + await said());
    Object.assign(a, { failed: 0, ready: false, setup: { busy: true, pct: -1, unpack: 0, got: 0, size: 0 } }); await sleep(900);
    expect(/Готовлю снасти/.test(await said()) && !/%/.test(await said()), 'the first start, how much there is to fetch not known yet: ' + await said());
    Object.assign(a, { ready: true, setup: {} }); await sleep(900);
    expect(/Всё скачалось/.test(await said()) && /100%/.test(await said()), 'it is there: ' + await said());
    bad = true; await again(); await sleep(500);
    expect(await m.evaluate(() => !document.documentElement.classList.contains('off') && getComputedStyle($('menu')).opacity > 0), 'opened with no answer: the menu shows all the same');
    await m.click('#quit'); await sleep(200);
    expect(await m.isVisible('#ask'), 'and Quit asks, not knowing whether something downloads');
    await m.close();
  },
  // The tray menu opened again later: its first visible frame says what's going on now, not
  // what was going on when it was last open.
  async trayagain({ paste, go, idle, tray, expect }) {
    await paste(L('ta', 'TINY')); await go();
    const m = await tray(), said = () => m.$eval('.menu', e => e.innerText.replace(/\s+/g, ' '));
    await sleep(2500);
    const was = await said();
    await m.evaluate(() => away('hide')); // closed while it downloads
    await idle(); await sleep(500);
    // ТЯГА's answer comes a few frames after the menu shows (on Windows, more while it finishes
    // files); the stand answers at once, so it's held back here (the menu waits up to 250 ms).
    await m.route('**/api/tray', async r => { await sleep(150); r.continue(); });
    const first = await m.evaluate(() => new Promise(done => {
      window.dispatchEvent(new Event('focus')); // opened again
      (function look() {
        const e = document.querySelector('.menu');
        if (+getComputedStyle(e).opacity > 0.05) return done(e.innerText.replace(/\s+/g, ' '));
        requestAnimationFrame(look);
      })();
    }));
    expect(/Song/.test(was), 'it was downloading when closed: ' + was);
    expect(!/Song/.test(first), 'opened again, its first frame says what is going on now: ' + first);
    await m.close();
  },
};

(async () => {
  const names = only ? only.split(',') : Object.keys(S), unknown = names.filter(n => !S[n]);
  if (unknown.length) { console.error('no such scenario: ' + unknown.join(', ')); process.exit(2); }
  const b = await chromium.launch({ executablePath: process.env.CHROME || undefined }), queue = names.slice();
  await Promise.all(addresses.split(',').map(async (address, i, all) => {
    const ctx = await b.newContext({ viewport: { width: 653, height: 900 }, colorScheme: 'dark' });
    await ctx.addInitScript(() => { try { localStorage.setItem('tyaga-lang', 'ru'); } catch (e) {} });
    let lines = [];
    const log = all.length > 1 ? s => lines.push(s) : console.log; // several at a time: each scenario's lines together
    const pg = await ctx.newPage(), url = address + (address.includes('?') ? '' : '?'), t = hands(pg, url, log);
    pg.on('pageerror', e => t.expect(false, 'page error: ' + e.message));
    await pg.goto(url + '&w=1');
    await pg.waitForFunction(() => typeof window.LANG !== 'undefined');
    await sleep(800);
    await t.clean();
    for (let name; (name = queue.shift());) {
      t.name = name; log(name);
      const t0 = Date.now();
      try { await S[name](t); } catch (e) { t.expect(false, 'ran without crashing: ' + e.message.split('\n')[0]); }
      // Whatever happened, no scraps of code on the page.
      try { const scraps = await pg.evaluate(() => (document.body.innerText.match(/.{0,30}(undefined|NaN|\[object|null).{0,30}/) || [''])[0]); if (scraps) t.expect(false, 'on the page: ' + scraps); } catch (e) {}
      try { await pg.unrouteAll({ behavior: 'ignoreErrors' }); await t.clean(); } catch (e) { t.expect(false, 'tidied up after it: ' + e.message.split('\n')[0]); }
      log(`  (${((Date.now() - t0) / 1000).toFixed(0)} s)`);
      if (all.length > 1) { console.log(lines.join('\n')); lines = []; }
    }
  }));
  await b.close();
  if (fails.length) {
    console.error(`\n${fails.length} failed:\n- ` + fails.join('\n- '));
    // On GitHub: an annotation, readable on the pull request without the log (as ci.js does).
    if (process.env.GITHUB_ACTIONS) console.log('::error title=Scenarios::' + fails.join('\n').replace(/%/g, '%25').replace(/\r/g, '').replace(/\n/g, '%0A'));
    process.exit(1);
  }
  console.log('\nAll scenarios behave.');
})();
