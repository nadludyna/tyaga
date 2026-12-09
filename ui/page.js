var TOKEN = new URLSearchParams(location.search).get('t');
// On Linux the page is ТЯГА's own transparent window (gtk=1, window_gtk_linux.go), looking as on
// Windows; or, without GTK4 and WebKitGTK, a browser's app window (os=linux). Either is worked by
// ТЯГА through Hyprland when that's the desktop (wm=hypr): see window_linux.go, html[data-gtk]
// and html[data-os] in page.css.
(function (q) {
  var wm = q.get('wm') === 'hypr' ? 'hypr' : 'linux';
  if (q.get('os') === 'linux') document.documentElement.dataset.os = wm;
  else if (q.get('gtk') === '1') document.documentElement.dataset.gtk = wm;
})(new URLSearchParams(location.search));

// Languages: English and Russian, switched like the theme (the button next to it) and
// remembered (the tray menu reads it too); Windows' language until one is picked. The words
// are written in English everywhere (the program's own texts too) and T() gives them in the
// language picked.
var LANG = (function () {
  try { var l = localStorage.getItem('tyaga-lang'); if (l === 'en' || l === 'ru') return l; } catch (e) {}
  return 'en'; // English until Russian is picked with the globe button (the owner: English by default)
})();
var RU = {
  'Reel it in.': 'Подсекай.', 'Download': 'Скачать', 'Audio': 'Аудио', 'Video': 'Видео', 'Best': 'Лучшее',
  'whole playlist': 'весь плейлист', 'Fragment': 'Фрагмент',
  'for editing': 'для монтажа', 'For editing': 'Для монтажа', 'from': 'с', 'to': 'до', 'end': 'конец',
  'More': 'Ещё', 'Downloads': 'Загрузки',
  'Clear finished': 'Убрать готовые',
  'Undo': 'Вернуть', 'Language': 'Язык',
  'Sign in to YouTube': 'Войти в YouTube', 'Sign out?': 'Выйти?',
  'Sign in': 'Войти', 'Retry': 'Повторить', 'Copy error': 'Копировать ошибку', 'Copied': 'Скопировано',
  "Couldn't copy": 'Не вышло', 'Show file': 'Показать файл',
  'Queued': 'В очереди', 'Downloading': 'Скачивается', 'Waiting': 'Ждём', 'Getting ready': 'Готовимся',
  'Finishing': 'Завершаем', 'Done': 'Готово', 'Already there': 'Уже есть', 'Failed': 'Ошибка', 'Already in the list': 'Уже в списке', 'Not finished': 'Не докачано',
  'Cancelled': 'Отменено', 'Waiting for setup': 'Ждём установки', 'Cancel': 'Отменить',
  'track': 'трек', 'video': 'видео', 'of': 'из', 'one file': 'одним файлом',
  'Reading the video page': 'Читаю страницу видео', 'Asking YouTube for the formats': 'Спрашиваю у YouTube форматы',
  'Picked the best format': 'Выбран лучший формат', "Passing YouTube's check": 'Прохожу проверку YouTube',
  'Downloading the picture': 'Качаю картинку', 'Downloading the sound': 'Качаю звук',
  'Joining the picture and the sound': 'Склеиваю картинку и звук', 'Adding the cover': 'Добавляю обложку',
  'Cutting out the sponsors': 'Вырезаю рекламу', 'Already in the folder': 'Уже в папке',
  'Found the album cover': 'Нашёл обложку альбома', 'Tagging the tracks': 'Подписываю треки', 'Gluing into one file': 'Склеиваю в один файл',
  'Private video.': 'Приватное видео.', 'Removed or not available.': 'Удалено или недоступно.',
  'SponsorBlock didn\'t answer: turn cutting the ads off, then Retry.': 'SponsorBlock не ответил: выключи вырезание рекламы и нажми «Повторить».',
  'Signed in. Click to sign out': 'Вход выполнен. Нажми, чтобы выйти',
  'ТЯГА is still getting ready. Sign in again once it\'s done.': 'ТЯГА ещё готовится. Войди снова, когда она будет готова.',
  "Couldn't open the sign-in window.": 'Не удалось открыть окно входа.',
  "Couldn't take the sign-in from that window. Try once more.": 'Не удалось взять вход из того окна. Попробуй ещё раз.',
  'Not signed in: the window was closed before YouTube opened with your account.': 'Вход не выполнен: окно закрыли раньше, чем YouTube открылся с твоим аккаунтом.',
  "Couldn't save the sign-in next to the program.": 'Не удалось сохранить вход рядом с программой.',
  'The fragment times look wrong. Examples: 1:20, 0:45, 1:02:03; "to" after "from".': 'Время фрагмента не похоже на правду. Примеры: 1:20, 0:45, 1:02:03; «до» позже «с».',
  'YouTube asks you to sign in: sign in, then Retry.': 'YouTube просит войти: войди и нажми «Повторить».',
  'YouTube asks you to sign in: put a fresh youtube-cookies.txt next to ТЯГА.': 'YouTube просит войти: положи свежий youtube-cookies.txt рядом с ТЯГОЙ.',
  'YouTube is limiting requests: try again later.': 'YouTube ограничивает запросы: попробуй позже.',
  'YouTube refused (403): Retry usually helps.': 'YouTube отказал (403): нажми «Повторить».',
  'ТЯГА is not responding. Start the program again.': 'ТЯГА не отвечает. Запусти программу заново.',
  "That didn't work. Try again.": 'Не получилось. Попробуй ещё раз.',
  'Nothing on the hook yet': 'На крючке пока пусто', 'Add at least one link.': 'Добавь хотя бы одну ссылку.',
  'Light theme': 'Светлая тема', 'Dark theme': 'Тёмная тема', 'Minimize': 'Свернуть',
  "Couldn't copy the file": 'Не удалось скопировать файл',
  'Edit title and author': 'Изменить название и автора', 'Title': 'Название', 'Author': 'Автор', 'Save': 'Сохранить', 'Saving': 'Сохраняю',
  'Enter a title.': 'Впиши название.',
  "Couldn't change the file. If it's open in a player, close it and try again.": 'Не удалось изменить файл. Если он открыт в плеере, закрой его и попробуй ещё раз.',
  "The file isn't there any more: it was moved or deleted.": 'Файла уже нет на месте: его перенесли или удалили.',
  'Done ✓': 'Готово ✓',
  "Nothing on the hook yet. Cast a link above.": "На крючке пусто. Закинь ссылку сверху.",
  "Paste links any way you like": "Вставляй ссылки как угодно",
  "Video quality": "Качество видео",
  "Best quality": "Лучшее качество",
  "Audio format": "Формат звука",
  "Original": "Оригинал",
  "Original YouTube audio, no conversion": "Оригинальный звук YouTube, без конвертации",
  "Converted to MP3. Plays anywhere": "В MP3. Играет везде",
  "Download only part of the video": "Скачать только часть видео",
  "A fragment is for one video at a time": "Фрагмент — только для одного видео",
  "Paste a link to a video first": "Сначала вставь ссылку на видео",
  "Only a part of it": "Скачать только кусок",
  "Reset": "Сбросить",
  "Open": "Открыть",
  "For editing: H.264 + AAC, opens in any editor. Up to 1080p: above that YouTube has only VP9": "Для монтажа: H.264 + AAC, откроется в любом редакторе. До 1080p: выше у YouTube только VP9",
  "For editing above 1080p: YouTube has no H.264 there, it comes in VP9 + AAC. Not every editor opens VP9": "Для монтажа выше 1080p: H.264 у YouTube там нет, придёт VP9 + AAC. Не каждый редактор его откроет",
  "For editing: only for video": "Для монтажа: только для видео",
  "The link starts there. Off: from the beginning": "Ссылка начинается отсюда. Выключить — скачать с начала",
  "Pin on top": "Закрепить поверх окон",
  "Unpin": "Открепить",
  "Change…": "Сменить…", "Music and Videos": "Музыка и Видео",
  'Audio goes to Music, video to Videos': 'Аудио — в «Музыку», видео — в «Видео»', 'Music': 'Музыка', 'Videos': 'Видео',
  'Pick what to download from the playlist': 'Выбрать, что скачать из плейлиста',
  'The picked videos are no longer in the playlist.': 'Выбранных видео в плейлисте больше нет.', 'Nothing picked in the playlist': 'В плейлисте ничего не выбрано',
  'Back to Music and Videos.': 'Снова в «Музыку» и «Видео».',
  "Close to tray": "Свернуть в трей",
  "Copy all files": "Копировать все файлы",
  "Clear finished. Files stay on disk": "Убрать готовые. Файлы останутся",
  "Clear the box": "Очистить поле",
  "Update": "Обновить",
  "Updating…": "Обновляюсь…",
  "Update after the downloads finish": "Обновить можно, когда закончатся загрузки",
  "There's no new version to update to.": "Новой версии для обновления нет.",
  "Wait for the downloads to finish, then update.": "Дождись конца загрузок, потом обновляй.",
  "Hide downloads list": "Скрыть список загрузок",
  "Show downloads list": "Показать список загрузок",
  "Copy file": "Копировать файл",
  "Join into one file with chapters": "Склеить в один файл с главами",
  "Split into tracks by chapters": "Разрезать на треки по главам",
  "Cut ads marked by SponsorBlock": "Вырезать рекламу по разметке SponsorBlock",
  "Checking sign-in…": "Проверяю вход…",
  "Finish signing in on the page that opened": "Заверши вход на открывшейся странице",
  "Finish signing in in the new window": "Заверши вход в новом окне",
  "Click again to sign out": "Нажми ещё раз, чтобы выйти",
  "Sign in to YouTube. Some videos need it": "Войти в YouTube. Некоторые видео без этого не скачать", 'Checking for yt-dlp updates…': 'Проверяю обновления yt-dlp…',
};
var RU_RE = [
  [/^Playlist: (.*)$/, 'Плейлист: $1'], [/^Converting to (\w+)$/, 'Конвертирую в $1'],
  [/^Waiting for YouTube · (\d+) s$/, 'YouTube просит подождать · $1 с'],
  [/^Signed in via (.+)\. Click to sign out$/, 'Вход через $1. Нажми, чтобы выйти'],
  [/^Downloads folder: (.+)$/, 'Папка загрузок: $1'],
  [/^Update to (v[\d.]+)$/, 'Обновить до $1'], [/^Restart into (v[\d.]+)$/, 'Перезапустить ТЯГУ в версии $1'],
  [/^Downloads now go to (.+)\.$/, 'Теперь файлы сохраняются в $1.'],
  [/^This doesn't look like a link: (.+)$/, 'Это не похоже на ссылку: $1'],
  [/^A YouTube Mix never ends, so only the first (\d+) videos\.$/, 'Микс YouTube бесконечный, поэтому только первые $1 видео.'],
  [/^Downloading (yt-dlp|ffmpeg|[Dd]eno)(.*)$/, function (m, n, rest) { return 'Скачиваю ' + n + Tnums(rest); }], // "… 34% (12 of 40 MB)"
  [/^Didn't see you sign in to YouTube in (.+)\. Sign in there, then click Sign in again\.$/, 'Не вижу входа в YouTube в $1. Войди там и нажми «Войти» ещё раз.'],
  [/^Could not download (\S+)\. Check your internet and restart ТЯГА\. (.*)$/, function (m, a, b) { return 'Не удалось скачать ' + a + '. Проверь интернет и перезапусти ТЯГУ. ' + T(b); }],
  [/^Download (\S+) manually and put it into the bin folder next to the program\.$/, 'Скачай $1 вручную и положи в папку bin рядом с программой.'],
  [/^Put (\S+) into PATH\.$/, 'Добавь $1 в PATH.'],
  [/^yt-dlp failed: (.*)$/, 'yt-dlp не справился: $1'],
  [/^(\S+) not found\. (.*)$/, function (m, a, b) { return a + ' не найден. ' + T(b); }],
  [/^(\d+) (?:track|video)s? (?:was|were) skipped\.\s*(.*)$/, function (m, n, rest) { return 'Пропущено: ' + n + '. ' + T(rest); }],
];
function T(s) {
  if (LANG !== 'ru' || !s) return s;
  if (Object.prototype.hasOwnProperty.call(RU, s)) return RU[s];
  for (var i = 0; i < RU_RE.length; i++) if (RU_RE[i][0].test(s)) return s.replace(RU_RE[i][0], RU_RE[i][1]);
  return s;
}
// Sizes and times as yt-dlp's numbers come: "3 MB of 5 MB", "8 MB so far", "0:02 left".
function Tnums(s) {
  if (LANG !== 'ru' || !s) return s;
  return s.replace(/ of /g, ' из ').replace(/ so far/g, ' пока').replace(/\bGB\b/g, 'ГБ').replace(/\bMB\b/g, 'МБ').replace(/\bKB\b/g, 'КБ')
    .replace(/\/s\b/g, '/с').replace(/(\d+:\d+(?::\d+)?) left/g, 'ещё $1');
}
// The page's fixed words: data-t (text), data-ph (placeholder), data-tip (hints, translated when shown).
function applyLang() {
  document.documentElement.lang = LANG;
  document.querySelectorAll('[data-t]').forEach(function (e) { e.textContent = T(e.dataset.t); });
  document.querySelectorAll('[data-ph]').forEach(function (e) { e.placeholder = T(e.dataset.ph); });
  // labels for screen readers, in the page's language too (the English one kept to start from)
  document.querySelectorAll('[aria-label]').forEach(function (e) { if (!e.dataset.al) e.dataset.al = e.getAttribute('aria-label'); e.setAttribute('aria-label', T(e.dataset.al)); });
  var b = document.getElementById('lang');
  if (b) { b.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3z"/></svg>'; b.dataset.tip = LANG === 'ru' ? 'Переключить на английский' : 'Switch to Russian'; }
}
// The theme: Windows' own until the theme button picks one; that choice is remembered (the
// tray menu reads it too).
try { var t0 = localStorage.getItem('tyaga-theme'); if (t0 === 'light' || t0 === 'dark') document.documentElement.dataset.theme = t0; } catch (e) {}
// The page is always ТЯГА's own window (a plain browser tab is no longer a mode of its own):
// its buttons minimise and close it.
['Min', 'Close'].forEach(function (b) {
  document.getElementById('w' + b).onclick = function () { act('/api/window', { text: b.toLowerCase() }); };
});
var LABEL = { queued: 'queued', running: 'downloading', done: 'done', error: 'failed', cancelled: 'cancelled' };
var state = {}, OFFLINE = 'ТЯГА is not responding. Start the program again.';

function $(id) { return document.getElementById(id); }

function el(tag, cls, text) {
  var e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
}

// Request to the server: no body — GET, with a body — POST.
function api(path, body) {
  return fetch(path, {
    method: body ? 'POST' : 'GET',
    headers: { 'x-token': TOKEN, 'content-type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  }).then(function (r) {
    if (!r.ok) throw new Error(r.status);
    return r.json();
  });
}
// A button's call to ТЯГА: a failure is said under the links box, never swallowed (AGENTS.md).
// ТЯГА gone: the "not responding" line; ТЯГА answered with an error: "That didn't work". The
// caller gets {} then, so a .then() after it still runs (and refreshes the list). The next call
// that works takes "That didn't work" away: it's no longer true.
var FAILED = "That didn't work. Try again.";
function act(path, body) {
  return api(path, body).then(function (r) {
    if ($('msg').textContent === T(FAILED)) $('msg').textContent = '';
    return r;
  }, function (e) {
    $('msg').textContent = T(/^\d+$/.test(e && e.message) ? FAILED : OFFLINE);
    return {};
  });
}

// A switch made of several buttons: returns a function that gives the selected value.
// With an argument it selects that value (used to restore the saved settings).
function segmented(id, onChange) {
  var value = $(id).querySelector('.on').dataset.v;
  function pick(b) {
    value = b.dataset.v;
    $(id).querySelectorAll('button').forEach(function (x) { x.classList.toggle('on', x === b); });
    if (onChange) onChange(value);
    save();
  }
  $(id).querySelectorAll('button').forEach(function (b) { b.onclick = function () { pick(b); }; });
  return function (v) {
    var b = v != null && $(id).querySelector('[data-v="' + v + '"]');
    if (b) pick(b);
    return value;
  };
}

// Native title tooltips are slow and tiny: turn them into the styled data-tip bubbles.
document.querySelectorAll('main [title]').forEach(function (e) {
  e.dataset.tip = e.title;
  e.removeAttribute('title');
});

// The ripple from where a control is pressed (transform and opacity only; gone in 0.6 s).
var PRESS = '.seg button,.chip,.btn,.go,.tbtn,.wbtns button';
addEventListener('pointerdown', function (e) {
  var c = e.target.closest && e.target.closest(PRESS);
  if (!c || e.button !== 0 || c.disabled || c.querySelector('input:disabled') || still()) return;
  var r = c.getBoundingClientRect(), x = e.clientX - r.left, y = e.clientY - r.top;
  var d = 2 * Math.hypot(Math.max(x, r.width - x), Math.max(y, r.height - y));
  var w = el('span', 'rip');
  w.style.width = w.style.height = d + 'px';
  w.style.left = x - d / 2 + 'px'; w.style.top = y - d / 2 + 'px';
  c.append(w);
  setTimeout(function () { w.remove(); }, 600);
});

// Hints: one bubble (#tip). It shows half a second after the mouse stops on something with a
// hint, below it, or above when there's no room below (the window ends right under the first
// card when the list is empty), and never past the window's edges. A click hides it.
(function () {
  var tip = $('tip'), on = null, timer = 0;
  function hide() { clearTimeout(timer); on = null; tip.classList.remove('on'); }
  function show(t) {
    if (t.getAttribute('aria-expanded') === 'true') return; // its drop-down is open: the hint would cover it
    var text = (t.dataset.tip || '').split('\n').map(T).join('\n');
    if (!text || !t.isConnected || !t.getClientRects().length || getComputedStyle(t).pointerEvents === 'none') return; // gone meanwhile (✕ of a row that finished)
    tip.textContent = text;
    var r = t.getBoundingClientRect(), w = tip.offsetWidth, h = tip.offsetHeight, gap = 8;
    var below = r.bottom + gap + h <= innerHeight - 4;
    var x = Math.max(8, Math.min(innerWidth - w - 8, r.left + r.width / 2 - w / 2));
    var y = below ? r.bottom + gap : Math.max(4, r.top - gap - h);
    tip.style.transition = 'none';
    tip.style.transform = 'translate(' + x + 'px,' + (y + (below ? -4 : 4)) + 'px)';
    void tip.offsetWidth;
    tip.style.transition = '';
    tip.style.transform = 'translate(' + x + 'px,' + y + 'px)';
    tip.classList.add('on');
  }
  addEventListener('mouseover', function (e) {
    var t = e.target.closest && e.target.closest('[data-tip]');
    if (t === on) return;
    hide();
    if (!t) return;
    on = t;
    timer = setTimeout(function () { if (on === t) show(t); }, 500);
  });
  window.tipNow = function (t) { hide(); on = t; show(t); };
  addEventListener('pointerdown', hide, true);
  addEventListener('keydown', hide, true);
  addEventListener('wheel', hide, { passive: true });
  document.documentElement.addEventListener('mouseleave', hide);
})();

// A double-click on a button that goes away at the first click (the editor's ×, a drop-down's
// item, ✕ on a row): the second click fell on whatever took its place (Copy file, the row under
// the drop-down, Retry) and did that too. The rest of a double-click counts only where its first
// click was (rule 1c).
(function () {
  var first = null;
  function gone(e) { return !e.isConnected || !e.getClientRects().length || getComputedStyle(e).pointerEvents === 'none'; }
  ['click', 'dblclick'].forEach(function (type) {
    addEventListener(type, function (e) {
      if (type === 'click' && e.detail <= 1) { first = e.target; return; }
      if (e.detail > 1 && first && first !== e.target && gone(first)) { e.preventDefault(); e.stopImmediatePropagation(); }
    }, true);
  });
})();

// Elements with data-for="audio" / "video" are visible only in their mode.
var mode = segmented('mode', function (m) {
  document.querySelectorAll('[data-for]').forEach(function (e) { e.hidden = e.dataset.for !== m; });
  if (window.state && window.render && state.jobs) render(); // the folder button names this mode's folder
  // The preview too: what's offered depends on audio or video ("split into tracks" is audio's;
  // it only appeared on the next redraw, a language switch moved the list by its height).
  if (window.syncBoxes) syncBoxes(); else if (window.optLabels) optLabels();
});
var format = segmented('format', function () { closeFly(); optLabels(); });
var quality = segmented('quality', function () { closeFly(); optLabels(); });
// The switches that stay the same from link to link are remembered in this browser (audio
// or video, the format, the quality, "for editing"). Storage may be unavailable (private
// mode), then they just start from the defaults.
var restoring = true;
function save() {
  if (restoring) return;
  var s = { mode: mode(), format: format(), quality: quality(), edit: $('edit').checked };
  try { localStorage.setItem('tyaga', JSON.stringify(s)); } catch (e) {}
}
function restore() {
  var s = null;
  try { s = JSON.parse(localStorage.getItem('tyaga')); } catch (e) {}
  if (s) {
    mode(s.mode); format(s.format); quality(s.quality);
    if (typeof s.edit === 'boolean') $('edit').checked = s.edit;
  }
  restoring = false;
}
$('edit').addEventListener('change', save);

// What each link is (inspect.go), and the options that go with it. Every link in the box
// gets a line under it: its picture, its title, what's in it, and only the switches that make
// sense for it, already set the sensible way:
// - a video inside a playlist: "only this video" or "the whole playlist";
// - audio of an album uploaded as one video (music with 3 chapters or more): split into
//   tracks, on; other videos with chapters: offered, off;
// - ads that SponsorBlock knows of: cut them, on; none known: nothing to switch;
// - a whole playlist: as one file, off.
// What's set by hand for a link stays (picks). The rest (format, quality, a fragment, for
// editing) is under "More", for all the links.
var facts = {}, picks = {}, pvRows = {}, lookT = 0, TIMES = ['cutFrom', 'cutTo'];
function tr(en, ru) { return LANG === 'ru' ? ru : en; }
function isListLink(l) { return /youtube\.com\/(playlist\?|@|channel\/|c\/|user\/)/.test(l); }
// A link's preview fills in as fast as each part can be had: the picture at once (its address
// is the video's id), the title and channel in a moment (YouTube's oEmbed, /api/peek), the rest
// (length, chapters, qualities, ads) when yt-dlp has looked: that takes seconds, 2.5 of them
// just for it to start. At most LOOKS of those at a time, in the order pasted: ten at once
// made each slower and took every connection the page has to ТЯГА (the owner: it choked).
var LOOKS = 4, looking = 0, toLook = [];
function look(link) {
  var was = facts[link];
  if (was && was.dropped) { delete was.dropped; toLook.push(link); nextLook(); return; } // pasted again: looked up after all
  if (was) return;
  facts[link] = { looking: true, id: ytIds(link).v };
  api('/api/peek', { text: link }).then(function (p) {
    var f = facts[link];
    if (!f || !f.looking || !p.title) return;
    f.title = p.title; f.channel = p.channel;
    syncBoxes();
  }, function () {});
  toLook.push(link);
  nextLook();
}
function nextLook() {
  while (looking < LOOKS && toLook.length) (function (link) {
    looking++;
    var done = function (f) { looking--; facts[link] = f; syncBoxes(); nextLook(); };
    var failed = function () { var was = facts[link] || {}; done({ failed: true, id: was.id, title: was.title, channel: was.channel }); }; // what the preview had stays
    api('/api/inspect', { text: link }).then(function (f) { if (f.error) failed(); else done(f); }, failed);
  })(toLook.shift());
}
function plan(link, m) {
  var f = facts[link] || { looking: true }, p = picks[link] || {}, audio = (m || mode()) === 'audio';
  var kind = f.kind || (isListLink(link) ? 'list' : /[?&]list=/.test(link) ? 'inlist' : 'video');
  var o = { kind: kind, whole: kind === 'list' || (kind === 'inlist' && !!p.whole) };
  var junk = audio && f.offtopic >= 20; // music: talking and intros SponsorBlock knows of
  o.canSplit = audio && !o.whole && f.chapters >= 2;
  o.split = o.canSplit && (p.split !== undefined ? p.split : !!(f.music && f.chapters >= 3));
  o.canAds = !o.whole && (f.ads > 0 || junk);
  // Not known (still looking, couldn't look, a playlist): cutting stays on, it only cuts what's known.
  o.sponsors = o.canAds ? (p.sponsors !== undefined ? p.sponsors : true) : !(f.ads === 0 && !junk);
  o.canMerge = o.whole;
  o.merge = o.whole && !!p.merge;
  // Which of a playlist's videos: all of them unless some were unticked (trkChip). items: the rest,
  // as yt-dlp's --playlist-items takes them ("1-3,5"); empty when it's all of them.
  var n = o.whole && f.entries ? f.entries.length : 0;
  o.canPick = n >= 2;
  o.off = o.canPick && p.off ? p.off : [];
  o.picked = n - o.off.length;
  o.items = o.off.length ? pickRanges(n, o.off) : '';
  return o;
}
function pickRanges(n, off) {
  var out = [], from = 0;
  for (var i = 1; i <= n + 1; i++) {
    var on = i <= n && off.indexOf(i) < 0;
    if (on && !from) from = i;
    if (!on && from) { out.push(from === i - 1 ? '' + from : from + '-' + (i - 1)); from = 0; }
  }
  return out.join(',');
}
function clockOf(s) { s = Math.round(s || 0); var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60; return (h ? h + ':' + pad(m) : m) + ':' + pad(s % 60); }
function plural(n, one, few, many) { var a = n % 10, b = n % 100; return a === 1 && b !== 11 ? one : a >= 2 && a <= 4 && (b < 12 || b > 14) ? few : many; }
function pvFacts(f, o) {
  if (f.looking) return tr('Looking at the link…', 'Смотрю, что за ссылка…');
  if (f.failed) return tr("Couldn't look it up: it'll download with the usual settings", 'Не вышло посмотреть: скачаю с обычными настройками');
  var bits = [], b = pvSize(f, o);
  if (b) bits.push(sizeText(b));
  if (o.kind === 'list') bits.push(tr('Playlist · ' + f.listCount + ' videos', 'Плейлист · ' + f.listCount + ' видео'));
  else {
    if (f.duration && !f.id) bits.push(clockOf(f.duration)); // (with a picture, the length is on it)
    if (f.chapters >= 2) bits.push(tr(f.chapters + ' chapters', f.chapters + ' ' + plural(f.chapters, 'глава', 'главы', 'глав')));
    if (f.ads > 0) bits.push(tr(f.ads + (f.ads === 1 ? ' ad' : ' ads') + ' inside', f.ads + ' ' + plural(f.ads, 'рекламная вставка', 'рекламные вставки', 'рекламных вставок')));
  }
  return bits.join(' · ');
}
// How big the file will be, from what yt-dlp says of the video's formats (size.go) and what's
// picked: audio or video, the format, the quality, for editing; a fragment is that part of it, cut
// ads take their length off. 0: not known (a whole playlist is looked at only as a list).
function pvSize(f, o) {
  var s = f.sizes, d = f.duration;
  if (!s || !d || o.whole) return 0;
  var audio = mode() === 'audio', b = s[audio ? (format() === 'mp3' ? 'mp3' : 'm4a') : ($('edit').checked ? 'e' : 'v') + qualityShown()];
  if (!b) return 0;
  if (cutOn() && linksIn($('links').value).length === 1) { var e = trimEnds(d); return b * (e[1] - e[0]) / d; }
  if (o.sponsors) b *= Math.max(0, d - (f.adsSec || 0) - (audio && f.offtopic || 0)) / d;
  return b;
}
// "≈ 48 MB", "≈ 4.2 MB", "≈ 1.3 GB" (MB as yt-dlp counts them, 1024 × 1024).
function sizeText(b) {
  var mb = b / 1048576;
  return '≈ ' + Tnums(mb >= 1000 ? (mb / 1024).toFixed(1) + ' GB' : (mb >= 10 ? Math.round(mb) : mb.toFixed(1)) + ' MB');
}
// The sizes follow the switches (the quality, the format, the fragment's handles) as they change.
function pvSizes() {
  Object.keys(pvRows).forEach(function (l) { var f = facts[l]; if (f) setText(pvRows[l].f, pvFacts(f, plan(l))); });
}
// A switch in a preview line: a chip, on or off.
function pvChip(on, text, tip, flip) {
  var b = el('button', 'chip' + (on ? ' on' : ''));
  b.type = 'button';
  b.setAttribute('aria-pressed', on);
  b.append(el('span', '', text));
  if (tip) b.dataset.tip = tip;
  b.onclick = flip;
  return b;
}
var ICON = {
  queued: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8"/><path d="M12 8v4l3 2"/></svg>',
  // Failed: ТЯГА's fish, belly up, RIP (what the fishing line showed when it happened).
  error: '<svg viewBox="0 0 24 24"><g transform="translate(12.5 14.5) scale(1 -1)"><ellipse rx="5.6" ry="4.8"/><path d="M-4.2 0L-8.2-4.1Q-7.2 0-8.2 4.1Z"/><circle cx="3.2" cy="-1.4" r=".6" fill="currentColor"/></g><text x="12" y="6.4" text-anchor="middle" font-size="5.2" font-weight="700" fill="currentColor" stroke="none" font-family="system-ui,sans-serif">RIP</text></svg>',
  cancelled: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8"/><path d="M9 9l6 6M15 9l-6 6"/></svg>',
  audio: '<svg viewBox="0 0 24 24"><path d="M9 18V6l10-2v12"/><circle cx="6.5" cy="18" r="2.5"/><circle cx="16.5" cy="16" r="2.5"/></svg>',
  video: '<svg viewBox="0 0 24 24"><rect x="3" y="6" width="18" height="12" rx="2"/><path d="M10 9.5v5l4.5-2.5z"/></svg>',
  list: '<svg viewBox="0 0 24 24"><path d="M4 6h11M4 11h11M4 16h7"/><path d="M17 13.5v6l4.5-3z"/></svg>',
  retry: '<svg viewBox="0 0 24 24"><path d="M4 12a8 8 0 1 0 2.5-5.8M4 4v5h5"/></svg>',
  folder: '<svg viewBox="0 0 24 24"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>',
  cancel: '<svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg>',
  copy: '<svg viewBox="0 0 24 24"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></svg>',
  user: '<svg viewBox="0 0 24 24"><circle cx="12" cy="8.5" r="3.5"/><path d="M5 19.5c1.2-3.3 3.9-5 7-5s5.8 1.7 7 5"/></svg>',
  check: '<svg viewBox="0 0 24 24"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>',
  edit: '<svg viewBox="0 0 24 24"><path d="M4 20h4L19 9l-4-4L4 16zM13 7l4 4"/></svg>',
  // The states, all in one style: a circle with what it means inside.
  sDone: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M8 12.3l2.8 2.8L16.2 9.5"/></svg>',
  sFailed: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M9.2 9.2l5.6 5.6M14.8 9.2l-5.6 5.6"/></svg>',
  sQueued: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M12 7.5V12l3 2"/></svg>',
  sCancelled: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M8.5 15.5l7-7"/></svg>',
  sDownloading: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M12 7.5v8M8.5 12.5l3.5 3.5 3.5-3.5"/></svg>',
  sWaiting: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M10 9v6M14 9v6"/></svg>',
  sFinishing: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M8 12h.01M12 12h.01M16 12h.01"/></svg>',
};
function renderPv() {
  var links = linksIn($('links').value), box = $('pv'), seen = {};
  // Looked up once the box is still for a moment: typing a link by hand doesn't look up every half of it.
  clearTimeout(lookT);
  if (links.some(function (l) { return !facts[l]; })) lookT = setTimeout(function () { linksIn($('links').value).forEach(look); }, 400);
  links.forEach(function (link, i) {
    var f = facts[link] || { looking: true }, o = plan(link), r = pvRows[link];
    seen[link] = 1;
    if (!r) {
      r = pvRows[link] = { el: el('div', 'pvi'), pic: el('div', 'pvp'), t: el('div', 'pvt'), ch: el('div', 'pvch'), f: el('div', 'pvf'), c: el('div', 'pvc'), k: el('div', 'trkp') };
      var b = el('div', 'pvb');
      b.append(r.t, r.ch, r.f, r.c);
      r.el.append(r.pic, b, r.k);
    }
    if (box.children[i] !== r.el) box.insertBefore(r.el, box.children[i] || null);
    var key = JSON.stringify([LANG, mode(), f, o, $('cutFrom').value, links.length]);
    if (r.key === key) return;
    r.key = key;
    r.el.classList.toggle('looking', !!f.looking);
    var pic = f.id && o.kind !== 'list' ? 'https://i.ytimg.com/vi/' + f.id + '/mqdefault.jpg' : '';
    var icon = o.kind === 'list' ? 'list' : mode() === 'audio' ? 'audio' : 'video';
    if (r.picSrc !== pic || r.icon !== icon) {
      r.picSrc = pic; r.icon = icon;
      r.pic.innerHTML = ICON[icon];
      if (pic) { var im = new Image(); im.onload = function () { if (r.picSrc === pic) { r.pic.innerHTML = ''; r.pic.append(im); if (r.durT) r.pic.append(el('i', '', r.durT)); } }; im.src = pic; }
    }
    // its length on the picture, like YouTube
    r.durT = o.kind !== 'list' && f.duration ? clockOf(f.duration) : '';
    var di = r.pic.querySelector('i');
    if (r.durT && r.pic.querySelector('img')) { if (!di) r.pic.append(di = el('i')); setText(di, r.durT); } else if (di) di.remove();
    // The channel's name alone: a grey person in front of it read as a missing picture (the owner).
    r.ch.innerHTML = '';
    if (f.channel && o.kind !== 'list') r.ch.append(el('span', '', f.channel));
    r.ch.hidden = !r.ch.firstChild;
    setText(r.t, o.kind === 'list' ? (f.listTitle || link) : (f.title || link.replace(/^https?:\/\/(www\.)?/, '')));
    setText(r.f, pvFacts(f, o));
    r.c.innerHTML = '';
    var set = function (k, v) { picks[link] = picks[link] || {}; picks[link][k] = v; syncBoxes(); };
    if (o.kind === 'inlist' && !f.looking) {
      var seg = el('div', 'seg pvseg');
      [[false, tr('Only this video', 'Только это видео')], [true, tr('Whole playlist · ' + f.listCount, 'Весь плейлист · ' + f.listCount)]].forEach(function (c) {
        var b = el('button', o.whole === c[0] ? 'on' : '', c[1]);
        b.type = 'button';
        b.onclick = function () { set('whole', c[0]); };
        seg.append(b);
      });
      r.c.append(seg);
    }
    if (o.canPick) r.c.append(trkChip(link, f, o, r));
    if (o.canSplit) r.c.append(pvChip(o.split, tr('Split into ' + f.chapters + ' tracks', 'Разбить на ' + f.chapters + ' ' + plural(f.chapters, 'трек', 'трека', 'треков')),
      'Split into tracks by chapters', function () { set('split', !o.split); }));
    if (o.canAds) r.c.append(pvChip(o.sponsors, f.ads > 0 ? tr('Cut the ads (' + clockOf(f.adsSec) + ')', 'Вырезать рекламу (' + clockOf(f.adsSec) + ')')
      : tr('Cut the non-music parts (' + clockOf(f.offtopic) + ')', 'Вырезать не-музыку (' + clockOf(f.offtopic) + ')'),
      'Cut ads marked by SponsorBlock', function () { set('sponsors', !o.sponsors); }));
    if (o.canMerge) r.c.append(pvChip(o.merge, tr('As one file', 'Одним файлом'), 'Join into one file with chapters', function () { set('merge', !o.merge); }));
    // A link with a time in it (YouTube's Share → "Start at"): the fragment starts there, said
    // here and switched off in one click.
    var ls = links.length === 1 && !o.whole ? linkStart(link) : 0;
    if (ls > 0) r.c.append(pvChip($('cutFrom').value === clockOf(ls), tr('From ' + clockOf(ls) + ', as in the link', 'С ' + clockOf(ls) + ', как в ссылке'),
      'The link starts there. Off: from the beginning', function () {
        $('cutFrom').value = $('cutFrom').value === clockOf(ls) ? '' : clockOf(ls);
        optLabels(); renderPv();
      }));
    // The row of switches keeps its place in both modes when the other mode has some ("split into
    // tracks" is audio's): switching audio and video never changes the window's height (rule 1b).
    if (!o.canPick && r.open) trkOpen(link, false, true);
    if (r.open) trkSync(link);
    var oo = plan(link, mode() === 'audio' ? 'video' : 'audio');
    r.c.hidden = !r.c.firstChild && !(oo.canSplit || oo.canAds);
    r.c.style.minHeight = !r.c.firstChild && !r.c.hidden ? '28px' : '';
  });
  Object.keys(pvRows).forEach(function (l) { if (!seen[l]) { pvRows[l].el.remove(); delete pvRows[l]; } });
  box.hidden = !links.length;
  if (links.length) endFoldPv();
  trkHold();
  capPv();
  $('empty').hidden = !!links.length || !document.body.classList.contains('solo');
}
// A playlist's videos, to untick the ones not wanted (the owner). "All tracks ▾" comes first in
// its preview's row, "As one file" right after it (both about this playlist; pushed to the row's
// end it left a hole between them), and opens the list right under the preview, inside it: it
// stays with its playlist however many links there are, and the previews' box scrolls as it does
// anyway. Six rows in sight, the rest scroll. Ticking redraws the chip;
// the list itself stays as it is (and where it's scrolled to).
function trkChip(link, f, o, r) {
  var n = f.entries.length, b = el('button', 'chip pick' + (o.picked < n ? ' on' : ''));
  b.type = 'button';
  b.setAttribute('aria-expanded', !!r.open);
  // One width whatever it says, in either language and mode: a new count never moves or wraps the row.
  var words = el('span', 'tw');
  words.append(el('span', '', o.picked < n ? tr(o.picked + ' of ' + n, o.picked + ' из ' + n) : mode() === 'audio' ? tr('All tracks', 'Все треки') : tr('All videos', 'Все видео')));
  ['All tracks', 'Все треки', 'All videos', 'Все видео', n + ' of ' + n, n + ' из ' + n].forEach(function (t) { words.append(el('span', 'ghost', t)); });
  b.append(words);
  b.insertAdjacentHTML('beforeend', '<svg class="chev" viewBox="0 0 24 24"><path d="m7 10 5 5 5-5"/></svg>');
  b.dataset.tip = 'Pick what to download from the playlist';
  b.onclick = function () { trkOpen(link, !pvRows[link].open); };
  return b;
}
function trkName(e) {
  return e.title === '[Private video]' ? tr('Private video', 'Закрытое видео') : e.title === '[Deleted video]' ? tr('Deleted video', 'Удалённое видео') : e.title || '—';
}
// The list's rows, built when it first opens (and again if the playlist was looked at again).
function trkFill(link, r) {
  var es = facts[link].entries, inner = el('div', 'trkin'), head = el('div', 'fh'), list = el('div', 'trks');
  r.kFor = es;
  var all = el('button', 'lnk tw');
  all.type = 'button';
  all.append(el('span'), el('span', 'ghost'));
  all.onclick = function () { var off = (picks[link] || {}).off || []; trkSet(link, off.length ? [] : es.map(function (e, i) { return i + 1; })); };
  head.append(el('b', 'trv'), all);
  es.forEach(function (e, i) {
    var b = el('button', 'trk' + (e.gone ? ' gone' : ''));
    b.type = 'button';
    b.append(el('i', 'ck'), el('span', 'tn', i + 1), el('span', 'cn', trkName(e)), el('span', 'ct', e.dur ? clockOf(e.dur) : ''));
    b.onclick = function () {
      var off = ((picks[link] || {}).off || []).slice(), k = off.indexOf(i + 1);
      if (k < 0) off.push(i + 1); else off.splice(k, 1);
      trkSet(link, off.sort(function (a, z) { return a - z; }));
    };
    list.append(b);
  });
  // The arrows step through the rows, as in a list.
  list.addEventListener('keydown', function (e) {
    if (!/^(ArrowDown|ArrowUp|Home|End)$/.test(e.key)) return;
    var rows = [].slice.call(list.children), i = rows.indexOf(document.activeElement);
    e.preventDefault();
    i = e.key === 'Home' ? 0 : e.key === 'End' ? rows.length - 1 : Math.max(0, Math.min(rows.length - 1, i + (e.key === 'ArrowDown' ? 1 : -1)));
    rows[i].focus();
  });
  inner.append(head, list);
  r.k.innerHTML = '';
  r.k.append(inner);
  trkSync(link);
}
function trkSet(link, off) {
  picks[link] = picks[link] || {};
  picks[link].off = off;
  syncBoxes();
}
// The rows' ticks and the header's words, from picks.
function trkSync(link) {
  var r = pvRows[link], f = facts[link];
  if (!r || !f || !f.entries || r.kFor !== f.entries) return;
  var off = (picks[link] || {}).off || [], n = f.entries.length;
  r.k.querySelectorAll('.trk').forEach(function (b, i) { var on = off.indexOf(i + 1) < 0; b.classList.toggle('on', on); b.setAttribute('aria-pressed', on); });
  setText(r.k.querySelector('.trv'), tr(n - off.length + ' of ' + n + ' picked', 'Выбрано ' + (n - off.length) + ' из ' + n));
  var sw = r.k.querySelectorAll('.lnk>span'), none = !off.length;
  setText(sw[0], none ? tr('Untick all', 'Снять все') : tr('Tick all', 'Выбрать все'));
  setText(sw[1], none ? tr('Tick all', 'Выбрать все') : tr('Untick all', 'Снять все'));
}
// Opens and closes by sliding (0.2 s); the window grows at once and shrinks once it's closed.
function trkOpen(link, on, now) {
  var r = pvRows[link], f = facts[link];
  if (!r || !!r.open === on) return;
  r.open = on;
  if (on && r.kFor !== f.entries) trkFill(link, r);
  var chip = r.c.querySelector('.chip.pick');
  if (chip) chip.setAttribute('aria-expanded', on);
  clearTimeout(r.kT);
  var done = function () { r.k.classList.remove('moving'); trkHold(); capPv(); fitLater(); };
  trkHold(on);
  if (now || still()) { r.k.classList.toggle('open', on); return done(); }
  r.k.classList.add('moving');
  void r.k.offsetHeight;
  r.k.classList.toggle('open', on);
  capPv();
  r.kT = setTimeout(done, 230);
}
// With nothing in the list the preview sits in the middle of its area; a list opening under it
// would push it up as the area outgrows its least height. While one is open (or sliding) the
// preview is held where it was, and goes back to the middle once none is.
function trkHold(opening) {
  var area = $('area'), held = !!area.style.paddingTop;
  if (opening && !held && document.body.classList.contains('solo')) {
    var top = $('pv').offsetTop;
    area.style.justifyContent = 'flex-start';
    area.style.paddingTop = top + 'px';
  } else if (!opening && held && !$('pv').querySelector('.trkp.open,.trkp.moving')) area.style.justifyContent = area.style.paddingTop = '';
}
// Three previews in sight at most and the top of the fourth, so it's plain there are more: the
// rest scroll inside the box (the owner: ten links made the window as tall as the screen, and
// "and 4 more" hid them). Every link gets its preview, scrolled to.
function capPv() {
  var box = $('pv'), it = box.querySelectorAll('.pvi');
  var cap = it.length > 3 && !box.hidden ? Math.ceil(it[2].offsetTop + it[2].offsetHeight - it[0].offsetTop + 30) + 'px' : '';
  if (box.style.maxHeight !== cap) { box.style.maxHeight = cap; fitLater(); }
}
// The drop-downs follow the links: a fragment is for one video; the qualities are the ones
// that video has (the rest hidden).
// The time a YouTube link starts at: ?t=90, t=90s, t=1m30s, t=1h2m3s (or start=90), in seconds.
var fromLink = {};
function linkStart(link) {
  var t = '';
  try { var u = new URL(link); t = u.searchParams.get('t') || u.searchParams.get('start') || ''; } catch (e) { return 0; }
  if (/^\d+s?$/.test(t)) return parseInt(t, 10);
  var m = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/.exec(t);
  return t && m ? (+m[1] || 0) * 3600 + (+m[2] || 0) * 60 + (+m[3] || 0) : 0;
}
function cutOn() { return TIMES.some(function (id) { return $(id).value !== ''; }); }
function topHeight() {
  var links = linksIn($('links').value), f = links.length === 1 && facts[links[0]];
  return f && f.heights && f.heights.length ? f.heights[0] : 0;
}
function syncBoxes() {
  var links = linksIn($('links').value), one = links.length === 1 ? plan(links[0]) : null;
  var canCut = !!(one && !one.whole); // a part of one video: no link, nothing to cut (the owner)
  // Several links: Fragment stays where it is, greyed out (it vanishing made the buttons after it jump).
  $('cutB').setAttribute('aria-disabled', !canCut); // (not disabled: its hint still shows under the mouse)
  $('cutB').dataset.canCut = canCut ? '1' : '';
  if (!canCut && flyOpen && flyOpen.btn === $('cutB')) closeFly();
  if (!canCut && cutOn()) TIMES.forEach(function (id) { $(id).value = ''; });
  // A link with a time in it starts the fragment there, once (cleared by hand, it stays cleared).
  if (one && canCut) {
    var ls = linkStart(links[0]);
    if (ls > 0 && !fromLink[links[0]]) { fromLink[links[0]] = true; if (!cutOn()) $('cutFrom').value = clockOf(ls); }
  }
  var top = topHeight(), shown = qualityShown();
  document.querySelectorAll('#quality button').forEach(function (b) {
    var h = +b.dataset.v;
    // Only what this video has (the owner: greyed-out ones were noise); with no link, several or
    // a playlist nothing is known, so all of them.
    b.hidden = !!(top && h && h > top);
    b.classList.toggle('on', b.dataset.v === shown);
  });
  optLabels();
  renderPv();
}
// The quality as this video gets it: one picked higher than the video goes shows as Best (that's
// what it downloads: the best up to the pick), but stays picked and saved for the next video.
// Saving Best here lost the pick for good, and the next video came in 4K.
function qualityShown() {
  var q = quality(), top = topHeight();
  return top && +q > top ? '0' : q;
}
// What each drop-down shows: what's picked now.
function optLabels() {
  var q = qualityShown(), top = topHeight();
  setText($('qualT'), q === '0' ? T('Best') : q + 'p'); // narrow: the short word
  setText($('qBest'), T('Best') + (top ? ' (' + top + 'p)' : ''));
  setText($('fmtT'), format() === 'mp3' ? 'MP3' : T('Original'));
  // The icons alone (the owner): the picked value is in the hint. They look the same whatever is
  // picked (lighting up a changed one was tried in build 15: the owner said no).
  $('qualB').dataset.tip = 'Video quality\n' + (q === '0' ? 'Best' : q + 'p');
  $('fmtB').dataset.tip = 'Audio format\n' + (format() === 'mp3' ? 'MP3' : 'Original');
  var on = cutOn(), lk = linksIn($('links').value), ff = lk.length === 1 && facts[lk[0]], dur = ff && ff.duration ? Math.round(ff.duration) : 0;
  $('cutTo').placeholder = dur ? clockOf(dur) : '–';
  $('cutOff').hidden = !cutOn(); // nothing to reset until a part is set
  renderChaps(ff && ff.parts && ff.parts.length >= 2 ? ff.parts : [], dur);
  renderTrim(dur);
  $('cutB').classList.toggle('on', on);
  var part = (timeOf('cutFrom') || '0:00') + '–' + (timeOf('cutTo') || (dur ? clockOf(dur) : '…'));
  setText($('cutT'), on ? part : T('Fragment'));
  $('cutB').dataset.tip = !$('cutB').dataset.canCut ? (linksIn($('links').value).length ? 'A fragment is for one video at a time' : 'Paste a link to a video first')
    : on ? 'Only a part of it' + '\n' + part : 'Download only part of the video';
  $('editB').setAttribute('aria-pressed', $('edit').checked);
  // In audio it stays in its place, greyed out (hidden, it left a hole in the row: build 19);
  // it says why in its hint. Nothing moves when switching.
  var vid = mode() === 'video';
  $('editB').setAttribute('aria-disabled', vid ? 'false' : 'true');
  // Above 1080p YouTube has no H.264: the quality picked wins, in VP9 (videoCodec in jobs.go).
  $('editB').dataset.tip = !vid ? 'For editing: only for video' : $('edit').checked && +q > 1080 ? 'For editing above 1080p: YouTube has no H.264 there, it comes in VP9 + AAC. Not every editor opens VP9' : 'For editing: H.264 + AAC, opens in any editor. Up to 1080p: above that YouTube has only VP9';
  if (!vid) $('editB').setAttribute('aria-pressed', 'false');
  pvSizes();
}
// Drop-downs: one open at a time; under the button, or above it when there's no room below in
// the window (the window never grows for one); at the right edge they open leftwards.
var flyOpen = null;
// Closing rolls it back up into its button (0.1 s), then it's hidden and the card's clip closes;
// going straight to another drop-down (now = true) hides it at once, as menus do.
function closeFly(now) {
  if (!flyOpen) return;
  var fly = flyOpen.fly, btn = flyOpen.btn, card = document.querySelector('.card.form');
  btn.setAttribute('aria-expanded', 'false');
  flyOpen = null;
  // Picked from it by keyboard: the focus goes back to its button, not to nowhere.
  if (fly.contains(document.activeElement)) btn.focus();
  var done = function () { fly.classList.remove('out'); fly.hidden = true; if (!flyOpen) card.style.clipPath = ''; };
  clearTimeout(fly.closing);
  if (now || still()) return done();
  fly.classList.add('out');
  fly.closing = setTimeout(done, 110);
}
// Over the list, the top card is clipped at its bottom edge (its shadow would darken the list's
// top). An open drop-down hangs out of it: the clip opens only where the drop-down is, so the
// card's shadow still doesn't fall on the list (turning the clip off darkened the seam).
function clipFor(fly) {
  var card = document.querySelector('.card.form');
  if ($('jobsCard').hidden) return;
  var c = card.getBoundingClientRect(), f = fly.getBoundingClientRect();
  var H = c.height, l = f.left - c.left - 14, r = f.right - c.left + 14, b = f.bottom - c.top + 34;
  if (b <= H) return;
  card.style.clipPath = 'polygon(-40px -40px,' + (c.width + 40) + 'px -40px,' + (c.width + 40) + 'px ' + H + 'px,' + r + 'px ' + H + 'px,' + r + 'px ' + b + 'px,' + l + 'px ' + b + 'px,' + l + 'px ' + H + 'px,-40px ' + H + 'px)';
}
// The items of a list drop-down (quality, format, the folder menu) that can be stepped through.
function flyItems(fly) { return [].filter.call(fly.querySelectorAll('button'), function (b) { return !b.hidden && !b.disabled && b.offsetParent; }); }
function openFly(btn, fly, byKey) {
  closeFly(true);
  // One at a time: another one still rolling up goes at once (as going straight to it does).
  document.querySelectorAll('.opts .fly.out').forEach(function (o) { if (o !== fly) { clearTimeout(o.closing); o.classList.remove('out'); o.hidden = true; } });
  $('tip').classList.remove('on');
  clearTimeout(fly.closing); // opened again while rolling up: it unrolls from where it is
  if (fly.classList.contains('out')) { fly.classList.remove('out'); fly.style.animation = 'none'; void fly.offsetWidth; fly.style.animation = ''; }
  fly.classList.remove('up', 'end');
  fly.style.left = '';
  fly.hidden = false;
  // The picked chapter in view (the list shows three at a time).
  var lit = fly.querySelector('.chap.on');
  if (lit) lit.parentNode.scrollTop = lit.offsetTop - lit.parentNode.offsetTop - 6;
  var r = fly.getBoundingClientRect(), b = btn.getBoundingClientRect();
  // Its right edge: the card's (the window may be wider than the card, and a drop-down sticking
  // out of the card's side looked broken in a narrow window).
  var edge = Math.min(innerWidth, document.querySelector('.card.form').getBoundingClientRect().right) - 8;
  if (r.right > edge) {
    fly.classList.add('end');
    // A narrow window: neither under its left edge nor its right one fits. Pull it in from the right.
    if (fly.getBoundingClientRect().left < 8) { fly.classList.remove('end'); fly.style.left = (edge - r.width - r.left) + 'px'; }
  }
  // Where ТЯГА's window really ends: under its last card (a browser's page may go on further).
  var cards = [].filter.call(document.querySelectorAll('main>.card'), function (c) { return !c.hidden && c.offsetParent; });
  var bottom = Math.min(innerHeight, cards.length ? cards[cards.length - 1].getBoundingClientRect().bottom : innerHeight);
  if (r.bottom > bottom - 12 && b.top - r.height - 8 >= 4) fly.classList.add('up');
  clipFor(fly);
  btn.setAttribute('aria-expanded', 'true');
  flyOpen = { btn: btn, fly: fly };
  var first = fly.querySelector('input,button.on,button:not(:disabled)');
  if (first && fly.id === 'cutFly') first.focus();
  // Opened by keyboard: the focus on what's picked (or the first item), so the arrows work.
  else if (byKey) { var items = flyItems(fly); (fly.querySelector('button.on:not([hidden])') || items[0] || btn).focus(); }
}
[['qualB', 'qualFly'], ['fmtB', 'fmtFly'], ['cutB', 'cutFly'], ['dest', 'destMenu']].forEach(function (p) {
  $(p[0]).onclick = function (e) {
    e.stopPropagation();
    if (this.getAttribute('aria-disabled') === 'true') return;
    if (flyOpen && flyOpen.btn === $(p[0])) closeFly(); else openFly($(p[0]), $(p[1]), e.detail === 0); // detail 0: Enter or Space
  };
});
addEventListener('click', function (e) { if (flyOpen && !flyOpen.fly.contains(e.target)) closeFly(); });
addEventListener('keydown', function (e) {
  if (e.key === 'Escape' && flyOpen) { var b = flyOpen.btn; closeFly(); b.focus(); return; }
  // In a list drop-down, as in a Windows menu: the arrows step through it, Home and End jump to
  // its ends (the fragment's has fields and a slider of its own, the arrows are theirs).
  if (!flyOpen || flyOpen.fly.id === 'cutFly' || !/^(ArrowDown|ArrowUp|Home|End)$/.test(e.key)) return;
  var items = flyItems(flyOpen.fly), i = items.indexOf(document.activeElement);
  if (!items.length) return;
  e.preventDefault();
  i = e.key === 'Home' ? 0 : e.key === 'End' ? items.length - 1
    : i < 0 ? 0 : (i + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
  items[i].focus();
});
// The focus leaves an open drop-down by keyboard (Tab past it): it closes, as a click elsewhere
// does. Only keyboard focus (:focus-visible): a press on another drop-down's button focuses it
// before its click, and closing here would roll the first one up instead of switching at once.
addEventListener('focusin', function (e) {
  if (flyOpen && !flyOpen.fly.contains(e.target) && e.target !== flyOpen.btn && e.target.matches(':focus-visible')) closeFly();
});
addEventListener('resize', function () { closeFly(true); optLabels(); });
$('editB').onclick = function () { if (this.getAttribute('aria-disabled') === 'true') return; $('edit').checked = !$('edit').checked; $('edit').dispatchEvent(new Event('change')); };
$('cutOff').onclick = function () { TIMES.forEach(function (id) { $(id).value = ''; }); optLabels(); closeFly(); };
$('edit').addEventListener('change', optLabels);
$('links').addEventListener('input', syncBoxes);
restore();
syncBoxes();

// Fragment times: one field each (the owner: four counters made the drop-down big). "1:30",
// "1:02:03", or digits alone: up to two are seconds ("90" = 1:30), more end in the seconds
// ("130" = 1:30). Written back as a clock when the field is left or Enter is pressed;
// arrows step a second, Shift + arrow ten.
function pad(n) { return (n < 10 ? '0' : '') + n; }
function secsOf(v) {
  v = String(v || '').trim().replace(/[.,;\s]+/g, ':');
  if (!v) return null;
  if (/^\d+$/.test(v)) return v.length <= 2 ? +v : +v.slice(0, -2) * 60 + +v.slice(-2);
  if (!/^\d+(:\d{1,2}){1,2}$/.test(v)) return NaN;
  return v.split(':').reduce(function (a, x) { return a * 60 + +x; }, 0);
}
function tidy(id) {
  var n = secsOf($(id).value);
  $(id).value = n === null || isNaN(n) ? '' : clockOf(n);
}
TIMES.forEach(function (id) {
  $(id).addEventListener('change', function () { tidy(id); optLabels(); });
  $(id).addEventListener('input', optLabels);
  $(id).addEventListener('keydown', function (e) {
    if (e.key === 'Enter') { e.preventDefault(); tidy(id); closeFly(); optLabels(); return; }
    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return;
    e.preventDefault();
    var n = secsOf($(id).value) || 0;
    $(id).value = clockOf(Math.max(0, (isNaN(n) ? 0 : n) + (e.shiftKey ? 10 : 1) * (e.key === 'ArrowUp' ? 1 : -1)));
    optLabels();
  });
});
// The slider: the whole video as a strip, the part to download between two handles, what's
// picked written in the drop-down's header (the owner: no typing times, no frame pictures). The
// time fields stay as the state, and are shown only when the video's length isn't known.
function trimDur() { var lk = linksIn($('links').value), ff = lk.length === 1 && facts[lk[0]]; return ff && ff.duration ? ff.duration : 0; }
function trimEnds(dur) {
  var a = secsOf($('cutFrom').value), z = secsOf($('cutTo').value);
  a = a === null || isNaN(a) ? 0 : Math.min(Math.max(0, a), dur);
  z = z === null || isNaN(z) ? dur : Math.min(Math.max(a, z), dur);
  return [a, z];
}
function renderTrim(dur) {
  var box = $('cutTrim');
  box.hidden = !dur;
  $('cutTimes').hidden = !!dur; // the fields only when the length isn't known (no slider then)
  var v = $('trV');
  if (!dur) { setText(v, ''); return; }
  var e = trimEnds(dur), pa = e[0] / dur * 100, pz = e[1] / dur * 100;
  var fill = box.querySelector('.tr-fill'), hs = box.querySelectorAll('.tr-h');
  fill.style.left = pa + '%'; fill.style.width = (pz - pa) + '%';
  hs[0].style.left = pa + '%'; hs[1].style.left = pz + '%';
  hs[0].setAttribute('aria-valuetext', clockOf(e[0])); hs[1].setAttribute('aria-valuetext', clockOf(e[1]));
  setText(v, clockOf(e[0]) + '–' + clockOf(e[1]));
  v.classList.toggle('on', cutOn());
}
(function () {
  var track = $('trTrack'), drag = null;
  var at = function (e) { var r = track.getBoundingClientRect(); return Math.min(Math.max(0, e.clientX - r.left), r.width) / r.width; };
  var put = function (h, t, dur) {
    var e = trimEnds(dur);
    t = Math.round(Math.min(Math.max(0, t), dur));
    if (h === 'a') { t = Math.min(t, e[1] - 1); $('cutFrom').value = t <= 0 ? '' : clockOf(t); }
    else { t = Math.max(t, e[0] + 1); $('cutTo').value = t >= dur - 0.5 ? '' : clockOf(t); }
    optLabels();
  };
  track.addEventListener('pointerdown', function (e) {
    var dur = trimDur(); if (!dur) return;
    var t = at(e) * dur, ends = trimEnds(dur);
    // the handle pressed, or the nearer one to where the strip was pressed
    drag = e.target.dataset && e.target.dataset.h || (Math.abs(t - ends[0]) <= Math.abs(t - ends[1]) ? 'a' : 'z');
    track.setPointerCapture(e.pointerId);
    track.querySelector('.tr-h[data-h="' + drag + '"]').classList.add('drag');
    put(drag, t, dur);
    e.preventDefault();
  });
  track.addEventListener('pointermove', function (e) { var dur = trimDur(); if (drag && dur) put(drag, at(e) * dur, dur); });
  var end = function () {
    if (!drag) return;
    track.querySelectorAll('.tr-h').forEach(function (x) { x.classList.remove('drag'); });
    drag = null; renderPv();
  };
  track.addEventListener('pointerup', end);
  track.addEventListener('pointercancel', end);
  // A handle by the keyboard: arrows move it a second, Shift + arrow ten.
  track.querySelectorAll('.tr-h').forEach(function (h) {
    h.addEventListener('keydown', function (e) {
      var dur = trimDur(), d = { ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1 }[e.key];
      if (!dur || !d) return;
      e.preventDefault();
      var ends = trimEnds(dur);
      put(h.dataset.h, ends[h.dataset.h === 'a' ? 0 : 1] + d * (e.shiftKey ? 10 : 1), dur);
      renderPv();
    });
  });
})();
// The video's chapters under the times: one click sets "from" and "to" to it, no numbers to know
// (the owner: knowing timestamps is a chore). The picked one is lit.
function renderChaps(parts, dur) {
  var box = $('cutChaps'), key = JSON.stringify(parts);
  if (box.dataset.k !== key) {
    box.dataset.k = key;
    box.innerHTML = '';
    parts.forEach(function (p) {
      var b = el('button', 'chap');
      b.type = 'button';
      b.append(el('span', 'cn', p.title), el('span', 'ct', clockOf(p.start) + '–' + clockOf(p.end)));
      b.dataset.tip = p.title;
      b.onclick = function () {
        $('cutFrom').value = p.start > 0 ? clockOf(p.start) : '';
        $('cutTo').value = dur && p.end >= dur - 1 ? '' : clockOf(p.end);
        optLabels(); renderPv();
        closeFly();
      };
      b.dataset.s = Math.round(p.start); b.dataset.e = Math.round(p.end);
      box.append(b);
    });
  }
  box.hidden = !parts.length;
  var a = secsOf($('cutFrom').value) || 0, z = secsOf($('cutTo').value);
  if (z === null) z = dur;
  box.querySelectorAll('.chap').forEach(function (b) { b.classList.toggle('on', cutOn() && +b.dataset.s === Math.round(a) && Math.abs(+b.dataset.e - z) <= 1); });
}
// "m:ss" (or "h:mm:ss") for the server, or "" when the field is empty (= start / end).
function timeOf(id) {
  var n = secsOf($(id).value);
  return n === null || isNaN(n) ? '' : clockOf(n);
}

// The picked videos by id: ТЯГА finds their places again when the download starts (the playlist
// may have changed by then).
function pickedIds(link, o) {
  var es = (facts[link] || {}).entries;
  if (!o.items || !es) return [];
  return es.filter(function (e, i) { return e.id && o.off.indexOf(i + 1) < 0; }).map(function (e) { return e.id; });
}
// The switches for one link, for /api/add.
function options(link) {
  var o = plan(link), cut = cutOn() && !o.whole;
  return {
    text: link, mode: mode(), format: format(), quality: +quality(), edit: $('edit').checked,
    playlist: o.whole, split: o.split, merge: o.merge, sponsors: o.sponsors, items: o.items, picked: pickedIds(link, o),
    from: cut ? timeOf('cutFrom') : '', to: cut ? timeOf('cutTo') : '',
    lang: LANG, // the Video / Audio folder is named in the page's language
  };
}

// Each link goes in with its own switches, one after another (so the list keeps their order).
function add() {
  var links = linksIn($('links').value);
  if (!links.length) { // not a link: the server says what's wrong with it
    if ($('links').value.trim()) act('/api/add', { text: $('links').value.trim() }).then(function (r) { addMsg(T(r.error) || ''); });
    return;
  }
  // A link that's already waiting or downloading (in the same mode) isn't added twice: said
  // instead. Downloaded before is fine: maybe in another format (and "Already there" says so).
  // One left unfinished when ТЯГА closed ("Not finished") is resumed instead of added again.
  var on = {}, dup = [], resume = [], sent = 0;
  (state.jobs || []).forEach(function (j) {
    var k = linkKey(j.url, j.list) + '|' + j.mode + '|' + (j.items || '');
    if (j.status === 'queued' || j.status === 'running') on[k] = j;
    else if (j.status === 'cancelled' && j.stopped && !on[k]) on[k] = { resume: j };
  });
  // A playlist with every video unticked: nothing to download, said instead.
  var none = links.length;
  links = links.filter(function (l) { var o = plan(l); return !o.canPick || o.picked > 0; });
  none = none - links.length ? T('Nothing picked in the playlist') : '';
  links = links.filter(function (l) {
    var k = linkKey(l, plan(l).whole) + '|' + mode() + '|' + plan(l).items;
    // Still on its way from a click a moment ago (a double-click, Enter twice): the list
    // doesn't know it yet, and it came in two or three times.
    if (adding[k]) { sent++; return false; }
    if (on[k] && on[k].resume) { resume.push(on[k].resume); on[k] = true; return false; }
    if (on[k]) { if (on[k] !== true) dup.push(on[k]); return false; }
    on[k] = true;
    return true;
  });
  if (sent && !links.length && !resume.length && !dup.length && !none) return; // the click before does it
  var dupText = !dup.length ? '' : dup.length > 1 ? T('Already in the list') + ': ' + dup.length
    : T('Already in the list') + ': ' + ((dup[0].title || knownTitle(dup[0].url) || '').replace(/^\[\d+\/\d+\] /, '') || dup[0].url.replace(/^https?:\/\/(www\.)?/, ''));
  var go = Promise.resolve({});
  resume.forEach(function (j) { go = go.then(function (r) { return r.error ? r : api('/api/retry', { id: j.id }); }); });
  if (!links.length) { if (!none) clearForm(); addMsg(none || dupText); if (resume.length) go.then(refresh, function () { $('msg').textContent = T(OFFLINE); }); return; }
  var keys = links.map(function (l) { return linkKey(l, plan(l).whole) + '|' + mode() + '|' + plan(l).items; });
  keys.forEach(function (k) { adding[k] = true; });
  links.forEach(function (l) { go = go.then(function (r) { return r.error ? r : api('/api/add', options(l)); }); });
  // Until the list has them: the refresh after adding, or a failure.
  var done = function () { keys.forEach(function (k) { delete adding[k]; }); };
  go.then(function (r) {
    addMsg(T(r.error) || dupText || none);
    if (!r.error) { // a fragment is a one-off: the next link is whole again
      // The links that went to download aren't looked up any more: each look is a yt-dlp run
      // and a request to YouTube, next to the downloads, for nothing (the quick peek still
      // names a queued row). A playlist still is: only the look has its name, for its row.
      toLook = toLook.filter(function (l) {
        if (links.indexOf(l) < 0 || isListLink(l)) return true;
        facts[l].dropped = true;
        return false;
      });
      // The first download: the preview stays until the list takes its place (setGone), in the
      // same frame, so the window never shows an empty bottom in between.
      if (fold.gone) { handOver = clearForm; setTimeout(function () { if (handOver === clearForm) { handOver = null; clearForm(); } }, 3000); }
      else { foldPv(); clearForm(); }
    }
    return refresh();
  }).then(done, function () { done(); $('msg').textContent = T(OFFLINE); });
}
var adding = {}; // links sent to /api/add that the list doesn't have yet (add)
// What Download said (not a link, already in the list) is about the links that were in the
// box: it goes as soon as the box changes, so it never stays saying something no longer true.
var addSaid = false;
function addMsg(text) {
  if (!text && !addSaid) return;
  $('msg').textContent = text;
  addSaid = !!text;
}
$('links').addEventListener('input', function () { addMsg(''); });

function clearForm() {
  $('links').value = '';
  boxUndo = []; boxRedo = [];
  picks = {};
  countLinks();
  TIMES.forEach(function (id) { $(id).value = ''; });
  fitBox();
  syncBoxes();
}
var handOver = null;
// The list on screen and the links gone to download: their previews fold up and fade, and the list
// slides up after them (it jumped up by their height in one frame, under the pointer). A copy of
// them folds; the box and the real previews are already clear for the next link. A link pasted
// meanwhile ends the fold at once (renderPv).
var pvFold = null;
function foldPv() {
  var a = $('area'), pv = $('pv');
  if (still() || pv.hidden || pvFold || document.body.classList.contains('solo')) return;
  var h = a.offsetHeight, g = pv.cloneNode(true);
  g.removeAttribute('id');
  g.classList.add('pvgo');
  a.insertBefore(g, pv);
  g.scrollTop = pv.scrollTop;
  a.style.height = h + 'px';
  a.classList.add('folding');
  void a.offsetHeight;
  a.classList.add('fold');
  pvFold = { g: g, t: setTimeout(endFoldPv, 260) };
}
function endFoldPv() {
  if (!pvFold) return;
  clearTimeout(pvFold.t);
  pvFold.g.remove();
  pvFold = null;
  var a = $('area');
  a.classList.remove('folding', 'fold');
  a.style.height = '';
  fitLater();
}
$('go').onclick = function () { askNotify(); add(); };
// The links box: as tall as its links (two lines at least, about five at most, then it scrolls).
function fitBox() {
  var t = $('links');
  t.style.height = '';
  var h = Math.min(150, Math.max(68, t.scrollHeight + 2));
  t.style.height = h + 'px';
}
$('links').addEventListener('input', fitBox);
function isDark() {
  var t = document.documentElement.dataset.theme;
  return t ? t === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
}
var themeHooks = []; // what has to pick up the new colours (canvases draw with them)
function syncThemeBtn() {
  var b = $('theme'), dark = isDark();
  b.classList.toggle('moon', dark);
  b.dataset.tip = dark ? 'Light theme' : 'Dark theme';
}
$('theme').onclick = function () {
  var want = isDark() ? 'light' : 'dark', b = $('theme').getBoundingClientRect(), root = document.documentElement;
  var apply = function () {
    root.dataset.theme = want;
    try { localStorage.setItem('tyaga-theme', want); } catch (e) {}
    syncThemeBtn();
    themeHooks.forEach(function (f) { f(); });
  };
  if (!document.startViewTransition || still()) return apply();
  // The circle grows from the button's middle to the farthest corner.
  var x = b.left + b.width / 2, y = b.top + b.height / 2;
  root.style.setProperty('--tx', x + 'px'); root.style.setProperty('--ty', y + 'px');
  root.style.setProperty('--tr', Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y)) + 'px');
  var vt = themeVT = document.startViewTransition(apply);
  vt.finished.finally(function () { if (themeVT === vt) themeVT = null; });
};
// A press while the new theme spreads (0.35 s) fell on the snapshot over the page: it went to the
// page's root and did nothing (Download clicked then didn't download), and a press on the root
// starts dragging the window. The circle finishes at once instead and the click goes to what's
// under the pointer (rule 1c).
var themeVT = null, vtPress = null;
addEventListener('mousedown', function (e) {
  if (!themeVT) return;
  e.stopImmediatePropagation();
  vtPress = { at: Date.now(), done: themeVT.finished };
  themeVT.skipTransition();
}, true);
addEventListener('click', function (e) {
  if (!vtPress || e.target !== document.documentElement) return;
  var p = vtPress, x = e.clientX, y = e.clientY;
  vtPress = null;
  if (Date.now() - p.at > 1500) return;
  e.stopImmediatePropagation();
  p.done.finally(function () {
    var t = document.elementFromPoint(x, y);
    if (!t || t === document.documentElement) return;
    var b = t.closest('button,a,label,[role=menuitem],[role=button],[data-tip]');
    if (b) b.click();
    else if (t.closest('textarea,input')) t.closest('textarea,input').focus();
  });
}, true);
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function () {
  syncThemeBtn(); themeHooks.forEach(function (f) { f(); });
});
syncThemeBtn();
applyLang();
countLinks(); // "Download" in the language picked
$('lang').onclick = function () {
  var apply = function () {
    LANG = LANG === 'ru' ? 'en' : 'ru';
    try { localStorage.setItem('tyaga-lang', LANG); } catch (e) {}
    applyLang(); countLinks(); syncBoxes(); // the link lines are written in the language too
    Object.keys(rows).forEach(function (id) { rows[id].actsKey = ''; rows[id].st0 = ''; });
    render();
  };
  // The words slide in where they are (fading the whole window out and in again looked like a blink).
  var root = document.documentElement;
  apply();
  if (still()) return;
  root.classList.remove('lang-swap'); void root.offsetWidth; root.classList.add('lang-swap');
  clearTimeout(window.langT); window.langT = setTimeout(function () { root.classList.remove('lang-swap'); }, 250);
};
// The pin: ТЯГА's window stays over all the others (remembered; ТЯГА's window only).
function setPin(on) {
  $('pin').classList.toggle('on', on);
  $('pin').setAttribute('aria-pressed', on);
  $('pin').dataset.tip = on ? 'Unpin' : 'Pin on top';
  api('/api/window', { text: 'top', n: on ? 1 : 0 }).catch(function () {});
}
$('pin').onclick = function () {
  var on = !$('pin').classList.contains('on');
  try { localStorage.setItem('tyaga-top', on ? '1' : ''); } catch (e) {}
  setPin(on);
};
(function () { var on = false; try { on = localStorage.getItem('tyaga-top') === '1'; } catch (e) {} if (on) setPin(on); else $('pin').dataset.tip = 'Pin on top'; })();
// The fish is cast as soon as a link goes in (add() checks it's not empty).

// Ctrl+A anywhere outside a text field selects the links, not the whole page.
addEventListener('keydown', function (e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'a' && !/^(TEXTAREA|INPUT)$/.test(document.activeElement.tagName)) {
    e.preventDefault();
    $('links').focus(); $('links').select();
  }
});

// Drag a link (from the address bar, a YouTube page, a chat) anywhere onto the page: it lands in the box.
var dragDepth = 0;
addEventListener('dragenter', function (e) { if (++dragDepth === 1) document.body.classList.add('drop'); e.preventDefault(); });
addEventListener('dragleave', function () { if (--dragDepth <= 0) { dragDepth = 0; document.body.classList.remove('drop'); } });
addEventListener('dragover', function (e) { e.preventDefault(); });
addEventListener('drop', function (e) {
  e.preventDefault();
  dragDepth = 0;
  document.body.classList.remove('drop');
  var add = linksIn(e.dataTransfer.getData('text/uri-list') || e.dataTransfer.getData('text/plain') || '');
  if (add.length) putLinks(add);
});
// In ТЯГА's own window (WebView2) a right-click gives only what an app needs: copy and paste
// in text, not the browser's Back / Reload / Print.
if (window.chrome && window.chrome.webview) addEventListener('contextmenu', function (e) {
  if (!e.target.closest('textarea,input,.name,.sub,.log') && !String(getSelection())) e.preventDefault();
});

// Links: pasting puts each one on its own line, cleaned of YouTube's share junk (?si=, &pp=…),
// without repeats, and the caret waits on a fresh line for the next one. Download says how many.
function cleanLink(u) {
  try {
    var x = new URL(u);
    ['si', 'pp', 'feature', 'fbclid', 'gclid', 'utm_source', 'utm_medium', 'utm_campaign', 'ab_channel'].forEach(function (k) { x.searchParams.delete(k); });
    return x.toString().replace(/\?$/, '');
  } catch (e) { return u; }
}
// Links in any text: with https:// or without it (youtube.com/…, youtu.be/…, as people write
// them in chats), without the comma or full stop after them. Links stuck together (one put at the
// end or in the middle of another, or glued in a message) are split first: every http(s):// and
// every YouTube address after a letter or digit starts a link of its own.
function linksIn(text) {
  text = text.replace(/(?<=\S)(?=https?:\/\/)/gi, ' ').replace(/(?<=[\w-])(?=(?:www\.|m\.|music\.)?(?:youtube\.com|youtu\.be)\/)/gi, ' ');
  return (text.match(/(?:https?:\/\/|(?<![\w.\/-])(?=(?:www\.|m\.|music\.)?(?:youtube\.com|youtu\.be)\/))[^\s<>"'«»]+/gi) || []).map(function (l) {
    l = l.replace(/[.,;:!?)\]]+$/, '');
    return cleanLink(/^https?:\/\//i.test(l) ? l : 'https://' + l);
  });
}
// A YouTube link's video id and playlist id, however it's written (watch?v=, youtu.be/, shorts/,
// live/), or '' for each.
function ytIds(l) {
  var v = /(?:[?&]v=|youtu\.be\/|shorts\/|live\/)([\w-]{11})/.exec(l), list = /[?&]list=([\w-]+)/.exec(l);
  return { v: v ? v[1] : '', list: list ? list[1] : '' };
}
// The same video (or playlist) however its link is written: youtu.be/…, watch?v=…, shorts/…,
// music.…, with or without extra bits. whole: a video inside a playlist taken as the playlist.
function linkKey(l, whole) {
  var id = ytIds(l);
  return whole && id.list ? 'l:' + id.list : id.v ? 'v:' + id.v : id.list ? 'l:' + id.list : l;
}
// Ctrl+Z takes a paste back, Ctrl+Y (Ctrl+Shift+Z) puts it again. putLinks sets the box's text,
// which wipes the browser's own undo, so each paste keeps its own step: it applies while the box
// is as the paste left it (typing after a paste is the browser's to undo first).
var boxUndo = [], boxRedo = [];
function boxStep(back) {
  var box = $('links'), from = back ? boxUndo : boxRedo, s = from[from.length - 1];
  if (!s || box.value !== (back ? s.after : s.before)) return false;
  from.pop();
  (back ? boxRedo : boxUndo).push(s);
  box.value = back ? s.before : s.after;
  box.selectionStart = box.selectionEnd = back ? s.caret : box.value.length;
  box.dispatchEvent(new Event('input')); // the count, the preview and the box's height follow
  return true;
}
$('links').addEventListener('beforeinput', function (e) { // the text box's own menu: Undo, Redo
  if ((e.inputType === 'historyUndo' || e.inputType === 'historyRedo') && boxStep(e.inputType === 'historyUndo')) e.preventDefault();
});
// The box's × empties it, the previews go with the links; Ctrl+Z brings them back (a step of its
// own, as a paste has).
$('linksX').onclick = function () {
  var box = $('links');
  if (!box.value) return;
  boxUndo.push({ before: box.value, after: '', caret: box.selectionStart });
  if (boxUndo.length > 50) boxUndo.shift();
  boxRedo = [];
  box.value = '';
  box.focus();
  box.dispatchEvent(new Event('input')); // the count, the preview and the box's height follow
};
function putLinks(add) {
  var box = $('links'), have = linksIn(box.value), keys = have.map(function (l) { return linkKey(l); });
  var all = have.concat(add.filter(function (l) { var k = linkKey(l); if (keys.indexOf(k) >= 0) return false; keys.push(k); return true; }));
  addMsg('');
  var text = all.join('\n') + '\n';
  box.focus();
  if (box.value !== text) {
    boxUndo.push({ before: box.value, after: text, caret: box.selectionStart });
    if (boxUndo.length > 50) boxUndo.shift();
    boxRedo = [];
    box.value = text;
  }
  all.forEach(look); // pasted links are whole: looked up now, not after the pause kept for typing
  box.selectionStart = box.selectionEnd = box.value.length;
  box.scrollTop = box.scrollHeight;
  fitBox(); syncBoxes(); countLinks();
}
function countLinks() {
  var n = linksIn($('links').value).length;
  setText($('goT'), T('Download'));
  var b = $('goN'), k = n > 1 ? String(n) : '';
  if (b.textContent !== k) { b.innerHTML = k ? '<span>' + k + '</span>' : ''; b.hidden = !k; } // a span: centred by the digits themselves (.gon)
}
$('links').addEventListener('paste', function (e) {
  var add = linksIn((e.clipboardData || window.clipboardData).getData('text') || '');
  if (!add.length) return; // not a link: an ordinary paste
  e.preventDefault();
  putLinks(add);
});
// Ctrl+V with the focus outside any text field (after a click on a row or an empty part of the
// window): the links land in the box, as a dragged link does. Text fields paste as they do.
document.addEventListener('paste', function (e) {
  if (e.defaultPrevented || (e.target.closest && e.target.closest('textarea,input,[contenteditable]'))) return;
  var add = linksIn((e.clipboardData || window.clipboardData).getData('text') || '');
  if (!add.length) return;
  e.preventDefault();
  putLinks(add);
});
$('links').addEventListener('input', countLinks);
$('links').onkeydown = function (e) {
  if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); askNotify(); add(); return; }
  // By the key's place (e.code), not its letter: with the Russian layout Ctrl+Z is "я".
  var mod = (e.ctrlKey || e.metaKey) && !e.altKey;
  if (mod && (e.code === 'KeyZ' || e.code === 'KeyY') && boxStep(e.code === 'KeyZ' && !e.shiftKey)) e.preventDefault();
};
$('open').onclick = function () { closeFly(); act('/api/open', { text: mode(), lang: LANG }); }; // audio: Music, video: Videos (or the picked folder's Аудио / Видео)
// Back to Windows' own Music and Videos after a folder was picked.
$('std').onclick = function () { closeFly(); act('/api/std', {}).then(function () { notice(T('Back to Music and Videos.'), null, 'folder'); refresh(); }); };
// Another downloads folder: Windows' folder dialog (ТЯГА's window only), remembered.
$('pick').onclick = function () {
  closeFly();
  act('/api/folder', {}).then(function (r) { if (r.out) notice(T('Downloads now go to ' + r.out + '.'), null, 'folder'); refresh(); });
};
// Clear finished takes the rows off at once, and says so with an Undo for a few seconds.
$('clear').onclick = function () {
  // Will the list still be there after? (only if something is still downloading or waiting)
  var stays = (state.jobs || []).some(function (j) { return j.status === 'running' || j.status === 'queued'; });
  act('/api/clear', {}).then(function (r) {
    refresh();
    // Short: with a download still running it shares the list's header with its buttons, and the
    // longer "Cleared 7 downloads from the list. The files stay." was cut off in a narrow window.
    if (r && r.n) notice(LANG === 'ru' ? 'Убрано: ' + r.n + '. Файлы на месте.' : 'Cleared ' + r.n + '. The files stay.', function () {
      act('/api/unclear', {}).then(refresh);
    }, 'clear', stays);
  });
};
// A copy button says how it went on itself: a tick (or not) and its hint, then back as it was.
function flashCopied(b, ok, okTip, failTip, idleTip) {
  b.innerHTML = ok ? ICON.check : ICON.copy;
  b.dataset.tip = ok ? okTip : failTip;
  clearTimeout(b.flashT); // copied again meanwhile: the tick stays its full time
  b.flashT = setTimeout(function () { b.innerHTML = ICON.copy; b.dataset.tip = idleTip; }, 1800);
}
// Every finished file onto the clipboard at once (Ctrl+V in a chat attaches them all).
$('copyall').onclick = function () {
  act('/api/copyall', {}).then(function (x) {
    flashCopied($('copyall'), x.ok, LANG === 'ru' ? 'Скопировано: ' + x.n : 'Copied ' + x.n + ' files', "Couldn't copy", 'Copy all files');
  });
};
// A short message (Clear finished, a new downloads folder), with "Undo" when there's a way
// back, for a few seconds, said where it belongs in ТЯГА's window, in its own colours: the list's
// header line, in place of its summary; with no list (it was all cleared), the empty state, in
// place of "Nothing on the hook yet". It takes no room of its own: nothing moves. (Before: a line
// opening in the card with "Undo · 7" counting down; then a snackbar stuck to the window's
// bottom. The owner: neither looked like part of ТЯГА.)
var noticeTimer = 0, NOTICE_MS = 6000;
function notice(text, undo, icon, listStays) { inlineNote(text, undo, icon, listStays); }
// The note itself: where (the list's header, or the empty state), the words and the Undo.
var noteAt = null;
function inlineNote(text, undo, icon, listStays) {
  hideNotice(true);
  var list = listStays === undefined ? !$('jobsCard').hidden && !fold.gone : listStays;
  var host = list ? $('lhead') : $('empty');
  var n = el('div', 'inote');
  var ic = el('i', 'ni' + (icon ? ' ' + icon : ''));
  ic.innerHTML = icon === 'folder' ? ICON.folder : '<svg viewBox="0 0 24 24"><path d="M4 7h16M9 7V5h6v2M6 7l1 12h10l1-12"/></svg>';
  n.append(ic, el('span', 'nt', text));
  if (undo) {
    var b = el('button', 'nb', T('Undo'));
    b.type = 'button';
    b.onclick = function (e) { e.stopPropagation(); hideNotice(); undo(); };
    n.append(b);
  }
  host.classList.add('noting');
  host.append(n);
  noteAt = { host: host, el: n };
  noticeTimer = setTimeout(hideNotice, NOTICE_MS);
}
function hideNotice(now) {
  if (noteAt) {
    var a = noteAt; noteAt = null;
    clearTimeout(noticeTimer);
    a.el.classList.add('out');
    setTimeout(function () { a.el.remove(); if (!noteAt || noteAt.host !== a.host) a.host.classList.remove('noting'); }, now === true ? 0 : 180);
    if (now === true) { a.el.remove(); a.host.classList.remove('noting'); }
  }
}

