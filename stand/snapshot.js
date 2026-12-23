// Pixel snapshots of every state of the page, to compare before and after a change that must not
// change how anything looks (a clean-up, a refactor): every pixel that differs is reported.
//   node stand/snapshot.js <stand address> <dir>                    → saves the PNGs
//   node stand/snapshot.js <stand address> <dir> --compare <before>  → saves, then compares
// The page is given a fixed state (the list, the looks at links, the pictures) instead of real
// downloads, and motion is reduced, so the same code draws the same picture every time.
const { chromium } = require('playwright');
const fs = require('fs'), path = require('path');
const [url, dir, flag, before] = process.argv.slice(2);
if (!url || !dir) { console.error('usage: node stand/snapshot.js <stand address> <dir> [--compare <dir>]'); process.exit(2); }
fs.mkdirSync(dir, { recursive: true });
const sleep = ms => new Promise(r => setTimeout(r, ms));

// Pictures: a 16:9 "thumbnail" and a square "cover", drawn as SVG (no image files needed).
const thumb = c => `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180"><defs><linearGradient id="g" x2="1" y2="1"><stop offset="0" stop-color="${c}"/><stop offset="1" stop-color="#222"/></linearGradient></defs><rect width="320" height="180" fill="url(#g)"/><circle cx="160" cy="90" r="40" fill="#fff" fill-opacity=".35"/></svg>`;
const cover = `<svg xmlns="http://www.w3.org/2000/svg" width="300" height="300"><rect width="300" height="300" fill="#2d6a4f"/><rect x="75" y="75" width="150" height="150" fill="#f1c0e8"/></svg>`;
const pic = id => `https://i.ytimg.com/vi/${id}/mqdefault.jpg`;

const job = o => Object.assign({ id: 1, url: 'https://youtu.be/aaaaaaaaaaa', mode: 'audio', format: 'mp3', quality: 0, playlist: false, split: false, merge: false, sponsors: false, from: '', to: '', lang: 'en',
  list: false, listTitle: '', note: '', status: 'done', title: 'Song', channel: 'Pilotredsky', thumb: '', log: [], progress: 100, speed: '', size: '', bytes: 0, cover: 0, wait: 0, pos: 0, of: 0, eta: '', left: 0, again: 0, error: '', errorRaw: '', files: [], already: false, stopped: false, gone: false, tags: null }, o);
const DONE = job({ id: 1, title: 'Rotten Apple Juice', files: ['Pilotredsky - Rotten Apple Juice.mp3'], cover: 1, bytes: 6081741, tags: { artist: 'Pilotredsky', title: 'Rotten Apple Juice' } });
const VIDEO = job({ id: 2, url: 'https://youtu.be/bbbbbbbbbbb', mode: 'video', quality: 1080, title: 'Nice Little Penguin (Official Video)', channel: 'Lazy Lizard', files: ['Nice Little Penguin.mp4'], bytes: 88081741, tags: { artist: 'Lazy Lizard', title: 'Nice Little Penguin (Official Video)' }, thumb: pic('bbbbbbbbbbb') });
const RUNNING = job({ id: 3, url: 'https://youtu.be/ccccccccccc', status: 'running', title: 'Digital Love', channel: 'Daft Punk', progress: 42, speed: '3.1 MB/s', size: '8 MB of 19 MB', eta: '0:04', thumb: pic('ccccccccccc'), log: ['Downloading the sound'] });
const QUEUED = job({ id: 4, url: 'https://youtu.be/ddddddddddd', status: 'queued', title: 'Song in the queue', progress: 0, thumb: pic('ddddddddddd') });
const LIST = [DONE, VIDEO, RUNNING, QUEUED,
  job({ id: 5, url: 'https://youtu.be/eeeeeeeeeee', status: 'running', title: 'A song that waits', progress: 0, log: ['Asking YouTube about the video'], thumb: pic('eeeeeeeeeee') })];
