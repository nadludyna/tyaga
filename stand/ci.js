// The stand's layout checks, run by CI in a browser without a window: the same checks as by hand
// before every build (docs/ui-principles.md), so a pull request can't break what worked.
//   stand/run.sh                       → prints the page address
//   node stand/ci.js <address>         → needs Playwright (npm i playwright; npx playwright install chromium)
// Every state: the empty window, a link pasted and looked at, its fragment open, a playlist's videos,
// several links, search results, a new version ready, the first start, downloads (a playlist, a
// failure, a video) running and done, a finished one being renamed; dark and light, English and
// Russian, ТЯГА's width and a narrow one. And the seams: at Windows' 125, 150 and 175 % nothing
// of the desktop shows between the parts of the surface.
// Any page error or any problem a check reports fails the run.
const path = require('path');
const { chromium } = require('playwright');

const url = process.argv[2];
if (!url) { console.error('usage: node stand/ci.js <stand address>'); process.exit(2); }
const page = url + (url.includes('?') ? '&' : '?') + 'w=1'; // the page as ТЯГА's window shows it
const CHECK = path.join(__dirname, 'check.js');
// The page gets about 643 px of ТЯГА's 653 on Windows (the browser's window on Linux, os=linux: 625,
// the surface fills it); 440 is the narrow window the checks also cover.
const WIDTHS = [/[?&]os=linux/.test(url) ? 625 : 643, 440], THEMES = ['dark', 'light'], LANGS = ['en', 'ru'];
const LINKS = ['https://www.youtube.com/playlist?list=PLci', 'https://www.youtube.com/watch?v=FAILci00001', 'https://www.youtube.com/watch?v=TINYci00001'];

// Rows for the states played through /api/state alone: long words in every place.
const row = (id, o) => Object.assign({ id, url: 'https://youtu.be/ROWci0000' + id, title: 'A song whose name is much longer than the row has room for, live at the old theatre', channel: 'A channel with quite a long name', mode: 'audio', format: 'mp3', status: 'done', files: ['a.mp3'], bytes: 9e6, log: [], tags: { title: 'A song', artist: 'An artist' } }, o);
const ROWS = [row(1), row(2, { status: 'error', files: [], error: 'This video is private.' }), row(3, { status: 'cancelled', stopped: true, files: [], progress: 40, from: '1:02:03', to: '1:10:20' }), row(4, { mode: 'video', quality: 1080, format: 'mp4', bytes: 12.4e9, from: '1:02:03', to: '1:10:20' })];

const problems = [];
const sleep = ms => new Promise(r => setTimeout(r, ms));

async function open(browser, o) {
  const ctx = await browser.newContext({ viewport: { width: o.width, height: 800 }, colorScheme: o.theme });
  // Set before the page's own script reads them: clicking the theme button plays a circle over
  // the page that the checks would measure.
  await ctx.addInitScript(([lang, theme]) => {
    try { localStorage.setItem('tyaga-lang', lang); localStorage.setItem('tyaga-theme', theme); } catch (e) {}
  }, [o.lang, o.theme]);
  // The stand's ТЯГА has no version (it never updates): the header gets one, `fake.update` plays a
  // new version downloaded (update.go), `fake.setup` the first start (tools.go).
  const fake = { version: 'v2.8.0' };
  await ctx.route('**/api/state*', async r => {
    try {
      const res = await r.fetch().catch(() => r.fetch()); // (a kept connection the program has just closed)
      await r.fulfill({ response: res, json: Object.assign(await res.json(), fake) });
    } catch (e) { await r.abort().catch(() => {}); } // the page was closed while it asked; unanswered, it would hold the next look
  });
  const pg = await ctx.newPage();
  const where = `${o.theme} ${o.lang} ${o.width}px`;
  pg.on('pageerror', e => problems.push(`${where}: page error: ${e.message}`));
  await pg.goto(page);
  await pg.waitForFunction(() => typeof window.LANG !== 'undefined' && document.fonts && document.fonts.status === 'loaded', null, { timeout: 30000 });
  // Linux draws fonts a little differently from Windows: measures by the letters get 1 px, not 0.5.
  if (process.platform === 'linux') await pg.evaluate(() => { window.TYAGA_TEXT_TOL = 1; });
  await pg.addScriptTag({ path: CHECK });
  return { ctx, pg, where, fake };
}