// Closing or reloading the page: tell TYAGA. If no page comes back, it finishes
// the downloads and quits by itself.
addEventListener('pagehide', function () {
  navigator.sendBeacon('/api/bye?t=' + encodeURIComponent(TOKEN));
});


// In a playlist: "video" or "track", and how far the current one is (the progress counts the
// whole playlist: video 3 of 12 half done is 21 %).
function itemWord(j) { return T(j.mode === 'audio' ? 'track' : 'video'); }

// What the download is: "Audio · MP3", "Video · MP4 · 1080p", plus fragment / one file.
function kindText(j) {
  var k = (j.channel ? j.channel + ' · ' : '') +
    (j.mode === 'audio' ? T('Audio') + ' · ' + j.format.toUpperCase() : T('Video') + ' · MP4' + (j.quality ? ' · ' + j.quality + 'p' : ''));
  if (j.merge && j.list) k += ' · ' + T('one file');
  if (j.from || j.to) k += ' · ✂ ' + (j.from || '0:00') + '–' + (j.to || T('end'));
  return k;
}
function statusText(j) {
  if (j.status === 'done') return j.already ? '✓ Already there' : '✓ Done';
  if (j.status === 'running' && j.wait > 0) return 'waiting';
  // Downloaded, now yt-dlp converts it, joins the picture and the sound or adds the cover.
  var now = (j.log || [])[(j.log || []).length - 1] || '';
  if (j.status === 'running' && !j.speed && /^(Converting|Joining|Adding the cover)/.test(now)) return 'converting';
  // The file is at 100%, but yt-dlp is still working: converting, merging or embedding the cover.
  if (j.status === 'running' && j.progress >= 100) return 'finishing';
  if (j.status === 'queued' && !state.ready) return 'waiting for setup';
  return LABEL[j.status];
}

