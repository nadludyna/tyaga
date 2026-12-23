// The stand's layout check: run it in the page (the browser's console, or a test tool's
// "run JavaScript") in every state you look at; it returns a list of problems, empty when
// all is well. What it measures is what the owner had to point out by eye before:
// - a button's label not in the middle of its icon or of the button (by the letters
//   themselves, not by the font's line box), more than half a pixel off;
// - controls in one row overlapping each other, or buttons of one card or row lying on each other or
//   on its words, wherever they're placed;
// - a line cut off with "…" and no hint with the whole of it; an icon's button squeezed; a label
//   pressed against its button's edge; anything below the surface's bottom;
// - anything sticking out of the window sideways, or a label cut off without "…";
// - in Russian, a label still in English; a label not in Onest (a button's own font);
// - words side by side in a row not standing on one line.
(function () {
  // How far a measure made by the letters themselves may be off: half a pixel on Windows (what
  // ТЯГА runs on). CI runs on Linux, whose fonts are drawn a little differently (a label came out
  // 0.78 px higher there, centred on Windows): it sets window.TYAGA_TEXT_TOL to 1.
  var TEXT = window.TYAGA_TEXT_TOL || 0.5;
  var cv = document.createElement('canvas').getContext('2d');
  function seen(e) {
    if (!e.isConnected || e.closest('[hidden]')) return false;
    var r = e.getBoundingClientRect(), cs = getComputedStyle(e);
    return r.width > 0 && r.height > 0 && cs.visibility !== 'hidden' && +cs.opacity > 0.05;
  }
  function name(e) {
    return (e.id ? '#' + e.id : e.tagName.toLowerCase() + (e.className && e.className.baseVal === undefined ? '.' + String(e.className).trim().split(/\s+/).join('.') : '')) +
      ' "' + (e.textContent || '').trim().slice(0, 24) + '"';
  }
  // The middle of the capital letters of a label (where the eye puts its middle).
  function capMid(t) {
    var cs = getComputedStyle(t), r = document.createRange();
    r.selectNodeContents(t);
    var b = r.getBoundingClientRect();
    if (!b.height) return null;
    cv.font = cs.fontWeight + ' ' + cs.fontSize + ' ' + cs.fontFamily;
    var m = cv.measureText('Hн'), cap = cv.measureText('H').actualBoundingBoxAscent;
    // The text's own box (not the element's) is the font's box: baseline = its top + ascent.
    var base = b.top + (b.height - m.fontBoundingBoxAscent - m.fontBoundingBoxDescent) / 2 + m.fontBoundingBoxAscent;
    return base - cap / 2;
  }
  function textEl(b) {
    var s = [].slice.call(b.querySelectorAll('span,b')).filter(function (x) { return x.textContent.trim() && seen(x); })[0];
    // The button's own text only if it has some outside its spans (a narrow window hides a label
    // in a span: then there's no label to measure, not the button's hidden words).
    var own = [].some.call(b.childNodes, function (n) { return n.nodeType === 3 && n.textContent.trim(); });
    return s || (own ? b : null);
  }
  window.tyagaCheck = function () {
    var bad = [];
    // 0. The page's script ran at all: a syntax error in it leaves a page that looks right and
    // does nothing, and every other check below passes on it (build 14: a line break in a string).
    if (typeof window.natural !== 'function' || typeof window.waveState !== 'object') bad.push('the page script did not load (a syntax error?)');
    // Measure things where they end up, not halfway through their appearing (a badge pops in from 30 %).
    document.getAnimations().forEach(function (x) { try { if (x.effect && x.effect.getTiming().iterations !== Infinity) x.finish(); } catch (e) {} });
    // 0b. A list scrolls only when what's in it doesn't fit: something invisible hanging out of a
    // row (a folded fishing line's canvas) gave one row a scrollbar (the owner, by eye).
    document.querySelectorAll('#list,.pvl,.hits,.chaps,.trks').forEach(function (lst) {
      if (!seen(lst) || lst.scrollHeight <= lst.clientHeight + 1) return;
      var last = lst.lastElementChild, need = 0;
      if (last) need = last.getBoundingClientRect().bottom - lst.getBoundingClientRect().top + lst.scrollTop + parseFloat(getComputedStyle(lst).paddingBottom);
      if (need <= lst.clientHeight + 1) bad.push('scrolls with nothing to scroll to (' + (lst.scrollHeight - lst.clientHeight) + ' px): ' + name(lst));
    });
    // A scrollbar along the bottom: anything that can scroll sideways and is wider than itself
    // (the rows' icons, 3 px too wide: the owner).
    document.querySelectorAll('#list,.pvl,.hits,.chaps,.trks').forEach(function (e) {
      if (!seen(e)) return;
      var ox = getComputedStyle(e).overflowX;
      if ((ox === 'auto' || ox === 'scroll') && e.scrollWidth > e.clientWidth + 1) bad.push('scrolls sideways (' + (e.scrollWidth - e.clientWidth) + ' px): ' + name(e));
    });
    // 0c. Two zones, one surface: the water starts where the upper zone ends (a gap there shows the
    // desktop through the window) and fills the surface to its bottom.
    var win = document.getElementById('win').getBoundingClientRect(), area = document.getElementById('area').getBoundingClientRect(), deep = document.getElementById('deep').getBoundingClientRect();
    if (Math.abs(deep.top - area.bottom) > 0.5) bad.push('a gap between the two zones: ' + (deep.top - area.bottom).toFixed(1) + ' px');
    if (Math.abs(win.bottom - deep.bottom) > 0.5) bad.push('the water ends ' + (win.bottom - deep.bottom).toFixed(1) + ' px off the surface\'s bottom');
    // 0d. One next step: at most one solid orange button at a time.
    var solid = [].slice.call(document.querySelectorAll('.pill.solid')).filter(function (e) { return seen(e) && !e.closest('.fly,.job'); });
    if (solid.length > 1) bad.push('two next steps at once: ' + solid.map(name).join(' and '));
    // What is chosen (a track's tick, a search result's) is tonal: the solid orange is that button's.
    var probe = document.createElement('i'); document.body.append(probe);
    var colour = function (v) { probe.style.color = 'var(' + v + ')'; return getComputedStyle(probe).color; }, acc = colour('--acc'), grey = colour('--mut');
    probe.remove();
    var chosen = [].slice.call(document.querySelectorAll('button:not(.solid),.tk')).filter(function (e) { return seen(e) && getComputedStyle(e).backgroundColor === acc; });
    if (chosen.length) bad.push(chosen.length + ' chosen, but solid orange: ' + name(chosen[0].closest('button')));
    // 0e. A button that works doesn't look switched off: its word isn't the grey of a quiet Download
    // (the search's "Try again" took the colour of the text around it).
    document.querySelectorAll('.pill').forEach(function (b) {
      if (seen(b) && !b.disabled && b.getAttribute('aria-disabled') !== 'true' && getComputedStyle(b).color === grey) bad.push('looks switched off: ' + name(b));
    });
    // 0f. The empty window's words don't run into the fish: it looked like the sentence's last letter.
    var line = document.createRange(), words = document.querySelector('#empty p');
    if (seen(words)) {
      line.selectNodeContents(words);
      [].forEach.call(document.querySelectorAll('.scene.front g:has(>.eye)'), function (f) {
        var b = f.getBoundingClientRect();
        if (b.width && [].some.call(line.getClientRects(), function (r) { return r.right + 8 > b.left && r.left < b.right && r.bottom + 2 > b.top && r.top - 2 < b.bottom; })) bad.push('the fish touches the text');
      });
    }
    // 1. Labels in the middle.
    document.querySelectorAll('button').forEach(function (b) {
      if (!seen(b) || b.matches('.side,.mi.two,.hitb')) return; // (a picture, two lines, no words)
      var t = textEl(b);
      if (!t) return;
      if (!/Onest/.test(getComputedStyle(t).fontFamily)) bad.push('not in Onest: ' + name(b));
      var c = capMid(t);
      if (c === null) return;
      var icon = [].slice.call(b.querySelectorAll(':scope>svg')).filter(seen)[0];
      var ir = icon && icon.getBoundingClientRect();
      if (icon) {
        var d = c - (ir.top + ir.bottom) / 2;
        if (Math.abs(d) > TEXT) bad.push('label vs icon ' + d.toFixed(2) + ' px: ' + name(b));
      } else if (b.getBoundingClientRect().height <= 40) {
        var br = b.getBoundingClientRect(), d2 = c - (br.top + br.bottom) / 2;
        if (Math.abs(d2) > 0.75) bad.push('label vs button ' + d2.toFixed(2) + ' px: ' + name(b));
      }
      if (t.scrollWidth > t.clientWidth + 1 && getComputedStyle(t).textOverflow !== 'ellipsis' && t !== b) bad.push('label cut off: ' + name(b));
    });
    // 2. Nothing overlaps in a row.
    document.querySelectorAll('.job,.field,.opts,.lbar,.top,.line2,header,.pvi,.pvc,.pvh,.fh,.hit,.trim,.trkh,.first,.first .l1,.first .l3').forEach(function (row) {
      if (!seen(row)) return;
      var kids = [].slice.call(row.children).filter(function (k) { return seen(k) && getComputedStyle(k).position !== 'absolute'; });
      for (var i = 0; i < kids.length; i++) for (var j = i + 1; j < kids.length; j++) {
        var a = kids[i].getBoundingClientRect(), b = kids[j].getBoundingClientRect();
        var w = Math.min(a.right, b.right) - Math.max(a.left, b.left), h = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
        if (w > 1 && h > 1) bad.push('overlap: ' + name(kids[i]) + ' and ' + name(kids[j]));
      }
      // A button wider than the box it sits in: the box shrank, the button didn't, and it lies over
      // its neighbour while the boxes themselves don't overlap (the folder under Download, build 14).
      kids.forEach(function (k) {
        var kr = k.getBoundingClientRect();
        k.querySelectorAll('button').forEach(function (b) {
          if (!seen(b) || b.closest('.fly')) return;
          var br = b.getBoundingClientRect();
          if (br.right <= kr.right + 1 && br.left >= kr.left - 1) return;
          if (kids.some(function (o) {
            if (o === k) return false;
            var r = o.getBoundingClientRect();
            return Math.min(br.right, r.right) - Math.max(br.left, r.left) > 1 && Math.min(br.bottom, r.bottom) - Math.max(br.top, r.top) > 1;
          })) bad.push('sticks out of its place: ' + name(b));
        });
      });
    });
    // 2a. Buttons of one card or row, placed in its corners or not: none lies on another or on the
    // card's words (the ✕ in a card's corner lay on the options in a narrow window).
    document.querySelectorAll('.pvc,.pvi,.job,.hit,header,.lbar').forEach(function (box) {
      if (!seen(box)) return;
      var btns = [].filter.call(box.querySelectorAll('button,[role=button]'), function (b) { return seen(b) && getComputedStyle(b).pointerEvents !== 'none' && !b.matches('.hitb,.side') && !b.closest('.fly') && !b.querySelector('button'); });
      var words = [].filter.call(box.querySelectorAll('.name,.nums,.left,.pvt,.pvm,.hn,.hm,h1'), seen);
      // (words: where the letters are, not the line's whole box; what's cut off ends with the box)
      var where = function (o) {
        var r = o.getBoundingClientRect();
        if (words.indexOf(o) < 0) return r;
        var t = document.createRange(), cs = getComputedStyle(o); t.selectNodeContents(o); t = t.getBoundingClientRect();
        return { left: t.left, top: t.top, right: Math.min(t.right, r.right - parseFloat(cs.paddingRight)), bottom: Math.min(t.bottom, r.bottom) };
      };
      btns.forEach(function (b, i) {
        var a = b.getBoundingClientRect();
        btns.slice(i + 1).concat(words).forEach(function (o) {
          if (b.contains(o) || o.contains(b)) return;
          var r = where(o);
          if (Math.min(a.right, r.right) - Math.max(a.left, r.left) > 1 && Math.min(a.bottom, r.bottom) - Math.max(a.top, r.top) > 1) bad.push('lies on ' + name(o) + ': ' + name(b));
        });
      });
    });
    // 2a'. The header's buttons keep apart; an icon's button keeps its size; a label has air around it.
    var hk = [].filter.call(document.querySelectorAll('header button,header h1'), seen).map(function (e) { return [e.getBoundingClientRect(), e]; }).sort(function (a, b) { return a[0].left - b[0].left; });
    hk.slice(1).forEach(function (k, i) { var g = k[0].left - hk[i][0].right; if (g < 1.5 && !(hk[i][1].matches('.ibtn') && k[1].matches('.ibtn'))) bad.push('the header is too tight (' + g.toFixed(1) + ' px): ' + name(hk[i][1]) + ' and ' + name(k[1])); });
    document.querySelectorAll('.ibtn').forEach(function (b) { if (!seen(b)) return; var r = b.getBoundingClientRect(); if (r.width < 27 || Math.abs(r.width - r.height) > 2.5 && !b.textContent.trim()) bad.push('a squeezed button (' + Math.round(r.width) + '×' + Math.round(r.height) + '): ' + name(b)); });
    document.querySelectorAll('.pill,.chip,.go,.dd').forEach(function (b) {
      if (!seen(b)) return;
      var r = b.getBoundingClientRect(), c = document.createRange(); c.selectNodeContents(b);
      var k = [].filter.call(b.querySelectorAll('svg,span,b'), seen).map(function (e) { return e.getBoundingClientRect(); });
      if (!k.length) k = [c.getBoundingClientRect()];
      var l = Math.min.apply(null, k.map(function (x) { return x.left; })) - r.left, e = r.right - Math.max.apply(null, k.map(function (x) { return x.right; }));
      if (l < 3.5 || e < 3.5) bad.push('pressed against the edge (' + l.toFixed(1) + ', ' + e.toFixed(1) + ' px): ' + name(b));
    });
    // 2a''. A line cut off with "…" says the whole of it under the mouse: a hint of its own, or the
    // page's hint for names and lines (1-base.js, cutOff).
    document.querySelectorAll('span,b,p,h2,div').forEach(function (e) {
      if (!seen(e) || e.scrollWidth <= e.clientWidth + 1 || getComputedStyle(e).textOverflow !== 'ellipsis') return;
      if (!e.closest('[data-tip],.name,.nums,.pvt,.pvm,.hn,.hm,.cn,.nt,.pvh')) bad.push('cut off with no hint: ' + name(e));
    });
    // 2b. Words side by side in one row stand on one line: their letters' middles within 1 px.
    document.querySelectorAll('.lbar,.opts,.line2,.top,.pvh,.fh').forEach(function (row) {
      if (!seen(row)) return;
      var mids = [];
      row.querySelectorAll('span,b,button').forEach(function (e) {
        if (!seen(e) || e.closest('.fly,.bad .line2') || ![].some.call(e.childNodes, function (n) { return n.nodeType === 3 && n.textContent.trim(); })) return;
        var c = capMid(e);
        if (c !== null) mids.push([c, e]);
      });
      // (a row that wraps in a narrow window puts things on a second line, and so does a failure's
      // text: those aren't compared)
      mids.forEach(function (m) { var d = Math.abs(m[0] - mids[0][0]); if (d > 1 && d < 12) bad.push('not on one line with ' + name(mids[0][1]) + ' by ' + (m[0] - mids[0][0]).toFixed(1) + ' px: ' + name(m[1])); });
    });
    // 2c. The options (audio/video, the drop-down, the folder, Download) stay one row.
    if (innerWidth > 390) {
      var tops = [].slice.call(document.querySelectorAll('.opts>.seg,.opts>.ddw>.dd,.opts>.go')).filter(seen).map(function (e) { return e.getBoundingClientRect().top; });
      if (tops.length && Math.max.apply(null, tops) - Math.min.apply(null, tops) > 6) bad.push('the options row broke into lines');
      // with the same gap between every button: a window wider than the row put the spare width
      // into one gap (the browser's window on KDE, 35 px by the folder: the owner)
      var opts = [].slice.call(document.querySelectorAll('.opts>.seg,.opts>.ddw>.dd,.opts>.go')).filter(seen).map(function (e) { return e.getBoundingClientRect(); });
      var gaps = opts.slice(1).map(function (r, i) { return r.left - opts[i].right; });
      if (gaps.length && Math.max.apply(null, gaps) - Math.min.apply(null, gaps) > 2) bad.push('the options row has an uneven gap: ' + gaps.map(Math.round).join(', ') + ' px');
      // and the folder's name on its button is whole (where the files go: one of the four questions)
      var dt = document.getElementById('destT');
      if (dt && seen(dt) && dt.scrollWidth > dt.clientWidth + 1) bad.push('the folder name is cut: ' + name(dt));
      var go = document.getElementById('goT');
      if (go && seen(go) && go.scrollWidth > go.clientWidth + 1) bad.push('the main button\'s word is cut: ' + name(go));
    }
    // 2d. Letters whole: where a label is clipped (… at the end), the clip must not cut the
    // tails of у, р, g (the label's box, trimmed to the letters, plus its padding).
    document.querySelectorAll('span,div,b,p,h1,h2').forEach(function (e) {
      if (!seen(e) || !e.textContent.trim() || e.children.length || e.closest('#live')) return;
      var cs = getComputedStyle(e);
      if (+cs.webkitLineClamp >= 1) return; // cut after a line or two: measured with the hidden ones
      var r = document.createRange(); r.selectNodeContents(e);
      var t = r.getBoundingClientRect();
      if (!t.height) return;
      // the box that clips it: its own, or a parent's (the list header's text was cut by the
      // button around it)
      var b = null, gone = false;
      for (var p = e; p && p !== document.body; p = p.parentElement) {
        var ps = p === e ? cs : getComputedStyle(p);
        if (ps.overflowY === 'visible' && ps.overflowX === 'visible') continue;
        if (p !== e && /auto|scroll/.test(ps.overflowY)) {
          // A scrolled list cuts rows on purpose. A label it has scrolled out of sight (even in
          // part) isn't shown at all, so the boxes around the list don't cut it either (a long
          // list's rows below its edge were reported as cut by the card).
          if (t.bottom > p.getBoundingClientRect().top + p.clientTop + p.clientHeight) { gone = true; break; }
          continue;
        }
        var pr = p.getBoundingClientRect();
        if (!b || pr.bottom < b.bottom) b = { bottom: pr.bottom };
      }
      if (!b || gone) return;
      cv.font = cs.fontWeight + ' ' + cs.fontSize + ' ' + cs.fontFamily;
      var m = cv.measureText('уgр'), base = t.top + (t.height - m.fontBoundingBoxAscent - m.fontBoundingBoxDescent) / 2 + m.fontBoundingBoxAscent;
      if (base + m.actualBoundingBoxDescent > b.bottom + TEXT) bad.push('letters cut at the bottom: ' + name(e));
    });
    // 3. Nothing sticks out sideways.
    var se = document.scrollingElement;
    if (se.scrollWidth > se.clientWidth + 1) bad.push('the page scrolls sideways by ' + (se.scrollWidth - se.clientWidth) + ' px');
    document.querySelectorAll('.win,.panel,.pv,.found,.job').forEach(function (card) {
      if (!seen(card)) return;
      var cr = card.getBoundingClientRect();
      card.querySelectorAll('button,p,h2,.pvm,.nums,.left,.pvi,.job').forEach(function (e) {
        if (!seen(e) || e.closest('.fly') && !card.matches('.win')) return;
        var r = e.getBoundingClientRect();
        if (card.matches('.win') && r.bottom > cr.bottom + 0.5 && !e.closest('.fly,#list,.pvl,.hits,.chaps,.trks')) bad.push('below the surface\'s bottom by ' + Math.round(r.bottom - cr.bottom) + ' px: ' + name(e));
        if (r.right > cr.right + 0.5 || r.left < cr.left - 0.5) bad.push('out of ' + name(card).split(' "')[0] + ': ' + name(e));
      });
    });
    // 4. Every word in the language picked. People's own words (titles, channels, folders, file
    // names) are apart: dir="auto" marks them, and the lines that carry a channel's name.
    var w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT), OWN = '[dir=auto],.nums,.pvm,.hm,.fh b,#destT,#live,.fly p b,script,style,svg,input';
    for (var n; (n = w.nextNode());) {
      var p = n.parentElement, t = n.textContent.trim();
      if (!t || !seen(p) || p.closest(OWN)) continue;
      if (window.LANG === 'en' && /[а-яё]/i.test(t.replace(/ТЯГА/g, ''))) bad.push('Russian in English: ' + name(p));
      if (window.LANG === 'ru' && /[a-z]{3}/i.test(t.replace(/YouTube|GitHub|VPN|SponsorBlock|Firefox|Chrome|Edge|Ctrl/g, ''))) bad.push('not translated: ' + name(p));
    }
    // 5. An open drop-down lies inside the window.
    document.querySelectorAll('.fly').forEach(function (f) {
      if (!seen(f)) return;
      var r = f.getBoundingClientRect();
      if (r.top < 0 || r.left < 0 || r.right > innerWidth + 0.5 || r.bottom > innerHeight + 0.5) bad.push('drop-down outside the window: ' + name(f));
      // It may hang below the surface (the window makes room for it), but keeps to its sides.
      var W = document.getElementById('win').getBoundingClientRect();
      if (r.left < W.left + 7.5 || r.right > W.right - 7.5) bad.push('drop-down past the surface\'s side: ' + name(f) + ' (' + Math.round(r.left - W.left) + ', ' + Math.round(W.right - r.right) + ' px)');
      if (f.scrollWidth > f.clientWidth + 1) bad.push('drop-down narrower than what is in it: ' + name(f));
    });
    return bad;
  };
  // The drop-downs (docs/ui-principles.md, 1b): each one opened in turn must fit in the window,
  // not change the page's height (the window would follow) and pass tyagaCheck while open.
  window.tyagaFlyCheck = function () {
    var bad = [], h0 = document.querySelector('main').scrollHeight;
    document.querySelectorAll('.opts .dd,#acct,.job .acts [aria-haspopup]').forEach(function (b) {
      if (!seen(b)) return;
      b.click();
      // Measured where it ends up: a drop-down that unrolls is clipped (and not hit) while it does.
      // (one rolling up after being closed is still there for 0.1 s: not the open one)
      var fo = document.querySelector('.fly:not([hidden]):not(.out)');
      if (fo && fo.getAnimations) fo.getAnimations().forEach(function (x) { x.finish(); });
      var h = document.querySelector('main').scrollHeight;
      // the open drop-down is really on top: nothing covers or clips any of its corners
      var f = document.querySelector('.fly:not([hidden]):not(.out)');
      if (f) {
        // it comes in as one piece: nothing inside it moves or fades by itself (the owner saw the
        // fragment's fields rise inside it)
        document.getAnimations().forEach(function (a) {
          var t = a.effect && a.effect.target;
          if (t && t !== f && f.contains(t) && a.playState === 'running') bad.push(name(b) + ' open: something inside it animates: ' + name(t) + ' (' + (a.animationName || a.transitionProperty) + ')');
        });
        var fr = f.getBoundingClientRect();
        [[fr.left + 10, fr.top + 10], [fr.right - 10, fr.top + 10], [fr.left + 10, fr.bottom - 10], [fr.right - 10, fr.bottom - 10]].forEach(function (p) {
          var at = document.elementFromPoint(p[0], p[1]);
          if (!at || !f.contains(at)) bad.push(name(b) + ' open: its drop-down is covered or cut at ' + p.map(Math.round) + ' by ' + (at ? name(at) : 'nothing'));
        });
      }
      if (Math.abs(h - h0) > 1) bad.push('opening ' + name(b) + ' changed the height by ' + (h - h0) + ' px');
      window.tyagaCheck().forEach(function (x) { bad.push(name(b) + ' open: ' + x); });
      document.body.click();
    });
    return bad;
  };
  // Switching video/audio moves nothing in the options row.
  window.tyagaModeCheck = function () {
    var at = function () { return [].map.call(document.querySelectorAll('.opts>*'), function (e) { return e.hidden ? 'h' : Math.round(e.getBoundingClientRect().right); }); };
    var btn = document.querySelectorAll('#mode button'), was = document.querySelector('#mode .on'), out = [];
    var a = null, h = null;
    // ...and changes no height: the window grows only on its own few events (rule 1b). (In a narrow
    // window a card's options for audio may need a line of their own.)
    var tall = function () { return Math.round(document.getElementById('win').getBoundingClientRect().height); };
    [].forEach.call(btn, function (b) {
      b.click();
      var r = at().filter(function (x) { return x !== 'h'; }).join(',');
      if (a !== null && r !== a) out.push('switching to ' + b.dataset.v + ' moved the row: ' + a + ' → ' + r);
      a = r;
      var t = tall();
      if (h !== null && t !== h && innerWidth > 560) out.push('switching to ' + b.dataset.v + ' changed the height: ' + h + ' → ' + t);
      h = t;
    });
    was.click();
    return out;
  };
  // Switching the language moves nothing (the owner, build 15): every control in the header, the
  // options row, the list bar and the rows keeps its place and size. Async: it switches the
  // language, waits for the words to swap, measures, and switches back.
  //   tyagaLangCheck().then(console.log)
  window.tyagaLangCheck = function () {
    var sel = 'header button, #fieldB, .opts button, .lbar .ibtn, .job .acts button';
    // The controls themselves are remembered, not their places in the page: a row that ends its
    // download meanwhile gets other buttons.
    var all = [].filter.call(document.querySelectorAll(sel), seen);
    // In the list, where it is in the list: the list scrolls by itself to the download that's
    // running, and that isn't the language moving it.
    var at = function (e) { var r = e.getBoundingClientRect(), list = e.closest('#list'); return [r.left, r.top + (list ? list.scrollTop : 0), r.width, r.height]; };
    var wait = function (ms) { return new Promise(function (r) { setTimeout(r, ms); }); };
    var was = all.map(at), called = all.map(name), out = [];
    document.getElementById('lang').click();
    return wait(700).then(function () {
      all.forEach(function (e, i) {
        if (!e.isConnected || !seen(e)) return;
        var now = at(e);
        if (now.some(function (v, k) { return Math.abs(v - was[i][k]) > 0.5; })) out.push('moves with the language: ' + called[i] + ' (' + was[i].map(Math.round) + ' → ' + now.map(Math.round) + ')');
      });
      document.getElementById('lang').click();
      return wait(700);
    }).then(function () { return out; });
  };
})();