// The seams. Windows at 125 or 150 % puts the parts of the surface at fractions of a pixel: a gap
// between two of them shows the desktop as a hair-thin line. The page over magenta: none of it
// inside the surface (its round corners and the pictures aside).
async function seams(browser, scale, fill) {
  const ctx = await browser.newContext({ viewport: { width: WIDTHS[0], height: 800 }, colorScheme: 'dark', deviceScaleFactor: scale });
  const pg = await ctx.newPage(), where = `at ${scale * 100} %`;
  await pg.goto(page);
  await pg.waitForFunction(() => typeof window.LANG !== 'undefined');
  await pg.addStyleTag({ content: 'html{background:#f0f!important}' });
  for (const [state, text] of fill) {
    await pg.evaluate(() => { document.activeElement.blur(); });
    if (text) await paste(pg, text);
    await settle(pg);
    const shot = (await pg.screenshot()).toString('base64');
    const bad = await pg.evaluate(async ([b64, k]) => {
      const im = new Image(); im.src = 'data:image/png;base64,' + b64; await im.decode();
      const c = document.createElement('canvas'); c.width = im.width; c.height = im.height;
      const x = c.getContext('2d', { willReadFrequently: true }); x.drawImage(im, 0, 0);
      const r = document.getElementById('win').getBoundingClientRect(), d = x.getImageData(0, 0, c.width, c.height).data, rows = new Map();
      const skip = [...document.querySelectorAll('.pvp,.side,.hp')].map(e => e.getBoundingClientRect());
      for (let py = Math.ceil(r.top * k) + 1; py < Math.floor(r.bottom * k) - 1; py++) for (let px = Math.ceil(r.left * k) + 1; px < Math.floor(r.right * k) - 1; px++) {
        const X = px / k, Y = py / k, cx = Math.min(X - r.left, r.right - X), cy = Math.min(Y - r.top, r.bottom - Y);
        if (cx < 27 && cy < 27 || skip.some(s => X >= s.left - 1 && X <= s.right + 1 && Y >= s.top - 1 && Y <= s.bottom + 1)) continue;
        const i = (py * c.width + px) * 4;
        if (Math.min(d[i], d[i + 2]) - d[i + 1] > 24) rows.set(py, (rows.get(py) || 0) + 1);
      }
      return [...rows].filter(q => q[1] > 3).map(q => `y ${(q[0] / k).toFixed(1)}: ${q[1]} px`);
    }, [shot, scale]);
    if (bad.length) problems.push(`${where}, ${state}: the desktop shows through the surface (${bad.slice(0, 4).join('; ')})`);
    console.log(`${where}, ${state}: ${bad.length ? 'a seam' : 'no seams'}`);
  }
  await ctx.close();
}

// Waits until nothing in the list is opening, folding or animating, so the checks measure the
// settled page (they report false alarms mid-animation).
async function settle(pg) {
  await pg.waitForFunction(() => !document.querySelector('.job.grow,.job.bye,.glide,.held') &&
    !document.getAnimations().some(a => a.playState === 'running' && !(a.effect && a.effect.getTiming().iterations === Infinity)), null, { timeout: 15000 }).catch(() => {});
  await sleep(300);
}

// Every look (width, theme, language), four at a time.
async function each(look) {
  const todo = [];
  for (const width of WIDTHS) for (const theme of THEMES) for (const lang of LANGS) todo.push([width, theme, lang]);
  for (const lang of LANGS) todo.push([322, 'dark', lang]); // the window at the browser's 200 %
  await Promise.all([1, 2, 3, 4].map(async () => { for (let l; (l = todo.shift());) await look(...l); }));
}

async function checks(pg, where, state) {
  await settle(pg);
  const r = await pg.evaluate(async () => ({
    layout: tyagaCheck(), flyouts: tyagaFlyCheck(), mode: tyagaModeCheck(), lang: await tyagaLangCheck(),
  }));
  let n = 0;
  for (const [k, list] of Object.entries(r)) for (const p of list) { problems.push(`${where}, ${state}, ${k}: ${p}`); n++; }
  console.log(`${where}, ${state}: ${n ? n + ' problem(s)' : 'ok'}`);
}

// The cards of these links alone, looked up (yt-dlp -J).
async function paste(pg, text) {
  await pg.evaluate(t => { setCards([]); took(t, false); }, text);
  await pg.waitForFunction(() => cards.length && cards.every(c => { const f = facts[c.link]; return f && !f.looking; }), null, { timeout: 30000 });
  await sleep(400);
}