// A system notification when a download finishes or fails while you're in another tab or window.
// Permission is asked once, on the first Download click (browsers only allow asking after a click).
var lastStatus = {}, caught = [];
function ping(jobs) {
  jobs.forEach(function (j) {
    var was = lastStatus[j.id];
    lastStatus[j.id] = j.status;
    if (was !== 'running' || (j.status !== 'done' && j.status !== 'error')) return;
    if (j.status === 'done') caught.push(j.id);
    if (!document.hidden || !window.Notification || Notification.permission !== 'granted') return;
    try {
      var n = new Notification(T(j.status === 'done' ? 'Done ✓' : 'Failed'), {
        body: j.title || j.url, icon: document.querySelector('link[rel=icon]').href, tag: 'tyaga' + j.id,
      });
      n.onclick = function () { window.focus(); n.close(); };
    } catch (e) {}
  });
}
function askNotify() {
  try { if (window.Notification && Notification.permission === 'default') Notification.requestPermission(); } catch (e) {}
}

var rows = {}; // job id → its row and the parts of it
// In ТЯГА's window the window follows the rows' height (see windowFit).
// Not while a row is opening or folding away: the window gets their final height at the start
// (openHeight) and is fitted again at their end, instead of being resized every frame.
var rowWatch = window.ResizeObserver ? new ResizeObserver(function (en) {
  if (en.some(function (e) { return !/\b(grow|bye|lining)\b/.test(e.target.className); })) fitLater();
}) : null;

