// The README's screenshot (docs/screenshot.png), retaken on the stand: ТЯГА's window, dark, 653 px:
// a link just pasted (its card), a finished song and a video downloading, the fish on a crest of
// the fishing line.
//   stand/run.sh                                   → a fresh stand (its downloads folder empty)
//   node stand/readme-shot.js <address> [out.png]  → docs/screenshot.png unless out.png is given
// Needs Playwright (like ci.js). The stand must have Deno in PATH, or the page says it's missing;
// a stand-in is enough, see the message below.
const { chromium } = require('playwright');
const fs = require('fs'), path = require('path');
const [url, out = path.join(__dirname, '..', 'docs', 'screenshot.png')] = process.argv.slice(2);
if (!url) { console.error('usage: node stand/readme-shot.js <stand address> [out.png]'); process.exit(2); }
const sleep = ms => new Promise(r => setTimeout(r, ms));

// The pictures. YouTube's previews can't be reached from the stand and the fake's covers are plain
// colours: landscapes and a cover are drawn here.
const scene = (sky, sun, hills) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 180" width="640" height="360"><defs><linearGradient id="s" x2="0" y2="1"><stop stop-color="${sky[0]}"/><stop offset=".75" stop-color="${sky[1]}"/></linearGradient></defs><rect width="320" height="180" fill="url(#s)"/><circle cx="${sun[0]}" cy="${sun[1]}" r="${sun[2]}" fill="${sun[3]}"/>${hills.map(h => `<path fill="${h[0]}" d="${h[1]}"/>`).join('')}</svg>`;
const LAKE = scene(['#7fb4e0', '#e6f0f5'], [250, 40, 14, '#fff6d8'], [
  ['#a9bccb', 'M0 104 40 74 74 92 118 50 160 88 206 62 250 96 286 70 320 90V180H0z'], ['#7d99a3', 'M0 124 52 98 104 116 150 86 196 114 246 92 320 118V180H0z'],
  ['#4a7a55', 'M0 142C60 122 110 138 170 132S270 124 320 140V180H0z'], ['#9cc7d8', 'M0 160C80 150 220 152 320 160V180H0z']]);
const NIGHT = scene(['#1d1a40', '#a0567f'], [226, 74, 16, '#ffe7bd'], [
  ['#4b3468', 'M0 120 46 88 88 108 140 66 184 104 232 82 280 112 320 94V180H0z'], ['#2c2149', 'M0 146 64 116 118 136 178 110 236 138 320 118V180H0z'], ['#17132b', 'M0 164C70 146 150 158 210 152S290 150 320 158V180H0z']]);
const COVER = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 300" width="300" height="300"><rect width="300" height="300" fill="#f2a35e"/>${[132, 110, 88, 66, 44, 22].map((r, i) => `<circle cx="150" cy="150" r="${r}" fill="${i % 2 ? '#f8e3c5' : '#d8486a'}"/>`).join('')}</svg>`;
const svg = body => ({ contentType: 'image/svg+xml', body });

(async () => {
  const b = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {});
  const pg = await b.newPage({ viewport: { width: 653, height: 800 }, deviceScaleFactor: 2, colorScheme: 'dark' });
  await pg.addInitScript(() => { try { localStorage.setItem('tyaga-lang', 'en'); localStorage.setItem('tyaga-theme', 'dark'); } catch (e) {} });
  await pg.route(/i\.ytimg\.com/, r => r.fulfill(svg(/Kl9mNo1Pq3R/.test(r.request().url()) ? NIGHT : LAKE)));
  await pg.route('**/api/cover**', r => r.fulfill(svg(COVER)));
  // The stand's files are tiny and go to a folder called "out". (No version by the name: it would be out of date.)
  await pg.route('**/api/state*', async r => { try { const res = await r.fetch().catch(() => r.fetch()), s = await res.json(); s.picked = false; s.jobs.forEach(j => { if (j.bytes) j.bytes = 6081741; j.already = false; }); await r.fulfill({ response: res, json: s }); } catch (e) { await r.abort().catch(() => {}); } });
  await pg.route('**/api/inspect', async r => { const res = await r.fetch().catch(() => r.fetch()), f = await res.json(); if (/SPON/.test(r.request().postData())) Object.assign(f, { title: 'How to catch a fish with your bare hands: the complete guide', channel: 'Fishing Channel', duration: 1834, sizes: { mp3: 44e6, m4a: 29e6, v0: 5.3e8, v1080: 5.3e8 } }); await r.fulfill({ response: res, json: f }); });
  await pg.route('**/api/peek', r => r.fulfill({ contentType: 'application/json', body: '{}' }));
  await pg.goto(url + '&w=1'); // w=1: the page as ТЯГА's window shows it (html.app in ui/page.css)
  await pg.waitForFunction(() => typeof window.LANG !== 'undefined' && booted && document.fonts.status === 'loaded');
  if (await pg.$eval('#first', s => !s.hidden)) {
    console.error('The page says something is missing (no Deno in PATH?): ' + await pg.$eval('#first', s => s.innerText.trim()) +
      '\nStart the stand with one, a stand-in will do:\n  mkdir -p /tmp/deno-stub && printf \'#!/bin/sh\\necho deno 2.5.0\\n\' > /tmp/deno-stub/deno' +
      ' && chmod +x /tmp/deno-stub/deno && PATH=/tmp/deno-stub:$PATH stand/run.sh');
    process.exit(1);
  }
  const paste = async t => {
    await pg.evaluate(t => took(t, false), t);
    await pg.waitForFunction(() => cards.length && cards.every(c => { const f = facts[c.link]; return f && !f.looking; }), null, { timeout: 30000 });
  };
  const percent = () => pg.$eval('.job.running .pct', p => parseInt(p.textContent) || 0).catch(() => 0);

  await pg.evaluate(() => api('/api/clear', {}));
  // A song, done: its cover in the row.
  await pg.click('#mode [data-v="audio"]');
  await paste('https://youtu.be/TINYAb3dEf5'); await pg.click('#go');
  await pg.waitForSelector('.job.done', { timeout: 60000 });
  // A video, downloading: the fishing line. Meanwhile the next link is pasted: its card.
  await pg.click('#mode [data-v="video"]');
  await paste('https://youtu.be/Kl9mNo1Pq3R'); await pg.click('#go');
  await pg.waitForSelector('.job.running', { timeout: 60000 });
  await paste('https://youtu.be/SPONab3dEf5');
  await pg.evaluate(() => document.activeElement.blur()); await pg.mouse.move(1, 1);
  for (let i = 0; i < 300 && (await percent()) < 30; i++) await sleep(200);

  // The window and its shadow, the same margin all round.
  const clip = await pg.evaluate(() => { const r = $('win').getBoundingClientRect(); return { x: 0, y: 0, width: innerWidth, height: Math.ceil(r.bottom + r.left + 4) }; });
  // The fish on a crest: where the play button on its side (the white in the line's canvas) is
  // highest, over a few seconds of the download.
  const fishY = () => pg.$eval('.job.running canvas.wave', cv => {
    const d = cv.getContext('2d').getImageData(0, 0, cv.width, cv.height).data;
    let sum = 0, n = 0;
    for (let i = 0; i < d.length; i += 4) if (d[i] > 235 && d[i + 1] > 235 && d[i + 2] > 235 && d[i + 3] > 200) { sum += (i / 4 / cv.width) | 0; n++; }
    return n ? sum / n : Infinity;
  }).catch(() => Infinity);
  let best = null, bestY = Infinity;
  for (let i = 0; i < 50 && (await percent()) < 70; i++) {
    const y = await fishY();
    if (y < bestY) { bestY = y; best = await pg.screenshot({ clip, omitBackground: true }); }
    await sleep(150);
  }
  if (!best) { console.error('No frame with the fish on the line. Use a fresh stand: a video that is there already is not downloaded again.'); process.exit(1); }
  fs.writeFileSync(out, best);
  console.log(`${out}: ${Math.round(clip.width * 2)}×${Math.round(clip.height * 2)}`);
  await b.close();
})();