const ENDS = [
  job({ id: 6, url: 'https://youtu.be/FAILfail001', status: 'error', title: '', channel: '', progress: 0, error: 'YouTube refused several times. Try again later.', errorRaw: 'ERROR: HTTP Error 403' }),
  job({ id: 7, url: 'https://youtu.be/FAILfail002', status: 'error', title: 'Only for grown-ups', channel: 'Some Channel', progress: 0, error: 'YouTube asks you to sign in.', errorRaw: 'ERROR: sign in', thumb: pic('fffffffffff') }),
  job({ id: 8, url: 'https://youtu.be/ggggggggggg', status: 'cancelled', stopped: true, title: 'Not finished song', progress: 42, thumb: pic('ggggggggggg') }),
  job({ id: 9, title: 'A song moved to a phone', files: ['x.mp3'], gone: true, bytes: 6081741, thumb: pic('hhhhhhhhhhh') }),
  job({ id: 10, url: 'https://www.youtube.com/playlist?list=PLs', list: true, listTitle: 'Night Drive', title: 'Night Drive', files: ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j'], cover: 1, bytes: 71303168, error: '2 tracks were skipped. This video is private.' }),
];
const PLAYLIST = job({ id: 11, url: 'https://www.youtube.com/playlist?list=PLsnap', list: true, listTitle: 'Discovery', status: 'running', title: '[2/12] Digital Love', channel: 'Daft Punk', progress: 12, pos: 2, of: 12, speed: '2.0 MB/s', size: '3 MB of 6 MB', eta: '0:02', left: 95, log: ['Downloading the sound'], thumb: pic('ccccccccccc') });
const MERGING = job({ id: 12, url: 'https://www.youtube.com/playlist?list=PLglue', list: true, merge: true, listTitle: 'Discovery', status: 'running', title: 'Discovery', progress: 100, pos: 12, of: 12, log: ['Gluing into one file'], thumb: pic('ccccccccccc') });

const facts = (id, o) => Object.assign({ kind: 'video', id, title: 'A video called ' + id, channel: 'Some Channel', duration: 245, thumb: '', chapters: 0, parts: [], music: false, heights: [2160, 1440, 1080, 720, 480, 360], sizes: { mp3: 6e6, m4a: 4e6, v0: 9e8, v2160: 9e8, v1440: 5e8, v1080: 2.4e8, v720: 1.2e8, v480: 6e7, v360: 3e7 }, listTitle: '', listCount: 0, ads: 0, adsSec: 0 }, o);
const watch = id => 'https://youtu.be/' + id, FACTS = {
  vvvvvvvvvvv: facts('vvvvvvvvvvv', { title: 'How to catch a fish with your bare hands: the complete guide for beginners', channel: 'Fishing Channel', duration: 1834, ads: 2, adsSec: 80 }),
  albumalbum1: facts('albumalbum1', { title: 'Pink Floyd - The Dark Side of the Moon (Full Album)', channel: 'Pink Floyd', duration: 2580, chapters: 3, music: true, parts: [{ title: 'Speak to Me', start: 0, end: 67 }, { title: 'Breathe', start: 67, end: 236 }, { title: 'On the Run', start: 236, end: 2580 }] }),
  liveliveliv: facts('liveliveliv', { title: 'Lofi radio', live: true, duration: 0, stop: "It's live now: it can be downloaded when it ends." }),
  privatepriv: facts('privatepriv', { title: 'Only for grown-ups', duration: 0, stop: 'YouTube asks you to sign in.' }),
  PLnight: { kind: 'list', id: '', listTitle: 'Night Drive: songs for an empty motorway', listCount: 12, entries: Array.from({ length: 12 }, (_, i) => ({ id: 'PLfirst' + String(i).padStart(4, '0'), title: 'Song number ' + (i + 1), dur: 180 + i * 17, gone: i === 7 })) },
  'list=PLin': facts('hhhhhhhhhhh', { kind: 'inlist', title: 'Nightcall', channel: 'Kavinsky', duration: 258, music: true, listTitle: 'Night Drive', listCount: 12 }),
};
const HITS = Array.from({ length: 9 }, (_, i) => ({ id: 'found' + String(i).padStart(6, '0'), title: 'Digital Love, version ' + (i + 1), channel: 'Daft Punk', dur: 298 + i * 7, views: 187000000 / (i * 40 + 1) | 0 }));
const TEN = Array.from({ length: 10 }, (_, i) => watch('many' + String(i).padStart(7, '0'))).join('\n');

const FIRST = { ready: false, setup: { busy: true, pct: 34, first: true, retry: false, got: 38e6, size: 117e6, unpack: 0 } };
const TRAY = { busy: 0, running: 0, ready: true, setup: { busy: false, pct: 0 }, problem: '', title: '', item: '', progress: 0, pos: 0, count: 0, size: '', speed: '', eta: '', wait: 0, step: '', left: 0, all: 0, n: 0, of: 0, stopped: 0, folder: '', std: true, canPick: true, update: '' };
const ONE = { busy: 1, running: 1, title: 'Adele - Hello (Official Music Video)', progress: 34, size: '12 MB of 35 MB', speed: '2.4 MB/s', eta: '0:08', all: 34, n: 1, of: 1 };

// A page with this list and this state of the program.
async function page(browser, look, jobs = [], more = {}) {
  const ctx = await browser.newContext({ viewport: { width: look.w, height: 800 }, colorScheme: look.theme, reducedMotion: 'reduce', deviceScaleFactor: 1 });
  await ctx.addInitScript(([l, t]) => { try { localStorage.setItem('tyaga-lang', l); localStorage.setItem('tyaga-theme', t); } catch (e) {} }, [look.lang, look.theme]);
  // The text cursor blinks and a hint comes a moment after the mouse: hidden, or the same state
  // would differ now and then.
  await ctx.addInitScript(() => addEventListener('DOMContentLoaded', () => { const st = document.createElement('style'); st.textContent = '*{caret-color:transparent!important}#tip{display:none}'; document.head.append(st); }));
  const now = { jobs, more, hits: HITS };
  const json = (r, o) => r.fulfill({ contentType: 'application/json', body: JSON.stringify(o) });
  await ctx.route('**/api/**', r => { // whatever else the page asks for changes nothing here
    const what = new URL(r.request().url()).pathname.slice(5), text = (r.request().postDataJSON() || {}).text || '';
    if (what === 'state') return json(r, Object.assign({ version: 'v2.8.0', ready: true, setup: { busy: false, pct: 0 }, problem: '', update: '', out: 'C:\\Users\\me\\Music', outName: 'me › Music', picked: false, canPick: true, musicName: 'me › Music', videoName: 'me › Videos', jobs: now.jobs, login: { can: true, in: false, open: false }, hidden: false, given: 0 }, now.more));
    if (what === 'inspect') { const k = Object.keys(FACTS).find(k => text.includes(k)); return json(r, k ? FACTS[k] : facts(text.slice(-11), { title: 'Song number ' + (+text.slice(-7) + 1), duration: 180 + +text.slice(-7) })); }
    if (what === 'search') return json(r, { hits: now.hits });
    if (what === 'cover') return r.fulfill({ contentType: 'image/svg+xml', body: cover });
    return json(r, {});
  });
  await ctx.route('https://i.ytimg.com/**', r => r.fulfill({ contentType: 'image/svg+xml', body: thumb(/b{11}/.test(r.request().url()) ? '#3a86ff' : /c{11}/.test(r.request().url()) ? '#ff006e' : '#8338ec') }));
  const pg = await ctx.newPage(), tag = `${look.theme}-${look.lang}-${look.w}`;
  pg.on('pageerror', e => { errors++; console.log('PAGE ERROR', tag, e.message); });
  await pg.goto(url + (url.includes('?') ? '&' : '?') + 'w=1');
  await pg.waitForFunction(() => typeof window.LANG !== 'undefined' && booted && document.fonts.status === 'loaded');
  return {
    pg, now, close: () => ctx.close(),
    async set(o) { Object.assign(now, o); await pg.evaluate(() => refresh()); await sleep(200); },
    async paste(text) { // these links alone, looked at (not on the first start: there's nothing to look with yet)
      await pg.evaluate(t => { setCards([]); took(t, false); }, text);
      await pg.waitForFunction(() => cards.length && (!state.ready || cards.every(c => { const f = facts[c.link]; return f && !f.looking; })), null, { timeout: 15000 });
      await pg.mouse.move(1, 1); // no hover on anything
    },
    async shot(name) {
      await still(pg);
      const h = await pg.evaluate(() => Math.ceil(Math.max($('win').getBoundingClientRect().bottom, ...[...document.querySelectorAll('.fly:not([hidden])')].map(f => f.getBoundingClientRect().bottom)) + 16));
      await pg.screenshot({ path: path.join(dir, `${tag}-${name}.png`), clip: { x: 0, y: 0, width: look.w, height: Math.min(800, h) } });
    },
    async press(sel, name) { await pg.click(sel); await pg.mouse.move(1, 1); await this.shot(name); await pg.keyboard.press('Escape'); await sleep(150); },
  };
}
// Settled: every picture loaded, nothing mid-animation.
async function still(pg) {
  await sleep(350);
  await pg.waitForFunction(() => [...document.images].every(i => i.complete), null, { timeout: 5000 }).catch(() => {});
  await pg.evaluate(() => document.getAnimations().forEach(a => { try { if (a.effect && a.effect.getTiming().iterations !== Infinity) a.finish(); } catch (e) {} }));
  await sleep(100);
}

let errors = 0;
(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME || undefined });
  const looks = [];
  for (const theme of ['dark', 'light']) for (const lang of ['en', 'ru']) for (const w of [653, 440]) looks.push({ theme, lang, w });
  // Four looks at a time.
  const shoot = async look => {
    // 1. Before anything is downloaded: the empty window, the first start, links as cards, search.
    let s = await page(browser, look);
    await s.shot('01-empty');
    await s.pg.evaluate(() => say(T('This is a YouTube page, not a video: open a video and copy its link.')));
    await s.shot('02-message');
    await s.pg.evaluate(() => say(''));
    await s.pg.fill('#links', 'digital love');
    await s.shot('03-words');
    await s.pg.keyboard.press('Enter'); await s.pg.waitForSelector('.hit:not(.ghost)');
    await s.shot('04-found');
    await s.pg.keyboard.press('Escape');
    s.now.hits = [];
    await s.pg.fill('#links', 'nothing like it'); await s.pg.keyboard.press('Enter'); await s.pg.waitForSelector('.nohit');
    await s.shot('05-found-nothing');
    await s.pg.keyboard.press('Escape'); await s.pg.fill('#links', '');
    await s.set({ more: FIRST });
    await s.shot('06-first-start');
    await s.set({ more: { ready: false, setup: Object.assign({}, FIRST.setup, { pct: 100, unpack: 40 }) } });
    await s.shot('07-unpacking');
    await s.paste(watch('vvvvvvvvvvv'));
    await s.shot('08-first-start-card');
    await s.pg.evaluate(() => setCards([]));
    await s.set({ more: { ready: false, setup: { busy: false, pct: 0, first: true, retry: true }, problem: 'Check your internet connection.' } });
    await s.shot('09-first-start-failed');
    await s.set({ more: { update: 'v2.9.0' } });
    await s.paste(watch('vvvvvvvvvvv'));
    await s.shot('10-card');
    await s.press('#fmtB', '11-format');
    await s.press('#dest', '12-folder');
    await s.pg.click('#mode [data-v="video"]');
    await s.press('#qualB', '13-quality');
    await s.pg.click('#mode [data-v="audio"]');
    await s.paste(watch('albumalbum1'));
    await s.pg.click('[data-k=cut]'); await s.pg.mouse.move(1, 1);
    await s.shot('14-fragment');
    await s.pg.click('.chap:nth-child(2)'); await s.pg.mouse.move(1, 1);
    await s.shot('15-fragment-picked');
    await s.paste('https://www.youtube.com/playlist?list=PLnight');
    await s.pg.click('[data-k=trk]'); await s.pg.click('.trk:nth-child(3)'); await s.pg.mouse.move(1, 1);
    await s.shot('16-playlist');
    await s.paste([watch('hhhhhhhhhhh') + '?list=PLin', watch('liveliveliv'), watch('privatepriv')].join('\n'));
    await s.shot('17-inlist-live-private');
    await s.paste(TEN);
    await s.shot('18-ten-links');
    await s.close();
    // 2. The list: every kind of row, one being renamed, a menu, a playlist, folded, the way back.
    s = await page(browser, look, LIST);
    await s.shot('20-list');
    s.pg.evaluate(() => { const r = rows[1]; editRow(r); }); await s.pg.waitForSelector('.job.editing');
    await s.shot('21-rename');
    await s.pg.keyboard.press('Escape');
    await s.press('.job[data-id="1"] .acts [aria-haspopup]', '22-row-menu');
    await s.set({ jobs: ENDS });
    await s.shot('23-ends');
    await s.set({ jobs: [PLAYLIST, MERGING, DONE] });
    await s.shot('24-playlists');
    await s.set({ jobs: [DONE, VIDEO, RUNNING] });
    await s.pg.evaluate(() => note(LANG === 'ru' ? 'Убрано: 3. Файлы на месте.' : 'Cleared 3. The files stay.', () => {}));
    await s.shot('25-way-back');
    await s.pg.click('#lchev'); await s.pg.mouse.move(1, 1);
    await s.shot('26-folded');
    await s.pg.click('#lchev');
    await s.set({ jobs: [] });
    await s.shot('27-way-back-empty');
    // 3. Under the mouse: every kind of button (the styles' :hover rules), in the wide look.
    if (look.w === 653) {
      await s.set({ jobs: LIST.concat(ENDS[2]) });
      await s.paste(watch('vvvvvvvvvvv'));
      for (const [n, sel] of [['seg', '#mode [data-v="video"]'], ['dd', '#fmtB'], ['dest', '#dest'], ['go', '#go'], ['paste', '#fieldB'], ['theme', '#theme'], ['lang', '#lang'], ['pin', '#pin'], ['close', '#wClose'], ['min', '#wMin'], ['chip', '[data-k=cut]'], ['card-off', '.pvx'],
        ['chev', '#lchev'], ['copyall', '#copyall'], ['clear', '#clear'], ['all', '#allB'], ['pen', '.job.done .pen'], ['show', '.job.done .acts .fill'], ['dots', '.job.done .acts [aria-haspopup]'], ['stop', '.job.running .stop'], ['resume', '.job.stopped .acts .pill']]) {
        const e = await s.pg.$(sel);
        if (!e || !(await e.isVisible())) { console.log(`(no ${n} to hover: ${sel})`); continue; }
        await e.scrollIntoViewIfNeeded();
        const b = await e.boundingBox();
        await s.pg.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await still(s.pg);
        await s.pg.screenshot({ path: path.join(dir, `${look.theme}-${look.lang}-${look.w}-h-${n}.png`), clip: { x: Math.max(0, b.x - 5), y: Math.max(0, b.y - 5), width: Math.min(b.width + 10, look.w - Math.max(0, b.x - 5)), height: b.height + 10 } });
      }
    }
    await s.close();
    // 4. The tray's menu. Its window (menuWidth, menuHeight in window_windows.go) asks for what's
    // going on every 0.7 s while it's open: the answer is the state being shown.
    if (look.w === 653) {
      const ctx = await browser.newContext({ viewport: { width: 296, height: 320 }, colorScheme: look.theme, reducedMotion: 'reduce' });
      await ctx.addInitScript(([l, t]) => { try { localStorage.setItem('tyaga-lang', l); localStorage.setItem('tyaga-theme', t); } catch (e) {} }, [look.lang, look.theme]);
      let tray = {};
      await ctx.route('**/api/tray', r => r.fulfill({ contentType: 'application/json', body: JSON.stringify(Object.assign({}, TRAY, tray)) }));
      const m = await ctx.newPage();
      m.on('pageerror', e => { errors++; console.log('PAGE ERROR in the tray menu', e.message); });
      for (const [d, n] of [[{}, 'idle'], [ONE, 'one'], [Object.assign({}, ONE, { busy: 3, of: 4, n: 2, all: 31, update: 'v2.9.0' }), 'several'],
        [Object.assign({}, ONE, { title: 'Night Drive', item: 'Nightcall', pos: 2, count: 12, left: 95 }), 'playlist'], [{ stopped: 2 }, 'stopped'], [FIRST, 'first-start']]) {
        tray = d;
        await m.goto(url.replace('/?', '/menu?')); await sleep(500);
        await m.screenshot({ path: path.join(dir, `${look.theme}-${look.lang}-tray-${n}.png`), omitBackground: true });
      }
      tray = ONE;
      await m.goto(url.replace('/?', '/menu?')); await sleep(500);
      await m.click('#quit'); await m.mouse.move(1, 1); await sleep(300);
      await m.screenshot({ path: path.join(dir, `${look.theme}-${look.lang}-tray-quit.png`), omitBackground: true });
      await ctx.close();
    }
    process.stdout.write('.');
  };
  await Promise.all([1, 2, 3, 4].map(async () => { for (let look; (look = looks.shift());) await shoot(look); }));
  console.log(`\n${fs.readdirSync(dir).filter(f => f.endsWith('.png') && !f.endsWith('.diff.png')).length} snapshots in ${dir}${errors ? `, ${errors} page error(s)` : ''}`);

  if (flag === '--compare' && before) {
    // Pixel by pixel, in the browser (no image library needed); a diff image for each that differs.
    // The browser rounds the edges of letters a little differently now and then: a pixel counts
    // from a difference of 30 (of 765), and a picture from ten of them.
    const cmp = await (await browser.newContext()).newPage();
    let differ = 0;
    for (const f of fs.readdirSync(before).filter(f => f.endsWith('.png') && !f.endsWith('.diff.png'))) {
      const a = path.join(before, f), b = path.join(dir, f);
      if (!fs.existsSync(b)) { console.log(`MISSING ${f}`); differ++; continue; }
      if (fs.readFileSync(a).equals(fs.readFileSync(b))) continue;
      const r = await cmp.evaluate(async ([x, y]) => {
        const load = src => new Promise(ok => { const i = new Image(); i.onload = () => ok(i); i.src = src; });
        const [i1, i2] = await Promise.all([load(x), load(y)]);
        const w = Math.max(i1.width, i2.width), h = Math.max(i1.height, i2.height);
        const get = i => { const c = document.createElement('canvas'); c.width = w; c.height = h; const g = c.getContext('2d'); g.drawImage(i, 0, 0); return g.getImageData(0, 0, w, h); };
        const d1 = get(i1), d2 = get(i2), out = document.createElement('canvas'); out.width = w; out.height = h;
        const go = out.getContext('2d'), od = go.createImageData(w, h);
        let n = 0, box = [w, h, 0, 0];
        for (let p = 0; p < d1.data.length; p += 4) {
          const diff = Math.abs(d1.data[p] - d2.data[p]) + Math.abs(d1.data[p + 1] - d2.data[p + 1]) + Math.abs(d1.data[p + 2] - d2.data[p + 2]) + Math.abs(d1.data[p + 3] - d2.data[p + 3]);
          const q = p / 4, px = q % w, py = (q - px) / w;
          if (diff > 30) { n++; od.data[p] = 255; od.data[p + 3] = 255; box = [Math.min(box[0], px), Math.min(box[1], py), Math.max(box[2], px), Math.max(box[3], py)]; }
          else { od.data[p] = od.data[p + 1] = od.data[p + 2] = d1.data[p] / 4; od.data[p + 3] = 255; }
        }
        go.putImageData(od, 0, 0);
        return { n, size: i1.width + 'x' + i1.height + (i1.width !== i2.width || i1.height !== i2.height ? ' → ' + i2.width + 'x' + i2.height : ''), box, png: out.toDataURL('image/png') };
      }, ['data:image/png;base64,' + fs.readFileSync(a).toString('base64'), 'data:image/png;base64,' + fs.readFileSync(b).toString('base64')]);
      if (r.n < 10 && !/→/.test(r.size)) continue;
      differ++;
      fs.writeFileSync(path.join(dir, f.replace('.png', '.diff.png')), Buffer.from(r.png.split(',')[1], 'base64'));
      console.log(`DIFFERS ${f}: ${r.n} px (${r.size}) in x ${r.box[0]}–${r.box[2]}, y ${r.box[1]}–${r.box[3]}`);
    }
    console.log(differ ? `\n${differ} snapshot(s) differ` : '\nIdentical, every pixel.');
    await browser.close();
    process.exit(differ ? 1 : 0);
  }
  await browser.close();
  if (errors) process.exit(1);
})();