// An icon and a word; the word goes in a span so it can sit in the middle by its letters (.btn>span).
// A button's word in both languages, the other one invisible in the same place: the button is as
// wide as the longer of the two, so switching the language changes no size (the owner, build 15).
function iconText(html) {
  return html.replace(/(<\/svg>)([^<]+)$/, function (m, svg, t) {
    return svg + '<span class="tw"><span>' + t + '</span><span class="ghost" aria-hidden="true">' + otherLang(t) + '</span></span>';
  });
}
// The same words in the language not shown now (from an English key or from the Russian shown).
function otherLang(t) {
  if (LANG !== 'ru') return Object.prototype.hasOwnProperty.call(RU, t) ? RU[t] : t;
  for (var k in RU) if (RU[k] === t) return k;
  return t;
}
// A button that is only an icon, its name in the hint (like the copy icon next to Show file).
function ibtn(cls, icon, tip, onclick) {
  var b = el('button', 'ibtn' + (cls ? ' ' + cls : ''));
  b.innerHTML = icon;
  b.dataset.tip = tip;
  b.setAttribute('aria-label', T(tip));
  b.onclick = onclick;
  return b;
}
function button(cls, label, title, onclick) {
  var b = el('button', 'btn ' + cls);
  b.innerHTML = iconText(label);
  if (title) b.dataset.tip = title;
  b.onclick = onclick;
  return b;
}