(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME || undefined }); // CHROME: a browser already installed, instead of Playwright's
  try {
    { // the rows a run before this one left in the stand's list
      const { ctx, pg } = await open(browser, { width: WIDTHS[0], theme: 'dark', lang: 'en' });
      await pg.evaluate(() => api('/api/clear', {}));
      await ctx.close();
    }
    // 1. Before anything is downloaded, in every look.
    await each(async (width, theme, lang) => {
      const { ctx, pg, where, fake } = await open(browser, { width, theme, lang });
      await checks(pg, where, 'empty');
      Object.assign(fake, { ready: false, setup: { busy: true, pct: 34, first: true, retry: false, got: 38e6, size: 117e6 } });
      await pg.waitForSelector('#first:not([hidden])', { timeout: 5000 });
      await checks(pg, where, 'the first start');
      fake.setup = { busy: true, pct: 100, unpack: 40, first: true, retry: false, got: 117e6, size: 117e6 };
      await pg.waitForFunction(() => /^(Unpacking|Распаковываю)/.test($('firstH').textContent), null, { timeout: 5000 });
      await checks(pg, where, 'the first start, unpacking');
      Object.assign(fake, { setup: { busy: false, pct: 0, first: true, retry: true }, problem: 'Check your internet connection.' });
      await pg.waitForSelector('#first.bad', { timeout: 5000 });
      await checks(pg, where, 'the first start without internet');
      fake.problem = "GitHub doesn't answer from this network, and ТЯГА's tools are there. Try another network or a VPN."; // the longest
      await pg.waitForFunction(() => /GitHub/.test($('firstP').textContent), null, { timeout: 5000 });
      await checks(pg, where, 'the first start with GitHub closed');
      delete fake.setup; delete fake.problem; delete fake.ready;
      await pg.waitForSelector('#first', { state: 'hidden', timeout: 5000 });
      await paste(pg, LINKS[2]);
      await checks(pg, where, 'a link pasted');
      await pg.click('[data-k=cut]');
      await checks(pg, where, 'its fragment open');
      // A long playlist, its list of videos open (it scrolls).
      await paste(pg, 'https://www.youtube.com/playlist?list=PLMANYci');
      await pg.click('[data-k=trk]');
      await checks(pg, where, 'a long playlist, its videos open');
      await paste(pg, [LINKS[2], 'https://youtu.be/CHAPci00001', 'https://www.youtube.com/watch?v=SPONci00001&list=PLci'].join('\n'));
      await checks(pg, where, 'three links: a song, an album, a video of a playlist');
      await pg.fill('#links', 'daft punk'); await pg.keyboard.press('Enter');
      await pg.waitForSelector('.hit:not(.ghost)', { timeout: 20000 });
      await pg.click('.hit .add'); await pg.waitForSelector('.hit .add.on');
      await checks(pg, where, 'found by words, one chosen');
      await pg.fill('#links', 'FAIL'); await pg.keyboard.press('Enter');
      await pg.waitForSelector('.nohit .pill', { timeout: 20000 });
      await checks(pg, where, 'a search that failed');
      await pg.keyboard.press('Escape');
      // The first start has failed and something is waiting for it: the reason and Try again stay.
      const stuck = { ready: false, setup: { busy: false, pct: 0, first: true, retry: true }, problem: "GitHub doesn't answer from this network, and ТЯГА's tools are there. Try another network or a VPN." };
      Object.assign(fake, stuck);
      await pg.waitForSelector('#first.bad', { timeout: 5000 });
      await checks(pg, where, 'the first start failed under a card');
      await pg.evaluate(() => setCards([]));
      fake.jobs = [row(5, { status: 'queued', files: [] })];
      await pg.waitForSelector('.job', { timeout: 5000 });
      await checks(pg, where, 'the first start failed, a row waiting');
      Object.keys(stuck).forEach(k => delete fake[k]);
      // Rows of every kind with long words; the note after Clear; a menu under the folded list.
      fake.jobs = ROWS;
      await pg.waitForFunction(() => document.querySelectorAll('.job').length === 4, null, { timeout: 5000 });
      await checks(pg, where, 'rows with long words');
      await pg.evaluate(() => note('Removed from the list. The file stays.', () => {}));
      await checks(pg, where, 'a note in the header');
      await pg.click('#lchev'); await checks(pg, where, 'the list folded');
      await pg.click('#lchev'); delete fake.jobs;
      await pg.waitForSelector('.job', { state: 'detached', timeout: 5000 });
      // Ten hours with long chapter names; twelve links at once; a hundred.
      const facts = l => ({ kind: 'video', id: (/[\w-]{11}$/.exec(l) || [''])[0], title: 'Twelve hours of rain on a tin roof for sleeping, no music and no advertisements', channel: 'Rain', duration: 36060, chapters: 3, music: false, ads: 2, parts: [0, 1, 2].map(n => ({ title: 'A chapter whose name is longer than the panel has room for in the narrow window ' + n, start: n * 12020, end: (n + 1) * 12020 })) });
      await pg.route('**/api/inspect', r => r.fulfill({ json: facts(r.request().postDataJSON().text) }));
      await paste(pg, 'https://youtu.be/LONGci00001');
      await pg.click('[data-k=cut]');
      await checks(pg, where, 'ten hours, long chapters');
      for (const n of [12, 100]) {
        await paste(pg, Array.from({ length: n }, (_, i) => 'https://youtu.be/M' + (1e9 + n * 1000 + i)).join('\n'));
        await checks(pg, where, n + ' links');
      }
      await pg.evaluate(() => setCards([])); await pg.unroute('**/api/inspect');
      fake.update = 'v2.9.0';
      await pg.waitForSelector('#updB:not([hidden])', { timeout: 5000 });
      await checks(pg, where, 'a new version ready');
      await ctx.close();
    });
    for (const scale of [1.25, 1.5, 1.75]) await seams(browser, scale, [['empty', ''], ['a link', LINKS[2]], ['three links', LINKS.join('\n')]]);
    // 2. Downloads: started once (the list lives in ТЯГА, every page after sees it), checked
    // while they run and once they're all over.
    {
      const { ctx, pg, where } = await open(browser, { width: WIDTHS[0], theme: 'dark', lang: 'ru' });
      await paste(pg, LINKS.join('\n'));
      await pg.click('#go');
      await pg.waitForSelector('.job.running', { timeout: 20000 });
      await checks(pg, where, 'downloading');
      await pg.waitForFunction(() => document.querySelectorAll('.job').length >= 3 && !document.querySelector('.job.running,.job.queued'), null, { timeout: 120000 });
      await ctx.close();
    }
    await each(async (width, theme, lang) => {
      const { ctx, pg, where } = await open(browser, { width, theme, lang });
      await pg.waitForSelector('.job', { timeout: 10000 });
      await checks(pg, where, 'downloads done and failed');
      // Rename on the finished video: its two fields in the row's own two lines. (The pencil in the
      // wide window, the row's menu in the narrow one.)
      if (width > 560) await pg.click('.job .pen'); else { await pg.click('.job.done:last-child .acts [aria-haspopup]'); await pg.click('#rowMenu [data-k=pen]'); }
      await checks(pg, where, 'a title and author being edited');
      await ctx.close();
    });
  } finally {
    await browser.close();
  }
  if (problems.length) {
    console.error(`\n${problems.length} problem(s):\n` + problems.map(p => '- ' + p).join('\n'));
    annotate(problems);
    process.exit(1);
  }
  console.log('\nAll layout checks are clean.');
})().catch(e => { console.error(e); annotate([String(e && e.stack || e)]); process.exit(1); });

// On GitHub the problems also go up as an annotation on the run: seen on the pull request
// without opening (or signing in to read) the log.
function annotate(list) {
  if (!process.env.GITHUB_ACTIONS) return;
  // The same problem in many looks is one line, with where it was seen first and how often.
  const kinds = new Map();
  for (const p of list) {
    const i = p.indexOf(': '), what = i < 0 ? p : p.slice(i + 2);
    const k = kinds.get(what) || { n: 0, first: i < 0 ? '' : p.slice(0, i) };
    k.n++; kinds.set(what, k);
  }
  const text = `${list.length} problem(s), ${kinds.size} kind(s):\n` + [...kinds].slice(0, 60)
    .map(([what, k]) => `- ${what} (${k.n}×, first: ${k.first})`).join('\n');
  console.log('::error title=Layout checks::' + text.replace(/%/g, '%25').replace(/\r/g, '').replace(/\n/g, '%0A'));
}
