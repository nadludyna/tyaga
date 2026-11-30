// The README's screenshot (docs/screenshot.png), retaken on the stand: ТЯГА's window, dark, 653 px,
// a finished song with its cover (Rotten Apple Juice) and a video downloading (Digital Love) with
// the fish on a crest of the fishing line.
//   stand/run.sh                                   → a fresh stand (its downloads folder empty)
//   node stand/readme-shot.js <address> [out.png]  → docs/screenshot.png unless out.png is given
// Needs Playwright (like ci.js) and ffmpeg. The stand must have Deno in PATH, or the page shows
// "deno not found" above the window; a stand-in is enough, see the message below.
const { chromium } = require('playwright');
const { execFileSync } = require('child_process');
const fs = require('fs'), os = require('os'), path = require('path');
const [url, out = path.join(__dirname, '..', 'docs', 'screenshot.png')] = process.argv.slice(2);
if (!url) { console.error('usage: node stand/readme-shot.js <stand address> [out.png]'); process.exit(2); }
const sleep = ms => new Promise(r => setTimeout(r, ms));

// YouTube's preview of the downloading video: the page takes it from i.ytimg.com, which the stand
// (offline) can't reach. It gets the picture the fake draws for Digital Love (keep it in step with
// the thumbnail in fake-yt-dlp), at YouTube's preview size.
const thumb = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'tyaga-shot-')), 'thumb.jpg');
execFileSync('ffmpeg', ['-v', 'error', '-y', '-f', 'lavfi', '-i', 'gradients=s=1280x720:c0=0x283c8c:c1=0x2ab478:seed=7',
  '-vf', 'drawbox=x=100:y=500:w=600:h=140:color=white:t=fill,scale=320:180', '-frames:v', '1', '-q:v', '3', thumb]);

(async () => {
  const b = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {});
  const pg = await b.newPage({ viewport: { width: 653, height: 760 }, deviceScaleFactor: 2.5, colorScheme: 'dark' });
  await pg.route(/i\.ytimg\.com/, r => r.fulfill({ path: thumb, contentType: 'image/jpeg' }));
  await pg.goto(url + '&w=1'); // w=1: the page as ТЯГА's window shows it (see html.app in ui/page.css)
  await sleep(3000);
  if (await pg.$eval('#setup', s => !s.hidden && s.textContent.trim()).catch(() => '')) {
    console.error('The page shows a setup message (no Deno in PATH?): ' + await pg.$eval('#setup', s => s.textContent.trim()) +
      '\nStart the stand with one, a stand-in will do:\n  mkdir -p /tmp/deno-stub && printf \'#!/bin/sh\\necho deno 2.5.0\\n\' > /tmp/deno-stub/deno' +
      ' && chmod +x /tmp/deno-stub/deno && PATH=/tmp/deno-stub:$PATH stand/run.sh');
    process.exit(1);
  }
  async function paste(t) { // as Ctrl+V does it (scenarios.js)
    await pg.click('#links');
    await pg.evaluate(t => {
      const x = document.getElementById('links'), dt = new DataTransfer(); dt.setData('text/plain', t);
      if (x.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true }))) { x.value += t; x.dispatchEvent(new Event('input', { bubbles: true })); }
    }, t);
    await sleep(2500);
  }
  const percent = () => pg.$eval('.job.running', j => +((j.innerText.match(/(\d+)\s*%/) || [])[1] || 0)).catch(() => 0);

  // A song, done: its cover in the row.
  await pg.click('#mode button[data-v="audio"]'); await sleep(200);
  await paste('https://youtu.be/TINYAb3dEf5'); await pg.click('.opts .go');
  for (let i = 0; i < 120 && !(await pg.$('.job.done')); i++) await sleep(500);
  await sleep(2500);
  // A video, downloading: the fishing line.
  await pg.click('#mode button[data-v="video"]'); await sleep(200);
  await paste('https://youtu.be/Kl9mNo1Pq3R'); await pg.click('.opts .go');
  for (let i = 0; i < 300 && (await percent()) < 30; i++) await sleep(200);

  // The window: the two cards and their shadow, the same margin all round as at the top.
  const clip = await pg.evaluate(() => {
    const rs = [...document.querySelectorAll('main > .card:not([hidden])')].map(c => c.getBoundingClientRect());
    const l = Math.min(...rs.map(r => r.left)), t = Math.min(...rs.map(r => r.top));
    const r = Math.max(...rs.map(r => r.right)), btm = Math.max(...rs.map(r => r.bottom));
    return { x: 0, y: 0, width: Math.ceil(r + l), height: Math.ceil(btm + t + 4) };
  });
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
  if (!best) { console.error('No frame with the fish on the line: did the video download?'); process.exit(1); }
  fs.writeFileSync(out, best);
  console.log(`${out}: ${Math.round(clip.width * 2.5)}×${Math.round(clip.height * 2.5)}`);
  await b.close();
})();