function makeRow(j) {
  var r = { row: el('div', 'job'), body: el('div', 'body'), top: el('div', 'top'), line2: el('div', 'line2') };
  r.row.dataset.id = j.id;
  r.name = el('span', 'name');
  r.st = el('span', 'st');                   // the state: an icon and a word (Done, Failed, Downloading…)
  r.x = el('button', 'ibtn x');              // cancel, while queued or downloading
  r.x.innerHTML = ICON.cancel;
  r.x.dataset.tip = 'Cancel';
  r.x.setAttribute('aria-label', T('Cancel'));
  r.x.onclick = function () { act('/api/cancel', { id: j.id }).then(refresh); };
  // The pencil's two fields (editRow): the title where the name is, the author where the second
  // line's words are. The row keeps its two lines and its height.
  r.et = el('input', 'ed');
  r.ea = el('input', 'ed');
  [r.et, r.ea].forEach(function (f) {
    f.hidden = true; f.maxLength = 200; f.spellcheck = false; f.autocomplete = 'off';
    f.addEventListener('keydown', function (e) {
      if (e.key === 'Enter') { e.preventDefault(); editSave(r); }
      if (e.key === 'Escape') { e.stopPropagation(); if (!r.saving) editDone(r); }
    });
  });
  r.top.append(r.name, r.et, r.x);
  r.kind = el('div', 'kind');                // Pilotredsky · Audio · MP3, or what went wrong
  r.nums = el('span', 'nums');               // while downloading: 3 MB of 5 MB · 1.2 MB/s · 0:02 left
  r.ovr = el('span', 'ovr');                 // and how far all of it is: 52 %, track 2 of 12 · 35 %
  r.acts = el('div', 'acts');
  r.line2.append(r.st, r.kind, r.nums, r.ovr, r.ea, r.acts); // the state first: "Done · Pilotredsky · Audio · M4A"
  r.msg = el('div', 'sub');                  // a note (videos of a playlist that were skipped)
  r.body.append(r.top, r.line2, r.msg);
  r.sideBox = el('div', 'side');
  r.lane = el('div', 'lane shut');           // the fishing line, full width under the row
  r.wave = el('canvas', 'wave');
  r.wave.dataset.id = j.id;
  r.lane.append(r.wave);
  r.row.append(r.sideBox, r.body, r.lane);
  // A finished row: double-click opens the file in its player, like in Explorer (and doesn't
  // select a word of the title on the way).
  r.row.addEventListener('mousedown', function (e) { if (e.detail > 1 && r.j && r.j.status === 'done' && !e.target.closest('input')) e.preventDefault(); });
  r.row.addEventListener('dblclick', function (e) {
    var j = r.j;
    if (!j || j.status !== 'done' || !j.files.length || e.target.closest('button,input')) return;
    act('/api/play', { id: j.id, n: j.files.length - 1 });
  });
  if (rowWatch) rowWatch.observe(r.row);
  return r;
}

// The pencil on a finished row: the title and the author of its file, as the owner wants them
// (YouTube's are often wrong). Enter or the tick saves them into the file's tags and its name,
// Esc or the cross leaves it as it was. What went wrong is said under the row, which stays open.
function editRow(r) {
  var j = r.j;
  if (!j || !j.tags || r.editing) return;
  r.editing = true;
  r.et.value = j.tags.title; r.ea.value = j.tags.artist;
  r.et.hidden = r.ea.hidden = false;
  r.row.classList.remove('edited');
  r.row.classList.add('editing');
  updateRow(r, j);
  r.et.focus(); r.et.select();
}
function editOff(r) {
  r.editing = r.saving = false; r.editErr = '';
  r.et.hidden = r.ea.hidden = true;
  r.et.readOnly = r.ea.readOnly = false;
  r.row.classList.remove('editing');
}
function editDone(r) {
  var had = r.row.contains(document.activeElement);
  editOff(r);
  // Its words fade back in. The class stays until the next edit: taken off, the words' and the
  // buttons' own fade-in started over (a second blink).
  r.row.classList.add('edited');
  if (r.j) updateRow(r, r.j);
  // The keyboard goes back to the pencil it came from, not to nowhere.
  var pen = had && r.acts.querySelector('[data-tip="Edit title and author"]');
  if (pen) pen.focus({ preventScroll: true });
}
function editBusy(r, on) {
  r.saving = r.et.readOnly = r.ea.readOnly = on;
  if (!r.eok) return;
  r.eok.disabled = r.eno.disabled = on;
  r.eok.dataset.tip = on ? 'Saving' : 'Save';
}
function editSave(r) {
  if (r.saving || !r.editing) return;
  if (!r.et.value.trim()) { r.et.focus(); return; }
  editBusy(r, true);
  act('/api/edit', { id: r.j.id, text: r.et.value, artist: r.ea.value }).then(function (x) {
    if (!r.editing) return; // the row left the list meanwhile
    if (x.ok) return refresh().then(function () { editDone(r); });
    editBusy(r, false);
    r.editErr = x.error || '';
    updateRow(r, r.j);
    r.et.focus();
  });
}

function updateRow(r, j) {
  if (r.editing && !(j.status === 'done' && j.tags)) editOff(r);
  // The picture: the cover that's really inside the finished file, else an icon of what it is
  // (or of what went wrong). One 16:9 box in every state, cross-faded, so the text never moves.
  // While it downloads: the preview of the video it's on (a playlist: of the track it's on), so
  // each row shows what's coming; the real cover replaces it when the file is done.
  var side = j.status === 'done' && j.cover ? 'cover' + j.cover
    : (j.status === 'running' || j.status === 'queued' || j.stopped) && j.thumb ? 'thumb' + j.thumb
    : j.status === 'done' || j.status === 'running' || j.stopped ? (j.mode === 'audio' ? 'audio' : 'video') : j.status;
  if (r.side !== side) {
    r.side = side;
    var pic, old = r.img;
    // The new picture fades in on top; the old one goes only once it's covered (fading both
    // at once left the box empty for a moment).
    var swap = function () { if (!old) return; var o = old; old = null; setTimeout(function () { o.remove(); }, 400); };
    if (side.indexOf('cover') === 0 || side.indexOf('thumb') === 0) {
      pic = el('div', 'cover');
      var src = side.indexOf('thumb') === 0 ? j.thumb : '/api/cover?id=' + j.id + '&v=' + j.cover + '&t=' + encodeURIComponent(TOKEN);
      var bg = el('img', 'bg'), fg = el('img', 'fg');
      bg.alt = fg.alt = '';
      pic.append(bg, fg);
      // The old icon stays until the cover has loaded, so the box is never empty.
      fg.onload = function () { pic.classList.add('ok'); swap(); };
      fg.onerror = function () { var ph = el('div', 'ph'); ph.innerHTML = ICON[j.mode === 'audio' ? 'audio' : 'video']; pic.replaceWith(ph); if (r.img === pic) r.img = ph; swap(); };
      bg.src = fg.src = src;
    } else {
      pic = el('div', 'ph');
      pic.innerHTML = ICON[side] || '';
    }
    r.sideBox.append(pic);
    if (!pic.classList.contains('cover')) swap();
    r.img = pic;
  }

  var running = j.status === 'running', waiting = running && j.wait > 0;
  var verb = statusText(j);
  var t = waveTarget[j.id] || (waveTarget[j.id] = {}), now = performance.now();
  var ind = running && !waiting && j.progress < 1 && !j.speed;
  var conv = running && (verb === 'converting' || verb === 'finishing');
  // The state on the right of the title: an icon and a word, in one style for all of them.
  var key = running ? (waiting ? 'Waiting' : conv ? 'Finishing' : ind ? 'Getting ready' : 'Downloading')
    : j.status === 'done' ? (j.already ? 'Already there' : 'Done')
    : j.status === 'error' ? 'Failed' : j.stopped ? 'Not finished' : j.status === 'cancelled' ? 'Cancelled'
    : verb === 'waiting for setup' ? 'Waiting for setup' : 'Queued';
  var icon = { Waiting: 'sWaiting', Finishing: 'sFinishing', 'Getting ready': 'sDownloading', Downloading: 'sDownloading',
    'Already there': 'sDone', Done: 'sDone', Failed: 'sFailed', Cancelled: 'sCancelled', 'Not finished': 'sWaiting' }[key] || 'sQueued';
  var st = j.status + (waiting ? ' waiting' : '');
  if (r.st0 !== st + key) {
    r.row.className = 'job ' + j.status + (r.row.classList.contains('grow') ? ' grow' : '') + (r.row.classList.contains('lining') ? ' lining' : '') + (r.row.classList.contains('notemove') ? ' notemove' : '') + (r.editing ? ' editing' : '');
    r.st.className = 'st ' + st + (r.status && r.status !== 'done' && j.status === 'done' ? ' pop' : '');
    r.st.innerHTML = ICON[icon];
    // The word in a span of its own: in a narrow window a downloading or waiting row shows only
    // the icon (the numbers, "YouTube asks to wait · 5 s" and the fishing line say it), so the
    // time left and the seconds of the pause fit.
    r.st.append(el('span', 'stw', T(key)));
    r.st.classList.toggle('live', key === 'Downloading' || key === 'Waiting');
    r.st.setAttribute('aria-label', T(key));
    r.st0 = st + key;
  }
  // "[2/12] Song" → "Song". No title yet (queued, or it failed before yt-dlp got one): the
  // link, quieter and shorter.
  var known = j.title || knownTitle(j.url); // in the queue: the title the link check found
  setText(r.name, known ? known.replace(/^\[\d+\/\d+\] /, '') : j.url.replace(/^https?:\/\/(www\.)?/, ''));
  r.name.classList.toggle('link', !known);
  var canX = running || j.status === 'queued';
  r.x.classList.toggle('off', !canX);
  r.x.tabIndex = canX ? 0 : -1;

  // The fishing line: open while it downloads, and a moment longer when it ends (the catch,
  // the snapped line, the fish going belly up). It opens and folds smoothly; the window is
  // fitted once, not every frame (see .lining in windowFit).
  if (r.status === 'running' && /^(done|cancelled|error)$/.test(j.status) && !still()) {
    // Its last moment plays out, then the lane folds: done, the fish swims off (0.6 s) while the line
    // fades, and the lane folds as it goes, no empty band left behind (it hung on 1.7 s, a straight orange bar under a finished
    // row while the next one ran: the owner); failed or cancelled, RIP or the snapped line is seen.
    t.until = now + (j.status === 'done' ? 700 : 1800);
  }
  // (the fish may keep it open longer while it swims the last stretch: look again then)
  if (t.until > now) { clearTimeout(r.untilT); r.untilT = setTimeout(function () { if (r.j) updateRow(r, r.j); }, t.until - now + 30); }
  if (waiting && !t.wait) t.waitAt = now; // YouTube's pause began: count it down from now
  // A playlist: the line is the track it's on, 0 → 100 % each time (the owner: across 92 tracks
  // the fish crept a pixel a track and turned somersaults in place). How far the whole list is
  // stays in words ("track 2 of 92 · 1 %"), the title and the taskbar.
  var perTrack = !!(j.list && j.of > 1 && j.pos > 0);
  t.p = perTrack ? Math.max(0, Math.min(100, (j.progress / 100 * j.of - (j.pos - 1)) * 100)) : j.progress;
  t.status = j.status; t.wait = waiting ? j.wait : 0; t.speed = j.speed;
  t.ind = ind; t.conv = conv; t.pos = j.pos; t.of = j.of; t.list = perTrack;
  var open = running || now < (t.until || 0);
  // Held while someone aims at the rows (aiming), 5 s at most.
  var held = r.laneOpen !== undefined && r.laneOpen !== open && !still() && aiming();
  if (!held) r.heldAt = 0;
  else if (!r.heldAt) r.heldAt = now;
  if (held && now - r.heldAt < 5000) { clearTimeout(r.untilT); r.untilT = setTimeout(function () { if (r.j) updateRow(r, r.j); }, 300); }
  else if (r.laneOpen !== open) {
    var animate = r.laneOpen !== undefined && !still();
    r.laneOpen = open;
    r.lane.classList.toggle('shut', !open);
    if (animate) {
      r.row.classList.add('lining');
      clearTimeout(r.laneT);
      r.laneT = setTimeout(function () { r.row.classList.remove('lining'); fitLater(); }, 460); // (a fold waits .1 s for the picture to fade: see .lane.shut)
      fitLater(); // opening: the window grows ahead (it's transparent below the cards)
    }
  }

  // The second line: while downloading, what's happening and how far all of it is; else what
  // it is, or (failed) what went wrong, short, all of it in the hint.
  var list = j.of > 1 && j.pos;
  r.kind.hidden = running;
  r.nums.hidden = r.ovr.hidden = !running;
  // A failure: what went wrong goes on a line of its own under it, whole (cut off at the end of
  // the second line it lost the part that says what to do).
  setText(r.kind, kindText(j));
  setText(r.nums, running ? numsText(j) : '');
  t.ovr = !running || ind || (waiting && j.progress <= 0) ? null
    : list ? itemWord(j) + ' ' + j.pos + ' ' + T('of') + ' ' + j.of + ' · ' : '';
  setText(r.ovr, ovrText(t, waveState[j.id]));

  // A note: videos of a playlist that were skipped, a Mix that was cut short.
  var msg = j.status === 'done' || j.status === 'error' ? j.error : j.note;
  noteLine(r, T(r.editErr || msg) || '', !!r.editErr || j.status === 'error');

  // Buttons, at the right of the second line: rebuilt only when the state changes.
  var L = state.login || {}, needIn = j.status === 'error' && L.can && !L.in && /^YouTube asks you to sign in/.test(j.error || '');
  var acts = j.status + '|' + j.files.length + '|' + needIn + '|' + !!j.error + '|' + LANG + '|' + !!j.tags + '|' + !!r.editing;
  if (r.actsKey !== acts) {
    r.actsKey = acts;
    r.acts.innerHTML = '';
    r.eok = r.eno = null;
    r.et.placeholder = T('Title'); r.ea.placeholder = T('Author');
    r.et.setAttribute('aria-label', T('Title')); r.ea.setAttribute('aria-label', T('Author'));
    // Failed or cancelled: back into the queue. What's already downloaded is skipped.
    if (j.status === 'error' || j.status === 'cancelled') {
      if (needIn) r.acts.append(button('acc', ICON.user + T('Sign in'), null, signIn));
      // Retry and Copy error are icons (the owner: their words said nothing the icons don't); the
      // words are in their hints. One line with the error, like Show file and its copy icon.
      r.acts.append(ibtn(needIn ? '' : 'acc', ICON.retry, 'Retry',
        function () { act('/api/retry', { id: j.id }).then(refresh); }));
      // The full technical error, to send to someone (the page shows the plain-words version).
      if (j.status === 'error') {
        var copy = ibtn('', ICON.copy, 'Copy error', function () {
          var text = 'ТЯГА ' + (state.version || '') + '\nLink: ' + j.url + '\n' + (j.errorRaw || j.error || '');
          var done = function (ok) { flashCopied(copy, ok, 'Copied', "Couldn't copy", 'Copy error'); };
          try { navigator.clipboard.writeText(text).then(function () { done(true); }, function () { done(false); }); }
          catch (e) { done(false); }
        });
        r.acts.append(copy);
      }
    }
    // A playlist with skipped videos: try just those again.
    if (j.status === 'done' && j.error && !r.editing) {
      r.acts.append(ibtn('', ICON.retry, 'Retry',
        function () { act('/api/retry', { id: j.id }).then(refresh); }));
    }
    if (r.editing) {
      r.eok = ibtn('acc', ICON.check, 'Save', function () { editSave(r); });
      r.eno = ibtn('', ICON.cancel, 'Cancel', function () { editDone(r); });
      r.acts.append(r.eok, r.eno);
      if (r.saving) editBusy(r, true); // rebuilt while it saves: still not clickable
    } else if (j.status === 'done' && j.files.length) {
      // One file: its title and author can be put right (editRow).
      if (j.tags) r.acts.append(ibtn('', ICON.edit, 'Edit title and author', function () { editRow(r); }));
      // An icon like the row's other actions (a word in a button as wide as its Russian left a
      // hole in English), the folder's own colour, as on the folder button above.
      r.acts.append(ibtn('fold', ICON.folder, 'Show file',
        function () { act('/api/reveal', { id: j.id, n: j.files.length - 1 }); }));
      // The file itself onto the clipboard: Ctrl+V in a chat attaches it.
      var cp = ibtn('', ICON.copy, 'Copy file', function () {
        act('/api/copyfile', { id: j.id, n: j.files.length - 1 }).then(function (x) { flashCopied(cp, x.ok, 'Copied', "Couldn't copy the file", 'Copy file'); });
      });
      r.acts.append(cp);
    }
  }
  r.acts.hidden = !r.acts.children.length;
  r.status = j.status;
  r.j = j;
}

