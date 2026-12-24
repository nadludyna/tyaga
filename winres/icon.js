// Makes icon.ico of the two drawings: icon.svg for 40 px and up, icon-small.svg for less.
//   node winres/icon.js        (needs Playwright, like the stand)
// Then winres/make.sh, which puts it into the .syso files.
const { chromium } = require('playwright');
const fs = require('fs'), path = require('path');
const SIZES = [256, 128, 64, 48, 40, 32, 24, 20, 16];

(async () => {
  const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {});
  const page = await browser.newPage();
  const pictures = [];
  for (const size of SIZES) {
    const svg = fs.readFileSync(path.join(__dirname, size >= 40 ? 'icon.svg' : 'icon-small.svg'), 'utf8');
    await page.setViewportSize({ width: size, height: size });
    await page.setContent('<style>body{margin:0}svg{display:block;width:100vw;height:100vh}</style>' + svg);
    pictures.push(await page.screenshot({ omitBackground: true }));
  }
  await browser.close();

  // An .ico is a header, 16 bytes about each picture, then the pictures themselves (PNGs).
  const head = Buffer.alloc(6 + 16 * SIZES.length);
  head.writeUInt16LE(1, 2);
  head.writeUInt16LE(SIZES.length, 4);
  let offset = head.length;
  SIZES.forEach((size, i) => {
    const at = 6 + 16 * i;
    head[at] = head[at + 1] = size % 256; // 0 means 256
    head.writeUInt16LE(1, at + 4);
    head.writeUInt16LE(32, at + 6);
    head.writeUInt32LE(pictures[i].length, at + 8);
    head.writeUInt32LE(offset, at + 12);
    offset += pictures[i].length;
  });
  fs.writeFileSync(path.join(__dirname, 'icon.ico'), Buffer.concat([head, ...pictures]));
})();
