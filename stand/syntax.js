// Compiles the page's script (ui/page.js) and every inline script of the pages (ui/index.html,
// ui/menu.html) without running it. One typo in the page's script and the page does nothing at
// all while the Go tests stay green (it happened in a test build): CI runs this so it can't
// reach a build again.
//   node stand/syntax.js
const fs = require('fs'), path = require('path'), vm = require('vm');
const ui = path.join(__dirname, '..', 'ui');
let bad = 0;
function compile(code, where) {
  try { new vm.Script(code, { filename: where }); return true; }
  catch (e) { bad++; console.error(where + ': ' + e.message + '\n' + (e.stack || '').split('\n').slice(0, 3).join('\n')); return false; }
}
compile(fs.readFileSync(path.join(ui, 'page.js'), 'utf8'), 'ui/page.js');
console.log('ui/page.js: compiled');
for (const page of ['index.html', 'menu.html']) {
  const html = fs.readFileSync(path.join(ui, page), 'utf8');
  const re = /<script(\s[^>]*)?>([\s\S]*?)<\/script>/gi;
  let m, n = 0;
  while ((m = re.exec(html))) {
    if (/\bsrc=/.test(m[1] || '') || !m[2].trim()) continue;
    n++;
    const line = html.slice(0, m.index).split('\n').length;
    compile(m[2], 'ui/' + page + ' (script from line ' + line + ')');
  }
  console.log('ui/' + page + ': ' + n + ' inline script(s) compiled');
}
process.exit(bad ? 1 : 0);