// The numbers under the title while it downloads, or in words what it's doing right now:
// "3 MB of 5 MB · 1.2 MB/s · 0:02 left", "Waiting for YouTube · a 5 s pause", "Converting to MP3".
// The title a link check (renderPv) found for this link, by its video or playlist id.
function knownTitle(u) {
  var id = ytIds(u);
  for (var k in facts) {
    var f = facts[k];
    if (id.v && f.id === id.v && f.title) return f.title;
    if (!id.v && id.list && f.kind === 'list' && k.indexOf(id.list) >= 0 && f.listTitle) return f.listTitle;
  }
  return '';
}
function numsText(j) {
  var log = j.log || [], step = log[log.length - 1] || '';
  if (j.wait > 0) return waitText(waveTarget[j.id] || { wait: j.wait });
  if (!j.speed && /^(Converting|Joining|Adding the cover|Cutting out)/.test(step)) return T(step);
  if (j.progress >= 100) return ''; // the state says it: Finishing
  // A narrow window: no speed, and the time left first (cut off at the end, the speed took the
  // time left with it, and a playlist's "track 2 of 3 · 50 %" still left too little room for it:
  // the time left is what the row is for, the size can go).
  var left = j.eta && j.eta + ' left';
  if (j.speed) return Tnums((innerWidth > 560 ? [j.size, j.speed, left] : [left, j.size]).filter(Boolean).join(' · '));
  if (j.progress > 0) return T(step || 'Downloading'); // between the picture and the sound: which one is next
  // Before the first byte: one calm "Getting ready", not every step yt-dlp takes; only a step
  // that takes a while (YouTube's check can) is named.
  var t = waveTarget[j.id] || {}, now = performance.now();
  if (step !== t.step) { t.step = step; t.stepAt = now; }
  return step && now - t.stepAt > 2500 && !/^(Downloading the |Playlist: )/.test(step) ? T(step) : ''; // else the state says it: Getting ready
}

// The YouTube account, in the logo (login.go): its badge says the state, the hint says it in
// words. Signed in: the first click asks "Sign out?" (the hint shows at once), a second one
// within 3 s signs out.
var acctArm = 0, lastLoginMsg = '';
var BADGE = {
  in: '<svg viewBox="0 0 12 12"><path d="M2.6 6.3l2.2 2.2 4.6-4.9"/></svg>',
  out: '<svg viewBox="0 0 12 12"><circle cx="6" cy="4.2" r="1.9"/><path d="M2.4 10.2c.6-1.8 2-2.7 3.6-2.7s3 .9 3.6 2.7"/></svg>',
  wait: '<svg viewBox="0 0 12 12"><path d="M3 6h.01M6 6h.01M9 6h.01"/></svg>',
  arm: '<svg viewBox="0 0 12 12"><path d="M3.5 3.5l5 5M8.5 3.5l-5 5"/></svg>'
};
function renderAcct() {
  var L = state.login || {}, b = $('acct');
  var armed = L.in && !L.open && Date.now() < acctArm;
  var cls = !L.can ? '' : L.open ? 'wait' : armed ? 'arm' : L.in ? 'in' : 'out';
  var tip = !L.can ? ''
    : L.open && L.step === 'check' ? 'Checking sign-in…'
    : L.open && L.step === 'window' ? 'Finish signing in in the new window'
    : L.open ? 'Finish signing in on the page that opened'
    : armed ? 'Click again to sign out'
    : L.in && L.via ? 'Signed in via ' + L.via + '. Click to sign out'
    : L.in ? 'Signed in. Click to sign out'
    : 'Sign in to YouTube. Some videos need it';
  var c = 'logob' + (cls ? ' can ' + cls : '');
  if (b.className !== c) { b.className = c; $('badge').innerHTML = BADGE[cls] || ''; }
  if (tip) { if (b.dataset.tip !== tip) b.dataset.tip = tip; } else delete b.dataset.tip;
  // What came of signing in goes in the message line under the options; it goes away by itself
  // with the next try (a message about something else is left alone).
  if (L.msg !== lastLoginMsg) {
    if (L.msg || $('msg').textContent === T(lastLoginMsg)) $('msg').textContent = T(L.msg);
    lastLoginMsg = L.msg;
  }
}
function signIn() { act('/api/login', {}).then(refresh); }

// The version after the name, and a downloaded update (update.go) over the motto: clicked, ТЯГА
// restarts into it, as with "Update to vX now" in the tray. Not while something downloads (the
// restart would stop it): the button says so under the mouse.
var updWait = 0;
function renderUpd() {
  setText($('ver'), /^v\d/.test(state.version || '') ? state.version : '');
  var u = state.update || '', b = $('updB'), t = b.closest('.title');
  var busy = (state.jobs || []).some(function (j) { return j.status === 'queued' || j.status === 'running'; });
  var now = Date.now() < updWait, key = u && LANG + u + now;
  t.classList.toggle('up', !!u);
  if (b.dataset.k !== key) {
    b.dataset.k = key;
    // (A narrow window has room only for "Update": while it restarts, the button is just greyed.)
    if (u) [['updL', 'Update to ' + u, 'Updating…'], ['updS', 'Update']].forEach(function (p) {
      var box = $(p[0]), want = p.slice(1), shown = T(want[now ? want.length - 1 : 0]), was = LANG, words = [];
      // All its labels, in both languages, lie in one grid cell: the button keeps its width. Only the one meant shows.
      ['en', 'ru'].forEach(function (l) { LANG = l; want.forEach(function (w) { words.push(T(w)); }); });
      LANG = was;
      box.textContent = '';
      words.forEach(function (w) { var e = document.createElement('span'); e.textContent = w; if (w === shown && !box.querySelector('.on')) e.className = 'on'; box.appendChild(e); });
    });
    placeSky(); // the sky makes room for the button
  }
  if (!u) return;
  b.setAttribute('aria-disabled', now || busy ? 'true' : 'false');
  var tip = now ? '' : busy ? 'Update after the downloads finish' : 'Restart into ' + u;
  if (tip) b.dataset.tip = tip; else delete b.dataset.tip;
}
$('updB').onclick = function () {
  if (this.getAttribute('aria-disabled') === 'true') { tipNow(this); return; }
  // ТЯГА quits and its new version opens the window again; if it's still here after a while,
  // the restart didn't happen (the log says why) and the button can be clicked again.
  updWait = Date.now() + 15000;
  renderUpd();
  act('/api/update', {}).then(function (r) {
    if (!r.ok) { updWait = 0; if (r.error) $('msg').textContent = T(r.error); }
    renderUpd();
  });
  setTimeout(renderUpd, 15050);
};
$('acct').onclick = function () {
  var L = state.login || {};
  if (!L.can) return;
  // Under way: only shows what's going on (and brings ТЯГА's own sign-in window up again);
  // never opens YouTube a second time.
  if (L.open) { signIn(); tipNow($('acct')); return; }
  if (!L.in) { $('msg').textContent = ''; signIn(); return; }
  // The second click of a double-click isn't the "yes": it signed out at once. It only keeps the hint.
  if (Date.now() < acctArm - 2600) { tipNow($('acct')); return; }
  if (Date.now() < acctArm) { acctArm = 0; act('/api/logout', {}).then(refresh); return; }
  acctArm = Date.now() + 3000;
  renderAcct();
  tipNow($('acct'));
  setTimeout(renderAcct, 3050);
};

// The sky over the header sits in the middle of the gap between the name and the header buttons,
// or not at all when the gap is too small for it (a narrow window).
function placeSky() {
  var card = document.querySelector('.card.form'), c = card.getBoundingClientRect();
  var t = document.querySelector('header .title'), l = t.getBoundingClientRect().right, r = document.querySelector('header .hpair').getBoundingClientRect().left;
  // As wide as the room between the name and the buttons allows (up to 230 px, 8 px clear of
  // each): a fixed 230 px hid it for good once the pin and language buttons took 1.5 px of it.
  var w = Math.min(230, Math.floor(r - l - 16)), fits = c.width > 0 && w >= 150;
  card.style.setProperty('--sky', fits ? 'block' : 'none');
  if (fits) { card.style.setProperty('--skyw', w + 'px'); card.style.setProperty('--skyx', Math.round((l + r) / 2 - w / 2 - c.left) + 'px'); }
  // The faint sky over the whole header (header::before) leaves the gap to this one, and lies at its height.
  var hd = document.querySelector('header'), h = hd.getBoundingClientRect(), gl = Math.round((l + r) / 2 - w / 2 - h.left), hb = Math.round(r - h.left - 6);
  hd.classList.toggle('up', t.classList.contains('up')); // (the clouds showed through the update button's tint)
  hd.style.setProperty('--tl', Math.round(l - h.left) + 'px'); hd.style.setProperty('--hb', hb + 'px');
  hd.style.setProperty('--gl', (fits ? gl : hb) + 'px'); hd.style.setProperty('--gr', (fits ? gl + w : hb) + 'px');
  hd.style.setProperty('--skyt', Math.round(c.top + 22 - h.top) + 'px');
}
// Placed again whenever the header changes size: ТЯГА's window starts hidden (zero size), and
// a placement made then hid the sky for good (build 13, the owner's PC).
if (window.ResizeObserver) new ResizeObserver(function () { placeSky(); }).observe(document.querySelector('header'));
addEventListener('resize', function () { placeSky(); });
if (document.fonts) document.fonts.ready.then(function () { placeSky(); });
function setText(e, t) { if (e.textContent !== t) e.textContent = t; }

function render() {
  anim.kick();
  renderAcct();
  renderUpd();
  $('pick').hidden = !state.canPick;
  var nf = (state.jobs || []).reduce(function (a, j) { return a + (j.status === 'done' ? j.files.length : 0); }, 0);
  // The list was all cleared: its header keeps its buttons while it fades (they vanished a frame
  // ahead of it).
  if ((state.jobs || []).length || $('jobsCard').hidden) {
    $('copyall').hidden = nf < 2; // two finished files or more
    // "Clear finished" only once something has finished (done, failed or cancelled): before that
    // there is nothing for it to clear.
    $('clear').hidden = !(state.jobs || []).some(function (j) { return j.status !== 'queued' && j.status !== 'running'; });
  }
  // Just the folder's own name on the button (the narrower window: the full path is in its hint).
  // Just the name: next to Download, with the folder icon and a frame, the button says it's the
  // folder (the "Folder:" in front was for the header, where its name alone looked like a link).
  // Not picked: Windows' Music (audio) or Videos (video), named for the mode it's in.
  var dn = state.picked && state.outName ? state.outName.split(' › ').pop() : T(mode() === 'audio' ? 'Music' : 'Videos');
  if ($('destT').dataset.n !== dn + LANG) { $('destT').dataset.n = dn + LANG; $('destT').innerHTML = ''; $('destT').append(dn); }
  $('dest').dataset.tip = state.picked ? (state.outName ? 'Downloads folder: ' + state.outName : '') : 'Audio goes to Music, video to Videos';
  $('std').hidden = !state.picked || !state.canPick;

  // Setup: downloading yt-dlp / ffmpeg / Deno on first start, or something wasn't found.
  // The window fits it when it comes, goes or rewraps, also with the list empty (that branch
  // below returns before the list's own fitLater).
  var note = state.setup || state.problem || '', su = $('setup'), was = su.hidden + su.textContent;
  su.hidden = !note;
  su.textContent = T(note);
  su.classList.toggle('err', !state.setup && !!state.problem);
  if (su.hidden + su.textContent !== was) fitLater();

  var list = $('list'), jobs = state.jobs || [];
  // While something downloads, the fish in the logo gets reeled in.
  var run = jobs.filter(function (j) { return j.status === 'running'; })[0];
  document.body.classList.toggle('busy', !!run);
  // The tab shows the progress, so it's visible from another tab too.
  document.title = run ? Math.floor(run.progress) + '% · ТЯГА' : 'ТЯГА';
  ping(jobs);

  if (!jobs.length) {
    // The list card goes (setGone): its rows fade with its header, in place, and are taken out
    // once it's gone. (Folding up as it faded, they pulled the card's bottom up in two frames,
    // with its water.)
    var old = Object.keys(rows).map(function (id) { return rows[id].row; });
    setTimeout(function () { old.forEach(function (row) { row.remove(); }); }, still() ? 0 : 200);
    rows = {};
    syncFold(jobs);
    return;
  }

  // Every download has its own row that stays on the page and is only updated, so nothing
  // blinks or starts its animation over. A part is rebuilt only when it really changes.
  var alive = {}, fresh = [];
  // In the order they were added, like a queue: done on top, then what's downloading, then
  // what waits. (Newest first put a long queue upside down and the download it was on out of
  // sight at the bottom.) keepInView follows the download that's running.
  jobs.forEach(function (j, i) {
    alive[j.id] = true;
    var r = rows[j.id];
    if (!r) { r = rows[j.id] = makeRow(j); fresh.push(r.row); }
    updateRow(r, j);
    if (list.children[i] !== r.row) list.insertBefore(r.row, list.children[i] || null);
  });
  if (booted) growAll(fresh);
  if (run && run.id !== inView.id && rows[run.id]) { inView.id = run.id; keepInView(rows[run.id].row, fresh.length > 0); }
  Object.keys(rows).forEach(function (id) {
    if (!alive[id]) { bye(rows[id].row); delete rows[id]; }
  });
  // The window is fitted after the rows are in, so it grows once, straight to the height it
  // needs (fitting it first made it too short and then grow again frame by frame).
  syncFold(jobs); fitLater();
  booted = true;

  // Just finished: the row glows green for a moment and the fish on the hook jumps.
  caught.splice(0).forEach(function (id) {
    var row = list.querySelector('.job[data-id="' + id + '"]');
    if (!row) return;
    row.classList.add('just');
    setTimeout(function () { row.classList.remove('just'); }, 1800); // the glow is over: no trace left
    document.body.classList.remove('caught');
    void document.body.offsetWidth; // restart the animation if it's still running
    document.body.classList.add('caught');
    setTimeout(function () { document.body.classList.remove('caught'); }, 950);
  });
}

// When the next download starts and its row is out of sight in a long list, the list scrolls
// to it, gently, unless the list was just scrolled by hand (then it stays where it was put).
var inView = { id: 0, user: 0 };
// (a press on the list's scroll bar is scrolling by hand too)
['wheel', 'touchmove', 'keydown', 'pointerdown'].forEach(function (e) { $('list').addEventListener(e, function () { inView.user = Date.now(); }, { passive: true }); });
// The pointer moving over the list: someone is aiming at a row's button. What would move the rows
// under it (a fishing line opening or folding, the list scrolling to the next download) waits
// until the pointer rests or leaves the list, as a browser's tabs keep their width until the
// pointer leaves the tab strip (rule 1c). After a cancel the rows below slid up 46 px under the
// pointer on its way to the next ✕.
var aimAt = 0;
$('list').addEventListener('pointermove', function () { aimAt = Date.now(); }, { passive: true });
$('list').addEventListener('pointerleave', function () { aimAt = 0; });
function aiming() { return Date.now() - aimAt < 1500; }
function keepInView(row, wait) {
  // Looked at once the row is in, and again once its fishing line has opened under it (the
  // list can't scroll to a bottom that isn't there yet).
  var d = wait ? 380 : 120;
  setTimeout(pass, d); setTimeout(pass, d + 420);
  var by = Date.now() + 5000;
  function pass() {
    var l = $('list');
    if (aiming() && Date.now() < by) return setTimeout(pass, 300);
    if (!row.isConnected || Date.now() - inView.user < 4000 || l.scrollHeight <= l.clientHeight + 1) return;
    // Its bottom as it will be: the fishing line opening under it adds its 46 px.
    var lane = row.querySelector('.lane'), grow = lane ? Math.max(0, 46 - lane.offsetHeight) : 0;
    var top = row.getBoundingClientRect().top - l.getBoundingClientRect().top + l.scrollTop, bot = top + row.offsetHeight + grow;
    var to = top < l.scrollTop ? top - 4 : bot > l.scrollTop + l.clientHeight ? bot - l.clientHeight + 8 : null;
    if (to !== null) l.scrollTo({ top: to, behavior: still() ? 'auto' : 'smooth' });
  }
}

// Dragging the window by its header (or the empty space around the cards) also when Windows
// doesn't: a press there that reaches the page wasn't taken as the title bar, so ТЯГА is asked
// to start the drag itself. (With ten links pasted, WebView2 stopped telling Windows where the
// title bar is: the window couldn't be moved, buttons and scrolling still worked. The owner.)
document.addEventListener('mousedown', function (e) {
  if (e.button !== 0 || e.detail > 1) return;
  var t = e.target;
  var bare = t === document.body || t === document.documentElement || t.tagName === 'MAIN' || t.closest('header');
  if (!bare || t.closest('button,a,input,textarea,select,[contenteditable],.logob,.hpair,.wbtns,[role="button"]')) return;
  api('/api/window', { text: 'drag' }).catch(function () {});
});

// The list card's fold (ТЯГА's window only, see .lhead in the styles).
var fold = { on: false, gone: false, count: -1 };
function foldSummary(jobs) {
  if (!jobs.length) return $('lsum').innerHTML; // the card is leaving: keep its line
  var n = { running: 0, queued: 0, done: 0, error: 0, stopped: 0 }, run = null;
  jobs.forEach(function (j) { if (j.stopped) n.stopped++; else if (j.status in n) n[j.status]++; if (j.status === 'running') run = j; });
  var ru = LANG === 'ru';
  var esc = function (t) { return t.replace(/&/g, '&amp;').replace(/</g, '&lt;'); };
  // The number in a span of its own: the fishing line keeps it where the fish is (fishPct).
  var pct = run && waveTarget[run.id] ? fishPct(waveTarget[run.id], waveState[run.id]) : run && Math.floor(run.progress);
  var num = '<span class="lpct">' + pct + '</span>';
  // Two at once: how many, no number. Each row's number is where its own fish is; one number
  // over both would match neither.
  var runs = jobs.filter(function (j) { return j.status === 'running'; });
  var waits = runs.every(function (j) { return statusText(j) === 'waiting'; });
  var html = !run ? [] : runs.length > 1 ? [esc(waits ? (ru ? 'Ждём YouTube' : 'Waiting for YouTube') : ru ? 'Скачивается: ' + runs.length : runs.length + ' downloading')]
    : [statusText(run) === 'waiting' ? esc(ru ? 'Ждём YouTube' : 'Waiting for YouTube')
    : run.of > 1 && run.pos ? esc(ru ? 'Скачивается ' + itemWord(run) + ' ' + run.pos + ' из ' + run.of + ', всего ' : 'Downloading ' + itemWord(run) + ' ' + run.pos + ' of ' + run.of + ', ') + num + (ru ? '%' : '% of all')
    : run.progress >= 100 ? esc(T('Finishing'))
    : esc(T('Downloading') + ' ') + num + '%'];
  // Failures right after what's going on now: in a narrow window the end of the line is cut off,
  // and "1 failed" is what the line is for, more than "3 done".
  if (n.error) html.push('<span class="bad">' + (ru ? 'с ошибкой: ' + n.error : n.error + ' failed') + '</span>');
  var rest = [];
  if (n.queued) rest.push(ru ? 'в очереди: ' + n.queued : n.queued + ' queued');
  if (n.stopped) rest.push(ru ? 'не докачано: ' + n.stopped : n.stopped + ' not finished');
  if (n.done) rest.push(ru ? 'готово: ' + n.done : n.done + ' done');
  html = html.concat(rest.map(esc)).join(' · ');
  return html || (ru ? 'загрузок: ' + jobs.length : jobs.length + (jobs.length === 1 ? ' download' : ' downloads'));
}
// Nothing in the list: no list card at all, the window is just the first card. The first link
// that goes in brings the card in, open; clearing the list takes it away again (not while the
// ).
// The line under a row (an error, a note) opens and closes by its own height, so the row and the
// rows below follow it smoothly: shown in one frame, a failure made everything under it jump
// 16 px (and Retry jump back). The row's own height stays free, because its fishing line may open
// or fold at the same moment (Retry). The body's 3 px gap goes with it (a negative margin).
// While it moves, the row is "notemove": the window may grow ahead but shrinks only after
// (windowFit), and openHeight counts it at the height it's going to (dataset.h).
function noteLine(r, text, err) {
  var m = r.msg, show = !!text, was = m.dataset.to ? m.dataset.to === 'shown' : !m.hidden;
  if (show) { setText(m, text); m.className = 'sub' + (err ? ' err' : ''); }
  if (show === was) { if (!r.msgT) m.hidden = !show; return; }
  m.dataset.to = show ? 'shown' : 'hidden';
  // The first look at a row, a row being added (it opens as a whole), or "reduce motion": at once.
  if (still() || !r.j || !r.row.isConnected || r.row.classList.contains('grow')) {
    clearTimeout(r.msgT); r.msgT = 0;
    m.hidden = !show; m.style.cssText = '';
    if (!show) setText(m, '');
    return;
  }
  var h0 = m.hidden ? 0 : m.offsetHeight;
  m.hidden = false; m.style.cssText = '';
  var h1 = show ? m.offsetHeight : 0;
  m.dataset.h = h1;
  m.style.cssText = 'overflow:hidden;height:' + h0 + 'px;margin-top:' + (h0 ? 0 : -3) + 'px;opacity:' + (h0 ? 1 : 0);
  void m.offsetHeight;
  m.style.transition = 'height .3s cubic-bezier(.2,.8,.2,1),margin-top .3s cubic-bezier(.2,.8,.2,1),opacity .2s ease';
  m.style.height = h1 + 'px'; m.style.marginTop = (h1 ? 0 : -3) + 'px'; m.style.opacity = h1 ? 1 : 0;
  r.row.classList.add('notemove');
  fitLater();
  clearTimeout(r.msgT);
  r.msgT = setTimeout(function () {
    r.msgT = 0;
    r.row.classList.remove('notemove');
    m.style.cssText = '';
    if (m.dataset.to === 'hidden') { m.hidden = true; setText(m, ''); }
    fitLater();
  }, 320);
}
// A row leaves: it folds up and fades, then it's gone. With "reduce motion": at once.
function bye(row) {
  if (still() || !row.offsetHeight) return row.remove();
  row.style.height = row.offsetHeight + 'px';
  void row.offsetHeight;
  row.classList.add('bye');
  setTimeout(function () { row.remove(); fitLater(); }, 280);
}
// A new row opens up from nothing; the rows below glide down with it.
var booted = false;
// (one query, asked once: matchMedia every frame of the fishing line cost as much as drawing the fish)
var REDUCE = matchMedia('(prefers-reduced-motion: reduce)');
function still() { return REDUCE.matches; }
// Several rows at once (ten links pasted): every height is read first, then every row starts
// from nothing, one layout for all of them. One grow() after another laid the page out once per
// row: 270 ms with the CPU 6× slower (the stand measured it).
function growAll(list) {
  if (still() || !list.length) return;
  var hs = list.map(function (row) { return row.offsetHeight; });
  list.forEach(function (row, i) {
    if (!hs[i]) return;
    row.style.height = '0px'; row.style.paddingTop = row.style.paddingBottom = '0px'; row.style.opacity = '0';
  });
  void document.body.offsetHeight;
  list.forEach(function (row, i) {
    if (!hs[i]) return;
    row.classList.add('grow');
    row.style.height = hs[i] + 'px'; row.style.paddingTop = row.style.paddingBottom = row.style.opacity = '';
  });
  setTimeout(function () { list.forEach(function (row) { row.classList.remove('grow'); row.style.height = ''; }); fitLater(); }, 340);
}
function syncFold(jobs) {
  var html = foldSummary(jobs);
  if ($('lsum').innerHTML !== html) $('lsum').innerHTML = html;
  if (fold.count < 0) { if (jobs.length) { $('jobsCard').hidden = false; setFold(false, false); } else setGone(true, false); }  // first look (the card starts hidden: no joined-up corners for a moment)
  else if (jobs.length && fold.gone) setGone(false, true);                // the first link went in
  else if (jobs.length > fold.count && fold.on) setFold(false, true);     // another one, while folded
  else if (!jobs.length && !fold.gone) setGone(true, true); // the list was cleared
  fold.count = jobs.length;
}
// The list card goes away (fades, then the window shrinks to the first card) or comes in (the
// window grows first, invisibly: it's transparent; then the card fades and rises in, open).
function setGone(on, animate) {
  var card = $('jobsCard');
  fold.gone = on;
  comeWait = false;
  animate = animate && !still();
  if (on) {
    var away = function () {
      if (!fold.gone) return;
      var was = card.getBoundingClientRect().bottom;
      card.hidden = true;
      document.body.classList.add('solo'); // the area under the options comes back (empty state)
      renderPv();
      // The water stays where it was: the empty area starts as tall as the list was and settles
      // to its own height, then the window shrinks.
      var area = $('area'), d = was - document.querySelector('.card.form').getBoundingClientRect().bottom;
      if (animate && Math.abs(d) > 1) {
        area.style.minHeight = area.offsetHeight + d + 'px';
        void area.offsetHeight;
        area.classList.add('settle');
        area.style.minHeight = '';
        clearTimeout(area.settleT);
        area.settleT = setTimeout(function () { area.classList.remove('settle'); windowFit(); }, 320);
      }
      windowFit();
    };
    // The list's words fade out (0.15 s), then hand over to the empty state in one frame and the
    // window shrinks once: the reverse of how it came. The card and its water stay: when the whole
    // card faded, the empty state's water came back a frame later and the bottom of the window
    // blinked (the owner). (It vanished in one frame; folding it first and then growing the empty
    // state made the window shrink and grow again.)
    if (!animate) return away();
    card.classList.add('going');
    setTimeout(function () { card.classList.remove('going'); away(); }, 150);
    return;
  }
  fold.on = false;
  comeAt = Date.now();
  card.classList.remove('folded', 'anim', 'going');
  card.style.height = '';
  var show = function () {
    comeWait = false;
    if (fold.gone) return;
    // In one frame: the area under the options goes (the preview's links are taken out) and the list comes.
    document.body.classList.remove('solo');
    if (handOver) { var h = handOver; handOver = null; h(); } else renderPv();
    card.hidden = false;
    if (animate) { card.classList.remove('come'); void card.offsetWidth; card.classList.add('come'); }
  };
  // The height it'll need once the area under the options is gone (measured with it gone).
  var b = document.body, solo = b.classList.contains('solo'), pvh = $('pv').hidden, emh = $('empty').hidden;
  b.classList.remove('solo');
  if (handOver) $('pv').hidden = true;
  $('empty').hidden = true;
  var need = openHeight();
  b.classList.toggle('solo', solo); $('pv').hidden = pvh; $('empty').hidden = emh;
  // The card comes in right away.
  if (innerHeight >= need - 2) { lastFit = need; return show(); }
  // Until it's in, the page still has the link's preview under the options: a fit now would
  // measure that too and ask for more than the list needs (an empty band on Linux).
  comeWait = true; lastFit = need;
  askHeight(need).catch(function () {}).then(function () {
    if (!animate) return show();
    return new Promise(function (ok) { var t = setTimeout(ok, 300); addEventListener('resize', function f() { removeEventListener('resize', f); clearTimeout(t); setTimeout(ok, 30); }); }).then(show);
  });
}
// The window is as tall as the cards: full when unfolded, down to the folded line when folded.
// Growing: the window first (it's transparent, so that's invisible), then the card slides open.
// Shrinking: the card slides shut, then the window follows.
function foldedHeight() {
  var card = $('jobsCard');
  return Math.ceil($('lhead').getBoundingClientRect().bottom - card.getBoundingClientRect().top + parseFloat(getComputedStyle(card).paddingBottom) + 1);
}
// The window fits what's in it, no empty space under the list: it grows when a download is
// added (up to the full height, then the list scrolls) and shrinks when rows get shorter or go.
// Sent only when the height really changes.
function mainPad() { return parseFloat(getComputedStyle(document.querySelector('main')).paddingBottom); }
function openHeight() { // the open list card's natural height, measured without painting
  var card = $('jobsCard'), list = $('list');
  var was = [card.hidden, card.className, card.style.height];
  card.hidden = false; card.classList.remove('folded', 'anim'); card.style.height = ''; // not 'come': taking it off and back restarts its fade (the card blinked on every update)
  // Parts that are opening or folding right now count at the height they're going to.
  var moving = [];
  list.querySelectorAll('.job.grow').forEach(function (e) {
    moving.push([e, e.style.height, e.style.paddingTop, e.style.paddingBottom, e.hidden]);
    e.style.height = e.style.paddingTop = e.style.paddingBottom = '';
  });
  var n = card.offsetTop + card.offsetHeight - list.clientHeight + list.scrollHeight + mainPad();
  // A row's note line that's opening or closing: where it's going minus where it is (setting its
  // height back for a moment, as for the rows above, would stop its transition dead: noteLine).
  list.querySelectorAll('.job.notemove>.body>.sub').forEach(function (e) {
    n += (e.dataset.to === 'shown' ? +e.dataset.h : -3) - e.offsetHeight - parseFloat(e.style.marginTop || 0);
  });
  list.querySelectorAll('.job.lining .lane').forEach(function (l) { n += (l.classList.contains('shut') ? 0 : 46) - l.offsetHeight; });
  moving.forEach(function (m) { m[0].style.height = m[1]; m[0].style.paddingTop = m[2]; m[0].style.paddingBottom = m[3]; m[0].hidden = m[4]; });
  card.hidden = was[0]; card.className = was[1]; card.style.height = was[2];
  return Math.ceil(n);
}
var lastFit = 0;
// askHeight: the window's height to fit the page, n CSS pixels. ТЯГА sets it (Windows, Hyprland);
// on another Linux desktop only the browser's app window itself can (ТЯГА can't move another
// program's window there), up to the same 800 px. A browser's app window can have more than the
// page in it (a title bar, a bar the browser shows on top): that comes on top (bars).
// The window stays 80 px shorter than the screen's free height: room for the desktop's title bar,
// which the browser doesn't count, and for a panel where the browser doesn't know about it
// (Wayland). KWin maximises a window as tall as the free part of the screen, and a maximised
// window ignores resizeTo (seen on KDE Plasma at 1280×800). What's asked is also the height the
// window opens at next time (window_linux.go), so that one fits the screen too.
var PAGE_W = 625; // the browser window's width off Hyprland: see keepW below
function askHeight(n) {
  var os = document.documentElement.dataset.os, h = os ? Math.min(n, 800) + bars : n;
  if (os === 'linux') {
    h = Math.min(h, screen.availHeight - 80);
    if (h !== outerHeight || innerWidth !== PAGE_W) { if (barsWait) barsCheck(); try { resizeTo(PAGE_W + outerWidth - innerWidth, h); } catch (e) {} }
  }
  return api('/api/window', { text: 'height', n: h });
}
// bars: the browser's own height over the page's (outerHeight - innerHeight), measured when the
// page opens, and again only when the two disagree with it for a whole second of a still window.
// Right after resizeTo, outerHeight already has the new height and innerHeight still the old one
// (Chromium on KWin): that difference, taken for a bar, left the window that much too tall, an
// empty band under the water.
var bars = 0, barsWait = 0;
function barsNow() { return Math.min(200, Math.max(0, outerHeight - innerHeight)); }
function barsCheck() {
  clearTimeout(barsWait);
  barsWait = barsNow() === bars ? 0 : setTimeout(function () {
    barsWait = 0;
    if (barsNow() !== bars) { bars = barsNow(); lastFit = 0; fitLater(); } // a bar came or went: the window fits again
  }, 1000);
}
if (document.documentElement.dataset.os) { bars = barsNow(); addEventListener('resize', barsCheck); }
// PAGE_W: the browser's window off Hyprland is as wide as the options row and stays so (Windows'
// window can't be resized at all; this one the desktop lets the user drag): a wider window put
// the spare width into a gap in the row, and the sky over the header slid against the card. The
// window gets its width back a moment after it changes (browserWidth in window_linux.go).
var keepW = 0;
if (document.documentElement.dataset.os === 'linux') addEventListener('resize', function () {
  clearTimeout(keepW);
  keepW = setTimeout(function () { if (innerWidth !== PAGE_W) try { resizeTo(PAGE_W + outerWidth - innerWidth, outerHeight); } catch (e) {} }, 150);
});
// A link in the box while the list is empty: the window grows now, to about the height the
// list will need (it's transparent below the cards, so nothing shows), so that Download
// doesn't have to wait for Windows to resize the window: that wait, and the resizing during
// the animation, was the stutter. An empty box gives the room back.
var comeAt = 0, comeWait = false;
function windowFit() {
  var n;
  if (comeWait) return; // the window is growing for the list card: setGone shows it then
  if ($('jobsCard').classList.contains('going')) return; // the list's words are fading: away() fits the window once the card is out
  if (fold.gone || fold.on) {
    // From the layout, not getBoundingClientRect: at start the cards are still rising into place
    // (a 14 px slide), and measuring then made the window that much too tall.
    var card = fold.gone ? document.querySelector('.card.form') : $('jobsCard');
    n = Math.ceil(card.offsetTop + card.offsetHeight + mainPad());
  } else if ($('jobsCard').classList.contains('anim')) return; // sliding open: it fits at the end
  else n = openHeight();
  // While something in the list opens or folds, the window may grow at once (it's transparent
  // below the cards, so that's invisible) but shrinks only once it's all settled (each part
  // fits it again at its end): resizing the window every frame is what made it stutter.
  // (Also not while the list card is coming in: the room made ahead is given back after.)
  if (n < innerHeight - 1 && ($('list').querySelector('.job.grow,.job.bye,.job.lining,.job.notemove') || /settle|folding/.test($('area').className) || $('pv').querySelector('.trkp.moving') || Date.now() - comeAt < 600)) {
    if (Date.now() - comeAt < 600) setTimeout(fitLater, 650);
    return;
  }
  // Asked already and the window has it (or as much as fits): nothing to do. If Windows didn't
  // apply it (it happens when a few come at once), ask again.
  if (n === lastFit && (Math.abs(innerHeight - n) <= 1 || innerHeight >= 800)) return;
  lastFit = n;
  askHeight(n).catch(function () {});
}
var fitSoon = 0;
function fitLater() { if (!fitSoon) fitSoon = requestAnimationFrame(function () { fitSoon = 0; windowFit(); }); }
function setFold(on, animate) {
  var card = $('jobsCard');
  fold.on = on;
  $('lchev').setAttribute('aria-label', T(on ? 'Show downloads list' : 'Hide downloads list'));
  card.classList.remove('anim');
  if (!animate || still()) {
    card.classList.toggle('folded', on);
    card.style.height = on ? foldedHeight() + 'px' : '';
    windowFit();
    return;
  }
  if (on) {
    card.style.height = card.offsetHeight + 'px';
    void card.offsetHeight;
    card.classList.add('anim', 'folded');
    card.style.height = foldedHeight() + 'px';
    setTimeout(function () { if (fold.on) windowFit(); }, 260);
  } else {
    var from = card.offsetHeight;
    lastFit = openHeight();
    askHeight(lastFit).catch(function () {}).then(function () {
      return new Promise(function (ok) { var t = setTimeout(ok, 300); addEventListener('resize', function f() { removeEventListener('resize', f); clearTimeout(t); setTimeout(ok, 30); }); });
    }).then(function () {
      if (fold.on) return;
      card.classList.remove('folded');
      card.style.height = '';
      var to = card.offsetHeight;
      card.style.minHeight = '0'; // else the open card's min-height snaps it to 180 px at once, and there's little left to slide (the owner: no unfolding animation)
      card.style.height = from + 'px';
      void card.offsetHeight;
      card.classList.add('anim');
      card.style.height = to + 'px';
      setTimeout(function () { card.style.minHeight = ''; if (!fold.on) { card.classList.remove('anim'); card.style.height = ''; windowFit(); } }, 260);
    });
  }
}
$('lchev').onclick = function () { setFold(!fold.on, true); };
// The first card can grow (fragment times, an error): the folded window follows it.
if (window.ResizeObserver) new ResizeObserver(fitLater).observe(document.querySelector('.card.form'));

addEventListener('unhandledrejection', function (e) { e.preventDefault(); });
function refresh() {
  return api('/api/state')
    .then(function (s) {
      state = s;
      if ($('msg').textContent === T(OFFLINE)) $('msg').textContent = '';
      render();
    })
    .catch(function () { if ($('msg')) $('msg').textContent = T(OFFLINE); });
}

// Asking for the state: every 0.7 s while something is going on, every 2 s when nothing is
// (a click asks at once anyway), every 3 s while the window is in the tray.
function pollDelay() {
  var L = state.login || {};
  var busy = state.setup || L.open || (state.jobs || []).some(function (j) { return j.status === 'queued' || j.status === 'running'; });
  return state.hidden ? 3000 : busy ? 700 : 2000;
}
(function poll() { refresh().then(function () { setTimeout(poll, pollDelay()); }); })();
// Shown again (from the tray, un-minimised, back to the front): ask at once. Waiting for the next
// round left the list and the fishing line standing still for up to 3 s (the round while hidden)
// and then catching up in a jump. WebView2 tells the page when ТЯГА's window hides or comes back
// (Wails hides its view with the window); a click on it gives the focus anyway.
function wake() { if (!document.hidden && state.hidden !== undefined) refresh(); }
document.addEventListener('visibilitychange', wake);
addEventListener('focus', wake);

// The progress bar is a fishing line with ТЯГА's fish on it (the one from the logo). The line
// is a gentle wave the whole length, grey ahead and orange where the fish has been, and the
// fish says what's going on without words:
// - starting (no number yet): once the lane is open the line runs out from the left and the
//   fish swims in over the left edge; it waits there, level, tail going;
// - downloading: it swims along, its tail beating faster the faster the bytes come;
// - YouTube's pause: it goes grey and floats, level (the seconds count down);
// (No bubbles or drops trailing behind it: the owner found them noise, 22.11.)
// - nothing comes for 10 s: it stops, looks around, a "?" over it;
// - a playlist: the line is the track; at each new one the fish swims on, out over the right
//   edge, and the next cast brings it in from the left (seamless: the owner, 23.11);
// - converting (100 %): it is drawn in, a tug now and then, and a glint runs along the line;
// - done: the line pulls straight and the fish swims on, out over the right edge (then the
//   lane folds and the row shows the file);
// A change of state never snaps: colour, tilt and wave height grow out of the last look.
// - failed: grey, belly up, RIP; cancelled: the line snaps and it swims off.
// The bar follows the progress with a soft spring (progress comes in steps every 0.7 s; a
// spring keeps its speed when the target moves again, so it glides instead of lurching), very
// soft, critically damped, stiffer only when far behind.
// One canvas per row, drawn only while something moves (a settled one is drawn once); asleep
// while the window is hidden. "Reduce motion": the fish just sits where the progress is.
var anim = { loops: [], kick: function () { anim.loops.forEach(function (f) { f(); }); } };
var waveTarget = {}, waveState = {};
(function () {
  var root = document.documentElement, acc, dim, card;
  function colours() {
    var c = getComputedStyle(root);
    acc = c.getPropertyValue('--acc').trim(); dim = c.getPropertyValue('--dim').trim();
    card = c.getPropertyValue('--card').trim();
  }
  colours();
  themeHooks.push(function () { colours(); anim.kick(); });
  var TRACK = 'rgba(127,127,127,.32)', EYE = '#161616', GLINT = 'rgba(255,255,255,.6)';
  // A swell the fish glides over, tilting up to about 10°: 3 px every 30 px, it hopped from bump
  // to bump (19°); 2 px every 60 px read as almost flat (the owner).
  var AMP = 2.5, LEN = 50, S = 7, MID = 26; /* (26: the leap, the '?', the splashes fit in the canvas over the line and stay clear of the row above: the owner) */ // px: wave height (half), wavelength, fish size, the line in the canvas
  // Colours mixed by a number (0 = orange, 1 = grey), so a change of colour can fade.
  function rgb(c) {
    var m = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(c);
    return m ? [parseInt(m[1], 16), parseInt(m[2], 16), parseInt(m[3], 16)] : [255, 107, 44];
  }
  function mix(a, b, k) {
    var x = rgb(a), y = rgb(b);
    return 'rgb(' + [0, 1, 2].map(function (i) { return Math.round(x[i] + (y[i] - x[i]) * k); }).join(',') + ')';
  }
  // The angle nearest to `from` that looks the same as `to` (no extra turn when blending).
  function near(from, to) { return to + Math.round((from - to) / (2 * Math.PI)) * 2 * Math.PI; }
  var ACCEL = 2400; // %/s²: about 4 px more a frame, at most, in the wide window
  function spring(gap) { var k = 4 + Math.min(60, Math.max(0, gap - 12) * 1.2); return [k, 2 * Math.sqrt(k)]; }
  function ease(k) { k = Math.max(0, Math.min(1, k)); return 1 - Math.pow(1 - k, 3); }
  function easeIO(k) { k = Math.max(0, Math.min(1, k)); return k < .5 ? 2 * k * k : 1 - 2 * (1 - k) * (1 - k); }
  // How lively the tail is (0…1) from the speed: 50 KB/s lazy, 10 MB/s flat out.
  function liveliness(speed) {
    var m = /([\d.]+)\s*(KB|MB)\/s/.exec(speed || '');
    if (!m) return 0;
    var b = +m[1] * (m[2] === 'MB' ? 1048576 : 1024);
    return Math.max(0, Math.min(1, Math.log(b / 51200) / Math.log(200)));
  }

  // The fish from the logo: a fat body, a tail, the play button on its side, an eye. A thin
  // ring in the card's colour goes round it first, so the line seems to go into the fish.
  function fish(cx, x, y, col, tail, rot, dir, op) {
    if (op <= 0) return;
    cx.save();
    cx.globalAlpha = op;
    cx.translate(x, y); cx.rotate(rot); cx.scale(S * dir, S);
    function tailPath() {
      cx.save(); cx.translate(-.74, 0); cx.rotate(tail);
      cx.beginPath(); cx.moveTo(.05, 0); cx.lineTo(-.67, -.7); cx.quadraticCurveTo(-.49, 0, -.67, .7); cx.closePath();
      cx.restore();
    }
    function bodyPath() { cx.beginPath(); cx.ellipse(0, 0, 1, .87, 0, 0, 2 * Math.PI); }
    cx.lineWidth = .35; cx.lineJoin = 'round'; cx.strokeStyle = card;
    tailPath(); cx.stroke(); bodyPath(); cx.stroke();
    cx.fillStyle = col;
    tailPath(); cx.fill(); bodyPath(); cx.fill();
    cx.fillStyle = '#fff';
    cx.beginPath(); cx.moveTo(-.31, -.29); cx.lineTo(-.31, .29); cx.lineTo(.22, 0); cx.closePath(); cx.fill();
    cx.fillStyle = EYE;
    cx.beginPath(); cx.arc(.58, -.26, .12, 0, 2 * Math.PI); cx.fill();
    cx.restore();
  }
  // Where the fish is on the line at a given progress (the same sum as in draw).
  function splash(st, x, y, n, pw) {
    for (var i = 0; i < n; i++) st.parts.push({ k: 'd', x: x, y: y, vx: (Math.random() - .5) * pw * 1.6, vy: -pw * (.6 + Math.random() * .6), life: 0, max: .6, r: 1.1 });
  }

  // One row's bar. Returns whether it's still moving (false: drawn for good, no need to redraw).
  function draw(cv, now, dt, w, h) {
    var id = cv.dataset.id, t = waveTarget[id] || { p: 0, status: 'running' };
    var st = waveState[id];
    if (!st) {
      st = waveState[id] = { shown: t.p || 0, vel: 0, phase: 0, amp: 1, parts: [], mode: '', at: now, born: now + 350, // the lane opens first (and the list card fades in): then the intro
        lastP: t.p, lastPAt: now, ev: {} };
      if (t.status !== 'running') st.born = st.at = now - 1e5; // already over when the page saw it: its last look at once
    }
    var still = REDUCE.matches;
    var mode = t.status === 'done' ? 'done' : t.status === 'error' ? 'err' : t.status === 'cancelled' ? 'cancel'
      : t.wait ? 'wait' : t.conv ? 'conv' : t.ind ? 'start' : 'move';
    if (t.p !== st.lastP) { st.lastP = t.p; st.lastPAt = now; }
    // A new state (it waited in the queue, it started): "nothing came for a while" counts from now,
    // or a row that waited long in the queue started with the "?" up (one frame, the stand saw it).
    if (t.status !== st.stat) { st.stat = t.status; st.lastPAt = now; }
    if (mode === 'move' && now - st.lastPAt > 10000) mode = 'stall';
    // 100 % came in a step: it swims the rest of the way first, then the somersaults or the catch.
    var finishing = mode === 'done' || (mode === 'conv' && t.p >= 99);
    if (finishing && st.shown < 99.3 && !still) {
      mode = 'move';
      // The lane stays open until it's there and the catch has played (it folded with the fish short of the end).
      if (t.status === 'done') t.until = Math.max(t.until || 0, now + 700);
    }
    if (mode !== st.mode) {
      var over = /^(done|err|cancel)$/.test(mode);
      if (mode === 'start' && /^(err|cancel)$/.test(st.mode)) { st.born = now + 350; } // Retry: the lane opens again, it drops in again
      st.from = st.mode && st.last ? st.last : null; // the look it had: the new one grows out of it
      st.mode = mode; st.ev = {};
      if (!over) st.gone = 0; // (Retry: the fish is back)
      st.at = over && st.born < now - 9e4 ? now - 1e5 : now; // over before the page saw it: its last look at once
    }
    var tm = (now - st.at) / 1000;

    // A playlist, a new track: the one before is caught (the fish leaps where it got to, the
    // line pulls straight), then the line is cast again from the start and the fish drops onto
    // it. Nothing goes back: it's a new line, said by the leap and the cast.
    var catchK = -1;
    if (t.list && t.pos > (st.trk || 0)) {
      if (st.trk && t.status === 'running' && !still) { st.catchAt = now; st.caughtAt = st.shown; }
      st.trk = t.pos;
    }
    if (st.catchAt) {
      catchK = (now - st.catchAt) / 800;
      if (catchK >= 1 && mode === 'done') { st.catchAt = 0; catchK = -1; st.gone = 1; } // over: no new cast, the fish stays where it is
      else if (catchK >= 1) { // caught: a new cast
        st.catchAt = 0; catchK = -1; st.shown = 0; st.vel = 0; st.born = now; st.from = null;
      }
    }

    // The spring, in small steps (a long frame must not make it overshoot).
    var target = finishing ? 100 : t.p; // converting mid-playlist: where it is
    if (mode === 'err' || mode === 'cancel') { target = st.shown; st.vel = 0; } // over: it stays where it got to
    if (catchK >= 0) target = st.shown; // mid-catch: it stays where it got to
    else if (t.p < st.shown - 5 && mode !== 'done' && !t.list) { st.shown = t.p; st.vel = 0; }
    if (still) st.shown = t.list && st.catchAt ? st.shown : target;
    else if (finishing && catchK < 0) {
      // 100 % came in a step (a short clip goes 0 → 100 at once): the rest of the way is swum, not
      // sprung. A stiff spring crossed the whole line in 0.4 s, 60–90 px a frame (the stand saw
      // it). Now up to 1.3 s (less when little is left), picking up the speed it already had
      // and slowing into the end: no lurch where it starts, none where it stops.
      if (st.finAt == null) {
        st.finAt = now; st.finFrom = st.shown; st.finDur = 400 + 900 * (100 - st.shown) / 100;
        st.finV = Math.max(0, Math.min(2.5, st.vel * st.finDur / 1000 / Math.max(1, 100 - st.shown))); // its speed, as a share of the rest per the whole swim
      }
      var fk = Math.min(1, (now - st.finAt) / st.finDur), fh = st.finV * (fk * fk * fk - 2 * fk * fk + fk) + (3 * fk * fk - 2 * fk * fk * fk);
      var was = st.shown;
      st.shown = Math.max(st.shown, Math.min(100, st.finFrom + (100 - st.finFrom) * fh));
      st.vel = dt > 0 ? (st.shown - was) / dt : 0;
    } else for (var left = dt; left > 1e-4; left -= 1 / 60) {
      var d = Math.min(1 / 60, left), sp = spring(target - st.shown);
      var push = sp[0] * (target - st.shown) - sp[1] * st.vel; // (not "acc": that's the accent colour)
      // Speeding up, no harder than ACCEL: a track that came in one step after YouTube's wait
      // (0 → 98 %) set off the stiffest spring, and the fish went from still to 10 px a frame in
      // one frame (the stand's line scenario). Braking stays free: held back, it would overshoot
      // the target, and the fish never goes back.
      if (push > 0 && st.vel >= 0) push = Math.min(push, ACCEL);
      st.vel += push * d;
      st.shown = Math.max(st.shown, Math.min(100, st.shown + st.vel * d)); // never back
    }
    if (!finishing) st.finAt = null;

    var dpr = window.devicePixelRatio || 1;
    if (cv.width !== Math.round(w * dpr) || cv.height !== Math.round(h * dpr)) { cv.width = Math.round(w * dpr); cv.height = Math.round(h * dpr); }
    var cx = cv.getContext('2d');
    cx.setTransform(dpr, 0, 0, dpr, 0, 0);
    cx.clearRect(0, 0, w, h);

    var padL = 2, x0 = padL + S * 1.5, end = w - S - 3, x = x0 + Math.max(0, end - x0) * st.shown / 100;
    // g: how grey the fish is, gl: how grey the line behind it (0 orange … 1 grey). level: the
    // fish lies flat (waiting, looking round) instead of following the slope of the wave.
    var ampK = 1, g = 0, gl = 0, F = 1.3, A = .18, fx = x, dy = 0, rot = null, dir = 1, op = 1, level = false;
    var lineOp = 1, trackOp = 1, qm = 0, rip = 0, glint = -1, cut = null, wiggle = false, moving = !still;
    function wy(xx) { return MID + Math.sin(xx / LEN * 2 * Math.PI) * AMP * ampK; }
    function slope(xx) { return Math.cos(xx / LEN * 2 * Math.PI) * AMP * ampK * 2 * Math.PI / LEN; }
    var born = (now - st.born) / 1000;

    if (mode === 'start') {
      F = 1; A = .14; level = true; fx = x0; dy = Math.sin(tm * 2) * .5;
    } else if (mode === 'move') {
      var lv = liveliness(t.speed);
      F = .8 + lv * 3.4; A = .2 + lv * .15; wiggle = true;
    } else if (mode === 'wait') {
      g = 1; F = .75; A = .07; dy = Math.sin(tm * 1.6) * .6; level = true;
    } else if (mode === 'stall') {
      F = .5; A = .06; qm = ease((tm - .3) / .35); level = true;
      if (tm > .6) dir = Math.floor((tm - .6) / 1.3) % 2 ? -1 : 1;
    } else if (mode === 'conv') {
      // Converting, joining, adding the cover: the fish is being drawn in. Now and then a tug pulls
      // it back a little, head up, and it settles again; a glint runs along the line. (It turned
      // somersaults in place: it read as a spinner, or a glitch. The owner.)
      ampK = 1 - .65 * ease(tm / .5); F = 1.4; A = .14; level = true;
      glint = (tm % 1.6) / 1.6;
      var cyc = tm % 1.4, tug = cyc < .3 ? Math.sin(cyc / .3 * Math.PI) : 0;
      fx = x - 4 * tug; dy = -.6 * tug; rot = -.18 * tug;
    } else if (mode === 'done') {
      // The line pulls straight and the fish swims on, faster and faster, out over the right
      // edge, and is gone; the lane then folds with the line (the owner: seamless, 23.11).
      ampK = 1 - ease(tm / .4); F = 3; A = .3; level = true;
      lineOp = trackOp = 1 - ease((tm - .1) / .45); // the line fades as the fish leaves: nothing stays behind
      var ok = Math.min(1, tm / .6);
      fx = x + (w + 2 * S - x) * ok * ok;
      if (st.gone || ok >= 1) { op = 0; st.gone = 1; }
      moving = moving && tm < 1;
    } else if (mode === 'err') {
      g = gl = 1; A = 0;
      var e = ease(tm / .7);
      rot = Math.PI * e; dy = -2 * e + (tm < 1.6 ? Math.sin(tm * 1.1) * .4 * e : 0);
      rip = ease((tm - .6) / .4);
      moving = moving && tm < 1.6;
    } else if (mode === 'cancel') {
      var sx = x;
      if (tm < .3) { fx = sx + Math.sin(tm * 60) * 1.2; F = 4; A = .3; }
      else {
        if (!st.ev.snap) { st.ev.snap = 1; if (tm < 1) splash(st, sx, wy(sx), 4, 18); }
        var c2 = tm - .3;
        gl = 1; trackOp = Math.max(.35, 1 - c2 * 1.5);
        cut = { back: ease(c2 / .35) * 30, sag: ease(c2 / .6) * 7 };
        fx = sx + c2 * 26 + c2 * c2 * 14; dy = c2 * 8 + c2 * c2 * 22; rot = .5; op = Math.max(0, 1 - c2 / 1.3); F = 3.5; A = .25;
      }
      moving = moving && tm < 1.8;
    }
    if (still) { dy = mode === 'err' ? -2 : 0; rot = mode === 'err' ? Math.PI : 0; dir = 1; A = 0; op = mode === 'cancel' ? 0 : 1; lineOp = trackOp = 1; st.parts = []; if (mode === 'done' || mode === 'conv') ampK = mode === 'done' ? 0 : .35; }

    // A playlist, a track done: the fish swims on, faster and faster, the line filling behind it,
    // out over the right edge (the new cast brings it in from the left). Other lists (a channel
    // looked at whole) keep a dot where each video starts, up to 20.
    var of = !t.list && t.of > 1 ? t.of : 0;
    if (catchK >= 0) {
      var pOut = 100 * (w + 2 * S - x0) / Math.max(1, end - x0), pv = st.caughtAt + (pOut - st.caughtAt) * catchK * catchK;
      st.shown = Math.max(st.shown, Math.min(100, pv));
      x = x0 + Math.max(0, end - x0) * st.shown / 100;
      fx = x0 + Math.max(0, end - x0) * pv / 100;
      level = true; F = 3; A = .3; dy = 0; rot = 0; g = 0;
      moving = true;
    }

    if (rot === null) rot = level ? 0 : Math.atan(slope(fx)) * .6 * dir * Math.min(1, Math.abs(st.vel) / 2.5);
    // A new state grows out of the last look over a third of a second: no colour, tilt or
    // wave height snaps from one to the other.
    if (st.from && tm < .35 && !still) {
      var bl = easeIO(tm / .35), f0 = st.from;
      var lerp = function (a, b) { return a + (b - a) * bl; };
      ampK = lerp(f0.ampK, ampK); rot = lerp(f0.rot, near(f0.rot, rot)); dy = lerp(f0.dy, dy);
      g = lerp(f0.g, g); gl = lerp(f0.gl, gl); A = lerp(f0.A, A);
    }
    st.last = { ampK: ampK, rot: rot, dy: dy, g: g, gl: gl, A: A };
    var col = g ? mix(acc, dim, g) : acc, lineCol = gl ? mix(acc, dim, gl) : acc;
    // Coming in (the start, each new track, Retry): the line runs out from the left and the fish
    // swims in over the left edge, the way it left over the right one.
    var reveal = still ? 1 : ease(born / .5), swim = still ? 1 : ease(born / .6);
    if (swim < 1) fx = -2 * S + (fx + 2 * S) * swim;
    if (reveal < 1 || swim < 1) moving = true;
    var fy = wy(fx) + dy;
    st.phase += F * 2 * Math.PI * dt;
    var tail = still ? 0 : Math.sin(st.phase) * A;
    if (wiggle && !still) rot -= tail * .25;

    // The line: grey ahead, orange (or grey, when it's over) behind; snapped when cancelled.
    var endDone = cut ? x - cut.back : x, done = [], ahead = [], xx;
    var x1 = x0 - S * 1.1; // the line starts under the fish's tail: nothing orange behind it at 0 %
    for (xx = x1; xx <= x1 + (w - 2 - x1) * reveal; xx += 1.5) {
      if (xx <= endDone) {
        var yy = wy(xx);
        if (cut) { var u = Math.max(0, 1 - (endDone - xx) / 22); yy += u * u * cut.sag; }
        done.push(xx, yy);
      } else if (xx > x) ahead.push(xx, wy(xx));
    }
    cx.lineCap = cx.lineJoin = 'round';
    function stroke(pts, colour, width, alpha) {
      if (pts.length < 4) return;
      cx.globalAlpha = alpha; cx.strokeStyle = colour; cx.lineWidth = width;
      cx.beginPath(); cx.moveTo(pts[0], pts[1]);
      for (var i = 2; i < pts.length; i += 2) cx.lineTo(pts[i], pts[i + 1]);
      cx.stroke(); cx.globalAlpha = 1;
    }
    if (ahead.length) ahead.unshift(x, wy(x));
    stroke(ahead, TRACK, 1.6, trackOp);
    stroke(done, lineCol, 2.2, lineOp);
    if (glint >= 0) {
      var gx = x1 + glint * (x - x1), gp = []; // only along what's done
      for (xx = Math.max(x1, gx - 14); xx <= gx; xx += 1.5) gp.push(xx, wy(xx));
      stroke(gp, GLINT, 2.4, 1);
    }
    if (of && of <= 20) for (var q = 1; q < of; q++) {
      var tx = x0 + (end - x0) * q / of;
      cx.globalAlpha = lineOp; cx.fillStyle = tx <= x ? lineCol : dim; cx.strokeStyle = card; cx.lineWidth = 1.2;
      cx.beginPath(); cx.arc(tx, wy(tx), 2.7, 0, 2 * Math.PI); cx.stroke(); cx.fill(); cx.globalAlpha = 1;
    }

    // Bubbles, drops, rings on the water.
    st.parts = st.parts.filter(function (p) {
      if (p.spawn === 'tail') { p.x = fx - dir * S * 1.5; p.y = fy; }
      if (p.spawn === 'mouth') { p.x = fx + dir * S * .95; p.y = fy - S * .2; }
      if (p.spawn === 'back') { p.x = fx - S * .6; p.y = fy - S * .4; }
      p.spawn = 0;
      p.life += dt;
      if (p.life > p.max) return false;
      if (p.life < 0) return true;
      var o = 1 - p.life / p.max;
      cx.globalAlpha = o;
      if (p.k === 'r') {
        var rr = 2 + p.life * 16;
        cx.strokeStyle = acc; cx.lineWidth = 1; cx.globalAlpha = o * .8;
        cx.beginPath(); cx.ellipse(p.x, p.y, rr, rr * .3, 0, 0, 2 * Math.PI); cx.stroke();
      } else {
        p.x += p.vx * dt; p.y += p.vy * dt;
        if (p.k === 'd') { p.vy += 70 * dt; cx.fillStyle = acc; cx.beginPath(); cx.arc(p.x, p.y, p.r, 0, 2 * Math.PI); cx.fill(); }
        else { cx.strokeStyle = mode === 'wait' ? dim : acc; cx.lineWidth = .9; cx.beginPath(); cx.arc(p.x, p.y, p.r + p.life * .6, 0, 2 * Math.PI); cx.stroke(); }
      }
      cx.globalAlpha = 1;
      return true;
    });
    if (st.parts.length) moving = moving || !still;

    fish(cx, fx, fy, col, tail, rot, dir, op);
    cx.textAlign = 'center';
    if (qm > 0) {
      // Beside the fish, up to its right, over the line: straight over it, it touched the row's picture (the owner).
      var qy = fy - 5 + (still ? 0 : Math.sin(now / 1000 * 2.2) * .8);
      cx.save(); cx.globalAlpha = qm; cx.translate(fx + S + 7, qy); cx.scale(.6 + .4 * qm, .6 + .4 * qm);
      cx.fillStyle = acc; cx.font = '700 12px Onest,system-ui,sans-serif'; cx.fillText('?', 0, 0); cx.restore();
    }
    if (rip > 0) {
      cx.globalAlpha = rip; cx.fillStyle = dim; cx.font = '700 9px Onest,system-ui,sans-serif';
      cx.fillText('RIP', fx, fy - S - 3); cx.globalAlpha = 1;
    }
    // YouTube's pause: the seconds left, counted here so they tick every second.
    var rowEl = cv.closest('.job');
    if (mode === 'wait' && rowEl) setText(rowEl.querySelector('.nums'), waitText(t));
    if (t.status === 'running' && rowEl) {
      setText(rowEl.querySelector('.ovr'), ovrText(t, st));
      var lp = document.querySelector('#lsum .lpct');
      if (lp) setText(lp, '' + fishPct(t, st));
    }
    return moving;
  }

  var raf = 0, last = performance.now();
  function frame(now) {
    raf = 0;
    var dt = Math.min(.5, (now - last) / 1000), moving = false;
    last = now;
    // Every line's size first, then the drawing: a drawing writes the row's numbers, and reading
    // the next canvas's size after that made the browser lay the page out again, once a row.
    var cvs = [].map.call(document.querySelectorAll('canvas.wave'), function (cv) { return [cv, cv.clientWidth, cv.clientHeight]; });
    cvs.forEach(function (c) {
      // A folded line (a finished, waiting or failed row) isn't drawn: nothing of it shows, and
      // drawing every row's canvas every frame cost the most while downloading.
      if (c[1] && c[2] && draw(c[0], now, dt, c[1], c[2])) moving = true;
    });
    // Nothing moves any more, or the window is hidden: sleep (render() wakes it).
    if (moving && !state.hidden) raf = requestAnimationFrame(frame);
  }
  anim.loops.push(function () { if (!raf && !state.hidden) { last = performance.now(); raf = requestAnimationFrame(frame); } });
})();
// How far it is, as a number beside the fishing line: as far as the fish has got, not as far as
// the last round said. The round's number came at once and the fish swam there a second later
// (48 % with the fish still at the start). A playlist's number is the whole list's: the tracks
// before this one, and this one as far as the fish is (while a caught track swims off, none of
// the new one yet, so the number never goes back when the next cast starts at 0).
// The list's header says the same number (it said 96 % over a row at 86 %).
function fishPct(t, st) {
  var p = st ? st.shown : t.p;
  if (t.list) p = st ? ((st.trk || t.pos) - 1 + (st.catchAt ? 0 : p / 100)) / t.of * 100 : (t.pos - 1 + p / 100) / t.of * 100;
  return Math.floor(Math.max(0, Math.min(100, p || 0)));
}
function ovrText(t, st) { return t.ovr == null ? '' : t.ovr + fishPct(t, st) + '%'; }
// "Waiting for YouTube · 4 s": YouTube's pause, counted down from when it began.
function waitText(t) {
  var left = Math.max(1, Math.ceil(t.wait - (performance.now() - (t.waitAt || performance.now())) / 1000));
  return T('Waiting for YouTube · ' + left + ' s');
}

