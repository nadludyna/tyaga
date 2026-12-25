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
var LINUX = !!(document.documentElement.dataset.os || document.documentElement.dataset.gtk);

// ---------------------------------------------------------------------------
//  Words
// ---------------------------------------------------------------------------

// Languages: English and Russian, switched like the theme (the button next to it) and remembered
// (the tray menu reads it too). The words are written in English everywhere (the program's own
// texts too) and T() gives them in the language picked; a phrase put together from parts is
// written in both on the spot (tr).
var LANG = (function () {
  try { var l = localStorage.getItem('tyaga-lang'); if (l === 'en' || l === 'ru') return l; } catch (e) {}
  return 'en'; // English until Russian is picked with the globe button (the owner: English by default)
})();
var RU = {
  // the header
  'Minimize': 'Свернуть', 'Close': 'Закрыть', 'Close to tray': 'Свернуть в трей', 'Close. Downloads go on, then ТЯГА quits': 'Закрыть. ТЯГА докачает и выйдет сама',
  'Language': 'Язык', 'Light or dark theme': 'Светлая или тёмная тема', 'Light theme': 'Светлая тема', 'Dark theme': 'Тёмная тема',
  'Keep on top': 'Держать поверх окон', 'Keep on top of other windows': 'Держать поверх других окон', 'Let other windows cover it': 'Не держать поверх других окон',
  'YouTube account': 'Аккаунт YouTube', 'Sign in to YouTube': 'Войти в YouTube', 'Signed in to YouTube': 'Вход в YouTube есть', 'Waiting for you to sign in': 'Жду, пока ты войдёшь',
  'Only some videos need it: 18+, private ones, those for members. ТЯГА never sees the password.': 'Это нужно не всем видео, а только 18+, закрытым и тем, что для спонсоров. Пароль ТЯГА не видит.',
  'Finish on the page that opened in your browser.': 'Заверши вход на странице, которая открылась в браузере.', 'Finish in the window that opened.': 'Заверши вход в окне, которое открылось.',
  'Sign in': 'Войти', 'Sign out': 'Выйти', 'Open the page again': 'Открыть страницу ещё раз',
  'Updating…': 'Обновляю…', 'Update after the downloads finish': 'Обновить можно, когда закончатся загрузки',
  "ТЯГА is still getting what it needs to work. Update once that's done.": 'ТЯГА ещё докачивает нужные программы. Обновишь, когда закончит.',
  "The new version couldn't be put in place. It goes in at the next start.": 'Не получилось поставить новую версию. Она встанет при следующем запуске.', "The new version couldn't be started. It goes in at the next start.": 'Новая версия не запустилась. Она встанет при следующем запуске.',
  "A part of ТЯГА keeps disappearing: an antivirus may be deleting it. Add ТЯГА's folder to its exceptions.": 'Часть ТЯГИ всё время пропадает: возможно, её удаляет антивирус. Добавь папку ТЯГИ в его исключения.',
  "There's no new version to update to.": 'Новой версии для обновления нет.', 'Wait for the downloads to finish, then update.': 'Дождись конца загрузок, потом обновляй.',
  // the field and the options
  'YouTube link, or a name to search for': 'Ссылка с YouTube или название для поиска', 'Another link, or a name to search for': 'Ещё одна ссылка или название',
  'Paste': 'Вставить', 'Find': 'Найти', 'Add': 'Добавить', 'Clear': 'Очистить',
  'Video': 'Видео', 'Audio': 'Аудио', 'Download': 'Скачать', 'Best': 'Лучшее',
  'Video or audio': 'Видео или аудио', 'Video quality': 'Качество видео', 'Audio format': 'Формат звука', 'Where files go': 'Куда сохранять',
  'Up to 1080p the video opens anywhere, in video editors too.': 'До 1080p видео откроется везде, и в видеоредакторах тоже.',
  'Plays anywhere': 'Играет везде', "YouTube's own sound, as it is": 'Звук YouTube как есть',
  'Music': 'Музыка', 'Videos': 'Видео', 'Open the folder': 'Открыть папку', 'Another folder…': 'Другая папка…', 'Back to Music and Videos': 'Вернуть «Музыку» и «Видео»',
  'Back to Music and Videos.': 'Снова в «Музыку» и «Видео».',
  "There's no link in it.": 'Ссылки в этом нет.',
  'Add at least one link.': 'Добавь хотя бы одну ссылку.',
  'First paste a link or type a name.': 'Сначала вставь ссылку или напиши название.',
  "Copy a video's link first, then paste it.": 'Сначала скопируй ссылку на видео, потом вставь её сюда.',
  "There's no link in what you copied.": 'В том, что скопировано, нет ссылки.',
  'Press Ctrl+V to paste.': 'Нажми Ctrl+V, чтобы вставить.',
  "This link is cut short: copy it again.": 'Ссылка обрезана: скопируй её ещё раз.',
  "This is a YouTube page, not a video: open a video and copy its link.": 'Это страница YouTube, а не видео: открой видео и скопируй его ссылку.',
  'Already above': 'Уже добавлено', 'Already in the list': 'Уже в списке', 'Already downloaded': 'Уже скачано', 'Nothing picked in the playlist': 'В плейлисте ничего не выбрано', 'Nothing picked': 'Ничего не выбрано',
  'No details, but you can still try to download it': 'Подробностей нет, но скачать можно попробовать', 'No details': 'Подробностей нет',
  // a link's card
  'Remove': 'Убрать', 'Remove all': 'Убрать все', 'Looking at the link…': 'Смотрю, что за ссылка…', 'Still looking. You can download without waiting.': 'Всё ещё смотрю. Скачать можно и не дожидаясь.',
  'Fragment': 'Фрагмент', 'Download only a part of it': 'Скачать только часть', 'The whole of it': 'Целиком', 'from': 'с', 'to': 'до',
  'Without ads': 'Без рекламы', 'Only the music': 'Только музыка',
  'Cut out the ads people marked in SponsorBlock': 'Вырезать рекламу, которую отметили люди в SponsorBlock', 'Cut out the talking people marked in SponsorBlock': 'Вырезать разговоры, которые отметили люди в SponsorBlock',
  'A file for each chapter': 'Каждую главу отдельным файлом', 'One file with chapters': 'Один файл с главами', 'As one file': 'Одним файлом',
  'The link starts there': 'Ссылка ведёт на это место', 'Live': 'Эфир',
  'Pick what to download': 'Выбрать, что скачать', 'This video': 'Это видео', 'Tick all': 'Выбрать все', 'Untick all': 'Снять все',
  // found by words
  'Close the search': 'Закрыть поиск', 'Add and keep looking': 'Добавить и искать дальше',
  "Couldn't search": 'Поиск не удался', 'Nothing found': 'Ничего не нашлось', 'No connection to YouTube. Check your internet.': 'Нет связи с YouTube. Проверь интернет.',
  'YouTube is limiting requests: try again later.': 'YouTube ограничивает запросы: попробуй позже.', 'Something went wrong on the way. Try once more, or paste a link.': 'Что-то пошло не так. Попробуй ещё раз или вставь ссылку.',
  "I'll search as soon as ТЯГА is ready": 'Поищу, как только всё будет готово', 'Try again': 'Повторить', 'Try other words, or paste a link.': 'Попробуй другие слова или вставь ссылку.',
  // the empty window, the first start
  'Nothing on the hook yet': 'На крючке пока пусто',
  'Paste a link above: a video, a song or a whole playlist. Or type a name, and ТЯГА will find it.': 'Вставь ссылку на видео, песню или целый плейлист. Или напиши название, и ТЯГА найдёт сама.',
  'Getting the tackle ready': 'Готовлю снасти', 'Unpacking': 'Распаковываю', 'Less than a minute': 'Меньше минуты',
  'Fetching the programs it needs, only once. You can paste a link and press Download: it starts by itself.': 'Докачиваю нужные программы, только один раз. Уже можно вставить ссылку и нажать «Скачать»: начнётся само.',
  'You can paste a link and press Download: it starts by itself.': 'Уже можно вставить ссылку и нажать «Скачать»: начнётся само.', 'Checking the sign-in': 'Проверяю вход', 'It takes a few seconds.': 'Это займёт несколько секунд.',
  "Couldn't get the programs ТЯГА needs": 'Нужные программы не скачались',
  'Check your internet connection.': 'Проверь подключение к интернету.', 'Something is missing': 'Чего-то не хватает',
  "GitHub doesn't answer from this network, and ТЯГА's tools are there. Try another network or a VPN.": 'GitHub из этой сети не отвечает, а нужные ТЯГЕ программы лежат там. Попробуй другую сеть или VPN.',
  "There's no space left on the disk: ТЯГА needs about 700 MB.": 'На диске кончилось место: ТЯГЕ нужно около 700 МБ.', 'The download came damaged. ТЯГА tries again.': 'Скачалось с ошибкой. ТЯГА пробует ещё раз.',
  "ТЯГА can't write in its own folder: move it somewhere else, to the Desktop for example.": 'ТЯГА не может писать в свою папку: перенеси её в другое место, например на рабочий стол.',
  // the list
  'Downloads': 'Загрузки', "Couldn't download": 'Не скачалось', 'Downloaded': 'Скачано',
  'Copy all files': 'Копировать все файлы', 'Clear finished. The files stay': 'Убрать готовые. Файлы останутся', 'Clear the ones that failed or were stopped': 'Убрать то, что не скачалось и остановлено', 'Hide the list': 'Свернуть список', 'Show the list': 'Развернуть список',
  'Stop all': 'Остановить все', 'Resume all': 'Докачать все', 'Retry all': 'Повторить все',
  'The file was moved or deleted': 'Файл перенесли или удалили', 'Download again': 'Скачать ещё раз', 'Undo': 'Вернуть', 'Removed from the list.': 'Убрано из списка.', 'Removed from the list. The file stays.': 'Убрано из списка. Файл на месте.',
  'Queued': 'В очереди', 'Getting ready': 'Готовлюсь', 'Finishing': 'Завершаю', 'Done': 'Готово', 'Cancelled': 'Отменено', 'Stopped': 'Остановлено',
  'Starts when ТЯГА is ready': 'Начну, когда всё будет готово', 'Waiting for YouTube': 'YouTube просит подождать',
  
  'Retry': 'Повторить', 'Resume': 'Докачать', 'Stop': 'Остановить', 'More': 'Ещё', 'Play': 'Включить', 'Open': 'Открыть', 'Show in the folder': 'Показать в папке', 'Copy the file': 'Копировать файл',
  'Rename': 'Переименовать', 'Also as video': 'Скачать ещё и видео', 'Also as audio': 'Скачать ещё и звук', 'Download as video': 'Скачать как видео', 'Download as audio': 'Скачать как звук', 'Copy the link': 'Копировать ссылку', 'Open on YouTube': 'Открыть на YouTube', 'Open the page': 'Открыть страницу', 'Copy the error': 'Копировать ошибку', 'Remove from the list': 'Убрать из списка',
  'Copied': 'Скопировано', "Couldn't copy": 'Не получилось скопировать', 'File copied. Paste it into a chat: Ctrl+V': 'Файл скопирован. Вставь его в чат: Ctrl+V',
  'Title': 'Название', 'Author': 'Автор', 'Save': 'Сохранить', 'Cancel': 'Отменить', 'Enter a title.': 'Впиши название.',
  // steps (jobs.go)
  'Reading the video page': 'Читаю страницу видео', 'Asking YouTube about the video': 'Спрашиваю у YouTube про это видео', "Passing YouTube's check": 'Прохожу проверку YouTube',
  'Downloading the picture': 'Качаю картинку', 'Downloading the sound': 'Качаю звук', 'Joining the picture and the sound': 'Склеиваю картинку и звук', 'Adding the cover': 'Добавляю обложку',
  'Cutting out the ads': 'Вырезаю рекламу', 'Finding where the ads are': 'Ищу, где реклама', 'Downloading the video': 'Качаю видео', 'Downloading the fragment': 'Качаю фрагмент', 'Already in the folder': 'Уже скачано', 'Found the album cover': 'Нашёл обложку альбома', 'Tagging the tracks': 'Подписываю треки', 'Gluing into one file': 'Склеиваю в один файл',
  'YouTube changed something. Updating and trying again': 'YouTube что-то поменял. Обновляюсь и пробую ещё раз',
  // what went wrong (jobs.go, login.go, edit.go)
  'This playlist is private or was removed.': 'Этот плейлист закрыт или удалён.', 'This channel has nothing there: try the link to its videos, Shorts or playlists.': 'На этой странице канала ничего нет: попробуй ссылку на его видео, Shorts или плейлисты.', "Couldn't open it.": 'Не получилось открыть.', "This channel was removed or isn't available.": 'Этот канал удалили или он недоступен.',
  'This video is private.': 'Это закрытое видео.', "This video was removed or isn't available.": 'Это видео удалили или оно недоступно.', "Only for this channel's members.": 'Это видео только для спонсоров канала.',
  "This video isn't available in your country.": 'Это видео недоступно в твоей стране.', "It hasn't started yet: try again after the premiere.": 'Ещё не началось: попробуй после премьеры.',
  "It's live now: it can be downloaded when it ends.": 'Сейчас идёт эфир: скачать можно, когда закончится.', "There's nothing to download here.": 'Здесь нечего скачивать.',
  'YouTube asks you to sign in.': 'YouTube просит войти в аккаунт.',
  'Only for YouTube Music Premium.': 'Это только для YouTube Music Premium.', 'This video has to be bought or rented on YouTube.': 'Это видео на YouTube продают или дают напрокат.', "This video is protected: it can't be downloaded.": 'Это видео защищено: скачать его нельзя.',
  "YouTube asks you to sign in to make sure you're not a robot.": 'YouTube просит войти: хочет убедиться, что ты не робот.', 'YouTube asks you to sign in: this video is for adults only.': 'YouTube просит войти: это видео только для взрослых.',
  'ТЯГА takes the sign-in from a browser: install Firefox, sign in to YouTube in it and try again.': 'ТЯГА берёт вход из браузера: поставь Firefox, войди в нём в YouTube и попробуй ещё раз.',
  'YouTube asks you to sign in. ТЯГА takes the sign-in from a browser: install Firefox, sign in to YouTube in it and try again.': 'YouTube просит войти. ТЯГА берёт вход из браузера: поставь Firefox, войди в нём в YouTube и попробуй ещё раз.',
  "YouTube changed something and ТЯГА can't download this yet. Try again later.": 'YouTube что-то поменял, и ТЯГА пока не может это скачать. Попробуй позже.',
  'YouTube refused: Retry usually helps.': 'YouTube отказал: обычно помогает «Повторить».', "The site doesn't answer. Check your internet.": 'Сайт не отвечает. Проверь интернет.',
  "The files are downloaded, but they couldn't be joined into one. Copy the error to see the details.": 'Файлы скачаны, но склеить их в один не вышло. Подробности — в тексте ошибки, его можно скопировать.',
  "ТЯГА can't read the sign-in from your browser any more. Sign in again if a video asks for it.": 'ТЯГА больше не может взять вход из твоего браузера. Войди ещё раз, если видео этого попросит.',
  'This page has several videos, so only the first one.': 'На этой странице несколько видео, поэтому только первое.',
  "The downloads folder isn't there: plug the drive in or pick another one.": 'Папки для загрузок нет на месте: подключи диск или выбери другую.',
  'YouTube refused several times. Try again later.': 'YouTube несколько раз отказал. Попробуй позже.', "There's no space left on the disk. Free some up.": 'На диске кончилось место. Освободи немного.',
  "ТЯГА can't write to this folder: pick another one.": 'В эту папку нельзя сохранять: выбери другую.', "ТЯГА can't download from this page.": 'С этой страницы ТЯГА качать не умеет.',
  "Couldn't download it. Copy the error to see the details.": 'Скачать не получилось. Подробности — в тексте ошибки, скопируй его.',
  "SponsorBlock didn't answer: the ads are still in.": 'SponsorBlock не ответил: реклама осталась.', 'The picked videos are no longer in the playlist.': 'Выбранных видео в плейлисте больше нет.',
  "The fragment times look wrong. Examples: 1:20, 0:45, 1:02:03; \"to\" after \"from\".": 'Время фрагмента не похоже на правду. Примеры: 1:20, 0:45, 1:02:03; «до» позже «с».',
  "ТЯГА is still getting ready. Sign in again once it's done.": 'ТЯГА ещё готовится. Войди снова, когда она будет готова.', "Couldn't open the sign-in window.": 'Не получилось открыть окно входа.',
  "Couldn't take the sign-in from that window. Try once more.": 'Не получилось взять вход из того окна. Попробуй ещё раз.', 'Not signed in: the window was closed before YouTube opened with your account.': 'Вход не выполнен: окно закрыли раньше, чем YouTube открылся с твоим аккаунтом.',
  "Couldn't save the sign-in next to the program.": 'Не получилось сохранить вход рядом с программой.', "Couldn't change the file. If it's open in a player, close it and try again.": 'Не получилось изменить файл. Если он открыт в плеере, закрой его и попробуй ещё раз.',
  "The file isn't there any more: it was moved or deleted.": 'Файла уже нет на месте: его перенесли или удалили.',
  'ТЯГА is not responding. Start the program again.': 'ТЯГА не отвечает. Запусти программу заново.', "That didn't work. Try again.": 'Не получилось. Попробуй ещё раз.',
};
var RU_RE = [
  [/^Playlist: (.*)$/, 'Плейлист: $1'], [/^Converting to (\w+)$/, 'Конвертирую в $1'],
  [/^Signed in via (.+)$/, 'Вход через $1'], [/^Update to (v[\d.]+)$/, 'Обновить до $1'], [/^Downloads now go to (.+)\.$/, 'Теперь файлы сохраняются в $1.'],
  [/^This doesn't look like a link: (.+)$/, 'Это не похоже на ссылку: $1'],
  [/^A YouTube Mix never ends, so only the first (\d+) videos\.$/, 'Микс YouTube бесконечный, поэтому только первые $1 видео.'],
  [/^Didn't see you sign in to YouTube in (.+)\. Sign in there, then click Sign in again\.$/, 'Не вижу входа в YouTube в $1. Войди там и нажми «Войти» ещё раз.'],
  [/^There's no ready-made (\S+) for this computer\. Install it, and ТЯГА will find it\.$/, 'Для этого компьютера нет готового $1. Установи его, и ТЯГА его найдёт.'],
  // Joining a playlist's files that differ: "… · 40%" once it's known how far.
  [/^Making the (videos|tracks) alike, this takes a while(?: · (\d+)%)?$/, function (m, what, pct) { return 'Привожу ' + (what === 'videos' ? 'видео' : 'треки') + ' к одному виду, это не быстро' + (pct ? ' · ' + pct + '%' : ''); }],
  [/^(\d+) (?:track|video)s? (?:was|were) skipped: (.*)\.$/, function (m, n, why) { return 'Пропущено: ' + n + ' (' + ({ 'private': 'доступ закрыт', 'removed or not available': 'удалено или недоступно', "only for the channel's members": 'только для спонсоров канала', 'not available in your country': 'недоступно в твоей стране', 'not out yet': 'ещё не вышло', 'only for YouTube Music Premium': 'только для YouTube Music Premium', 'paid': 'платное', 'protected': 'защищено' }[why] || why) + ').'; }],
  [/^(\d+) (?:track|video)s? (?:was|were) skipped\.\s*(.*)$/, function (m, n, rest) { return 'Пропущено: ' + n + '. ' + T(rest); }],
];
function T(s) {
  if (LANG !== 'ru' || !s) return s;
  if (Object.prototype.hasOwnProperty.call(RU, s)) return RU[s];
  for (var i = 0; i < RU_RE.length; i++) if (RU_RE[i][0].test(s)) return s.replace(RU_RE[i][0], RU_RE[i][1]);
  return s;
}
function tr(en, ru) { return LANG === 'ru' ? ru : en; }
function quoted(s) { return tr('“' + s + '”', '«' + s + '»'); }
// Sizes and times as yt-dlp's numbers come: "3.1 MB of 5 MB" (Russian writes a comma in them).
function Tnums(s) {
  if (LANG !== 'ru' || !s) return s;
  return s.replace(/(\d)\.(\d)/g, '$1,$2').replace(/ of /g, ' из ').replace(/([\d.,]+ [KMG]?B) so far/g, 'уже $1').replace(/\bGB\b/g, 'ГБ').replace(/\bMB\b/g, 'МБ').replace(/\bKB\b/g, 'КБ').replace(/\/s\b/g, '/с');
}
function plural(n, one, few, many) { var a = n % 10, b = n % 100; return a === 1 && b !== 11 ? one : a >= 2 && a <= 4 && (b < 12 || b > 14) ? few : many; }
// The page's fixed words: data-t (text), data-ph (placeholder), aria-label; hints (data-tip) are
// translated when shown.
function applyLang() {
  document.documentElement.lang = LANG;
  document.querySelectorAll('[data-t]').forEach(function (e) { e.textContent = T(e.dataset.t); });
  document.querySelectorAll('[data-ph]').forEach(function (e) { e.placeholder = T(e.dataset.ph); });
  if (!booted) document.querySelectorAll('[aria-label]').forEach(function (e) { e.dataset.al = e.getAttribute('aria-label'); });
  document.querySelectorAll('[data-al]').forEach(function (e) { e.setAttribute('aria-label', T(e.dataset.al)); });
  $('msg').textContent = T(saidText);
  // In the language it switches to: whoever needs it can't read the other one.
  $('lang').dataset.tip = LANG === 'ru' ? 'Switch to English' : 'Переключить на русский';
}

// ---------------------------------------------------------------------------
//  Small tools
// ---------------------------------------------------------------------------

function $(id) { return document.getElementById(id); }
function el(tag, cls, text) {
  var e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
}
function title(tag, cls, text) { var e = el(tag, cls, text); e.dir = 'auto'; return e; } // someone's own words: Arabic and Hebrew start at the right
function setText(e, t) { if (e.textContent !== t) e.textContent = t; }
function pad(n) { return (n < 10 ? '0' : '') + n; }
function clockOf(s) { s = Math.round(s || 0); var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60; return (h ? h + ':' + pad(m) : m) + ':' + pad(s % 60); }
// "≈ 48 MB", "4.2 MB", "1.3 GB" (MB as yt-dlp counts them, 1024 × 1024).
function sizeOf(b) { var mb = b / 1048576; return Tnums(mb >= 1000 ? (mb / 1024).toFixed(1) + ' GB' : (mb >= 10 ? Math.round(mb) : Math.max(.1, mb).toFixed(1)) + ' MB'); }
function sizeText(b) { return '≈ ' + sizeOf(b); }

// One set of icons, 24 × 24, drawn with one line (class i).
var I = {
  paste: '<path d="M9 4.5H7a2 2 0 0 0-2 2V19a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V6.5a2 2 0 0 0-2-2h-2"/><rect x="9" y="3" width="6" height="4" rx="1.5"/>',
  link: '<path d="M10 14a4 4 0 0 0 5.7 0l3-3A4 4 0 0 0 13 5.3l-1 1"/><path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"/>',
  find: '<circle cx="10.5" cy="10.5" r="6"/><path d="m15 15 5 5"/>', plus: '<path d="M12 5.5v13M5.5 12h13"/>',
  video: '<rect x="3" y="5.5" width="18" height="13" rx="3"/><path d="m10.2 9.3 4.6 2.7-4.6 2.7z"/>',
  audio: '<path d="M9 18V5.5l11-2V16"/><circle cx="6.2" cy="18" r="2.8"/><circle cx="17.2" cy="16" r="2.8"/>',
  chev: '<path d="m7.5 10 4.5 4.5 4.5-4.5"/>', up: '<path d="m7 14.5 5-5 5 5"/>',
  folder: '<path d="M3 7.5A2.5 2.5 0 0 1 5.5 5h3.3a2 2 0 0 1 1.5.7L11.5 7h7A2.5 2.5 0 0 1 21 9.5v7a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 16.5z"/>',
  folderTo: '<path d="M21 11V9.5A2.5 2.5 0 0 0 18.5 7h-7l-1.2-1.3a2 2 0 0 0-1.5-.7H5.5A2.5 2.5 0 0 0 3 7.5v9A2.5 2.5 0 0 0 5.5 19h6"/><path d="M15 17h6.5m-3-3 3 3-3 3"/>',
  undo: '<path d="M4.5 9.5h9a5.5 5.5 0 0 1 0 11H9M4.5 9.5l4-4M4.5 9.5l4 4"/>',
  down: '<path d="M12 4v11M7 10.5l5 5 5-5M5 20h14"/>', arrow: '<path d="M12 19V5M6 11l6-6 6 6"/>',
  cut: '<circle cx="6" cy="6.5" r="2.8"/><circle cx="6" cy="17.5" r="2.8"/><path d="M20 5 8.3 15.9M14.5 13.7 20 19M8.3 8.2l3.2 2.8"/>',
  noads: '<circle cx="12" cy="12" r="8.5"/><path d="m6 6 12 12"/>',
  split: '<path d="M4 6.5h16M4 12h16M4 17.5h16"/>', join: '<path d="M4 5h16M4 19h16M12 5v4.5m0 5V19M9 9.5 12 12.5l3-3M9 14.5"/>',
  check: '<path d="m5.5 12.5 4.3 4.3L18.5 8"/>', x: '<path d="m6.5 6.5 11 11M17.5 6.5l-11 11"/>', min: '<path d="M6.5 12h11"/>',
  pen: '<path d="m4.5 19.5.9-4L16 4.9a1.9 1.9 0 0 1 2.7 0l.4.4a1.9 1.9 0 0 1 0 2.7L8.5 18.6zM14 7l3 3"/>',
  copy: '<rect x="8.5" y="8.5" width="12" height="12" rx="2.5"/><path d="M15.5 8.5V6A2.5 2.5 0 0 0 13 3.5H6A2.5 2.5 0 0 0 3.5 6v7A2.5 2.5 0 0 0 6 15.5h2.5"/>',
  sweep: '<path d="M4 6.5h16M4 12h9M4 17.5h7M15.5 14.5l5 5m0-5-5 5"/>',
  user: '<circle cx="12" cy="8.5" r="3.7"/><path d="M4.8 20a7.3 7.3 0 0 1 14.4 0"/>',
  globe: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c5 5 5 12 0 17-5-5-5-12 0-17"/>',
  retry: '<path d="M19.5 12a7.5 7.5 0 1 1-2.3-5.4M19.5 4v4h-4"/>',
  note: '<path d="M14 3.5H7.5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V8zM14 3.5V8h4.5M9 12.5h6M9 16h4"/>',
  clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>',
  pin: '<path class="pinb" d="M9 4h6l-.8 6 2.8 3v2H7v-2l2.8-3z"/><path d="M12 15v5.5"/>',
  more: '<path d="M5.5 12h.01M12 12h.01M18.5 12h.01" stroke-width="3"/>',
  play: '<path d="M8.5 5.8v12.4a1 1 0 0 0 1.5.9l10-6.2a1 1 0 0 0 0-1.8L10 4.9a1 1 0 0 0-1.5.9z"/>',
  out: '<path d="M13.5 4.5h6v6M19.5 4.5 11 13M17 14v3.5a2 2 0 0 1-2 2H6.5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2H10"/>',
};
function ic(n, c) { return '<svg class="i' + (c ? ' ' + c : '') + '" viewBox="0 0 24 24" aria-hidden="true">' + I[n] + '</svg>'; }
function setIcon(e, n) { if (e.dataset.i !== n || !e.firstChild) { e.dataset.i = n; e.setAttribute('viewBox', '0 0 24 24'); e.setAttribute('aria-hidden', 'true'); e.innerHTML = I[n]; } }
document.querySelectorAll('svg[data-i]').forEach(function (e) { setIcon(e, e.dataset.i); });
function button(cls, icon, tip, run) {
  var b = el('button', cls);
  b.type = 'button';
  if (icon) b.innerHTML = ic(icon);
  if (tip) hint(b, tip);
  if (run) b.onclick = run;
  return b;
}
// A button's hint, which is its name for a screen reader too. In English: translated where it's shown.
function hint(b, tip) { if (b.dataset.tip === tip && b.dataset.al === tip) return; b.dataset.tip = b.dataset.al = tip; b.setAttribute('aria-label', T(tip)); }
// Someone's own words (a channel, a track) in the middle of a line: from right to left, they'd mix up
// the numbers after them.
function iso(s) { return /[\u0590-\u08ff]/.test(s || '') ? '\u2068' + s + '\u2069' : s || ''; }

// Request to the server: no body — GET, with a body — POST. ms: how long to wait for the answer
// (left out: as long as it takes; a folder dialog or a look at a link takes its time), or a signal
// that ends the waiting.
function api(path, body, ms) {
  return fetch(path, {
    method: body ? 'POST' : 'GET',
    headers: { 'x-token': TOKEN, 'content-type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
    signal: ms instanceof AbortSignal ? ms : ms && AbortSignal.timeout ? AbortSignal.timeout(ms) : undefined,
  }).then(function (r) {
    if (!r.ok) throw new Error(r.status);
    return r.json();
  });
}
// The line under the field: what went wrong. One thing at a time; it goes when what it's about
// changes: say('', why) clears only what was said for that reason. What to do next isn't said
// here but in a bubble where the click was (tipNow). text: in English, it follows the language.
var said = '', saidText = '', OFFLINE = 'ТЯГА is not responding. Start the program again.', FAILED = "That didn't work. Try again.";
function say(text, why) {
  var m = $('msg');
  if (!text && why && said !== why) return;
  said = text ? why || 'form' : '';
  saidText = text || '';
  if (m.textContent === T(saidText)) return;
  glide(function () { m.textContent = T(saidText); });
}
// A call that didn't get an answer to use: ТЯГА answered with an error (a number), or not at all.
// lost: a click never got there. When ТЯГА answers again, it's said that the click did nothing.
var lost = false;
function broke(e) { if (/^\d+$/.test(e && e.message)) say(FAILED, 'act'); else { lost = true; say(OFFLINE, 'offline'); } }
// A button's call to ТЯГА: a failure is said, never swallowed (AGENTS.md). ТЯГА gone: the "not
// responding" line; ТЯГА answered with an error: "That didn't work". The caller gets {} then, so a
// .then() after it still runs (and refreshes the list). but: an error that's said somewhere else.
function act(path, body, but) {
  return api(path, body).then(function (r) {
    say(r && r.error && !(but && but.test(r.error)) ? r.error : '', 'act');
    return r || {};
  }, function (e) { broke(e); return {}; });
}

// (one query, asked once: matchMedia every frame of the fishing line cost as much as drawing the fish)
var REDUCE = matchMedia('(prefers-reduced-motion: reduce)');
function still() { return REDUCE.matches; }

// Hints: one bubble (#tip). It shows half a second after the mouse stops on something with a
// hint, below it, or above when there's no room below, and never past the window's edges. A click
// hides it; tipNow() says something at once, where the thing is (copied, a button that can't do
// anything yet), for as long as it takes to read.
var tipNow = (function () {
  var tip = $('tip'), on = null, timer = 0, stay = 0;
  function hide() { clearTimeout(timer); on = null; stay = 0; tip.classList.remove('on'); }
  function show(t, text) {
    if (!text && t.getAttribute('aria-expanded') === 'true') return; // its drop-down is open: the hint would cover it
    text = text || (t.dataset.tip || '').split('\n').map(T).join('\n');
    if (!text || !t.isConnected || !t.getClientRects().length || getComputedStyle(t).pointerEvents === 'none') return; // gone meanwhile (✕ of a row that finished)
    tip.textContent = text;
    var r = t.getBoundingClientRect(), w = tip.offsetWidth, h = tip.offsetHeight, gap = 8, box = $('win').getBoundingClientRect();
    var below = r.bottom + gap + h <= innerHeight - 4;
    var x = Math.max(box.left + 8, Math.min(box.right - w - 8, r.left + r.width / 2 - w / 2));
    var y = below ? r.bottom + gap : Math.max(4, r.top - gap - h);
    tip.style.transform = 'translate(' + Math.round(x) + 'px,' + Math.round(y) + 'px)';
    tip.classList.add('on');
  }
  // Only for a pointer that has moved since the last click or key: what appears or changes under one
  // at rest isn't being asked about.
  var rest = false, atX = 0, atY = 0;
  function press(e) { hide(); rest = true; if (e.clientX !== undefined) { atX = e.clientX; atY = e.clientY; } }
  addEventListener('mousemove', function (e) { if (rest && Math.abs(e.clientX - atX) + Math.abs(e.clientY - atY) > 2) { rest = false; over(e); } atX = rest ? atX : e.clientX; atY = rest ? atY : e.clientY; });
  addEventListener('mouseover', over);
  function over(e) {
    if (rest) return;
    var t = e.target.closest && (e.target.closest('[data-tip]') || cutOff(e.target.closest('.name,.nums,.pvt,.pvm,.hn,.hm,.cn,.nt,.pvh>span')));
    if (t === on || Date.now() < stay) return;
    hide();
    if (!t) return;
    on = t;
    timer = setTimeout(function () { if (on === t) show(t, t.dataset.tip ? '' : t.textContent); }, 500);
  }
  // A name that didn't fit: its hint is the whole of it.
  function cutOff(t) { return t && (t.scrollWidth > t.clientWidth + 1 || t.scrollHeight > t.clientHeight + 1) ? t : null; }
  addEventListener('pointerdown', press, true);
  addEventListener('keydown', press, true);
  addEventListener('wheel', press, { passive: true });
  document.documentElement.addEventListener('mouseleave', function () { if (Date.now() >= stay) hide(); });
  return function (t, text) {
    hide();
    on = t;
    show(t, text);
    $('live').textContent = tip.textContent; // for a screen reader: the bubble alone isn't read out
    var ms = Math.max(2200, 1200 + tip.textContent.length * 45); // as long as it takes to read
    stay = Date.now() + ms;
    timer = setTimeout(hide, ms);
  };
})();

// Enter held down does one thing: held on a card's ×, it went on to the next card's as that one got
// the focus, and took all of them away; held in the field, it added the link and downloaded it before
// its card was seen.
addEventListener('keydown', function (e) { if (e.repeat && e.key === 'Enter') { e.preventDefault(); e.stopPropagation(); } }, true);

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

// ---------------------------------------------------------------------------
//  The options: what every download is made with
// ---------------------------------------------------------------------------

var state = { jobs: [] }; // ТЯГА's last answer (/api/state)
var opt = { mode: 'audio', format: 'mp3', quality: '1080' };
// What stays the same from link to link is remembered in this browser. Storage may be unavailable
// (private mode): then it starts from the defaults.
(function () {
  var s = null;
  try { s = JSON.parse(localStorage.getItem('tyaga')); } catch (e) {}
  if (!s) return;
  if (s.mode === 'video' || s.mode === 'audio') opt.mode = s.mode;
  if (s.format === 'mp3' || s.format === 'm4a') opt.format = s.format;
  if (/^\d+$/.test(s.quality)) opt.quality = String(s.quality);
})();
function save() { try { localStorage.setItem('tyaga', JSON.stringify(opt)); } catch (e) {} }
function setOpt(k, v) {
  if (opt[k] === v) return;
  opt[k] = v;
  save();
  renderOpts(); renderCards(); renderDest();
}
$('mode').querySelectorAll('.pill').forEach(function (b) { b.onclick = function () { setOpt('mode', b.dataset.v); }; });

// The qualities to choose from: what the videos above come in, all of them together; with nothing
// known about them yet, the usual ones. 240p and 144p only when there's nothing better.
var USUAL = [2160, 1440, 1080, 720, 480, 360];
function heights() {
  var seen = {}, all = [];
  cards.forEach(function (c) { ((facts[c.link] || {}).heights || []).forEach(function (h) { if (!seen[h]) { seen[h] = 1; all.push(h); } }); });
  if (!all.length) return USUAL;
  all.sort(function (a, b) { return b - a; });
  var fine = all.filter(function (h) { return h >= 360; });
  return fine.length ? fine : all;
}
function known() { return cards.some(function (c) { return ((facts[c.link] || {}).heights || []).length; }); }
function topHeight() { return known() ? heights()[0] : 0; }
// A quality above what the videos have is Best for them, and only for them: the pick itself stays
// for the next link (saving Best here lost it for good, and the next video came in 4K).
function qualityShown() { var top = topHeight(); return top && +opt.quality >= top ? '0' : opt.quality; }
function qName(h) { return h >= 4320 ? '8K' : h >= 2160 ? '4K' : h + 'p'; }
function renderOpts() {
  $('mode').querySelectorAll('.pill').forEach(function (b) { var on = b.dataset.v === opt.mode; b.classList.toggle('on', on); b.setAttribute('aria-pressed', on); });
  document.querySelectorAll('[data-for]').forEach(function (e) { e.hidden = e.dataset.for !== opt.mode; });
  var q = qualityShown(), top = topHeight();
  setText($('qualT'), q !== '0' ? qName(+q) : top ? qName(top) : T('Best'));
  setText($('fmtT'), opt.format.toUpperCase());
  $('qualB').setAttribute('aria-label', T('Video quality') + ': ' + $('qualT').textContent);
  $('fmtB').setAttribute('aria-label', T('Audio format') + ': ' + $('fmtT').textContent);
}
// on: true or false in a menu where one of them is picked.
function item(icon, name, small, on, run, two) {
  var b = el('button', 'mi' + (on ? ' on' : '') + (two ? ' two' : ''));
  b.type = 'button';
  b.setAttribute('role', on === undefined ? 'menuitem' : 'menuitemradio');
  if (on !== undefined) b.setAttribute('aria-checked', on);
  b.innerHTML = on ? ic('check', 'tick') : icon ? ic(icon) : '';
  if (two) { var s = el('span'); s.append(el('b', '', name), el('small', '', small)); b.append(s); }
  else { b.append(el('b', '', name)); if (small) b.append(el('small', '', small)); }
  b.onclick = run;
  return b;
}
// Filled as they open, so the sizes are those of the links above at that moment.
function fillQuality() {
  var box = $('quality'), q = qualityShown(), hs = heights(), top = topHeight();
  box.innerHTML = '';
  var pick = function (v) { return function () { closeFly(); setOpt('quality', v); }; };
  box.append(item('', top ? T('Best') + ', ' + qName(top) : T('Best'), sizeAt('0'), q === '0', pick('0')));
  hs.forEach(function (h) { if (h !== top) box.append(item('', qName(h), sizeAt(String(h)), q === String(h), pick(String(h)))); });
}
function fillFormat() {
  var box = $('format');
  box.innerHTML = '';
  [['mp3', 'Plays anywhere'], ['m4a', "YouTube's own sound, as it is"]].forEach(function (f) {
    box.append(item('', f[0].toUpperCase(), T(f[1]), opt.format === f[0], function () { closeFly(); setOpt('format', f[0]); }, true));
  });
}
// How big everything above comes out at that quality; '' when it isn't known for all of it.
function sizeAt(q) {
  var sum = 0;
  if (!cards.length) return '';
  for (var i = 0; i < cards.length; i++) {
    var b = cardSize(cards[i], q);
    if (!b) return '';
    sum += b;
  }
  return sizeOf(sum);
}
function musicName() { return opt.mode === 'audio' ? state.musicName : state.videoName; }
function renderDest() {
  var name = state.picked && state.outName ? state.outName.split(' › ').pop() : T(opt.mode === 'audio' ? 'Music' : 'Videos');
  setText($('destT'), name);
  $('dest').dataset.tip = 'Where files go';
  $('dest').setAttribute('aria-label', T('Where files go') + ': ' + name);
  $('pick').hidden = !state.canPick;
  $('std').hidden = !state.picked || !state.canPick;
  var p = $('destP'), where = state.picked ? state.outName : musicName(), k = LANG + opt.mode + where + state.picked;
  if (p.dataset.k === k) return;
  p.dataset.k = k;
  p.innerHTML = '';
  if (state.picked) p.append(tr('Files go to ', 'Файлы — в папку '), el('b', '', state.outName || name), '.'); // the whole path: two folders may have one name
  else p.append(tr('Audio goes to ', 'Звук — в папку '), el('b', '', T('Music')), tr(', video to ', ', видео — в папку '), el('b', '', T('Videos')), '.');
}
$('open').onclick = function () { closeFly(); act('/api/open', { text: opt.mode, lang: LANG }); };
$('std').onclick = function () { closeFly(); act('/api/std', {}).then(function (r) { if (r.ok) note('Back to Music and Videos.'); refresh(); }); };
$('pick').onclick = function () {
  closeFly();
  act('/api/folder', {}).then(function (r) { if (r.out) note('Downloads now go to ' + r.out + '.'); refresh(); });
};

// Drop-downs: one open at a time, under its button (above it when there's no room below), never
// past the surface's sides. Only under a folded list the window grows for one: everywhere else
// they're short enough for it, and over its bottom edge there's the clear margin.
var flyOpen = null, FILL = { qualFly: fillQuality, fmtFly: fillFormat };
function closeFly(now) {
  if (!flyOpen) return;
  var fly = flyOpen.fly, btn = flyOpen.btn, back = fly.contains(document.activeElement);
  flyOpen = null;
  btn.setAttribute('aria-expanded', 'false');
  if (back && btn.isConnected) btn.focus({ preventScroll: true }); // picked by keyboard: the focus goes back to its button
  clearTimeout(fly.closing);
  var done = function () { fly.classList.remove('out'); fly.hidden = true; fitLater(); };
  if (now || still()) return done();
  fly.classList.add('out');
  fly.closing = setTimeout(done, 110);
}
function flyItems(fly) { return [].filter.call(fly.querySelectorAll('button'), function (b) { return !b.hidden && !b.disabled && b.offsetParent; }); }
function openFly(btn, fly, byKey, place) {
  closeFly(true);
  document.querySelectorAll('.fly.out').forEach(function (o) { clearTimeout(o.closing); o.classList.remove('out'); if (o !== fly) o.hidden = true; });
  $('tip').classList.remove('on');
  if (FILL[fly.id]) FILL[fly.id]();
  fly.classList.remove('up');
  fly.style.left = '';
  fly.hidden = false;
  if (place) place(fly); else {
    // Inside the surface, 8 px from its sides. (Measured by layout: its rectangle is still scaled,
    // it's opening.)
    var box = $('win').getBoundingClientRect(), from = fly.offsetParent.getBoundingClientRect().left, x = from + fly.offsetLeft;
    var to = Math.max(box.left + 8, Math.min(x, box.right - 8 - fly.offsetWidth));
    if (Math.abs(to - x) > .5) fly.style.left = to - from + 'px';
    // Lower than the window goes now (a folded list): it's made room for, below the surface
    // everything is clear. No room on the screen either: it opens upwards.
    var need = Math.ceil(btn.getBoundingClientRect().bottom + 6 + fly.offsetHeight + 8);
    if (need > innerHeight && need > MAX_H) fly.classList.add('up'); else if (need > innerHeight) askHeight(need).catch(function () {});
  }
  btn.setAttribute('aria-expanded', 'true');
  flyOpen = { btn: btn, fly: fly };
  if (byKey) { var items = flyItems(fly); (fly.querySelector('button.on:not([hidden])') || items[0] || btn).focus(); }
}
[['qualB', 'qualFly'], ['fmtB', 'fmtFly'], ['dest', 'destMenu'], ['acct', 'acctFly']].forEach(function (p) {
  $(p[0]).onclick = function (e) {
    e.stopPropagation();
    if (flyOpen && flyOpen.btn === this) closeFly(); else openFly(this, $(p[1]), e.detail === 0); // detail 0: Enter or Space
  };
});
addEventListener('click', function (e) { if (flyOpen && !flyOpen.fly.contains(e.target)) closeFly(); });
addEventListener('keydown', function (e) {
  if (e.key === 'Escape' && flyOpen) { e.stopImmediatePropagation(); var b = flyOpen.btn; closeFly(); b.focus(); return; }
  // As in a menu of any program: the arrows step through it, Home and End jump to its ends.
  if (!flyOpen || !/^(ArrowDown|ArrowUp|Home|End)$/.test(e.key)) return;
  var items = flyItems(flyOpen.fly), i = items.indexOf(document.activeElement);
  if (!items.length) return;
  e.preventDefault();
  i = e.key === 'Home' ? 0 : e.key === 'End' ? items.length - 1 : i < 0 ? 0 : (i + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
  items[i].focus();
}, true);
// Tab past an open drop-down closes it. Only keyboard focus: a press on another one's button
// focuses it before its click, and closing here would roll up the first instead of switching.
addEventListener('focusin', function (e) {
  if (flyOpen && !flyOpen.fly.contains(e.target) && e.target !== flyOpen.btn && e.target.matches(':focus-visible')) closeFly();
});

// ---------------------------------------------------------------------------
//  Links
// ---------------------------------------------------------------------------

// A link cleaned of YouTube's share junk (?si=, &pp=…).
function cleanLink(u) {
  try {
    var x = new URL(u);
    ['si', 'pp', 'feature', 'fbclid', 'gclid', 'utm_source', 'utm_medium', 'utm_campaign', 'ab_channel'].forEach(function (k) { x.searchParams.delete(k); });
    return x.toString().replace(/\?$/, '');
  } catch (e) { return u; }
}
// Links in any text: with https:// or without it (youtube.com/…, vimeo.com/…, as people write them
// in chats), without the comma or full stop after them. Links stuck together (one put at the end
// or in the middle of another, or glued in a message) are split first: every http(s):// and every
// YouTube address after a letter or digit starts a link of its own.
var SITE = '(?:[a-z0-9-]+\\.)+(?:com|net|org|info|app|live|video|[a-z]{2})\\/[^\\s<>"\'«»]';
var LINK = new RegExp('(?:https?:\\/\\/|(?<![\\w.@\\/-])(?=' + SITE + '))[^\\s<>"\'«»]+', 'gi');
function linksIn(text) {
  text = text.replace(/(?<=\S)(?=https?:\/\/)/gi, ' ').replace(/(?<=[\w-])(?=(?:www\.|m\.|music\.)?(?:youtube\.com|youtu\.be)\/)/gi, ' ');
  return (text.match(LINK) || []).map(function (l) {
    l = l.replace(/[.,;:!?)\]*~|]+$/, '');
    return cleanLink(/^https?:\/\//i.test(l) ? l : 'https://' + l);
  });
}
// A YouTube link's video id and playlist id, however it's written (watch?v=, youtu.be/, shorts/,
// live/), or '' for each.
function ytIds(l) {
  var v = /(?:[?&]v=|youtu\.be\/|\/(?:shorts|live|embed|watch|v)\/)([\w-]{11})/.exec(l), list = /[?&]list=([\w-]+)/.exec(l);
  return { v: v ? v[1] : '', list: list ? list[1] : '' };
}
// The same video (or playlist) however its link is written: youtu.be/…, watch?v=…, shorts/…,
// music.…, with or without extra bits. whole: a video inside a playlist taken as the playlist.
function linkKey(l, whole) {
  var id = ytIds(l);
  return whole && id.list ? 'l:' + id.list : id.v ? 'v:' + id.v : id.list ? 'l:' + id.list : l;
}
function isYouTube(l) { return /^https?:\/\/([\w-]+\.)*(youtube\.com|youtube-nocookie\.com|youtu\.be)\//i.test(l); }
// YouTube's own page of search results: the words that were searched for.
function searchPage(l) {
  try { var u = new URL(l); return isYouTube(l) && /^\/(results|search)\/?$/.test(u.pathname) && (u.searchParams.get('search_query') || u.searchParams.get('q')) || ''; } catch (e) { return ''; }
}
function isListLink(l) { var id = ytIds(l); return /(?:youtube\.com|youtu\.be)\/(playlist\?|@|channel\/|c\/|user\/)/.test(l) || isYouTube(l) && !!id.list && !id.v; }
// A video's link cut off in the middle: no id where one should be, or not all 11 letters of it.
// (What else a link may be is ТЯГА's to say: links.go.)
function cutShort(l) {
  var id = ytIds(l), m = /^https?:\/\/(?:[\w-]+\.)*(?:youtube\.com\/watch|youtu\.be)\/?([^?#]*)/.exec(l);
  return !!m && !id.v && !id.list && /^[\w-]{0,10}$/.test(m[1]);
}
// The time a YouTube link starts at (?t=90, t=90s, t=1m30s, t=1h2m3s, start=90), in seconds.
function linkStart(link) {
  var t = '';
  try { var u = new URL(link); t = u.searchParams.get('t') || u.searchParams.get('start') || ''; } catch (e) { return 0; }
  if (/^\d+s?$/.test(t)) return parseInt(t, 10);
  var m = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/.exec(t);
  return t && m ? (+m[1] || 0) * 3600 + (+m[2] || 0) * 60 + (+m[3] || 0) : 0;
}

// What each link is (inspect.go). It's known piece by piece: the picture at once (its address is
// the video's id), the title and channel in a moment (YouTube's oEmbed, /api/peek), the rest
// (length, chapters, qualities, ads) when yt-dlp has looked: that takes seconds, 2.5 of them just
// for it to start. At most LOOKS of those at a time, in the order added: ten at once made each
// slower and took every connection the page has to ТЯГА (the owner: it choked).
var facts = {}, LOOKS = 4, looking = 0, toLook = [], looks = {}; // looks: what ends the waiting for a link's answer
function look(link, again) {
  var was = facts[link];
  if (was && was.dropped) { delete was.dropped; if (!was.title) peek(link); toLook.push(link); nextLook(); return; } // added again: looked up after all
  if (was && !(again && (was.failed || was.stop))) { if (again && was.ads < 0) askAds(link); return; } // (what couldn't be downloaded then may be fine by now)
  facts[link] = { looking: true, id: ytIds(link).v, title: was && was.title, channel: was && was.channel };
  peek(link);
  toLook.push(link);
  nextLook();
}
// SponsorBlock was silent about a link: it's asked again. The card keeps what it knows meanwhile, so that
// Download takes what was picked on it; no answer changes nothing.
function askAds(link) {
  var was = facts[link];
  api('/api/inspect', { text: link }, 10000).then(function (f) {
    if (facts[link] === was && !f.error && !f.stop) { facts[link] = f; learned(true); }
  }, function () {});
}
// One title at a time: ten at once took every connection the page has to ТЯГА, and with YouTube slow
// to answer the window and Download waited for all of them.
var toPeek = [], peeking = false;
function peek(link) { toPeek.push(link); nextPeek(); }
function nextPeek() {
  if (peeking || !toPeek.length) return;
  var link = toPeek.shift(), f = facts[link], next = function () { peeking = false; nextPeek(); };
  if (!f || f.title || f.dropped) return nextPeek(); // removed meanwhile, or looked at already
  peeking = true;
  api('/api/peek', { text: link }, 6000).then(function (p) {
    var f = facts[link];
    if (!f || f.title || !p.title) return;
    f.title = p.title; f.channel = p.channel;
    learned();
  }).then(next, next);
}
function nextLook() {
  while (state.ready !== false && looking < LOOKS && toLook.length) (function (link) {
    looking++;
    var stop = looks[link] = new AbortController();
    setTimeout(function () { var f = facts[link]; if (f && f.looking && !f.dropped) { f.slow = true; learned(true); } }, 5000);
    api('/api/inspect', { text: link }, stop.signal).then(function (f) {
      looking--; delete looks[link];
      // ТЯГА isn't ready yet (the first start): looked at again as soon as it is (render).
      if (f.error === 'not ready') { toLook.unshift(link); state.ready = false; return; }
      facts[link] = f.error ? failed(link) : f.stop ? keepShown(link, f) : f;
      var past = cards.filter(function (c) { return c.link === link && fitPart(c); })[0];
      learned(true); nextLook();
      if (cards.some(function (c) { return c.link === link && plan(c).stop; })) $('live').textContent = (f.title || shortLink(link)) + ': ' + T(f.stop); // for a screen reader: Download leaves it out
      if (past) tipNow(past.el.t, tr('The video is only ' + clockOf(f.duration) + ' long', 'Видео длится всего ' + clockOf(f.duration)));
    }, function () { looking--; if (!stop.signal.aborted) { delete looks[link]; facts[link] = failed(link); learned(true); } nextLook(); });
  })(toLook.shift());
}
// What the card had stays when the look brings less: YouTube names a video it then won't give
// without a sign-in.
function keepShown(link, f) { var was = facts[link] || {}; ['id', 'title', 'channel', 'duration'].forEach(function (k) { f[k] = f[k] || was[k]; }); return f; }
function failed(link) { return keepShown(link, { failed: true }); }
// Something was found out about a link. A few cards show it at once; with many, what comes within a
// tenth of a second is shown together: each time all of them are measured, and a hundred links kept
// the window busy for seconds.
var learnedT = 0, learnedSlide = false;
function learned(slide) {
  if (cards.length <= 10) return changed(slide);
  learnedSlide = learnedSlide || !!slide;
  if (!learnedT) learnedT = setTimeout(function () { var s = learnedSlide; learnedT = 0; learnedSlide = false; changed(s); }, 100);
}
// slide: what changed may make a card taller (a second row of options), so it's one move.
function changed(slide) { if (slide) glide(changed); else { renderOpts(); renderCards(); } }

// ---------------------------------------------------------------------------
//  What's about to be downloaded: a card for each link
// ---------------------------------------------------------------------------

// Every card has its link and what was picked on it (p); what isn't picked is what suits the
// video (plan). Changes are kept as steps, so Ctrl+Z brings back a card that was removed, and the
// cards that have just gone to download.
var cards = [], cardN = 0, past = [], future = [];
function snap() { return cards.map(function (c) { return { n: c.n, link: c.link, p: JSON.parse(JSON.stringify(c.p)) }; }); }
// (A step that changed nothing isn't one: Ctrl+Z seemed dead after a click into a time.)
function step() { var s = snap(); future = []; if (alike(s, past[past.length - 1])) return; past.push(s); if (past.length > 60) past.shift(); }
function alike(a, b) { return !!b && !b.text && JSON.stringify(a) === JSON.stringify(b); }
// One step for a run of small changes made by one control: the arrows on a handle, the letters
// typed into a time.
function stepOnce(e) { if (e.mark && e.mark === past[past.length - 1]) return; step(); e.mark = past[past.length - 1]; }
function undoStep(back) {
  var from = back ? past : future, now = snap(), s;
  do s = from.pop(); while (alike(now, s));
  if (!s) return false;
  (back ? future : past).push(now);
  // The cards that are still there stay the same ones, so what's open in them goes on working.
  setCards(s.map(function (x) { var c = cards.filter(function (y) { return y.n === x.n; })[0]; if (!c) return x; c.p = x.p; c.link = x.link; return c; }));
  if (s.text && !$('links').value) { $('links').value = s.text; renderField(); } // the words the × took
  return true;
}
function setCards(list) {
  glide(function () {
    var were = cards, on = function (cs, l) { return cs.some(function (c) { return c.link === l; }); };
    cards = list;
    // A card that's gone isn't looked up any more: thirty links pasted and removed kept the next
    // one waiting for all of them. (One that went to download is no longer among those that were.)
    drop(function (l) { return on(were, l) && !on(cards, l); }, true);
    cards.forEach(function (c) { look(c.link); fitPart(c); });
    renderCards(); renderOpts(); renderField();
  }, !list.length);
}
// These links aren't looked up any more. going: nor is the answer waited for where one is being looked
// at (ТЯГА finishes that look and keeps the answer, in case the link comes back).
function drop(which, going) {
  toLook = toLook.filter(function (l) { if (!which(l)) return true; if (facts[l]) facts[l].dropped = true; return false; });
  if (going) Object.keys(looks).filter(which).forEach(function (l) { looks[l].abort(); delete looks[l]; facts[l].dropped = true; });
}
// Adds links as cards: the same video isn't added twice (its card is shown instead). A card for a
// piece of a video doesn't count: the next one may be another piece of it.
function addLinks(links) {
  var keys = {}, fresh = [], twice = null, bad = '', more = false;
  cards.forEach(function (c) { if (!c.p.from && !c.p.to) keys[linkKey(c.link)] = c; });
  links.forEach(function (l) {
    if (cutShort(l)) { bad = 'This link is cut short: copy it again.'; return; }
    var k = linkKey(l);
    if (keys[k]) {
      twice = keys[k];
      // The same video, this time out of a playlist: its card takes this link, and offers the playlist.
      if (ytIds(l).list && !ytIds(twice.link).list) {
        if (!more) step();
        more = true;
        var was = facts[twice.link] || {}, old = twice.link;
        twice.link = l;
        drop(function (x) { return x === old; }, true);
        look(l);
        ['title', 'channel', 'duration'].forEach(function (k) { if (!facts[l][k]) facts[l][k] = was[k]; });
      } else look(twice.link, true);
      return;
    }
    keys[k] = { n: ++cardN, link: l, p: {} };
    look(l, true);
    fresh.push(keys[k]);
  });
  if (fresh.length) {
    step();
    // Words left in the field (a search that found nothing useful) go: the next step is Download now,
    // for the button and for Enter. Ctrl+Z brings them back.
    if (fieldDoes() === 'find') { past[past.length - 1].text = $('links').value; $('links').value = ''; }
    glide(function () { closeFound(true); setCards(cards.concat(fresh)); });
  }
  else if (more) changed(true);
  say(bad);
  if (fresh.length) reveal(fresh[fresh.length - 1]);
  else if (twice && twice.el) { reveal(twice); tipNow(twice.el.t, T('Already above')); }
  return fresh.length;
}
// Scrolls the cards so that this one is seen whole. (Not scrollIntoView: that scrolls every box
// around it too, the zone that is growing at that moment among them.)
function reveal(c) {
  requestAnimationFrame(function () {
    var L = $('pv').list, b = c.el && c.el.box;
    if (!L || !b || !b.isConnected) return;
    var top = b.offsetTop, low = top + b.offsetHeight - L.clientHeight, to = top < L.scrollTop ? top : low > L.scrollTop ? Math.min(top, low) : -1;
    if (to >= 0) L.scrollTo({ top: to, behavior: still() ? 'auto' : 'smooth' });
  });
}
function dropCard(c) {
  step();
  setCards(cards.filter(function (x) { return x.n !== c.n; }));
  if (!cards.length) $('links').focus();
}

// What a link comes down as: what was picked on its card, and what suits it otherwise:
// - a video inside a playlist: only this video, or the whole playlist;
// - audio of an album uploaded as one video (music with 3 chapters or more): split into tracks,
//   on; other videos with chapters: offered, off;
// - ads that SponsorBlock knows of: cut them, on; none known: nothing to switch;
// - a playlist: all of it, each video in a file of its own.
function plan(c, m) {
  var f = facts[c.link] || { looking: true }, p = c.p, audio = (m || opt.mode) === 'audio';
  var kind = f.kind || (isListLink(c.link) ? 'list' : /[?&]list=/.test(c.link) ? 'inlist' : 'video');
  var o = { kind: kind, whole: kind === 'list' || (kind === 'inlist' && !!p.whole) };
  var junk = audio && f.offtopic >= 1; // music: talking and intros SponsorBlock knows of, however short (seconds)
  // It can't be downloaded: said on the card, Download leaves it out. (Of a video in a playlist only the
  // video itself; the rest of the playlist may be fine.)
  o.stop = f.stop && (kind === 'list' || !o.whole) ? f.stop : '';
  o.part = !o.whole && !!(p.from || p.to);
  o.from = o.part ? p.from || 0 : 0; o.to = o.part ? p.to || 0 : 0; // seconds; 0: the video's own start or end
  o.canSplit = audio && !o.whole && !o.part && f.chapters >= 2;
  o.album = o.canSplit && !!f.music && f.chapters >= 3; // its chapters are tracks; a talk's or a lesson's are only chapters
  o.split = o.canSplit && (p.split !== undefined ? p.split : o.album);
  o.canAds = o.whole ? !f.looking && !o.stop : !o.part && !!(f.ads || junk); // (a playlist's are known only as its videos download, a silent SponsorBlock's (-1) when yt-dlp asks it)
  // On unless it was turned off, also with nothing to cut: a row's "off" is then somebody's choice (other).
  // A fragment is taken as it is (buildArgs).
  o.sponsors = !o.part && p.sponsors !== false;
  o.canMerge = o.whole && !o.stop && f.listCount !== 1; // (one video is one file anyway)
  o.merge = o.canMerge && !!p.merge;
  // Which of a playlist's videos: all of them unless some were unticked. items: the rest, as
  // yt-dlp's --playlist-items takes them ("1-3,5"); empty when it's all of them.
  // The private and deleted ones aren't there to pick, and don't count.
  var n = o.whole && f.entries ? f.entries.length : 0, gone = [];
  if (n) f.entries.forEach(function (e, i) { if (e.gone) gone.push(i + 1); });
  o.canPick = n >= 2;
  o.off = o.canPick && p.off ? p.off : [];
  o.gone = gone.length;
  o.all = n - gone.length;
  o.picked = o.all - o.off.length;
  o.items = o.off.length ? pickRanges(n, o.off.concat(gone)) : '';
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
// How long the file will be, in seconds (0: not known).
function cardTime(c, o) {
  var f = facts[c.link] || {}, d = f.duration || 0;
  if (o.whole) return (f.entries || []).reduce(function (a, e, i) { return a + (o.off.indexOf(i + 1) < 0 && e.dur || 0); }, 0);
  if (o.part && d) return (o.to || d) - o.from;
  if (!d) return o.part && o.to ? o.to - o.from : 0;
  return d;
}
// How big it will be, from what yt-dlp says of the video's formats (size.go) and what's picked; a
// piece is that share of it, ads that are cut take their length off. 0: not known.
function cardSize(c, q) {
  var f = facts[c.link] || {}, s = f.sizes, d = f.duration, o = plan(c), audio = opt.mode === 'audio';
  if (o.stop || !s || !d || o.whole) return 0;
  var b = audio ? s[opt.format] : s['v' + q] || s.v0;
  if (!b) return 0;
  if (o.part) return b * cardTime(c, o) / d;
  if (o.sponsors) b *= Math.max(0, d - (f.adsSec || 0) - (audio && f.offtopic || 0)) / d;
  return b;
}
function set(c, k, v) { step(); c.p[k] = v; changed(true); }

function trackWord(n) { return opt.mode === 'audio' ? tr(n === 1 ? 'track' : 'tracks', plural(n, 'трек', 'трека', 'треков')) : tr(n === 1 ? 'video' : 'videos', 'видео'); }
// How many are taken from a list: "31", or "500+" when not even YouTube says how many there are.
function listLong(f, o) { return o.canPick ? String(o.picked) : f.listCount ? f.listCount + (f.listMore ? '+' : '') : ''; }
var UNKNOWN = 'No details, but you can still try to download it'; // (whether it can be, nobody knows)
function meta(c, o) {
  var f = facts[c.link] || { looking: true }, bits = [];
  if (o.stop) return T(f.stop);
  if (o.whole) {
    var n = o.canPick ? o.picked : f.listCount;
    if (n && f.mix) bits.push(tr('First ' + n + ' ' + trackWord(n) + ' of the mix', 'Первые ' + n + ' ' + trackWord(n) + ' микса'));
    else if (n) bits.push(listLong(f, o) + ' ' + trackWord(n) + (o.gone && !o.off.length ? tr(', ' + o.gone + ' unavailable', ', ' + o.gone + ' ' + plural(o.gone, 'недоступен', 'недоступны', 'недоступны')) : ''));
    else if (o.canPick) bits.push(T('Nothing picked')); // (the line stays: without it the list below jumped under the pointer)
    var t = cardTime(c, o);
    if (t) bits.push(clockOf(t));
  } else {
    if (f.channel) bits.push(iso(f.channel));
    var b = cardSize(c, qualityShown());
    if (b) bits.push(sizeText(b));
  }
  if (f.failed) {
    var no = T(c.many ? 'No details' : UNKNOWN); // (in a list of cards the hint has the rest)
    bits.push(bits.length ? no.charAt(0).toLowerCase() + no.slice(1) : no);
  }
  else if (f.looking) {
    if (state.ready === false) bits.push(bits.length ? tr('more once ТЯГА is ready', 'остальное чуть позже') : tr('More once ТЯГА is ready', 'Подробности чуть позже'));
    else if (f.slow) return T('Still looking. You can download without waiting.');
    else bits.push(bits.length ? tr('looking…', 'смотрю…') : T('Looking at the link…'));
  }
  return bits.join(' · ');
}

function chip(cls, icon, text, tip, run) {
  var b = el('button', 'chip' + (cls ? ' ' + cls : ''));
  b.type = 'button';
  if (icon) b.innerHTML = ic(icon);
  b.append(el('span', '', text));
  if (tip) b.dataset.tip = tip;
  if (run) b.onclick = run;
  return b;
}
function sw(on, icon, text, tip, run) { var b = chip(on ? 'on' : '', on ? 'check' : icon, text, tip, run); b.setAttribute('aria-pressed', on); return b; }
function partName(c, o) {
  var f = facts[c.link] || {}, d = f.duration || 0, ch = chapterOf(f, o.from, o.to || d);
  return ch ? ch.title : clockOf(o.from) + '–' + (o.to || d ? clockOf(o.to || d) : '…');
}
function chapterOf(f, a, z) { return (f.parts || []).filter(function (p) { return Math.abs(p.start - a) < 1.5 && Math.abs(p.end - z) < 1.5; })[0]; }
function fillChips(c, f, o) {
  // A playlist's options come together, once it has been looked at: when some were there from the
  // start, the ones that came later took their places, and a click got another option (rule 1c).
  var box = c.el.c, chips = [], wait = !!f.looking && o.kind !== 'video';
  if (o.kind === 'inlist' && !wait) {
    // (as many as there are to download: the private and deleted ones are named in the card's line)
    var seg = el('div', 'pvseg'), all = f.entries ? f.entries.filter(function (e) { return !e.gone; }).length : f.listCount;
    [[false, T('This video')], [true, f.mix ? tr('First ' + f.listCount + ' of the mix', 'Первые ' + f.listCount + ' из микса') : tr('Whole playlist', 'Плейлист') + (all ? ', ' + all + (f.listMore ? '+' : '') : '')]].forEach(function (x) {
      var b = chip(o.whole === x[0] ? 'on' : '', '', x[1], '', function () { if (o.whole !== x[0]) { openPanel(c, ''); set(c, 'whole', x[0]); } });
      b.setAttribute('aria-pressed', o.whole === x[0]);
      seg.append(b);
    });
    chips.push(seg);
  }
  if (o.canPick) {
    var n = o.all, pick = chip(o.picked < n ? 'on' : '', '', o.picked < n ? tr(o.picked + ' of ' + n, o.picked + ' из ' + n) : opt.mode === 'audio' ? tr('All tracks', 'Все треки') : tr('All videos', 'Все видео'), 'Pick what to download', function () { openPanel(c, c.open === 'trk' ? '' : 'trk'); });
    // As wide with either of its words, so a tick below doesn't move what's beside it.
    pick.querySelector('span').className = 'wide';
    pick.querySelector('span').dataset.w = o.picked < n ? opt.mode === 'audio' ? tr('All tracks', 'Все треки') : tr('All videos', 'Все видео') : tr(n + ' of ' + n, n + ' из ' + n);
    pick.insertAdjacentHTML('beforeend', ic('chev', 'chev'));
    pick.setAttribute('aria-expanded', c.open === 'trk');
    pick.dataset.k = 'trk';
    chips.push(pick);
  }
  if (o.canMerge && !wait) chips.push(sw(o.merge, 'join', T('As one file'), 'One file with chapters', function () { set(c, 'merge', !o.merge); }));
  // The link has a time in it (YouTube's Share → "Start at"): offered, not assumed, so it's a
  // question (a value on a button is what's set). The fragment opens with its start there.
  var ls = o.whole || o.stop || o.part || c.open === 'cut' ? 0 : linkStart(c.link);
  if (f.duration && ls >= f.duration - 1) ls = 0;
  c.el.cut.hidden = !c.many || o.whole || !!o.stop || o.part || ls > 0;
  c.el.cut.setAttribute('aria-expanded', c.open === 'cut');
  if (!o.whole && !o.stop && !wait && (!c.many || o.part || ls > 0)) {
    var cut = chip(o.part ? 'on' : '', 'cut', o.part ? partName(c, o) : ls > 0 ? tr('Only from ' + clockOf(ls) + '?', 'Только с ' + clockOf(ls) + '?') : T('Fragment'), o.part ? '' : ls > 0 ? 'The link starts there' : 'Download only a part of it', function () {
      if (ls > 0) setPart(c, ls, 0, true);
      openPanel(c, c.open === 'cut' ? '' : 'cut');
    });
    cut.setAttribute('aria-expanded', c.open === 'cut');
    cut.dataset.k = 'cut';
    if (o.part) {
      cut.querySelector('span').dir = 'auto'; // (a chapter's name)
      cut.setAttribute('aria-label', T('Fragment') + ': ' + partName(c, o));
      var pair = el('div', 'pvseg'), x = chip('on chipx', '', '', 'The whole of it', function () { setPart(c, 0, 0, true); });
      x.innerHTML = ic('x');
      x.setAttribute('aria-label', T('The whole of it'));
      pair.append(cut, x);
      chips.push(pair);
    } else chips.push(cut);
  }
  if (o.canSplit) chips.push(sw(o.split, 'split', tr('Split into ' + f.chapters + (o.album ? ' tracks' : ' chapters'), 'Разбить на ' + f.chapters + ' ' + (o.album ? plural(f.chapters, 'трек', 'трека', 'треков') : plural(f.chapters, 'главу', 'главы', 'глав'))), 'A file for each chapter', function () { set(c, 'split', !o.split); }));
  // From sound the talking goes along with the ads: the time is of both, and the hint says what of what.
  var ads = f.ads > 0 && f.adsSec || 0, talk = opt.mode === 'audio' && f.offtopic || 0;
  if (o.canAds) chips.push(sw(o.sponsors, 'noads',
    o.whole || f.ads < 0 ? T('Without ads') : T(f.ads > 0 ? 'Without ads' : 'Only the music') + ', −' + clockOf(ads + talk),
    !o.whole && ads && talk ? tr('Cut out the ads (' + clockOf(ads) + ') and the talking (' + clockOf(talk) + ') people marked in SponsorBlock', 'Вырезать рекламу (' + clockOf(ads) + ') и разговоры (' + clockOf(talk) + '), которые отметили люди в SponsorBlock') :
      o.whole || f.ads ? 'Cut out the ads people marked in SponsorBlock' : 'Cut out the talking people marked in SponsorBlock', function () { set(c, 'sponsors', !o.sponsors); }));
  // Rebuilt chip by chip only where something changed: the focus and what's under the pointer stay.
  chips.forEach(function (n, i) {
    var was = box.children[i];
    if (was && was.outerHTML === n.outerHTML) { was.onclick = n.onclick; if (n.classList.contains('pvseg')) [].forEach.call(was.children, function (b, k) { b.onclick = n.children[k].onclick; }); return; }
    if (was) { n.style.animation = 'none'; [].forEach.call(n.children, function (k) { k.style.animation = 'none'; }); was.replaceWith(n); } else box.append(n);
  });
  while (box.children.length > chips.length) box.lastChild.remove();
  box.classList.toggle('wait', wait); // (their room is kept)
  box.classList.toggle('up', o.kind === 'video'); // Fragment is there before the look: what doesn't fit beside it goes over it
  // Two rows of them leave room for one line of the title (the hint has all of it): the card, and
  // the window with it, stays as tall.
  c.el.box.classList.toggle('tight', !c.many && box.offsetHeight > 45);
}
function makeCard(c) {
  var e = c.el = { box: el('div', 'pvi'), p: el('div', 'pvp'), b: el('div', 'pvb'), t: title('div', 'pvt'), m: el('div', 'pvm'), c: el('div', 'pvc') };
  e.x = button('ibtn pvx', 'x', 'Remove', function () { dropCard(c); });
  // With several cards the fragment is a button beside the ×: its word on every row was noise.
  e.cut = button('ibtn pvcut', 'cut', 'Download only a part of it');
  var words = el('div', 'pvw'); // the title and the line under it: in a narrow window beside the picture, the options below both
  words.append(e.t, e.m);
  e.b.append(words, e.c);
  e.box.append(e.p, e.b, e.cut, e.x);
  e.box.setAttribute('role', 'group'); // named by its title (renderCards)
  return e;
}
function setPic(c, f, o) {
  var e = c.el, stack = o.whole, id = o.kind === 'list' ? (f.entries || []).reduce(function (a, x) { return a || (!x.gone && x.id) || ''; }, '') : f.id;
  var src = id && isYouTube(c.link) ? 'https://i.ytimg.com/vi/' + id + '/mqdefault.jpg' : /^https:/.test(f.thumb) ? f.thumb : '', k = stack + src + (src ? '' : opt.mode); // another site's own
  if (e.picK !== k) {
    e.picK = k;
    e.p.classList.toggle('stack', stack);
    e.p.innerHTML = '';
    var pic = stack ? el('div', 'pic') : e.p;
    if (stack) e.p.append(pic);
    pic.insertAdjacentHTML('beforeend', ic(opt.mode === 'audio' ? 'audio' : 'video', 'big'));
    if (src) { var im = new Image(); im.alt = ''; im.onload = function () { if (im.naturalWidth !== 120) im.classList.add('ok'); }; im.src = src; pic.append(im); } // 120 px wide: YouTube's grey stand-in for a picture that's gone
    e.d = null;
  }
  // Its length on the picture, as on YouTube; a playlist: how many.
  var d = f.live ? T('Live') : o.whole ? listLong(f, o) : cardTime(c, o) ? clockOf(cardTime(c, o)) : '';
  if (!d) { if (e.d) { e.d.remove(); e.d = null; } return; }
  if (!e.d) { e.d = el('span', 'dur'); e.p.append(e.d); }
  e.d.classList.toggle('live', !!f.live);
  if (e.dT !== String(d) + stack) { e.dT = String(d) + stack; e.d.textContent = d; if (stack) e.d.insertAdjacentHTML('afterbegin', ic('split')); }
}
function renderCards() {
  renderAcct(); // a card that asks to sign in brings the header's account button with it
  var box = $('pv'), L = box.list || box.appendChild(box.list = el('div', 'pvl')), many = cards.length > 1;
  box.classList.toggle('many', many);
  if (many && !box.head) {
    box.head = el('div', 'pvh');
    box.headT = el('span');
    box.headX = el('button', 'lnk');
    box.headX.append(el('span', '', T('Remove all')));
    box.headX.type = 'button';
    box.headX.onclick = function () { step(); setCards([]); $('links').focus(); };
    box.head.append(box.headT, el('span', 'sp'), box.headX);
    box.prepend(box.head);
  } else if (!many && box.head) { box.head.remove(); box.head = null; }
  // The cards that left go first: moving the others past them would start their fading in over.
  [].slice.call(L.children).forEach(function (n) { if (!cards.some(function (c) { return (c.el || (box.els || {})[c.n] || {}).box === n; })) n.remove(); });
  var needed = cards.filter(function (c) { return needsIn((facts[c.link] || {}).stop); })[0];
  cards.forEach(function (c, i) {
    var f = facts[c.link] || { looking: true }, o = plan(c);
    if (!c.el) { var old = (box.els || {})[c.n]; if (old) c.el = old; else makeCard(c); }
    var e = c.el, at = L.children[i];
    c.many = many;
    e.x.onclick = function () { dropCard(c); };
    e.cut.onclick = function () { openPanel(c, c.open === 'cut' ? '' : 'cut'); };
    if (at !== e.box) L.insertBefore(e.box, at || null);
    var key = JSON.stringify([LANG, opt, f, o, c.open, many, state.ready, (state.login || {}).in, (state.login || {}).can, needsIn(f.stop) && !going() && needed === c]);
    if (e.key === key) return;
    e.key = key;
    setPic(c, f, o);
    setText(e.t, (o.whole ? f.listTitle : f.title) || shortLink(c.link));
    e.box.setAttribute('aria-label', e.t.textContent);
    setText(e.m, meta(c, o));
    e.m.classList.toggle('bad', !!o.stop);
    e.m.classList.toggle('full', !!f.failed && !many);
    if (f.failed && many) e.m.dataset.tip = UNKNOWN; else delete e.m.dataset.tip;
    fillChips(c, f, o);
    if (needsIn(f.stop) && (state.login || {}).can && !(state.login || {}).in) {
      if (!e.c.querySelector('.signin')) e.c.append(chip('on signin', 'user', T('Sign in'), '', signIn));
      // The next step, when nothing here downloads without it (on one card: one solid button at a time).
      e.c.querySelector('.signin').classList.toggle('solid', !going() && needed === c);
    }
    if (c.open === 'trk' && !o.canPick || c.open === 'cut' && (o.whole || o.stop)) openPanel(c, '', true);
    if (c.open === 'cut' && e.cutK !== cutKey(c)) cutGrow(c); else if (c.open === 'cut') cutSync(c); else if (c.open === 'trk') trkSync(c);
  });
  box.els = {};
  cards.forEach(function (c) { box.els[c.n] = c.el; });
  if (many) headLine(box);
  box.hidden = !cards.length || found.open;
  zones();
  renderGo();
  mend();
}
// The keyboard's place. A button that has the focus often goes away with what it did (a card
// removed, the × of a download that has stopped): the focus would fall to the top of the window and
// the next Tab start from there. It goes to what took the button's place, or to its neighbour.
var place = null;
addEventListener('focusin', function (e) {
  var t = e.target, home = flyOpen && flyOpen.fly.contains(t) ? flyOpen.btn : t; // a menu's item: where its menu came from
  place = null;
  if (!t.matches(':focus-visible')) return;
  var card = cards.filter(function (c) { return c.el && c.el.box.contains(home); })[0], row = home.closest('.job');
  place = { e: t, card: card, row: row, at: card ? cards.indexOf(card) : row ? [].indexOf.call($('list').children, row) : 0, head: !!home.closest('.lbar'), was: home.closest('.cutp,.pvcut,[data-k=cut],.chipx') ? 'cut' : home.closest('.trkp,[data-k=trk]') ? 'trk' : home.closest('.pvseg') ? 'seg' : home.matches('.chip') ? 'chip' : '', i: home.matches('.chip') ? [].indexOf.call(home.parentNode.children, home) : 0 };
});
addEventListener('pointerdown', function () { place = null; }, true);
function onScreen(e) { return !!e && e.isConnected && !e.closest('.bye,.win:not(.bare) .empty') && e.getClientRects().length > 0 && getComputedStyle(e).visibility !== 'hidden'; }
function mend() {
  var p = place, A = document.activeElement;
  if (!p || flyOpen || A && A !== document.body && onScreen(A)) return;
  var some = [];
  if (p.card) {
    var c = cards.indexOf(p.card) >= 0 ? p.card : null, next = cards[Math.min(p.at, cards.length - 1)];
    if (c) some.push(p.was === 'seg' ? c.el.c.querySelector('.pvseg .on') : p.was === 'cut' || p.was === 'trk' ? c.el.c.querySelector('[data-k=' + p.was + ']') : p.was === 'chip' ? c.el.c.children[p.i] : null, p.was === 'cut' ? c.el.cut : null, c.el.c.querySelector('.chip'), c.el.x);
    else if (next) some.push(next.el.x);
  } else if (p.row) {
    var L = [].filter.call($('list').children, function (e) { return !e.classList.contains('bye'); });
    if (L.indexOf(p.row) >= 0) { if (!(some[0] = p.row.querySelector('.acts:not(.soon) button'))) return; } // its last moment: the buttons are about to come
    else some.push((L[Math.min(p.at, L.length - 1)] || document).querySelector('.acts button'), document.querySelector('.inote:not(.out) button'));
  } else if (p.head) some.push(document.querySelector('.inote:not(.out) button'), $('lchev'));
  some.push($('links'));
  some.filter(onScreen)[0].focus({ preventScroll: true });
}
// What the two zones of the window hold: nothing at all (bare: the hook over the water), what's
// about to be downloaded, the list.
function zones() {
  var up = cards.length > 0 || found.open, down = (state.jobs || []).length > 0;
  $('area').classList.toggle('has', up);
  $('win').classList.toggle('list', down);
  $('win').classList.toggle('bare', !up && !down);
}
// Several: how many, how long, how big all of it is.
function headLine(box) {
  var t = 0, b = 0, all = true, sizes = true;
  cards.forEach(function (c) { var o = plan(c); if (o.stop) return; var x = cardTime(c, o), y = cardSize(c, qualityShown()); if (!x) all = false; if (!y) sizes = false; t += x; b += y; });
  var n = cards.length, single = cards.every(function (c) { return isYouTube(c.link) && !plan(c).whole; }), k = LANG + n + single + '|' + (all ? t : '') + '|' + (sizes ? b : '');
  setText(box.headX.firstChild, T('Remove all'));
  if (box.headK === k && box.headT.firstChild) return;
  box.headK = k;
  box.headT.innerHTML = '';
  box.headT.append(el('b', '', n + ' ' + (single ? tr('videos', 'видео') : tr('links', plural(n, 'ссылка', 'ссылки', 'ссылок')))));
  var rest = [all && t ? clockOf(t) : '', sizes && b ? sizeText(b) : ''].filter(Boolean).join(' · ');
  if (rest) box.headT.append(' · ' + rest);
}

// What opens inside a card: the fragment, the playlist's videos. One at a time in a card.
function openPanel(c, what, inGlide) {
  if ((c.open || '') === what) return;
  var run = function () {
    if (what && !inGlide) cards.forEach(function (x) { if (x !== c && x.open) openPanel(x, '', true); }); // in the same move: the surface goes from one height to the other
    c.open = what;
    if (c.el.panel) { c.el.panel.remove(); c.el.panel = null; }
    if (what) {
      c.el.panel = el('div', what === 'cut' ? 'cutp' : 'trkp');
      c.el.box.append(c.el.panel);
      if (what === 'cut') cutFill(c); else trkFill(c);
      c.el.panel.classList.add('comein');
    }
    if (!inGlide) renderCards();
  };
  if (inGlide) return run();
  glide(run);
  if (what) reveal(c);
}

// The fragment: two times to type ("1:30", "1:02:03", or digits alone: up to two are seconds, more
// end in the seconds, "130" = 1:30), a strip with two handles when the length is known, and the
// video's chapters: one click takes one.
function secsOf(v) {
  v = String(v || '').trim().replace(/[.,;\s]+/g, ':');
  if (!v) return null;
  if (/^\d+$/.test(v)) return v.length <= 2 ? +v : +v.slice(0, -2) * 60 + +v.slice(-2);
  if (!/^\d+(:\d{1,2}){1,2}$/.test(v)) return NaN;
  return v.split(':').reduce(function (a, x) { return a * 60 + +x; }, 0);
}
function setPart(c, from, to, asStep) {
  if (asStep) step();
  c.p.from = Math.round(from) || 0; c.p.to = Math.round(to) || 0;
  fitPart(c);
  changed();
}
// Within the video, once its length is known (the times may have been typed before that): past its end
// is the end, and a start there is none. True when a start went.
function fitPart(c) {
  var p = c.p, d = (facts[c.link] || {}).duration || 0, lost = d > 0 && p.from >= Math.round(d);
  if (d && p.to >= d - 0.6) p.to = 0;
  if (lost) p.from = 0;
  if (!p.from && !p.to) { delete p.from; delete p.to; } // the whole of it, as before
  return lost;
}
function cutFill(c) {
  var f = facts[c.link] || {}, d = Math.round(f.duration || 0), p2 = el('div', 'panel2'), trim = el('div', 'trim'), times = el('div', 'times'), e = c.el;
  var field = function (which) {
    var i = el('input');
    i.type = 'text'; i.inputMode = 'numeric'; i.maxLength = 9; i.spellcheck = false; i.autocomplete = 'off';
    i.setAttribute('aria-label', T(which === 'from' ? 'from' : 'to'));
    // Counted from the times there were before typing (was), not from what the last letter made of
    // them: "50:00" is "50" on the way. Past the end is the end; a start after the end takes the
    // piece to the video's end; what can't be a time, or an end before the start, changes nothing.
    var was = [0, 0], take = function () {
      var n = secsOf(i.value), from = was[0], to = was[1], d = ends(c)[2], bad = n !== null && isNaN(n);
      if (!bad && which === 'to') { to = n === null || (d && n >= d) ? 0 : n; bad = n !== null && n <= from; }
      else if (!bad) { from = n || 0; bad = !!d && from >= d; if (to && from >= to) to = 0; }
      i.classList.toggle('bad', !!bad);
      if (bad) { from = was[0]; to = was[1]; }
      if (from !== (c.p.from || 0) || to !== (c.p.to || 0)) { stepOnce(i); setPart(c, from, to); }
    };
    i.onfocus = function () { was = [c.p.from || 0, c.p.to || 0]; i.select(); };
    i.onblur = function () { i.mark = null; };
    i.oninput = take;
    i.onchange = function () { take(); i.classList.remove('bad'); was = [c.p.from || 0, c.p.to || 0]; cutSync(c, true); };
    i.onkeydown = function (ev) {
      if (ev.key === 'Enter') { ev.preventDefault(); i.onchange(); openPanel(c, ''); return; }
      if (ev.key !== 'ArrowUp' && ev.key !== 'ArrowDown') return;
      ev.preventDefault();
      stepOnce(i);
      nudge(c, which === 'from' ? 'a' : 'z', (ev.shiftKey ? 10 : 1) * (ev.key === 'ArrowUp' ? 1 : -1));
      was = [c.p.from || 0, c.p.to || 0];
      cutSync(c, true);
    };
    return i;
  };
  e.from = field('from'); e.to = field('to');
  e.cutK = cutKey(c);
  times.classList.toggle('long', d >= 36000);
  if (d) {
    e.track = el('div', 'tr-track');
    e.fill = el('div', 'tr-fill');
    e.ha = el('div', 'tr-h'); e.hz = el('div', 'tr-h');
    [[e.ha, 'a', 'from'], [e.hz, 'z', 'to']].forEach(function (h) {
      h[0].dataset.h = h[1]; h[0].tabIndex = 0; h[0].setAttribute('role', 'slider'); h[0].setAttribute('aria-label', T(h[2])); h[0].setAttribute('aria-valuemin', 0); h[0].setAttribute('aria-valuemax', d);
      h[0].onkeydown = function (ev) {
        var k = { ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1 }[ev.key];
        if (!k) return;
        ev.preventDefault();
        stepOnce(h[0]);
        nudge(c, h[1], k * (ev.shiftKey ? 10 : 1)); cutSync(c, true);
      };
      h[0].onblur = function () { h[0].mark = null; };
    });
    e.track.append(e.fill, e.ha, e.hz);
    slide(c, d);
    times.append(e.from, e.track, e.to);
  } else { e.track = null; times.append(el('span', '', T('from')), e.from, el('span', '', T('to')), e.to); }
  trim.append(times);
  p2.append(trim);
  e.chaps = [];
  if ((f.parts || []).length >= 2) {
    var box = el('div', 'chaps');
    f.parts.forEach(function (p) {
      var b = el('button', 'chap');
      b.type = 'button';
      b.append(el('span', 'ct', clockOf(p.start)), title('span', 'cn', p.title), el('span', 'cl', clockOf(p.end - p.start)));
      b.onclick = function () { setPart(c, p.start, p.end, true); openPanel(c, ''); };
      e.chaps.push([b, p]);
      box.append(b);
    });
    p2.append(box);
    e.chapBox = box;
  }
  e.panel.append(p2);
  cutSync(c, true);
  var on = e.chaps.filter(function (x) { return x[0].classList.contains('on'); })[0];
  if (on) requestAnimationFrame(function () { e.chapBox.scrollTop = on[0].offsetTop - e.chapBox.offsetTop - 60; });
}
// Opened before the video was looked at: the strip and the chapters come when it has been, but not
// while a time is being typed (what was typed went with the field; it's only judged by the length).
function cutKey(c) { var f = facts[c.link] || {}; return Math.round(f.duration || 0) + '|' + (f.parts || []).length; }
function cutGrow(c) {
  var e = c.el, busy = e.panel && e.panel.contains(document.activeElement);
  if (busy) { cutSync(c); if (document.activeElement.oninput) document.activeElement.oninput(); e.panel.addEventListener('focusout', function () { setTimeout(function () { if (c.open === 'cut' && e.cutK !== cutKey(c)) cutGrow(c); }, 0); }, { once: true }); return; }
  glide(function () { e.panel.innerHTML = ''; cutFill(c); });
}
function ends(c) { var d = Math.round((facts[c.link] || {}).duration || 0); return [c.p.from || 0, c.p.to || d, d]; }
function nudge(c, h, by) {
  var e = ends(c);
  if (h === 'a') setPart(c, Math.max(0, Math.min((e[1] || 1e9) - 1, e[0] + by)), c.p.to || 0);
  else setPart(c, c.p.from || 0, Math.max(e[0] + 1, Math.min(e[2] || 1e9, (e[1] || e[0]) + by)));
}
function slide(c, d) {
  var tk = c.el.track, drag = '';
  var at = function (ev) { var r = tk.getBoundingClientRect(); return Math.min(Math.max(0, ev.clientX - r.left), r.width) / r.width * d; };
  var put = function (t) {
    var e = ends(c);
    if (drag === 'a') setPart(c, Math.min(t, e[1] - 1), c.p.to || 0); else setPart(c, c.p.from || 0, Math.max(t, e[0] + 1));
    cutSync(c, true);
  };
  tk.onpointerdown = function (ev) {
    if (ev.button !== 0) return;
    var t = at(ev), e = ends(c);
    drag = ev.target.dataset.h || (Math.abs(t - e[0]) <= Math.abs(t - e[1]) ? 'a' : 'z');
    step();
    tk.setPointerCapture(ev.pointerId);
    var h = drag === 'a' ? c.el.ha : c.el.hz;
    h.classList.add('held');
    if (!ev.target.dataset.h) put(t);
    ev.preventDefault();
    h.focus({ preventScroll: true }); // then the arrows move it on, second by second
  };
  tk.onpointermove = function (ev) { if (drag) put(at(ev)); };
  tk.onpointerup = tk.onpointercancel = function () { drag = ''; c.el.ha.classList.remove('held'); c.el.hz.classList.remove('held'); };
}
function cutSync(c, times) {
  var e = c.el, x = ends(c), d = x[2];
  if (!e.panel || !e.from) return;
  var A = document.activeElement;
  if (times || A !== e.from) e.from.value = c.p.from || d ? clockOf(x[0]) : '';
  if (times || A !== e.to) e.to.value = x[1] ? clockOf(x[1]) : '';
  if (e.track && d) {
    var pa = x[0] / d * 100, pz = x[1] / d * 100;
    e.fill.style.left = pa + '%'; e.fill.style.right = 100 - pz + '%';
    e.ha.style.left = pa + '%'; e.hz.style.left = pz + '%';
    [[e.ha, x[0]], [e.hz, x[1]]].forEach(function (h) { h[0].setAttribute('aria-valuenow', h[1]); h[0].setAttribute('aria-valuetext', clockOf(h[1])); });
  }
  (e.chaps || []).forEach(function (k) {
    var on = !!(c.p.from || c.p.to) && Math.abs(k[1].start - x[0]) < 1.5 && Math.abs(k[1].end - (x[1] || k[1].end)) < 1.5;
    k[0].classList.toggle('on', on); k[0].setAttribute('aria-pressed', on);
  });
}

// A playlist's videos, to untick the ones not wanted.
function trkName(e) { return e.title === '[Private video]' ? tr('Private video', 'Закрытое видео') : e.title === '[Deleted video]' ? tr('Deleted video', 'Удалённое видео') : e.title || '—'; }
function trkFill(c) {
  var es = facts[c.link].entries, p2 = el('div', 'panel2'), head = el('div', 'trkh'), list = el('div', 'trks'), e = c.el;
  e.trkV = el('span');
  e.trkAll = el('button', 'lnk');
  e.trkAllT = el('span'); e.trkAll.append(e.trkAllT);
  e.trkAll.type = 'button';
  e.trkAll.onclick = function () { var off = c.p.off || []; set(c, 'off', off.length ? [] : es.map(function (x, i) { return x.gone ? 0 : i + 1; }).filter(Boolean)); };
  head.append(e.trkV, el('span', 'sp'), e.trkAll);
  e.trks = es.map(function (x, i) {
    var b = el('button', 'trk');
    b.type = 'button';
    b.setAttribute('role', 'checkbox');
    b.disabled = !!x.gone;
    b.tabIndex = -1; // one Tab stop for the whole list, the arrows go through it
    var tk = el('span', 'tk');
    tk.innerHTML = ic('check');
    b.append(tk, el('span', 'no', i + 1), title('span', 'cn', trkName(x)), el('span', 'cl', x.dur ? clockOf(x.dur) : ''));
    b.onclick = function () {
      var off = (c.p.off || []).slice(), k = off.indexOf(i + 1);
      if (k < 0) off.push(i + 1); else off.splice(k, 1);
      set(c, 'off', off.sort(function (a, z) { return a - z; }));
    };
    list.append(b);
    return b;
  });
  list.onkeydown = function (ev) {
    if (!/^(ArrowDown|ArrowUp|Home|End)$/.test(ev.key)) return;
    var there = e.trks.filter(function (b) { return !b.disabled; }), i = there.indexOf(document.activeElement);
    ev.preventDefault();
    i = ev.key === 'Home' ? 0 : ev.key === 'End' ? there.length - 1 : Math.max(0, Math.min(there.length - 1, i + (ev.key === 'ArrowDown' ? 1 : -1)));
    there[i].focus();
  };
  list.addEventListener('focusin', function (ev) { var b = ev.target.closest('.trk'); if (b) { e.trks.forEach(function (x) { x.tabIndex = -1; }); b.tabIndex = 0; } });
  var one = e.trks.filter(function (b) { return !b.disabled; })[0];
  if (one) one.tabIndex = 0;
  p2.append(head, list);
  e.panel.append(p2);
  trkSync(c);
}
function trkSync(c) {
  var e = c.el, o = plan(c), off = o.off;
  if (!e.trkV) return;
  e.trks.forEach(function (b, i) { b.setAttribute('aria-checked', !b.disabled && off.indexOf(i + 1) < 0); });
  setText(e.trkV, tr(o.picked + ' of ' + o.all + ' picked', 'Выбрано ' + o.picked + ' из ' + o.all));
  setText(e.trkAllT, T(off.length ? 'Tick all' : 'Untick all'));
}

// ---------------------------------------------------------------------------
//  The field: a link, or words to search by
// ---------------------------------------------------------------------------

function fieldLinks() { return linksIn($('links').value); }
// What the field's button does with what's in the field: nothing there, it pastes; words, it
// searches; a link typed by hand, it adds it. Solid when it's the next step to take.
function fieldDoes() { return !$('links').value.trim() ? 'paste' : fieldLinks().length ? 'add' : 'find'; }
var FIELD = { paste: ['paste', 'Paste'], find: ['find', 'Find'], add: ['plus', 'Add'] }, fieldAt = 0;
function renderField() {
  var does = fieldDoes(), b = $('fieldB'), bare = !cards.length && !(state.jobs || []).length;
  setIcon($('fieldI'), FIELD[does][0]);
  setText($('fieldT'), T(FIELD[does][1]));
  b.setAttribute('aria-label', T(FIELD[does][1]));
  if (b.dataset.does !== does) { b.dataset.does = does; fieldAt = Date.now(); }
  b.classList.toggle('solid', does === 'find' && !searched() || does === 'paste' && bare && !found.open);
  $('links').dataset.ph = cards.length || found.open ? 'Another link, or a name to search for' : 'YouTube link, or a name to search for';
  $('links').placeholder = T($('links').dataset.ph);
  renderGo();
}
// The words in the field are the ones already searched for: the next step is no longer Find.
function searched() { return !!found.hits && !found.error && found.words === $('links').value.replace(/\s+/g, ' ').trim(); }
// Download: how many it will start. Quiet while there's nothing to start; a click then says what
// to do first instead of nothing at all.
function going() { return cards.filter(function (c) { var o = plan(c); return !o.stop && !(o.canPick && !o.picked); }).length + fieldLinks().filter(function (l) { return !cutShort(l) && !searchPage(l); }).length; }
function renderGo() {
  var n = going(), b = $('go');
  b.classList.toggle('solid', n > 0 && (fieldDoes() !== 'find' || searched() && !(found.open && !found.hits.length)));
  b.setAttribute('aria-disabled', n ? 'false' : 'true');
  setText($('goT'), T('Download'));
  $('goN').hidden = n < 2;
  setText($('goN'), n > 1 ? String(n) : '');
  b.classList.toggle('n2', n > 9); b.classList.toggle('n3', n > 99); // its arrow gives way to a long number
}
$('links').addEventListener('input', function () { say('', 'form'); if (!this.value.trim()) closeFound(); renderField(); });
$('links').addEventListener('keydown', function (e) {
  // By the key's place (e.code), not its letter: with the Russian layout Ctrl+Z is "я".
  var mod = (e.ctrlKey || e.metaKey) && !e.altKey;
  if (e.key === 'Enter') {
    e.preventDefault();
    var does = fieldDoes();
    if (does === 'find') return found.open && $('go').classList.contains('solid') ? download() : search(); // several ticked in the results: Download is the next step
    if (does === 'add') return takeField();
    return download();
  }
  if (e.key === 'ArrowDown' && found.open && $('found').querySelector('.hitb')) { e.preventDefault(); $('found').querySelector('.hitb').focus(); return; }
  if (mod && (e.code === 'KeyZ' || e.code === 'KeyY') && !this.value && undoStep(e.code === 'KeyZ' && !e.shiftKey)) e.preventDefault();
});
addEventListener('keydown', function (e) {
  if (e.key === 'Escape' && !e.defaultPrevented) {
    if (found.open) { closeFound(); return; }
    var c = cards.filter(function (x) { return x.open; })[0];
    if (c) { openPanel(c, ''); return; }
  }
  if (/^(INPUT|TEXTAREA)$/.test(document.activeElement.tagName)) return;
  var mod = (e.ctrlKey || e.metaKey) && !e.altKey;
  if (mod && (e.code === 'KeyZ' || e.code === 'KeyY')) { if (undoStep(e.code === 'KeyZ' && !e.shiftKey)) e.preventDefault(); return; }
  // Ctrl+A anywhere outside a text field goes to the field, not over the whole page.
  if (mod && e.code === 'KeyA') { e.preventDefault(); $('links').focus(); $('links').select(); return; }
  // Typing with nothing chosen to type into goes to the field too: that's what is meant.
  if (e.key.length === 1 && e.key !== ' ' && !e.ctrlKey && !e.metaKey && !e.altKey && !flyOpen) $('links').focus();
});
// The link typed by hand becomes a card.
function takeField() {
  var links = fieldLinks();
  if (!links.length) return 0;
  if (links.length === 1 && searchPage(links[0])) { took(links[0]); return 0; }
  $('links').value = '';
  renderField();
  return addLinks(links);
}
$('linksX').onclick = function () { if ($('links').value.trim()) { step(); past[past.length - 1].text = $('links').value; } $('links').value = ''; $('links').focus(); say('', 'form'); closeFound(); renderField(); };
$('fieldB').onclick = function (e) {
  // The second click of a double-click on Paste isn't a click on Find, which has just come under
  // the pointer: what was copied would go to YouTube before it was even seen. Nor is it another
  // Paste: the link has just come, and it said "Already above".
  if (e.detail > 1 && (fieldDoes() === 'paste' || Date.now() - fieldAt < 450)) return;
  var does = fieldDoes();
  if (does === 'find') return search();
  if (does === 'add') { takeField(); $('links').focus(); return; }
  paste();
};
// Paste: ТЯГА reads the clipboard (the page alone can't in every window it lives in); where it
// can't, the page asks the browser.
function paste() {
  api('/api/clip', {}).then(function (r) {
    if (r.ok) return r.text;
    return navigator.clipboard.readText();
  }).then(function (text) { took(text || '', true); }, function () { $('links').focus(); tipNow($('fieldB'), T('Press Ctrl+V to paste.')); });
}
// What was pasted: its links become cards; a few words go into the field, to search by.
function took(text, byButton) {
  var links = linksIn(text), words = text.replace(/\s+/g, ' ').trim();
  if (links.length === 1 && searchPage(links[0])) { $('links').value = searchPage(links[0]); $('links').focus(); renderField(); search(); return true; }
  if (links.length) { addLinks(links); $('links').focus({ preventScroll: true }); return true; }
  var tell = function (t) { $('links').focus(); tipNow($(byButton ? 'fieldB' : 'links'), T(t)); return true; };
  if (!words) return tell("Copy a video's link first, then paste it.");
  if (words.length > 120 || /\n\s*\S/.test(text.trim())) return tell("There's no link in what you copied.");
  if (!byButton) return false;
  $('links').value = words;
  $('links').focus();
  say('', 'form');
  renderField();
  return true;
}
document.addEventListener('paste', function (e) {
  var into = e.target.closest && e.target.closest('input'), text = (e.clipboardData || window.clipboardData).getData('text') || '';
  if (into && into !== $('links')) return; // a row's title, a fragment's time: an ordinary paste
  if (took(text, !into)) e.preventDefault();
});
// Drag a link (from the address bar, a YouTube page, a chat) anywhere onto the window. A file has
// no link in it: the pointer says so, and the field doesn't light up for it.
var dragDepth = 0;
function dragText(e) { return [].some.call(e.dataTransfer.types || [], function (t) { return /^text\//.test(t); }); }
addEventListener('dragenter', function (e) { if (++dragDepth === 1 && dragText(e)) document.body.classList.add('drop'); e.preventDefault(); });
addEventListener('dragleave', function () { if (--dragDepth <= 0) { dragDepth = 0; document.body.classList.remove('drop'); } });
addEventListener('dragover', function (e) { e.preventDefault(); if (!dragText(e)) e.dataTransfer.dropEffect = 'none'; });
addEventListener('drop', function (e) {
  e.preventDefault();
  dragDepth = 0;
  document.body.classList.remove('drop');
  var text = e.dataTransfer.getData('text/uri-list') || e.dataTransfer.getData('text/plain') || '';
  if (linksIn(text).length) took(text); else tipNow($('links'), T("There's no link in it."));
});
// In ТЯГА's own window (WebView2) a right-click gives only what an app needs: copy and paste
// in text, not the browser's Back / Reload / Print.
if (window.chrome && window.chrome.webview) addEventListener('contextmenu', function (e) {
  if (!e.target.closest('input,.name,.sub,.pvt,.nums.bad') && !String(getSelection())) e.preventDefault();
});

// ---------------------------------------------------------------------------
//  Found by words
// ---------------------------------------------------------------------------

// The results take the cards' place until one is clicked (that's the one wanted: its card comes)
// or they're closed. The round button at a result's right adds it and keeps the list open, for
// taking several. The last search is kept: asked again, it opens at once.
var found = { open: false, words: '', hits: null, error: '', n: 0, wait: false };
function search() {
  var words = $('links').value.replace(/\s+/g, ' ').trim();
  if (!words) return;
  say('', 'form');
  if (found.words === words && found.hits && !found.error) { if (!found.open) openFound(); return; }
  found.words = words; found.hits = null; found.error = ''; found.wait = false;
  var n = ++found.n;
  if (found.open) glide(renderFound); else openFound();
  api('/api/search', { text: words }).then(function (r) {
    if (n !== found.n) return;
    if (r.error === 'not ready') { glide(function () { found.wait = true; renderFound(); }); return; } // the first start: asked again once ТЯГА is ready (render)
    answer(r.hits || [], r.error || '');
  }, function () { if (n === found.n) answer([], "couldn't search"); });
}
function answer(hits, error) { var show = function () { found.hits = hits; found.error = error; renderFound(); renderField(); }; if (hits.length) show(); else glide(show); }
function openFound() { glide(function () { cards.forEach(function (c) { if (c.open) openPanel(c, '', true); }); found.open = true; $('found').hidden = false; renderFound(); renderCards(); renderField(); $('found').classList.add('comein'); }); }
function closeFound(inGlide) {
  if (!found.open) return;
  found.open = false;
  found.n++; // an answer still on its way is for nobody
  if (!found.hits) found.words = '';
  var run = function () { var in_ = $('found').contains(document.activeElement); $('found').hidden = true; $('found').classList.remove('comein'); renderCards(); renderField(); if (in_) $('links').focus({ preventScroll: true }); };
  if (inGlide) run(); else glide(run, true);
}
function hitCard(h) { return cards.filter(function (c) { return ytIds(c.link).v === h.id; })[0]; }
function viewsText(n) {
  if (!n) return '';
  var u = n >= 1e9 ? [n / 1e9, 'B', ' млрд'] : n >= 1e6 ? [n / 1e6, 'M', ' млн'] : n >= 1e3 ? [n / 1e3, 'K', ' тыс.'] : [n, '', ''];
  var v = u[0] >= 10 || u[0] === n ? String(Math.floor(u[0])) : u[0].toFixed(1).replace(/\.0$/, '');
  return Tnums(v) + tr(u[1] + (n === 1 ? ' view' : ' views'), u[2] + ' ' + (u[2] ? 'просмотров' : plural(n, 'просмотр', 'просмотра', 'просмотров')));
}
function renderFound() {
  var box = $('found');
  if (!found.open) return;
  if (!box.firstChild) {
    box.head = el('div', 'fh'); box.headT = el('span');
    box.x = button('ibtn', 'x', 'Close the search', function () { closeFound(); });
    box.list = el('div', 'hits');
    box.head.append(box.headT, el('span', 'sp'), box.x);
    box.append(box.head, box.list);
    box.list.addEventListener('keydown', function (e) {
      if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
      var hs = [].slice.call(box.list.querySelectorAll('.hitb')), i = hs.indexOf(document.activeElement);
      e.preventDefault();
      if (e.key === 'ArrowUp' && i <= 0) $('links').focus(); else if (hs[i + (e.key === 'ArrowDown' ? 1 : -1)]) hs[i + (e.key === 'ArrowDown' ? 1 : -1)].focus();
    });
  }
  var none = found.wait || (found.hits && !found.hits.length);
  box.headT.innerHTML = '';
  if (!none) box.headT.append(found.hits ? tr('Found for ', 'Нашлось по запросу ') : tr('Looking for ', 'Ищу '));
  box.headT.append(el('b', '', quoted(found.words)));
  var L = box.list, key = found.n + '|' + LANG + '|' + (found.hits ? 'h' : found.wait ? 'w' : 'l') + found.error;
  if (L.dataset.k === key) { L.querySelectorAll('.add').forEach(function (b) { b.sync(); }); return; }
  L.dataset.k = key;
  L.innerHTML = '';
  L.scrollTop = 0;
  // For a screen reader: what the list has now.
  $('live').textContent = found.hits && found.hits.length ? box.headT.textContent + ': ' + found.hits.length : found.wait ? T("I'll search as soon as ТЯГА is ready") : found.error ? T("Couldn't search") : found.hits ? T('Nothing found') : box.headT.textContent;
  L.classList.toggle('none', !!none);
  if (!found.hits && !found.wait) {
    for (var i = 0; i < 6; i++) { var g = el('div', 'hit ghost'), gt = el('div', 'ht'); gt.append(el('i'), el('i')); g.append(el('div', 'hp'), gt); L.append(g); }
    return;
  }
  if (!found.hits || !found.hits.length) {
    var no = el('div', 'nohit'), why = { 'no connection': 'No connection to YouTube. Check your internet.', 'too many': 'YouTube is limiting requests: try again later.' }[found.error];
    no.append(el('h2', '', found.wait ? T("I'll search as soon as ТЯГА is ready") : found.error ? T("Couldn't search") : T('Nothing found')),
      el('p', '', found.wait ? '' : T(found.error ? why || 'Something went wrong on the way. Try once more, or paste a link.' : 'Try other words, or paste a link.')));
    if (found.error) { var b = el('button', 'pill'); b.type = 'button'; b.innerHTML = ic('retry'); b.append(el('span', '', T('Try again'))); b.onclick = function () { found.words = ''; search(); }; no.append(b); }
    L.append(no);
    return;
  }
  found.hits.forEach(function (h) {
    var r = el('div', 'hit'), hp = el('div', 'hp'), ht = el('div', 'ht'), link = 'https://www.youtube.com/watch?v=' + h.id;
    var go = el('button', 'hitb');
    go.type = 'button';
    go.setAttribute('aria-label', h.title);
    go.onclick = function () { $('links').value = ''; if (hitCard(h)) { closeFound(); return; } know(h); addLinks([link]); };
    var im = new Image(); im.alt = ''; im.loading = 'lazy'; im.onload = function () { if (im.naturalWidth !== 120) im.classList.add('ok'); }; im.onerror = function () { im.remove(); }; im.src = 'https://i.ytimg.com/vi/' + h.id + '/mqdefault.jpg';
    hp.innerHTML = ic('video'); // seen until the picture comes, or instead of it
    hp.append(im);
    if (h.dur) hp.append(el('span', 'dur', clockOf(h.dur)));
    ht.append(title('div', 'hn', h.title), el('div', 'hm', [iso(h.channel), viewsText(h.views)].filter(Boolean).join(' · ')));
    var add = button('ibtn fill add', 'plus', 'Add and keep looking', function () {
      var c = hitCard(h);
      step();
      if (c) { cards = cards.filter(function (x) { return x !== c; }); drop(function (l) { return l === c.link; }, true); }
      else { know(h); cards = cards.concat([{ n: ++cardN, link: link, p: {} }]); look(link); }
      renderCards(); renderOpts(); renderField(); add.sync();
    });
    add.sync = function () { var on = !!hitCard(h); add.classList.toggle('on', on); add.setAttribute('aria-pressed', on); add.dataset.tip = on ? 'Remove' : 'Add and keep looking'; add.setAttribute('aria-label', T(add.dataset.tip) + ': ' + h.title); add.innerHTML = ic(on ? 'check' : 'plus'); };
    add.sync();
    r.append(go, hp, ht, add);
    L.append(r);
  });
}
// What the search said about a video is on its card at once, before it's looked up.
function know(h) {
  var link = 'https://www.youtube.com/watch?v=' + h.id;
  if (!facts[link]) { facts[link] = { looking: true, id: h.id, title: h.title, channel: h.channel, duration: h.dur }; toLook.push(link); nextLook(); }
}

// ---------------------------------------------------------------------------
//  Download
// ---------------------------------------------------------------------------

function pickedIds(c, o) {
  var es = (facts[c.link] || {}).entries;
  if (!o.items || !es) return [];
  return es.filter(function (e, i) { return e.id && !e.gone && o.off.indexOf(i + 1) < 0; }).map(function (e) { return e.id; });
}
// One card, for /api/add. The picked videos of a playlist go by id too: ТЯГА finds their places
// again when the download starts (the playlist may have changed by then).
function options(c) {
  var o = plan(c);
  return {
    text: c.link, mode: opt.mode, format: opt.format, quality: +opt.quality, edit: false,
    playlist: o.whole, split: o.split, merge: o.merge, sponsors: o.sponsors, items: o.items, picked: pickedIds(c, o),
    from: o.from ? clockOf(o.from) : '', to: o.to ? clockOf(o.to) : '',
    auto: !(facts[c.link] || {}).kind, // not known yet, or it couldn't be looked at: ТЯГА itself takes what suits the video, as the card would have
    lang: LANG, // the Video / Audio folder is named in the page's language
  };
}
// The very same download is in the list already, says ТЯГА (again.go), so it wasn't added: one that was
// stopped goes on, any other is pointed at. In another format or quality, another piece of it, with its
// ads or to another folder it's another download.
function goOn(x) { return x.status === 'cancelled' ? api('/api/retry', { id: x.there }) : x; }
function sayThere(b, x, n) { here(x.there); tipNow(b, T(/^(queued|running)$/.test(x.status) ? 'Already in the list' : 'Already downloaded') + (n ? ': ' + n : '')); }
var adding = {}; // sent to /api/add, not in the list yet
function download() {
  if (fieldDoes() === 'find' && !cards.length) return search();
  say('', 'form');
  if (fieldLinks().length) takeField();
  if (found.open && !cards.length) return; // a search page's address: it's being searched
  if (!cards.length) { $('links').focus(); if (!$('msg').textContent) tipNow($('go'), T('First paste a link or type a name.')); return; }
  askNotify();
  var stay = [], none = false, send = [], went = cards;
  cards.forEach(function (c) {
    var o = plan(c), body = options(c), k = JSON.stringify(body);
    if (o.stop) { stay.push(c); return; }
    if (o.canPick && !o.picked) { stay.push(c); none = true; return; }
    if (adding[k]) return; // the click a moment ago does it
    send.push([k, body, c]);
    adding[k] = true;
  });
  var go = Promise.resolve(), have = [], bad = ''; // have: what was in the list already
  // A link that ТЯГА won't take (not a video) stays on its card with the reason; the rest go.
  send.forEach(function (s) {
    go = go.then(function () { return api('/api/add', s[1]); }).then(goOn).then(function (x) {
      if (x.there) have.push(x);
      if (!x.error) return;
      stay.push(s[2]);
      if (!s[1].from && !s[1].to) facts[s[2].link] = keepShown(s[2].link, { stop: x.error }); // (with a fragment it may be its times: they can be changed)
      bad = bad || x.error;
    });
  });
  if (!send.length) {
    if (none) tipNow($('go'), T('Nothing picked in the playlist'));
    else if (stay.length) tipNow($('go'), T(facts[stay[0].link].stop)); // a stream on air, a private video
    return;
  }
  var free = function () { send.forEach(function (s) { delete adding[s[0]]; }); };
  go.then(function () {
    // What went to download isn't looked up any more: each look is a yt-dlp run and a request to
    // YouTube, next to the downloads, for nothing. A playlist still is: only the look has its name.
    drop(function (l) { return !isListLink(l) && send.some(function (s) { return s[1].text === l; }); });
    // The cards go in the same move that brings their rows: the waterline comes up once. Those
    // pasted since the click stay.
    leave = function () {
      if (searched()) $('links').value = ''; // the search has given what it was for
      closeFound(true); step(); cards = cards.filter(function (c) { return went.indexOf(c) < 0 || stay.indexOf(c) >= 0; }); renderCards(); renderOpts(); renderField();
    };
    leaveAt = asked + 1;
    if (bad) tipNow($('go'), T(bad));
    else if (have.length) sayThere($('go'), have.filter(function (x) { return x.status !== 'done'; })[0] || have[0], send.length > 1 ? have.length : 0);
    return refresh();
  }).then(free, function (e) { free(); broke(e); });
}
var leave = null, leaveAt = 0; // what the render of that answer (or a later one) does with the cards that went to download
$('go').onclick = download;

// ---------------------------------------------------------------------------
//  The header
// ---------------------------------------------------------------------------

function isDark() {
  var t = document.documentElement.dataset.theme;
  return t ? t === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
}
var themeHooks = []; // what has to pick up the new colours (canvases draw with them)
function syncThemeBtn() { $('theme').classList.toggle('moon', isDark()); $('theme').dataset.tip = isDark() ? 'Light theme' : 'Dark theme'; }
try { var th = localStorage.getItem('tyaga-theme'); if (th === 'dark' || th === 'light') document.documentElement.dataset.theme = th; } catch (e) {}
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
    var b = t.closest('button,[role=menuitem],[role=button],[data-tip]');
    if (b) b.click(); else if (t.closest('input')) t.closest('input').focus();
  });
}, true);
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function () { syncThemeBtn(); themeHooks.forEach(function (f) { f(); }); });
syncThemeBtn();

$('lang').onclick = function () {
  LANG = LANG === 'ru' ? 'en' : 'ru';
  try { localStorage.setItem('tyaga-lang', LANG); } catch (e) {}
  applyLang();
  Object.keys(rows).forEach(function (id) { rows[id].key = rows[id].seen = ''; });
  cards.forEach(function (c) { var o = c.open; if (o) { openPanel(c, '', true); openPanel(c, o, true); } }); // what's open is filled again
  renderAll();
  api('/api/lang', { text: LANG }).catch(function () {}); // the tray, the notifications and the folder dialog follow
};
// The pin: ТЯГА's window stays over all the others (remembered; ТЯГА's window only).
function setPin(on) {
  $('pin').setAttribute('aria-pressed', on);
  $('pin').dataset.tip = on ? 'Let other windows cover it' : 'Keep on top of other windows';
  api('/api/window', { text: 'top', n: on ? 1 : 0 }).catch(function () {});
}
$('pin').onclick = function () {
  var on = $('pin').getAttribute('aria-pressed') !== 'true';
  try { localStorage.setItem('tyaga-top', on ? '1' : ''); } catch (e) {}
  setPin(on);
};
$('pin').dataset.tip = 'Keep on top of other windows';
try { if (localStorage.getItem('tyaga-top') === '1') setPin(true); } catch (e) {}
$('wMin').dataset.tip = 'Minimize';
$('wMin').onclick = function () { act('/api/window', { text: 'min' }); };
// ×: to the tray, or (a Linux desktop without one) away once the downloads are over.
function renderClose() { $('wClose').dataset.tip = state.tray === false ? 'Close. Downloads go on, then ТЯГА quits' : 'Close to tray'; }
$('wClose').onclick = function () { act('/api/window', { text: 'close' }); };
// Dragging the window by its header also when Windows doesn't: a press there that reaches the
// page wasn't taken as the title bar, so ТЯГА is asked to start the drag itself. (With ten links
// pasted, WebView2 stopped telling Windows where the title bar is. The owner.)
document.addEventListener('mousedown', function (e) {
  if (e.button !== 0 || e.detail > 1) return;
  var t = e.target, bare = t === document.body || t === document.documentElement || t.tagName === 'MAIN' || t.closest('header');
  if (!bare || t.closest('button,input,.fly')) return;
  api('/api/window', { text: 'drag' }).catch(function () {});
});

// The YouTube account (login.go): the button's dot says how it is, the panel says it in words and
// has the one button there's a use for.
var lastLoginMsg = '', wasIn = false, acctSeen = false;
function needsIn(why) { return /^YouTube asks you to sign in/.test(why || ''); }
function renderAcct() {
  var L = state.login || {}, b = $('acct');
  // It comes once a video asks for it (its card and its row have a Sign in of their own), and
  // stays: to someone who just wants a song, an account in the header says one is needed.
  acctSeen = acctSeen || L.in || L.open || cards.some(function (c) { return needsIn((facts[c.link] || {}).stop); }) || (state.jobs || []).some(function (j) { return needsIn(j.error); });
  $('acctW').hidden = !L.can || !acctSeen;
  if (!L.can) { if (flyOpen && flyOpen.btn === b) closeFly(true); return; }
  b.classList.toggle('in', !!L.in && !L.open); b.classList.toggle('wait', !!L.open);
  var check = L.open && L.step === 'check'; // no page is open yet: it may be signed in already
  b.dataset.tip = check ? 'Checking the sign-in' : L.open ? 'Waiting for you to sign in' : L.in ? 'Signed in to YouTube' : 'YouTube account';
  setText($('acctH'), T(check ? 'Checking the sign-in' : L.open ? 'Waiting for you to sign in' : L.in ? (L.via ? 'Signed in via ' + L.via : 'Signed in to YouTube') : 'Sign in to YouTube'));
  setText($('acctP'), T(check ? 'It takes a few seconds.' : L.open ? (L.step === 'window' ? 'Finish in the window that opened.' : 'Finish on the page that opened in your browser.')
    : 'Only some videos need it: 18+, private ones, those for members. ТЯГА never sees the password.'));
  setText($('acctGo'), T(L.open ? 'Open the page again' : L.in ? 'Sign out' : 'Sign in'));
  $('acctGo').classList.toggle('solid', !L.in && !L.open);
  // Signed in: what asked for it is looked up again, and its card says so instead of asking.
  var again = L.in && !wasIn ? cards.filter(function (c) { return needsIn((facts[c.link] || {}).stop); }) : [];
  wasIn = !!L.in;
  again.forEach(function (c) { look(c.link, true); });
  if (again.length) changed(true);
  if (L.msg !== lastLoginMsg) { lastLoginMsg = L.msg; say(L.msg || '', 'login'); }
}
function signIn() { say('', 'login'); lastLoginMsg = ''; act('/api/login', {}).then(refresh); }
$('acctGo').onclick = function () {
  var L = state.login || {};
  closeFly();
  if (L.in && !L.open) act('/api/logout', {}).then(refresh); else signIn();
};

// The version after the name, and a downloaded update (update.go) right after it: clicked, ТЯГА
// restarts into it. Not while something downloads (the restart would stop it): the button says so.
var updWait = 0;
function renderUpd() {
  setText($('ver'), /^v\d/.test(state.version || '') ? state.version : '');
  var u = state.update || '', b = $('updB');
  b.hidden = !u;
  if (!u) return;
  var now = Date.now() < updWait, busy = (state.jobs || []).some(function (j) { return j.status === 'queued' || j.status === 'running'; });
  setText($('updT'), now ? T('Updating…') : u);
  b.setAttribute('aria-disabled', now || busy);
  b.dataset.tip = now ? 'Updating…' : busy ? 'Update after the downloads finish' : 'Update to ' + u;
}
$('updB').onclick = function () {
  if (this.getAttribute('aria-disabled') === 'true') { tipNow(this); return; }
  // ТЯГА quits and its new version opens the window again; if it's still here after a while, the
  // restart didn't happen (the log says why) and the button can be clicked again.
  updWait = Date.now() + 15000;
  renderUpd();
  act('/api/update', {}).then(function (r) { if (!r.ok) { updWait = 0; renderUpd(); } });
  setTimeout(renderUpd, 15050);
};

// ---------------------------------------------------------------------------
//  The list of downloads
// ---------------------------------------------------------------------------

// Closing or reloading the page: tell ТЯГА. If no page comes back, it finishes the downloads and
// quits by itself.
addEventListener('pagehide', function () { navigator.sendBeacon('/api/bye?t=' + encodeURIComponent(TOKEN)); });

// What has just ended: the row glows, a screen reader says it. And when all of it is over while the
// window is out of sight, one system notification says how it went (ten links used to give ten).
// On Linux ТЯГА shows that one itself: closed to the tray, the window has no page to do it.
var lastStatus = {}, caught = [], ended = [];
function ping(jobs) {
  var busy = false;
  jobs.forEach(function (j) {
    var was = lastStatus[j.id];
    lastStatus[j.id] = j.status;
    if (/^(queued|running)$/.test(j.status)) { busy = true; ended = ended.filter(function (x) { return x.id !== j.id; }); return; } // (tried again: it hasn't ended)
    if (!was || was === j.status || (j.status !== 'done' && j.status !== 'error')) return;
    if (j.status === 'done') caught.push(j.id);
    ended = ended.filter(function (x) { return x.id !== j.id; }); // failed, tried again, done: one download
    ended.push(j);
    $('live').textContent = T(j.status === 'done' ? 'Done' : "Couldn't download") + ': ' + nameOf(j);
  });
  if (!busy && ended.length) tellEnd(ended.splice(0));
}
function tellEnd(over) {
  if (!document.hidden || LINUX || !window.Notification || Notification.permission !== 'granted') return;
  var bad = over.filter(function (j) { return j.status === 'error'; }).length, one = over.length === 1 ? over[0] : null, good = over.length - bad;
  var head = one ? T(bad ? "Couldn't download" : 'Downloaded')
    : [good && tr('Downloaded: ', 'Скачано: ') + good, bad && (good ? tr('failed: ', 'не скачалось: ') : tr("Couldn't download: ", 'Не скачалось: ')) + bad].filter(Boolean).join(', ');
  var text = one ? nameOf(one) + (bad ? ': ' + T(one.error || '') : '') : over.slice(0, 3).map(nameOf).join(', ') + (over.length > 3 ? '…' : '');
  try {
    var n = new Notification(head, { body: text, icon: document.querySelector('link[rel=icon]').href, tag: 'tyaga' });
    n.onclick = function () {
      n.close();
      if (one && !bad) api('/api/reveal', { id: one.id, n: one.files.length - 1 }).catch(function () {});
      else api('/api/show', {}).catch(function () {});
    };
  } catch (e) {}
}
// Browsers allow it only after a click: asked for once, on the first Download.
function askNotify() { try { if (!LINUX && window.Notification && Notification.permission === 'default') Notification.requestPermission(); } catch (e) {} }

function shortLink(u) { return u.replace(/^https?:\/\/(www\.)?/, ''); }
// The title a card's look found for this link: a row has it before yt-dlp says it.
function knownTitle(u) {
  var id = ytIds(u);
  for (var k in facts) {
    var f = facts[k];
    if (id.v && f.id === id.v && f.title) return f.title;
    if (!id.v && f.kind === 'list' && f.listTitle && (id.list ? k.indexOf(id.list) >= 0 : u.indexOf(k.replace(/\/$/, '')) === 0)) return f.listTitle; // (a channel: ТЯГА adds /videos to its link)
  }
  return '';
}
function plainTitle(j) { return (j.title || '').replace(/^\[\d+\/\d+\] /, ''); }
// A playlist's row has the playlist's name all the way; the video it's on is in the second line.
function nameOf(j) { return (isList(j) ? j.listTitle : !j.of && plainTitle(j)) || knownTitle(j.url) || (isList(j) ? '' : plainTitle(j)) || shortLink(j.url); }
function isList(j) { return !!j.list || j.of > 1; }
// The picture the card had, until ТЯГА sends one: a row starts with it, and the ones still waiting
// can be told apart.
function cardPic(j) {
  if (!isYouTube(j.url)) return '';
  var f = facts[j.url] || {}, id = isList(j) ? ((f.entries || []).filter(function (e) { return !e.gone && e.id; })[0] || {}).id : ytIds(j.url).v;
  return id ? 'https://i.ytimg.com/vi/' + id + '/mqdefault.jpg' : '';
}
function partText(j) { return j.to ? (j.from || '0:00') + '–' + j.to : j.from ? tr('from ' + j.from, 'с ' + j.from) : ''; }
function kindText(j) { return j.mode === 'audio' ? (j.format || '').toUpperCase() : j.quality ? qName(j.quality) : T('Video'); }
function fileCount(n, j) { return n + ' ' + (j.mode === 'audio' ? tr(n === 1 ? 'track' : 'tracks', plural(n, 'трек', 'трека', 'треков')) : tr(n === 1 ? 'video' : 'videos', 'видео')); }

// A finished row's note, short on the row and whole in its hint.
function noteShort(t) {
  var m = /^(\d+) (?:track|video)s? (?:was|were) skipped/.exec(t);
  if (m) return tr(m[1] + ' skipped', 'пропущено: ' + m[1]);
  if (/^SponsorBlock didn't answer/.test(t)) return tr('the ads are still in', 'реклама осталась');
  if (/^This page has several/.test(t)) return tr('only the first video', 'только первое видео');
  return T(t);
}
// What yt-dlp is at, in words worth saying (its small steps aren't).
function stepText(j, t) {
  var log = j.log || [], s = log[log.length - 1] || '', now = performance.now();
  if (s !== t.step) { t.step = s; t.stepAt = now; }
  if (/^(Converting|Joining|Adding the cover|Cutting out|Gluing|Making the |Tagging)/.test(s)) return T(s);
  if (j.progress >= 100) return T('Finishing');
  if (j.progress > 0 && !j.speed && /^Downloading the/.test(s)) return T(s);
  // Before the first byte: one calm "Getting ready"; a step that takes a while (YouTube's check can) is named.
  return s && now - t.stepAt > 2500 && !/^(Downloading the |Playlist: )/.test(s) ? T(s) : T('Getting ready');
}

var rows = {}; // job id → its row and the parts of it
// In ТЯГА's window the window follows the rows' height (windowFit). Not while a row opens or folds
// away: the window gets their final height at the start and is fitted again at their end.
var rowWatch = window.ResizeObserver ? new ResizeObserver(function (en) { if (en.some(function (e) { return !/\b(grow|bye)\b/.test(e.target.className); })) fitLater(); }) : null;

function makeRow(j) {
  var r = { row: el('div', 'job'), side: el('button', 'side'), body: el('div', 'body'), top: el('div', 'top'), line2: el('div', 'line2'), acts: el('div', 'acts'), sub: el('div', 'sub') };
  r.row.dataset.id = j.id;
  r.row.setAttribute('role', 'group'); // named by its title (updateRow), so "Stop" says of what
  r.side.type = 'button';
  r.name = title('span', 'name'); r.pct = el('span', 'pct'); r.ic = el('span', 'st'); r.nums = el('span', 'nums'); r.left = el('span', 'left');
  r.lane = el('div', 'lane'); r.wave = el('canvas', 'wave'); r.wave.dataset.id = j.id;
  r.lane.append(r.wave);
  // The pencil's two fields: the title where the name is, the author where the second line is. The
  // row keeps its two lines and its height.
  r.et = el('input', 'ed t'); r.ea = el('input', 'ed');
  [r.et, r.ea].forEach(function (f) {
    f.hidden = true; f.maxLength = 200; f.spellcheck = false; f.autocomplete = 'off';
    f.addEventListener('keydown', function (e) {
      if (e.key === 'Enter') { e.preventDefault(); editSave(r); }
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); if (!r.saving) editDone(r); }
    });
  });
  r.top.append(r.name, r.et, r.pct);
  r.line2.append(r.ic, r.nums, r.left);
  r.body.append(r.top, r.lane, r.line2, r.ea);
  r.sub.hidden = true;
  r.row.append(r.side, r.body, r.acts, r.sub);
  r.side.onclick = function () { play(r.j); };
  // Double-click anywhere on a finished row opens the file too, like in Explorer (and doesn't
  // select a word of the title on the way).
  r.row.addEventListener('mousedown', function (e) { if (e.detail > 1 && r.j && r.j.status === 'done' && !e.target.closest('input')) e.preventDefault(); });
  r.row.addEventListener('dblclick', function (e) { if (r.j && r.j.status === 'done' && !e.target.closest('button,input')) play(r.j); });
  r.row.addEventListener('contextmenu', function (e) { if (e.target.closest('input') || String(getSelection())) return; e.preventDefault(); rowMenu(r, null, e.clientX, e.clientY); });
  if (rowWatch) rowWatch.observe(r.row);
  return r;
}
// Something done with a finished file. When it isn't there any more, the row itself says so.
var GONE = /^The file isn't there/;
function withFile(path, body) { return act(path, body, GONE).then(function (x) { if (GONE.test(x.error)) refresh(); return x; }); }
function play(j) { if (j && j.status === 'done' && j.files.length && !j.gone) withFile('/api/play', { id: j.id, n: 0 }); }

// The picture: what's coming (the video's own thumbnail) while it waits and downloads, the cover
// that's really in the file once it's done, the belly-up fish when it failed.
var RIP = '<svg class="rip" viewBox="0 0 56 56" aria-hidden="true"><text x="28" y="17" text-anchor="middle">RIP</text><g transform="translate(29 34) scale(1 -1)"><ellipse rx="11" ry="9"/><path d="M-8 0-17-8Q-14.5 0-17 8Z"/><path class="ex" d="M3.8-4.6l3.6 3.6m0-3.6-3.6 3.6"/></g></svg>';
function setSide(r, j) {
  var src = j.status === 'done' && j.cover ? '/api/cover?id=' + j.id + '&v=' + j.cover + '&t=' + encodeURIComponent(TOKEN) : j.thumb || cardPic(j);
  var k = src + '|' + (j.status === 'error') + '|' + j.mode, s = r.side;
  s.disabled = !(j.status === 'done' && j.files.length && !j.gone);
  s.setAttribute('aria-label', T(j.mode === 'audio' ? 'Play' : 'Open'));
  if (r.sideK !== k) {
    // Layers: the kind's icon (seen until there's a picture), the picture. A new picture fades in
    // over the old one, which goes once it's covered: the box is never empty.
    var old = [].slice.call(s.querySelectorAll('.pic')), rip = s.querySelector('.rip');
    r.sideK = k;
    if (!s.querySelector('.kind')) s.insertAdjacentHTML('afterbegin', ic(j.mode === 'audio' ? 'audio' : 'video', 'kind'));
    var gone = function () { setTimeout(function () { old.forEach(function (o) { o.remove(); }); }, 300); };
    if (src) {
      var p = el('span', 'pic'), im = new Image();
      im.alt = ''; im.crossOrigin = /^http/.test(src) ? 'anonymous' : null;
      im.onload = function () { square(p, im); p.classList.add('ok'); gone(); };
      im.onerror = function () { if (im.crossOrigin) { im.crossOrigin = null; im.src = src; return; } p.remove(); };
      im.src = src;
      p.append(im);
      if (old.length) old[old.length - 1].after(p); else s.querySelector('.kind').after(p);
    } else gone();
    if (j.status === 'error' && !rip) s.insertAdjacentHTML('beforeend', RIP); else if (j.status !== 'error' && rip) rip.remove();
  }
  var veil = s.querySelector('.veil');
  if (s.disabled) { if (veil) veil.remove(); } else if (!veil) { veil = el('span', 'veil'); veil.innerHTML = ic('play'); s.append(veil); } else if (veil !== s.lastChild) s.append(veil);
  var n = j.status === 'done' && j.files.length > 1 ? String(j.files.length) : '', b = s.querySelector('.n');
  if (n) { if (!b) { b = el('span', 'n'); s.append(b); } setText(b, n); } else if (b) b.remove();
}
// A square cover in the wide box: the sides are its own left and right edges' colours (a blurred
// copy behind it looked dirty, and cost a filter a row).
function square(p, im) {
  if (im.naturalWidth / im.naturalHeight >= 1.35) return;
  p.classList.add('sq');
  try {
    var c = el('canvas'), x = c.getContext('2d', { willReadFrequently: true });
    c.width = 16; c.height = 16;
    x.drawImage(im, 0, 0, 16, 16);
    var edge = function (at) { var d = x.getImageData(at, 0, 2, 16).data, a = [0, 0, 0]; for (var i = 0; i < d.length; i += 4) { a[0] += d[i]; a[1] += d[i + 1]; a[2] += d[i + 2]; } return 'rgb(' + a.map(function (v) { return Math.round(v / (d.length / 4)); }).join(',') + ')'; };
    p.style.background = 'linear-gradient(90deg,' + edge(0) + ' 50%,' + edge(14) + ' 50%)';
  } catch (e) {}
}

function updateRow(r, j) {
  if (r.editing && !(j.status === 'done' && j.tags)) editOff(r);
  var was = r.j ? r.j.status : '', running = j.status === 'running', waiting = running && j.wait > 0;
  r.j = j;
  setSide(r, j);
  setText(r.name, nameOf(j));
  if (r.row.getAttribute('aria-label') !== r.name.textContent) r.row.setAttribute('aria-label', r.name.textContent);
  // The fishing line: open while it downloads, and a moment longer when it ends (the catch, the
  // snapped line, the fish going belly up).
  var t = waveTarget[j.id] || (waveTarget[j.id] = {}), now = performance.now();
  if (was === 'running' && !running && !still()) t.until = now + (j.status === 'error' ? 900 : 700); // no longer: the row's buttons (Resume, Retry) come after it
  if (waiting && !t.wait) t.waitAt = now; // YouTube's pause began: counted down from now
  var many = isList(j) && j.of > 1, at = j.progress || 0, last = (j.log || []).slice(-1)[0] || '';
  // A playlist: the fish is on the video that's coming now (ТЯГА's progress is the whole list's).
  t.list = many && j.pos > 0; t.pos = j.pos; t.of = j.of;
  t.p = !many ? at : j.pos > 0 ? Math.max(0, Math.min(100, at / 100 * j.of * 100 - (j.pos - 1) * 100)) : 0;
  t.status = j.status; t.wait = waiting ? j.wait : 0; t.speed = j.speed;
  t.ind = running && !waiting && t.p < 1 && !j.speed;
  t.conv = running && !waiting && !j.speed && (t.p >= 99.9 || /^(Converting|Joining|Adding the cover|Cutting out|Gluing|Making the |Tagging)/.test(last));
  var open = running || now < (t.until || 0);
  if (open && !running) { clearTimeout(r.untilT); r.untilT = setTimeout(function () { r.untilT = 0; if (r.j) updateRow(r, r.j); mend(); }, t.until - now + 30); }
  var stuck = j.status === 'queued' && state.ready === false && !setupBusy() && !!state.problem; // it waits for what ТЯГА couldn't get
  var cls = 'job ' + (open ? 'running' : j.stopped ? 'stopped' : j.status) + (j.status === 'error' ? ' bad' : '') + (stuck ? ' stuck' : '') + (r.editing ? ' editing' : '');
  ['grow', 'just', 'here'].forEach(function (c) { if (r.row.classList.contains(c)) cls += ' ' + c; });
  if (r.row.className !== cls) r.row.className = cls;

  // The second line: how it's going, or what came of it.
  var icon = '', line = [], bad = false, tip = '', left = '', short = innerWidth <= 560;
  if (running) {
    var step = stepText(j, t);
    tip = T(j.note || '');
    var gluing = many && /^(Gluing|Making the )/.test(last);
    if (waiting) { line.push(T('Waiting for YouTube')); left = waitText(t); }
    else if (many && j.pos && !gluing) { line.push(iso(plainTitle(j)) || step); if (j.speed && !short) line.push(Tnums(j.speed)); }
    else if (t.ind || t.conv || !j.speed) line.push(step);
    else { line.push(j.mode !== 'audio' && /^Downloading the sound/.test(j.now) ? T('Downloading the sound') : Tnums(j.size || '')); if (!short) line.push(Tnums(j.speed)); } // a video's second file: its few MB after the picture's looked like starting over
    if (!waiting && !gluing && (many || !t.conv)) left = leftText(j);
  } else if (j.status === 'queued') {
    icon = 'clock';
    tip = T(stuck ? state.problem : j.note || '');
    line.push(stuck ? tip : T(state.ready === false ? 'Starts when ТЯГА is ready' : 'Queued'));
    if (j.again > 1) line = [tr('YouTube refused, trying again soon', 'YouTube отказал, скоро попробую ещё раз')];
    else if (!stuck) line.push(kindText(j), partText(j));
  } else if (j.status === 'done' && j.gone) line.push(T('The file was moved or deleted'));
  else if (j.status === 'done') {
    icon = 'check';
    if (j.already) line.push(T('Already downloaded'));
    line.push(partText(j)); // which piece: what tells it from the whole video, so not where it's cut off
    if (j.files.length > 1) line.push(fileCount(j.files.length, j)); else if (j.merge && isList(j)) line.push(j.of > 1 ? tr(fileCount(j.of, j) + ' in one file', fileCount(j.of, j) + ' одним файлом') : T('One file')); else line.push(iso((j.tags && j.tags.artist) || j.channel));
    line.push(kindText(j), j.bytes ? sizeOf(j.bytes) : '');
    if (j.error || j.note) { line.push(/^(A YouTube Mix|This page has several)/.test(tip = j.error || j.note) ? noteShort(tip) : ['bad', noteShort(tip)]); tip = T(tip); } // (a list cut short: nothing went wrong)
  } else if (j.status === 'error') { bad = true; line.push(T(j.error || '')); }
  else if (j.stopped) line.push(at >= 1 && !partText(j) ? tr('Stopped at ' + Math.floor(at) + '%', 'Остановлено на ' + Math.floor(at) + '%') : T('Stopped'), kindText(j), partText(j));
  else line.push(T('Cancelled'), kindText(j));
  if (r.icN !== icon) { r.icN = icon; r.ic.innerHTML = icon ? ic(icon, icon === 'check' ? 'ok' : '') : ''; r.ic.hidden = !icon; }
  if (icon === 'check') { r.ic.setAttribute('role', 'img'); r.ic.setAttribute('aria-label', T('Done')); } else { r.ic.removeAttribute('role'); r.ic.removeAttribute('aria-label'); } // (the line says the rest)
  line = line.filter(Boolean);
  var lk = JSON.stringify(line) + bad;
  if (r.lineK !== lk) {
    r.lineK = lk;
    r.nums.textContent = '';
    line.forEach(function (x, i) { if (i) r.nums.append(' · '); r.nums.append(x[0] === 'bad' && x.length === 2 ? el('span', 'bad', x[1]) : x); });
    r.nums.classList.toggle('bad', bad);
  }
  if (tip) r.nums.dataset.tip = tip; else delete r.nums.dataset.tip;
  setText(r.left, left);
  // How far: its percent, where the fish is. A playlist: which of how many.
  t.pct = running && !t.ind && !(waiting && at < 1);
  r.pct.classList.toggle('tn', !many && t.p < 99.5); // fixed-width digits only while they run: the gaps around a 1 show
  setText(r.pct, !running ? '' : many ? j.pos > 0 ? tr(j.pos + ' of ' + j.of, j.pos + ' из ' + j.of) : '' : t.pct ? fishPct(t, waveState[j.id]) + '%' : '');

  // The buttons, rebuilt only when they change.
  var L = state.login || {}, needIn = j.status === 'error' && L.can && !L.in && needsIn(j.error);
  var key = [LANG, open ? 'running' + running : j.status, !!j.stopped, !!j.gone, j.files.length, needIn, !!j.tags, !!r.editing, !!(j.status === 'done' && j.error)].join('|');
  if (r.key !== key) {
    var first = !r.key;
    r.key = key;
    r.acts.innerHTML = '';
    // Its last moment (the line is ending): the buttons it will have keep their room already, so the
    // name and the message are cut once, not again when they show.
    r.acts.classList.toggle('soon', open && !running);
    fillActs(r, j, running, needIn);
    if (first) [].forEach.call(r.acts.children, function (b) { b.style.animation = 'none'; });
  }
  r.sub.hidden = !r.editErr;
  setText(r.sub, T(r.editErr || ''));
}
function word(icon, text, run, cls) { var b = el('button', 'pill' + (cls ? ' ' + cls : '')); b.type = 'button'; b.innerHTML = ic(icon); b.append(el('span', '', T(text))); b.setAttribute('aria-label', T(text)); b.onclick = run; return b; }
function dots(r) { var b = button('ibtn', 'more', 'More', function (e) { e.stopPropagation(); if (flyOpen && flyOpen.btn === b) closeFly(); else rowMenu(r, b, 0, 0, e.detail === 0); }); b.setAttribute('aria-haspopup', 'menu'); b.setAttribute('aria-expanded', 'false'); return b; }
// ✕: removes the row from the list. On a finished row it goes before the dots, not in Stop's place,
// so a second click on Stop can't remove the row.
function off(r, cls) { return button('ibtn ' + cls, 'x', 'Remove from the list', function () { remove(r); }); }
function fillActs(r, j, running, needIn) {
  var a = r.acts, retry = function () { act('/api/retry', { id: j.id }).then(refresh); };
  if (r.editing) {
    r.et.placeholder = T('Title'); r.ea.placeholder = T('Author');
    r.et.setAttribute('aria-label', T('Title')); r.ea.setAttribute('aria-label', T('Author'));
    r.eok = button('ibtn fill', 'check', 'Save', function () { editSave(r); });
    r.eno = button('ibtn', 'x', 'Cancel', function () { editDone(r); });
    a.append(r.eok, r.eno);
    return;
  }
  if (running) { a.append(button('ibtn stop', 'x', 'Stop', function () { act('/api/cancel', { id: j.id }).then(refresh); })); return; }
  if (j.status === 'queued') { a.append(off(r, 'stop')); return; }
  if (j.status === 'done' && j.gone) { a.append(word('down', 'Download again', retry), off(r, 'quiet'), dots(r)); return; }
  if (j.status === 'done') {
    if (j.error) a.append(button('ibtn', 'retry', 'Retry', retry)); // some of a playlist's were skipped
    if (!j.files.length) { a.append(off(r, 'quiet'), dots(r)); return; }
    if (j.tags) a.append(button('ibtn quiet pen', 'pen', 'Rename', function () { editRow(r); }));
    a.append(button('ibtn', 'copy', j.files.length > 1 ? 'Copy all files' : 'Copy the file', function () { copyFiles(r, this); }),
      button('ibtn fill', 'folder', 'Show in the folder', function () { withFile('/api/reveal', { id: j.id, n: j.files.length - 1 }); }), off(r, 'quiet'), dots(r));
    return;
  }
  if (needIn) a.append(word('user', 'Sign in', signIn, 'solid'));
  else a.append(j.stopped && !partText(j) ? word('down', 'Resume', retry) : word('retry', 'Retry', retry)); // (a fragment starts over: ffmpeg fetches it in one go)
  a.append(off(r, 'quiet'), dots(r));
}
// The file (all of them, for a row with several) goes to the clipboard: Ctrl+V in a chat attaches
// it. Said where it was clicked, with what to do next: a tick alone didn't say it was a file.
function copyFiles(r, b) {
  var j = r.j;
  withFile('/api/copyfile', { id: j.id, n: j.files.length > 1 ? -1 : 0 }).then(function (x) {
    var many = j.files.length > 1, n = x.n || j.files.length;
    copied(b, x.ok, many ? tr('Copied ' + n + ' files. Paste them into a chat: Ctrl+V', 'Скопировано файлов: ' + n + '. Вставь их в чат: Ctrl+V') : T('File copied. Paste it into a chat: Ctrl+V'));
  });
}
function copied(b, ok, text) {
  if (b && b.isConnected && b.matches('button')) { // (from a row's menu by a right click it's said by the title, which stays as it is)
    var was = b.dataset.was || (b.dataset.was = b.innerHTML);
    b.innerHTML = ic(ok ? 'check' : 'x');
    clearTimeout(b.flashT);
    b.flashT = setTimeout(function () { b.innerHTML = was; delete b.dataset.was; }, 1800);
  }
  if (b) tipNow(b, ok ? text : T("Couldn't copy"));
}
function copyText(text, b) {
  var done = function (ok) { copied(b, ok, T('Copied')); };
  try { navigator.clipboard.writeText(text).then(function () { done(true); }, function () { done(false); }); } catch (e) { done(false); }
}
// Takes one row off the list; the file stays. There's a way back for a few seconds.
function remove(r) {
  var j = r.j;
  act('/api/clear', { id: j.id }).then(function (x) {
    refresh();
    if (x && x.n) note(j.status === 'done' ? 'Removed from the list. The file stays.' : 'Removed from the list.', undoClear);
  });
}
function undoClear() { act('/api/unclear', {}).then(refresh); }

// A row's menu: what isn't worth a button of its own. By its dots, or a right click on the row.
function rowMenu(r, b, x, y, byKey) {
  var m = $('rowMenu'), j = r.j, L = [], add = function (icon, name, run, cls) { L.push(item(icon, T(name), '', undefined, function () { closeFly(true); run(); })); L[L.length - 1].dataset.k = icon; if (cls) L[L.length - 1].classList.add(cls); };
  var done = j.status === 'done', file = done && j.files.length && !j.gone, over = !/^(running|queued)$/.test(j.status), narrow = innerWidth <= 560; // (no room there for the row's .quiet buttons)
  if (file && j.tags && narrow) add('pen', 'Rename', function () { editRow(r); });
  if (over && ytIds(j.url).v && !isList(j)) { // ("also" only when there's a file already)
    var as = done ? { video: 'Also as video', audio: 'Also as audio' } : { video: 'Download as video', audio: 'Download as audio' }, to = j.mode === 'audio' ? 'video' : 'audio';
    add(to, as[to], function () { other(r); });
  }
  add('link', 'Copy the link', function () { copyText(j.url, b || r.name); });
  add('out', isYouTube(j.url) ? 'Open on YouTube' : 'Open the page', function () { act('/api/link', { id: j.id }); });
  if (j.status === 'error') add('note', 'Copy the error', function () { copyText('ТЯГА ' + (state.version || '') + '\nLink: ' + j.url + '\n' + (j.errorRaw || j.error || ''), b || r.name); });
  if (over && narrow) { L.push(el('hr')); add('x', 'Remove from the list', function () { remove(r); }, 'bad'); }
  m.innerHTML = '';
  L.forEach(function (e) { m.append(e); });
  openFly(b || r.name, m, byKey, function (fly) {
    // Under its button, or beside it when there's no room below; at the pointer after a right
    // click. Always inside the surface, so the window needs no resizing for a menu.
    var w = fly.offsetWidth, h = fly.offsetHeight, box = $('win').getBoundingClientRect(), at = b && b.getBoundingClientRect(), low = box.bottom - 8;
    var left = b ? at.right - w : x, top = b ? at.bottom + 6 : y;
    if (top + h > low) { top = low - h; if (b) left = at.left - w - 6; }
    fly.style.left = Math.round(Math.max(box.left + 8, Math.min(box.right - w - 8, left))) + 'px';
    fly.style.top = Math.round(Math.max(box.top + 8, top)) + 'px';
    fly.style.transformOrigin = (b ? at.left + 18 - parseFloat(fly.style.left) : 10) + 'px ' + (b ? at.top + 18 - parseFloat(fly.style.top) : 0) + 'px';
  });
}
// The same video once more, as the other kind.
function other(r) {
  var j = r.j, audio = j.mode === 'audio';
  act('/api/add', { text: j.url, mode: audio ? 'video' : 'audio', format: opt.format, quality: +opt.quality, edit: false, auto: !audio && !j.from && !j.to, playlist: false, split: false, merge: false, sponsors: j.sponsors !== false, items: '', picked: [], from: j.from || '', to: j.to || '', lang: LANG }).then(goOn).then(function (x) {
    if (x.there) sayThere(r.name, x);
    return refresh();
  }, broke);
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
  updateRow(r, j);
  r.et.focus(); r.et.select();
}
function editOff(r) { r.editing = r.saving = false; r.editErr = ''; r.et.hidden = r.ea.hidden = true; r.et.readOnly = r.ea.readOnly = false; }
function editDone(r) {
  var had = r.row.contains(document.activeElement);
  editOff(r);
  if (r.j) updateRow(r, r.j);
  var pen = had && r.acts.querySelector('.pen');
  if (pen) pen.focus({ preventScroll: true }); // back to the pencil it came from, not to nowhere
}
function editSave(r) {
  if (r.saving || !r.editing) return;
  if (!r.et.value.trim()) { r.et.focus(); r.editErr = 'Enter a title.'; updateRow(r, r.j); return; }
  var busy = function (on) { r.saving = r.et.readOnly = r.ea.readOnly = on; if (r.eok) r.eok.disabled = r.eno.disabled = on; };
  busy(true);
  act('/api/edit', { id: r.j.id, text: r.et.value, artist: r.ea.value }).then(function (x) {
    if (!r.editing) return; // the row left the list meanwhile
    if (x.ok) return refresh().then(function () { editDone(r); });
    busy(false);
    say('', 'act'); // it's said on the row
    r.editErr = x.error || FAILED;
    updateRow(r, r.j);
    r.et.focus();
  });
}

// ---------------------------------------------------------------------------
//  The list's header
// ---------------------------------------------------------------------------

function count(jobs, f) { return jobs.filter(f).length; }
// Open: how many of what (each row says its own percent). Folded, it speaks for the rows it
// hides: how far the running one is and how long it has left.
function renderHead(jobs) {
  var n = { run: count(jobs, function (j) { return j.status === 'running'; }), q: count(jobs, function (j) { return j.status === 'queued'; }), done: count(jobs, function (j) { return j.status === 'done'; }),
    bad: count(jobs, function (j) { return j.status === 'error'; }), stop: count(jobs, function (j) { return j.stopped; }) };
  var bits = [], run = jobs.filter(function (j) { return j.status === 'running'; })[0];
  if (n.bad) bits.push(['bad', tr(n.bad + ' failed', 'Не скачалось: ' + n.bad)]);
  if (setupStuck()) bits.push(['bad', T("Couldn't get the programs ТЯГА needs")]);
  if (setupBusy() && jobs.length) bits.push(['b', T(setupStep().un ? 'Unpacking' : 'Getting the tackle ready')], ['s', setupPct()]);
  else if (n.run === 1 && fold.on && run) bits.push(['b', tr('Downloading', 'скачиваю')], ['p', run.id], ['s', leftText(run)]);
  else if (n.run) bits.push(['b', tr(n.run + ' downloading', 'скачиваю: ' + n.run)]);
  if (n.q) bits.push(['s', tr(n.q + ' queued', 'в очереди: ' + n.q)]);
  if (n.stop) bits.push(['s', tr(n.stop + ' stopped', 'остановлено: ' + n.stop)]);
  if (n.done) bits.push([n.run || n.q || n.bad ? 's' : 'b', tr(n.done + ' done', 'готово: ' + n.done)]);
  bits = bits.filter(function (b) { return b[1] !== '' && b[1] != null; });
  if (!bits.length) bits.push(['s', T('Downloads')]);
  var s = $('lsum'), k = LANG + JSON.stringify(bits) + $('lhead').clientWidth;
  if (s.dataset.k === k) return;
  s.dataset.k = k;
  s.textContent = '';
  delete s.dataset.tip;
  bits.forEach(function (b, i) {
    var x = b[1];
    if (b[0] === 'p') { x = el('b', 'lpct tn', fishPct(waveTarget[b[1]] || { p: 0 }, waveState[b[1]]) + '%'); x.dataset.id = b[1]; s.append(' ', x); return; }
    if (LANG === 'ru' && !i) x = x.charAt(0).toUpperCase() + x.slice(1); // a sentence starts with a capital
    if (i) s.append(' · ');
    s.append(b[0] === 's' ? x : el(b[0] === 'b' ? 'b' : 'span', b[0] === 'bad' ? 'bad' : '', x));
  });
  // No room for all of it: whole parts go from its end (half a number would read as another one),
  // and the hint has the full line.
  var full = s.textContent;
  while (s.clientWidth && s.scrollWidth > s.clientWidth && s.childNodes.length > 2) { s.lastChild.remove(); s.lastChild.remove(); s.dataset.tip = full; }
}
// One button for the whole queue, its word by what there is to do: with several on their way, stop
// them all (their rows stay, to go on with later); with several stopped or failed, start them again;
// without what ТЯГА works with, fetch it once more.
function allDoes(jobs) {
  if (setupStuck()) return 'Try again';
  var on = count(jobs, function (j) { return j.status === 'running' || j.status === 'queued'; }), off = count(jobs, function (j) { return j.stopped || j.status === 'error'; });
  return on > 1 ? 'Stop all' : off > 1 && !on ? jobs.some(function (j) { return j.stopped; }) ? 'Resume all' : 'Retry all' : '';
}
$('allB').onclick = function () { act({ 'Stop all': '/api/stopall', 'Try again': '/api/setup' }[this.dataset.does] || '/api/retryall', {}).then(refresh); };
// Takes the finished ones off the list at once, and says so with a way back for a few seconds. What
// failed or was stopped can still be downloaded, so it goes only when there's nothing finished (and
// not with the second half of a double-click).
$('clear').onclick = function (e) {
  if (e.detail > 1) return;
  var done = (state.jobs || []).some(function (j) { return j.status === 'done'; });
  act('/api/clear', done ? { text: 'done' } : {}).then(function (r) {
    refresh();
    if (r && r.n) note(function () { return tr('Cleared ' + r.n + '.', 'Убрано: ' + r.n + '.') + (done ? tr(' The files stay.', ' Файлы на месте.') : ''); }, undoClear);
  });
};
$('copyall').onclick = function () {
  var b = this;
  act('/api/copyall', {}).then(function (x) { copied(b, x.ok, tr('Copied ' + x.n + ' files. Paste them into a chat: Ctrl+V', 'Скопировано файлов: ' + x.n + '. Вставь их в чат: Ctrl+V')); });
};
// What just happened, said for a few seconds where the list's counts are (or, with no list, in the
// empty window), with a way back when there is one. It takes no room of its own: nothing moves.
var noteAt = null, NOTE_MS = 7000, UNDO_MS = 14000; // (Undo works for 15 s: undoFor in jobs.go)
// text: in English, or what makes it (one with a number).
function note(text, undo) { noteAt = { text: typeof text === 'function' ? text : function () { return T(text); }, undo: undo, until: Date.now() + NOTE_MS, last: Date.now() + UNDO_MS }; $('live').textContent = noteAt.text(); placeNote(); setTimeout(placeNote, NOTE_MS + 20); }
function placeNote() {
  // It stays while the pointer or the focus is on it: someone is about to press Undo. Not for longer than Undo works.
  if (noteAt && Date.now() >= noteAt.until && Date.now() < noteAt.last && document.querySelector('.inote:hover,.inote:focus-within')) { noteAt.until = Math.min(Date.now() + 1000, noteAt.last); setTimeout(placeNote, noteAt.until - Date.now() + 20); }
  var N = noteAt && Date.now() < noteAt.until ? noteAt : null, host = (state.jobs || []).length ? $('lhead') : $('emptyNote'), old = document.querySelectorAll('.inote:not(.out)');
  if (!N) noteAt = null;
  [].forEach.call(old, function (e) { if (!N || e.N !== N || e.lang !== LANG || e.parentNode !== host) { e.classList.add('out'); setTimeout(function () { e.remove(); $('lsum').hidden = !!$('lhead').querySelector('.inote:not(.out)'); mend(); }, e.parentNode === host && N ? 0 : 160); } });
  if (!N || [].some.call(old, function (e) { return e.N === N && e.lang === LANG && e.parentNode === host; })) return;
  var n = el('div', 'inote');
  n.N = N; n.lang = LANG;
  n.append(el('span', 'nt', N.text()));
  if (N.undo) { var b = el('button', 'pill'); b.append(el('span', '', T('Undo'))); b.type = 'button'; b.onclick = function () { noteAt = null; placeNote(); N.undo(); }; n.append(b); }
  if (host === $('lhead')) $('lsum').hidden = true;
  host.append(n);
}

// ---------------------------------------------------------------------------
//  The first start
// ---------------------------------------------------------------------------

function setupBusy() { return !!(state.setup && state.setup.busy); }
function setupStuck() { return !!(state.problem && state.setup && state.setup.retry && !state.setup.busy); }
// ТЯГА fetches yt-dlp and ffmpeg, then unpacks them: two steps, each with a percentage of its own,
// as a playlist's videos. (Deno comes too, but nothing waits for it.)
function setupStep() { var s = state.setup || {}, un = s.pct >= 100; return { un: un, p: un ? s.unpack || 0 : Math.max(0, s.pct || 0), known: un ? s.unpack > 0 : s.pct >= 0 }; }
function setupPct() { var s = setupStep(); return s.known ? Math.floor(Math.min(100, s.p)) + '%' : ''; }
// The empty water says how far it is, the fishing line is its bar. What went wrong is said there
// too, with a button to try again.
function renderFirst() {
  var s = state.setup || {}, bad = !s.busy && state.problem, on = s.busy || !!bad, step = setupStep();
  if ($('win').classList.contains('getting') !== on) $('win').classList.toggle('getting', on);
  $('first').hidden = !on;
  $('empty').hidden = on;
  if (!on) return;
  setText($('firstH'), T(bad ? (s.retry ? "Couldn't get the programs ТЯГА needs" : 'Something is missing') : step.un ? 'Unpacking' : 'Getting the tackle ready'));
  setText($('firstPc'), bad ? '' : setupPct());
  setText($('firstP'), T(bad ? state.problem : s.first && !step.un ? 'Fetching the programs it needs, only once. You can paste a link and press Download: it starts by itself.' : 'You can paste a link and press Download: it starts by itself.'));
  setText($('firstN'), bad ? '' : step.un ? T('Less than a minute') : !s.size ? '' : tr(sizeNum(s.got) + ' of ' + sizeOf(s.size), sizeNum(s.got) + ' из ' + sizeOf(s.size)));
  $('firstB').hidden = !(bad && s.retry);
  $('firstN').hidden = !$('firstN').textContent;
  $('first').classList.toggle('bad', !!bad);
  var t = waveTarget.first || (waveTarget.first = {});
  t.status = bad ? 'error' : 'running'; t.list = true; t.pos = step.un ? 2 : 1; t.of = 2;
  t.ind = !bad && !step.known; t.conv = false; t.p = Math.min(100, step.p); t.speed = '3 MB/s';
}
function sizeNum(b) { return Tnums(String(Math.round((b || 0) / 1048576))); }
$('firstB').onclick = function () { act('/api/setup', {}).then(refresh); };

// ---------------------------------------------------------------------------
//  Putting it all on the page
// ---------------------------------------------------------------------------

var booted = false;
function renderAll() { renderOpts(); renderCards(); if (found.open) renderFound(); renderField(); render(); }
function render() {
  var jobs = state.jobs || [], list = $('list');
  renderAcct(); renderUpd(); renderClose(); renderDest();
  if (state.ready) {
    nextLook();
    if (found.wait && found.open) { found.wait = false; found.words = ''; if (fieldDoes() === 'find') search(); else closeFound(); }
  }
  ping(jobs);
  var run = jobs.filter(function (j) { return j.status === 'running'; })[0];
  document.title = run ? Math.floor(run.progress || 0) + '% · ТЯГА' : 'ТЯГА'; // seen on the taskbar too
  // What changes the two zones' heights happens in one move: the first row comes, the last one
  // goes, the cards that went to download leave, the first start begins or ends.
  var W = $('win'), has = jobs.length > 0, first = setupBusy() || !!state.problem;
  var goes = leave && drawn >= leaveAt, move = goes || W.classList.contains('list') !== has || W.classList.contains('getting') !== first || $('first').classList.contains('bad') !== (first && !setupBusy());
  var put = function () {
    var bare = W.classList.contains('bare');
    if (goes) { var l = leave; leave = null; l(); }
    zones();
    if (!has) {
      if (!$('jobsCard').hidden && booted && !still()) fadeOut($('jobsCard'));
      fold.on = false; W.classList.remove('folded');
    }
    // Rows that come into the empty window (Undo after Clear) come as they left: fading.
    if (has && $('jobsCard').hidden) $('jobsCard').classList.toggle('fadein', bare && booted);
    $('jobsCard').hidden = !has;
    renderFirst();
    fillList(jobs, list);
    renderField();
    placeNote();
    mend();
  };
  if (has && !fold.count && booted) fold.on = false;
  if (jobs.length > fold.count && fold.on && booted) setFold(false);
  fold.count = jobs.length;
  if (move && booted) glide(put, goes); else put();
  booted = true;
  anim.kick();
  fitIfNew();
  // Just finished: the row glows green for a moment and the logo's eye opens wide.
  caught.splice(0).forEach(function (id) {
    var r = rows[id];
    if (!r) return;
    r.row.classList.add('just');
    setTimeout(function () { r.row.classList.remove('just'); }, 1600);
    document.body.classList.remove('caught');
    void document.body.offsetWidth;
    document.body.classList.add('caught');
    clearTimeout(window.caughtT); window.caughtT = setTimeout(function () { document.body.classList.remove('caught'); }, 950);
  });
}
// What has just left the page fades out where it was, over what comes in its place.
function fadeOut(e) {
  var pic = e.cloneNode(true);
  pic.removeAttribute('id');
  pic.inert = true;
  pic.className += ' leaving';
  e.after(pic);
  setTimeout(function () { pic.remove(); }, 200);
}
// Every download has its own row that stays on the page and is only updated, so nothing blinks or
// starts its animation over. In the order they were added, like a queue.
function fillList(jobs, list) {
  var alive = {}, fresh = [], at = 0;
  jobs.forEach(function (j) { alive[j.id] = true; });
  // Before the ones that stay are put in order: each folds up where it was, and the rest slide up.
  Object.keys(rows).forEach(function (id) { if (!alive[id]) { clearTimeout(rows[id].untilT); bye(rows[id].row, !jobs.length); delete rows[id]; delete waveTarget[id]; delete waveState[id]; } });
  jobs.forEach(function (j) {
    var r = rows[j.id];
    if (!r) { r = rows[j.id] = makeRow(j); fresh.push(r.row); }
    // Nothing new to show on it: left alone. (One that runs, or is in its last moment, counts by itself.)
    var k = j.status !== 'running' && !r.untilT && JSON.stringify([j, LANG, innerWidth <= 560, state.ready, state.problem, setupBusy(), (state.login || {}).in, (state.login || {}).can, nameOf(j), cardPic(j)]);
    if (!k || r.seen !== k) { r.seen = k; updateRow(r, j); }
    while (list.children[at] && list.children[at].classList.contains('bye')) at++;
    if (list.children[at] !== r.row) list.insertBefore(r.row, list.children[at] || null);
    at++;
  });
  if (booted && $('win').classList.contains('list') && list.offsetParent) growAll(fresh, fresh.length === jobs.length);
  var files = jobs.reduce(function (a, j) { return a + (j.status === 'done' && j.files.length ? 1 : 0); }, 0);
  if (jobs.length) {
    $('copyall').hidden = files < 2;
    // Clear only once something is over: before that there is nothing for it to clear.
    $('clear').hidden = !jobs.some(function (j) { return j.status !== 'queued' && j.status !== 'running'; });
    hint($('clear'), jobs.some(function (j) { return j.status === 'done'; }) ? 'Clear finished. The files stay' : 'Clear the ones that failed or were stopped');
    var all = allDoes(jobs);
    $('allB').hidden = !all; $('allB').dataset.does = all;
    setText($('allT'), T(all));
    renderHead(jobs);
  }
  var run = jobs.filter(function (j) { return j.status === 'running'; })[0];
  if (run && run.id !== inView.id && rows[run.id]) { inView.id = run.id; keepInView(rows[run.id].row, fresh.length > 0); }
}
// When the next download starts and its row is out of sight in a long list, the list scrolls to
// it, gently, unless the list was just scrolled by hand (then it stays where it was put) or
// someone is aiming at a row's button (rule 1c).
var inView = { id: 0, user: 0 }, aimAt = 0;
['wheel', 'touchmove', 'keydown', 'pointerdown'].forEach(function (e) { $('list').addEventListener(e, function () { inView.user = Date.now(); if (flyOpen && flyOpen.fly.id === 'rowMenu' && e === 'wheel') closeFly(); }, { passive: true }); });
$('list').addEventListener('pointermove', function () { aimAt = Date.now(); }, { passive: true });
$('list').addEventListener('pointerleave', function () { aimAt = 0; });
function aiming() { return Date.now() - aimAt < 1500; }
// The row that's meant ("Already in the list"): scrolled to, and lit up for a moment.
function here(id) {
  var r = rows[id];
  if (!r) return;
  if (fold.on) setFold(false);
  inView.user = aimAt = 0;
  keepInView(r.row, false);
  r.row.classList.remove('here');
  void r.row.offsetWidth;
  r.row.classList.add('here');
  clearTimeout(r.hereT); r.hereT = setTimeout(function () { r.row.classList.remove('here'); }, 1550);
}
function keepInView(row, wait) {
  var by = Date.now() + 5000;
  setTimeout(function pass() {
    var l = $('list');
    if (aiming() && Date.now() < by) return setTimeout(pass, 300);
    if (!row.isConnected || Date.now() - inView.user < 4000 || l.scrollHeight <= l.clientHeight + 1) return;
    var top = row.getBoundingClientRect().top - l.getBoundingClientRect().top + l.scrollTop, bot = top + row.offsetHeight;
    var to = top < l.scrollTop ? top - 4 : bot > l.scrollTop + l.clientHeight ? bot - l.clientHeight + 8 : null;
    if (to !== null) l.scrollTo({ top: to, behavior: still() ? 'auto' : 'smooth' });
  }, wait ? 380 : 120);
}
// A row leaves: it folds up and fades, then it's gone. (The last ones fade with their list: put
// in render.)
function bye(row, all) {
  if (still() || all || !row.offsetHeight) return row.remove();
  row.style.height = row.offsetHeight + 'px';
  void row.offsetHeight;
  row.classList.add('bye');
  setTimeout(function () { row.remove(); fitLater(); }, 260);
}
// New rows open up from nothing; the rows below glide down with them. Every height is read first,
// then every row starts: one layout for all of them. (The first rows come with their list.)
function growAll(list, all) {
  if (still() || !list.length || all) return;
  var hs = list.map(function (row) { return row.offsetHeight; });
  list.forEach(function (row, i) { if (hs[i]) { row.style.height = '0px'; row.style.paddingTop = row.style.paddingBottom = row.style.marginTop = '0px'; row.style.opacity = '0'; } });
  void document.body.offsetHeight;
  list.forEach(function (row, i) { if (hs[i]) { row.classList.add('grow'); row.goes = hs[i]; row.style.height = hs[i] + 'px'; row.style.paddingTop = row.style.paddingBottom = row.style.marginTop = row.style.opacity = ''; } });
  setTimeout(function () { list.forEach(function (row) { row.classList.remove('grow'); row.style.height = ''; }); fitLater(); }, 320);
}

// ---------------------------------------------------------------------------
//  The window's height
// ---------------------------------------------------------------------------

// The window is as tall as what's in it, up to MAX_H; then the list scrolls. Everything that
// changes the height of its two zones goes through glide(): the window grows first (it's
// transparent under the surface, so nothing shows), then the waterline moves to its new place,
// then the window gives back what it doesn't need. Windows resizing it every frame stuttered.
var MAX_H = 800, fold = { on: false, count: 0 }, lastFit = 0, moving = 0, hold = 0;
function pads() { var c = getComputedStyle(document.querySelector('main')); return parseFloat(c.paddingTop) + parseFloat(c.paddingBottom); }
// Heights as they want to be, with no window to fit into.
function natural() {
  var m = document.querySelector('main'), A = $('area'), D = $('deep'), L = $('list'), was = [m.style.height, A.style.height, D.style.height, A.className, D.className];
  // Rows that are opening or folding count at the height they're going to. By arithmetic: any style
  // set on such a row, even to be put back at once, ends its animation with a jump.
  var moves = L.querySelector('.job.grow,.job.bye') && !fold.on;
  if (moves) L.style.height = [].reduce.call(L.children, function (h, e) { return h + (e.classList.contains('bye') ? 0 : 4 + (e.classList.contains('grow') ? e.goes : e.offsetHeight)); }, 0) + 'px';
  m.style.height = MAX_H + 'px'; m.classList.add('measured');
  A.style.height = D.style.height = '';
  A.classList.remove('glide', 'held'); D.classList.remove('glide', 'held');
  var r = [A.offsetHeight, D.offsetHeight, Math.ceil($('win').offsetHeight + pads()), shownBox() ? shownBox().list.offsetHeight : 0];
  if (moves) L.style.height = '';
  m.style.height = was[0]; m.classList.remove('measured'); A.style.height = was[1]; D.style.height = was[2]; A.className = was[3]; D.className = was[4];
  return r;
}
function shownBox() { return !$('pv').hidden ? $('pv') : !$('found').hidden ? $('found') : null; } // the cards, or what was found
// goes: the cards (or what was found) may leave in it (sinker).
function glide(change, goes) {
  var A = $('area'), D = $('deep');
  if (moving === 2) { change(); return; } // inside another one: part of the same move
  var a0 = A.offsetHeight, d0 = D.offsetHeight, n = ++hold, sink = goes && !still() ? sinker() : null, box;
  moving = 2;
  loose();
  try { change(); } finally { moving = 0; }
  var w = natural(), a1 = w[0], d1 = w[1];
  if (a0 === a1 && d0 === d1) { fitLater(); return; }
  moving = 1;
  A.classList.add('held'); D.classList.add('held');
  A.style.height = a0 + 'px'; D.style.height = d0 + 'px';
  // The card's lower edge goes along with the waterline. What's in it is laid out for the end of
  // the move at once and only uncovered: squeezed, its list scrolled away and back.
  box = shownBox();
  if (box) {
    box.style.flex = '1 1 auto'; box.style.maxHeight = 'none';
    if (a1 > a0) { box.list.style.flex = 'none'; box.list.style.height = w[3] + 'px'; }
  }
  if (sink) sink();
  room(w[2]).then(function () {
    if (n !== hold) return;
    if (still()) { moving = 0; loose(); fitLater(); return; } // no motion: from one state to the other, once the window has the room
    void A.offsetHeight;
    A.classList.add('glide'); D.classList.add('glide');
    A.style.height = a1 + 'px'; D.style.height = Math.min(d1, Math.max(0, innerHeight - pads() - (D.offsetTop - A.offsetHeight) - a1)) + 'px';
    setTimeout(function () {
      if (n !== hold) return;
      moving = 0;
      loose();
      fitLater();
    }, 300);
  });
  function loose() {
    [A, D].forEach(function (z) { z.classList.remove('glide', 'held'); z.style.height = ''; });
    [$('pv'), $('found')].forEach(function (b) { b.style.flex = b.style.maxHeight = ''; if (b.list) b.list.style.flex = b.list.style.height = ''; });
  }
}
// The cards (or what was found) that leave: a picture of them stays where they were, and the
// rising water covers it. Gone at once, they left a hole that the water filled only later.
function sinker() {
  var was = shownBox();
  if (!was || !was.offsetHeight) return null;
  var at = was.getBoundingClientRect(), win = $('win').getBoundingClientRect(), pic = was.cloneNode(true), top = [].map.call(was.querySelectorAll('.pvl,.hits'), function (x) { return x.scrollTop; });
  return function () {
    if (shownBox()) return; // something else took its place
    pic.removeAttribute('id');
    pic.style.cssText = 'left:' + (at.left - win.left) + 'px;top:' + (at.top - win.top) + 'px;width:' + at.width + 'px;height:' + at.height + 'px';
    var box = el('div', 'sunk'); // as large as the surface: nothing of it shows past the lower edge
    box.inert = true;
    box.append(pic);
    $('win').append(box);
    [].forEach.call(pic.querySelectorAll('.pvl,.hits'), function (x, i) { x.scrollTop = top[i]; });
    void box.offsetHeight;
    box.classList.add('fading');
    setTimeout(function () { box.remove(); }, 260);
  };
}
// Room for the page at this height, before anything moves in it. A window that didn't get as tall as
// it was asked to (a low screen) isn't waited for again on that screen.
var most = { at: '', h: MAX_H };
function screenNow() { return screen.availHeight + '/' + devicePixelRatio; }
function room(need) {
  need = Math.min(need, most.at === screenNow() ? most.h : MAX_H);
  if (innerHeight >= need - 1) return Promise.resolve();
  lastFit = need;
  return new Promise(function (ok) {
    // Half a second at most, whether ТЯГА has answered or not: everything on the page waits for this.
    var asked = false, t = setTimeout(function () { removeEventListener('resize', f); if (asked) most = { at: screenNow(), h: innerHeight }; ok(); }, 500);
    function f() { if (innerHeight < need - 1) return; removeEventListener('resize', f); clearTimeout(t); setTimeout(ok, 20); }
    addEventListener('resize', f);
    askHeight(need).then(function () { asked = true; }, function () { removeEventListener('resize', f); clearTimeout(t); ok(); });
  });
}
// askHeight: the window's height to fit the page, n CSS pixels. ТЯГА sets it (Windows, Hyprland);
// on another Linux desktop only the browser's app window itself can (ТЯГА can't move another
// program's window there). A browser's app window can have more than the page in it (a title bar, a
// bar the browser shows on top): that comes on top (bars). It stays 80 px shorter than the
// screen's free height: room for the desktop's title bar, which the browser doesn't count, and for
// a panel where the browser doesn't know about it (Wayland). KWin maximises a window as tall as
// the free part of the screen, and a maximised window ignores resizeTo (KDE Plasma at 1280×800).
// What's asked is also the height the window opens at next time (window_linux.go).
var PAGE_W = 625; // the browser window's width off Hyprland: see keepW below
function askHeight(n) {
  var os = document.documentElement.dataset.os, h = os ? Math.min(n, MAX_H) + bars : n;
  if (os === 'linux') {
    h = Math.min(h, screen.availHeight - 80);
    if (h !== outerHeight || innerWidth !== PAGE_W) { if (barsWait) barsCheck(); try { resizeTo(PAGE_W + outerWidth - innerWidth, h); } catch (e) {} }
  }
  return api('/api/window', { text: 'height', n: h });
}
// bars: the browser's own height over the page's (outerHeight - innerHeight), measured when the
// page opens, and again only when the two disagree with it for a whole second of a still window.
// Right after resizeTo, outerHeight already has the new height and innerHeight still the old one
// (Chromium on KWin): that difference, taken for a bar, left the window that much too tall.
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
// PAGE_W: the browser's window off Hyprland is as wide as the page and stays so (Windows' window
// can't be resized at all; this one the desktop lets the user drag). It gets its width back a
// moment after it changes (browserWidth in window_linux.go).
var keepW = 0;
if (document.documentElement.dataset.os === 'linux') addEventListener('resize', function () {
  clearTimeout(keepW);
  keepW = setTimeout(function () { if (innerWidth !== PAGE_W) try { resizeTo(PAGE_W + outerWidth - innerWidth, outerHeight); } catch (e) {} }, 150);
});
function windowFit() {
  if (moving) return; // it's fitted at the end of the move
  var n = Math.min(MAX_H, natural()[2]);
  // While a row opens or folds, or a drop-down hangs below the surface, the window may grow but
  // shrinks only after (each of them fits it again at its end).
  if (n < innerHeight - 1 && ($('list').querySelector('.job.grow,.job.bye') || document.querySelector('.fly:not([hidden])'))) return;
  // Asked already and the window has it (or as much as fits the screen): nothing to do. If Windows
  // didn't apply it (it happens when a few come at once), ask again.
  if (n === lastFit && (Math.abs(innerHeight - n) <= 1 || innerHeight >= MAX_H)) return;
  lastFit = n;
  askHeight(n).catch(function () {});
}
// After an answer from ТЯГА: only if something on the page got taller or shorter since (measuring
// lays the page out twice, and an answer comes every 0.7 s), or the window isn't as tall as asked.
var fitQ = '';
function fitIfNew() {
  var q = [$('list').childElementCount, $('list').scrollHeight, $('area').scrollHeight, $('deep').scrollHeight, $('win').className].join();
  if (q === fitQ && Math.abs(innerHeight - lastFit) <= 1) return;
  fitQ = q;
  fitLater();
}
var fitSoon = 0;
function fitLater() { if (!fitSoon) fitSoon = requestAnimationFrame(function () { fitSoon = 0; windowFit(); }); }
// (Only another width closes an open drop-down: the window gets shorter or taller by itself while
// a list changes, and the menu went from under the pointer.)
var lastW = innerWidth;
addEventListener('resize', function () { if (innerWidth !== lastW) { lastW = innerWidth; closeFly(true); } renderOpts(); });
function setFold(on) {
  glide(function () {
    fold.on = on;
    $('win').classList.toggle('folded', on);
    hint($('lchev'), on ? 'Show the list' : 'Hide the list');
    $('lchev').setAttribute('aria-expanded', !on);
    renderHead(state.jobs || []);
  });
}
$('lchev').dataset.tip = 'Hide the list';
$('lchev').onclick = function () { setFold(!fold.on); };

// ---------------------------------------------------------------------------
//  Asking ТЯГА how things are
// ---------------------------------------------------------------------------

// (The stand's scripts fail on what's logged here.)
function slip(e) { console.error("ТЯГА's page:", e); }
addEventListener('unhandledrejection', function (e) { if (!/^(AbortError|TimeoutError)$/.test((e.reason || {}).name) && !/fetch/i.test((e.reason || {}).message)) slip(e.reason); e.preventDefault(); });
// Numbered: an answer that comes after a later one's is left out (a stopped row ran again for a moment).
var given = false, asked = 0, drawn = 0;
function refresh() {
  var n = ++asked;
  return api('/api/state', null, 8000).then(function (s) {
    if (n < drawn) return;
    drawn = n;
    state = s;
    if (lost && said === 'offline') say(FAILED, 'act'); else say('', 'offline');
    lost = false;
    try { render(); } catch (e) { slip(e); } // the next answer is asked for all the same
    // Links given on the command line (tyaga <link>), or by a second start of ТЯГА.
    if (s.given && !given) { given = true; api('/api/given', {}).then(function (r) { given = false; if ((r.links || []).length) addLinks(r.links.map(cleanLink)); }, function () { given = false; }); }
  }, function () { say(OFFLINE, 'offline'); });
}
// Every 0.7 s while something is going on, every 2 s when nothing is (a click asks at once
// anyway), every 3 s while the window is in the tray.
function pollDelay() {
  var L = state.login || {};
  var busy = setupBusy() || L.open || (state.jobs || []).some(function (j) { return j.status === 'queued' || j.status === 'running'; });
  return state.hidden ? 3000 : busy ? 700 : 2000;
}
// Shown again (from the tray, un-minimised, back to the front): asked at once. Waiting for the
// next round left the list and the fishing line standing still for up to 3 s and then catching up
// in a jump. WebView2 tells the page when ТЯГА's window hides or comes back.
function wake() {
  if (document.hidden || state.hidden === undefined) return;
  refresh();
  if (document.activeElement === document.body) $('links').focus({ preventScroll: true });
}
document.addEventListener('visibilitychange', wake);
if (LINUX) document.addEventListener('visibilitychange', function () { api('/api/seen', { n: document.hidden ? 0 : 1 }).catch(function () {}); });
addEventListener('focus', wake);

// ---------------------------------------------------------------------------
//  The fishing line
// ---------------------------------------------------------------------------

// The progress bar is a fishing line with ТЯГА's fish on it (its eye is the logo's). The line is a
// gentle wave the whole length, grey ahead and orange where the fish has been, and the fish says
// what's going on without words:
// - starting (no number yet): the line runs out from the left and the fish swims in over the left
//   edge; it waits there, level, tail going;
// - downloading: it swims along, its tail beating faster the faster the bytes come;
// - YouTube's pause: it goes grey and floats, level (the seconds count down);
// - nothing comes for 10 s: it stops, looks around, a "?" beside it;
// - converting: it is drawn in, a tug now and then, and a glint runs along the line;
// - done: the line pulls straight and fades while the fish swims on, out over the right edge;
// - failed: grey, belly up; stopped: the line snaps and it swims off.
// A change of state never snaps: colour, tilt and wave height grow out of the last look.
// A playlist: the line is the video it's on (across 92 tracks a line for all of them crept a pixel
// a track). One done, the fish swims off over the right edge and comes in again from the left. How
// far the whole list is, is said in words: "3 of 12" where another row has its percent, which
// next to this fish would speak of something else.
// The fish follows the progress with a soft spring (progress comes in steps every 0.7 s; a spring
// keeps its speed when the target moves again, so it glides instead of lurching), critically
// damped, stiffer only when far behind. It never goes back.
// One canvas per row, drawn only while something moves (a settled one is drawn once); asleep while
// the window is hidden. "Reduce motion": the fish just sits where the progress is.
var anim = { kick: function () {} };
var waveTarget = {}, waveState = {};
(function () {
  var root = document.documentElement, acc, dim, track;
  function colours() {
    var c = getComputedStyle(root);
    acc = c.getPropertyValue('--prog').trim(); dim = c.getPropertyValue('--mut').trim(); track = c.getPropertyValue('--trk').trim();
  }
  colours();
  themeHooks.push(function () { colours(); anim.kick(); });
  var EYE = '#f6ecd8', PUPIL = '#12080e', GLINT = 'rgba(255,255,255,.6)';
  // A swell the fish glides over, tilting up to about 10°: 3 px every 30 px, it hopped from bump
  // to bump (19°); 2 px every 60 px read as almost flat (the owner).
  var AMP = 2.5, LEN = 50, S = 7, MID = 22; // px: wave height (half), wavelength, fish size, the line's place in the canvas
  // Colours mixed by a number (0 = orange, 1 = grey), so a change of colour can fade.
  function rgb(c) {
    var m = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(c);
    return m ? [parseInt(m[1], 16), parseInt(m[2], 16), parseInt(m[3], 16)] : [255, 107, 44];
  }
  function mix(a, b, k) { var x = rgb(a), y = rgb(b); return 'rgb(' + [0, 1, 2].map(function (i) { return Math.round(x[i] + (y[i] - x[i]) * k); }).join(',') + ')'; }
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

  // A fat body, a tail, and the logo's eye with the play button for a pupil. A thin ring is cut
  // out of the line round it first, so the line seems to go into the fish.
  function fish(cx, x, y, col, tail, rot, dir, op) {
    if (op <= 0) return;
    cx.save();
    cx.translate(x, y); cx.rotate(rot); cx.scale(S * dir, S);
    function tailPath() {
      cx.save(); cx.translate(-.74, 0); cx.rotate(tail);
      cx.beginPath(); cx.moveTo(.05, 0); cx.lineTo(-.67, -.7); cx.quadraticCurveTo(-.49, 0, -.67, .7); cx.closePath();
      cx.restore();
    }
    function bodyPath() { cx.beginPath(); cx.ellipse(0, 0, 1, .87, 0, 0, 2 * Math.PI); }
    cx.globalCompositeOperation = 'destination-out';
    cx.lineWidth = .4; cx.lineJoin = 'round';
    tailPath(); cx.stroke(); bodyPath(); cx.stroke(); cx.fill();
    cx.globalCompositeOperation = 'source-over';
    cx.globalAlpha = op;
    cx.fillStyle = col;
    tailPath(); cx.fill(); bodyPath(); cx.fill();
    cx.fillStyle = EYE;
    cx.beginPath(); cx.arc(.3, -.1, .48, 0, 2 * Math.PI); cx.fill();
    cx.fillStyle = PUPIL;
    cx.beginPath(); cx.moveTo(.15, -.37); cx.lineTo(.15, .17); cx.lineTo(.63, -.1); cx.closePath(); cx.fill();
    cx.restore();
  }

  // One line. Returns whether it's still moving (false: drawn for good, no need to redraw).
  function draw(cv, now, dt, w, h) {
    var id = cv.dataset.id || 'first', t = waveTarget[id] || { p: 0, status: 'running' }, st = waveState[id];
    if (!st) {
      st = waveState[id] = { shown: t.p || 0, vel: 0, phase: 0, drops: [], mode: '', at: now, born: now + 250, lastP: t.p, lastPAt: now };
      if (t.status !== 'running') st.born = st.at = now - 1e5; // already over when the page saw it: its last look at once
    }
    var still = REDUCE.matches;
    var mode = t.status === 'done' ? 'done' : t.status === 'error' ? 'err' : t.status === 'cancelled' ? 'cancel'
      : t.wait ? 'wait' : t.conv ? 'conv' : t.ind ? 'start' : 'move';
    if (t.p !== st.lastP) { st.lastP = t.p; st.lastPAt = now; }
    // A new state (it waited in the queue, it started): "nothing came for a while" counts from now.
    if (t.status !== st.stat) { st.stat = t.status; st.lastPAt = now; }
    if (mode === 'move' && now - st.lastPAt > 10000) mode = 'stall';
    // 100 % came in a step: it swims the rest of the way first.
    var finishing = mode === 'done' || (mode === 'conv' && t.p >= 99);
    if (finishing && st.shown < 99.3 && !still) {
      mode = 'move';
      if (t.status === 'done') t.until = Math.max(t.until || 0, now + 650); // the lane stays open until it's there and gone
    }
    if (mode !== st.mode) {
      var over = /^(done|err|cancel)$/.test(mode);
      if (/^(start|move|wait)$/.test(mode) && /^(err|cancel|done)$/.test(st.mode)) { st.born = now + 250; st.shown = t.p || 0; st.vel = 0; } // Retry: it swims in again
      st.from = st.mode && st.last ? st.last : null; // the look it had: the new one grows out of it
      st.mode = mode; st.snap = false;
      if (!over) st.gone = 0;
      st.at = over && st.born < now - 9e4 ? now - 1e5 : now; // over before the page saw it: its last look at once
    }
    var tm = (now - st.at) / 1000;

    // A playlist's next video: the fish swims off with the last one, then the line is cast again.
    var off = -1;
    if (t.list && t.pos < st.trk) { st.trk = 0; st.offAt = 0; } // started again
    if (t.list && t.pos > (st.trk || 0)) {
      if (st.trk && t.status === 'running' && !still) { st.offAt = now; st.offFrom = st.shown; }
      st.trk = t.pos;
    }
    if (st.offAt) {
      off = (now - st.offAt) / 800;
      if (off >= 1) {
        st.offAt = 0; off = -1;
        if (mode === 'done') st.gone = 1; // over meanwhile: no new cast
        else { st.shown = 0; st.vel = 0; st.born = now; st.from = null; }
      }
    }

    // The spring, in small steps (a long frame must not make it overshoot).
    var target = finishing ? 100 : t.p || 0;
    if (mode === 'err' || mode === 'cancel' || off >= 0) { target = st.shown; st.vel = 0; } // over: it stays where it got to
    else if (target < st.shown - 5 && mode !== 'done') { st.shown = target; st.vel = 0; }
    if (still) st.shown = target;
    else if (off >= 0) st.finAt = null;
    else if (finishing) {
      // The rest of the way is swum, not sprung (a short clip goes 0 → 100 at once, and a stiff
      // spring crossed the whole line in 0.4 s): up to 1.3 s, picking up the speed it already had
      // and slowing into the end.
      if (st.finAt == null) {
        st.finAt = now; st.finFrom = st.shown; st.finDur = 400 + 900 * (100 - st.shown) / 100;
        st.finV = Math.max(0, Math.min(2.5, st.vel * st.finDur / 1000 / Math.max(1, 100 - st.shown)));
      }
      var fk = Math.min(1, (now - st.finAt) / st.finDur), fh = st.finV * (fk * fk * fk - 2 * fk * fk + fk) + (3 * fk * fk - 2 * fk * fk * fk), was = st.shown;
      st.shown = Math.max(st.shown, Math.min(100, st.finFrom + (100 - st.finFrom) * fh));
      st.vel = dt > 0 ? (st.shown - was) / dt : 0;
    } else for (var left = dt; left > 1e-4; left -= 1 / 60) {
      var d = Math.min(1 / 60, left), sp = spring(target - st.shown), push = sp[0] * (target - st.shown) - sp[1] * st.vel;
      // Speeding up, no harder than ACCEL (from still to 10 px a frame in one frame looked like a
      // jump). Braking stays free: held back, it would overshoot, and the fish never goes back.
      if (push > 0 && st.vel >= 0) push = Math.min(push, ACCEL);
      st.vel += push * d;
      st.shown = Math.max(st.shown, Math.min(100, st.shown + st.vel * d));
    }
    if (!finishing) st.finAt = null;

    var dpr = window.devicePixelRatio || 1;
    if (cv.width !== Math.round(w * dpr) || cv.height !== Math.round(h * dpr)) { cv.width = Math.round(w * dpr); cv.height = Math.round(h * dpr); }
    var cx = cv.getContext('2d');
    cx.setTransform(dpr, 0, 0, dpr, 0, 0);
    cx.clearRect(0, 0, w, h);

    var x0 = 6 + S * 1.45, end = w - S - 6, x = x0 + Math.max(0, end - x0) * st.shown / 100;
    // g: how grey the fish is, gl: how grey the line behind it (0 orange … 1 grey). level: the
    // fish lies flat (waiting, looking round) instead of following the slope of the wave.
    var ampK = 1, g = 0, gl = 0, F = 1.3, A = .18, fx = x, dy = 0, rot = null, dir = 1, op = 1, level = false;
    var lineOp = 1, trackOp = 1, qm = 0, glint = -1, cut = null, wiggle = false, live = !still;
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
      // Now and then a tug pulls it back a little, head up, and it settles again.
      ampK = 1 - .65 * ease(tm / .5); F = 1.4; A = .14; level = true;
      glint = (tm % 1.6) / 1.6;
      var cyc = tm % 1.4, tug = cyc < .3 ? Math.sin(cyc / .3 * Math.PI) : 0;
      fx = x - 4 * tug; dy = -.6 * tug; rot = -.18 * tug;
    } else if (mode === 'done') {
      ampK = 1 - ease(tm / .4); F = 3; A = .3; level = true;
      lineOp = trackOp = 1 - ease((tm - .1) / .45);
      var ok = Math.min(1, tm / .6);
      fx = x + (w + 2 * S - x) * ok * ok;
      if (st.gone || ok >= 1) { op = 0; st.gone = 1; }
      live = live && tm < 1;
    } else if (mode === 'err') {
      g = gl = 1; A = 0;
      var e = ease(tm / .5);
      rot = Math.PI * e; dy = -2 * e + (tm < 1.6 ? Math.sin(tm * 1.1) * .4 * e : 0);
      live = live && tm < 1.6;
    } else if (mode === 'cancel') {
      if (tm < .12) { fx = x + Math.sin(tm * 60) * 1.2; F = 4; A = .3; }
      else {
        if (!st.snap) { st.snap = true; if (tm < 1) for (var i = 0; i < 4; i++) st.drops.push({ x: x, y: wy(x), vx: (Math.random() - .5) * 29, vy: -18 * (.6 + Math.random() * .6), life: 0 }); }
        var c2 = (tm - .12) * 1.7;
        gl = 1; trackOp = Math.max(.35, 1 - c2 * 1.5);
        cut = { back: ease(c2 / .35) * 30, sag: ease(c2 / .6) * 5 };
        fx = x + c2 * 26 + c2 * c2 * 14; dy = c2 * 6 + c2 * c2 * 14; rot = .5; op = Math.max(0, 1 - c2 / .9); F = 3.5; A = .25;
      }
      live = live && tm < 1.6;
    }
    if (still) { dy = 0; rot = mode === 'err' ? Math.PI : 0; dir = 1; A = 0; op = mode === 'cancel' ? 0 : 1; lineOp = trackOp = 1; st.drops = []; if (mode === 'conv') ampK = .35; }
    if (off >= 0) { // out over the right edge, faster and faster, the line filling behind it
      var out = 100 * (w + 2 * S - x0) / Math.max(1, end - x0), at = st.offFrom + (out - st.offFrom) * off * off;
      st.shown = Math.max(st.shown, Math.min(100, at));
      x = x0 + Math.max(0, end - x0) * st.shown / 100;
      fx = x0 + Math.max(0, end - x0) * at / 100;
      level = live = true; F = 3; A = .3; dy = rot = g = gl = 0; lineOp = trackOp = 1; glint = -1; ampK = 1; cut = null;
    }
    if (rot === null) rot = level ? 0 : Math.atan(slope(fx)) * .6 * dir * Math.min(1, Math.abs(st.vel) / 2.5);
    // A new state grows out of the last look over a third of a second.
    if (st.from && tm < .35 && !still) {
      var bl = easeIO(tm / .35), f0 = st.from, lerp = function (a, b) { return a + (b - a) * bl; };
      ampK = lerp(f0.ampK, ampK); rot = lerp(f0.rot, near(f0.rot, rot)); dy = lerp(f0.dy, dy);
      g = lerp(f0.g, g); gl = lerp(f0.gl, gl); A = lerp(f0.A, A);
    }
    st.last = { ampK: ampK, rot: rot, dy: dy, g: g, gl: gl, A: A };
    var col = g ? mix(acc, dim, g) : acc, lineCol = gl ? mix(acc, dim, gl) : acc;
    // Coming in: the line runs out from the left and the fish swims in over the left edge, the way
    // it leaves over the right one.
    var reveal = still ? 1 : ease(born / .5), swim = still ? 1 : ease(born / .6);
    if (swim < 1) fx = -2 * S + (fx + 2 * S) * swim;
    if (reveal < 1 || swim < 1) live = true;
    var fy = wy(fx) + dy;
    st.phase += F * 2 * Math.PI * dt;
    var tail = still ? 0 : Math.sin(st.phase) * A;
    if (wiggle && !still) rot -= tail * .25;

    // The line: grey ahead, orange (or grey, when it's over) behind; snapped when stopped.
    var endDone = cut ? x - cut.back : x, done = [], ahead = [], x1 = 7;
    for (var xx = x1; xx <= x1 + (w - 7 - x1) * reveal; xx += 1.5) {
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
    stroke(ahead, track, 1.8, trackOp);
    // A video at a time: the first bit of line under its tail is where it came from, not progress.
    if (st.shown > .4 || mode !== 'start') stroke(done, lineCol, 2.2, lineOp);
    else stroke(done, track, 1.8, trackOp);
    if (glint >= 0) {
      var gx = x1 + glint * (x - x1), gp = []; // only along what's done
      for (xx = Math.max(x1, gx - 14); xx <= gx; xx += 1.5) gp.push(xx, wy(xx));
      stroke(gp, GLINT, 2.4, 1);
    }
    // Drops where the line snapped.
    st.drops = st.drops.filter(function (p) {
      p.life += dt;
      if (p.life > .6) return false;
      p.x += p.vx * dt; p.y += p.vy * dt; p.vy += 70 * dt;
      cx.globalAlpha = 1 - p.life / .6; cx.fillStyle = acc;
      cx.beginPath(); cx.arc(p.x, p.y, 1.1, 0, 2 * Math.PI); cx.fill(); cx.globalAlpha = 1;
      return true;
    });
    fish(cx, fx, fy, col, tail, rot, dir, op);
    if (qm > 0) {
      cx.save(); cx.globalAlpha = qm; cx.translate(fx + S + 7, fy - 2 + (still ? 0 : Math.sin(now / 1000 * 2.2) * .8)); cx.scale(.6 + .4 * qm, .6 + .4 * qm);
      cx.textAlign = 'center'; cx.fillStyle = acc; cx.font = '700 12px Onest,system-ui,sans-serif'; cx.fillText('?', 0, 0); cx.restore();
    }
    // The numbers beside it go with the fish, not with ТЯГА's last answer: the answer came at once
    // and the fish swam there a second later (48 % with the fish still at the start).
    var row = rows[id];
    if (row && t.status === 'running') {
      if (t.wait) setText(row.left, waitText(t));
      if (t.pct && !t.list) setText(row.pct, fishPct(t, st) + '%');
      var lp = document.querySelector('#lsum .lpct');
      if (lp && lp.dataset.id === id) setText(lp, fishPct(t, st) + '%');
    }
    return live;
  }

  var raf = 0, last = performance.now();
  function frame(now) {
    raf = 0;
    var dt = Math.min(.5, (now - last) / 1000), live = false;
    last = now;
    // Every line's size first, then the drawing: a drawing writes the row's numbers, and reading
    // the next canvas's size after that made the browser lay the page out again, once a row.
    Object.keys(rows).filter(function (id) { return rows[id].row.classList.contains('running'); }).map(function (id) { return rows[id].wave; }).concat($('first').hidden ? [] : $('firstLn'))
      .map(function (cv) { return [cv, cv.clientWidth, cv.clientHeight]; })
      .forEach(function (c) { if (c[1] && c[2] && draw(c[0], now, dt, c[1], c[2])) live = true; });
    // Nothing moves any more, or the window is hidden: sleep (render() wakes it).
    if (live && !state.hidden) raf = requestAnimationFrame(frame);
  }
  anim.kick = function () { if (!raf && !state.hidden) { last = performance.now(); raf = requestAnimationFrame(frame); } };
  // The first start's line gets longer when the first card comes: drawn again at once, not stretched.
  if (window.ResizeObserver) new ResizeObserver(function () { anim.kick(); }).observe($('firstLn'));
})();
// How far it is, as a number: as far as the fish has got. A playlist's (said only where there is no
// fish beside it: the folded list's header) counts the videos before this one too; while one swims
// off, none of the next one yet, so the number never goes back.
function fishPct(t, st) {
  var p = (st ? st.shown : t.p) || 0;
  if (t.list) p = (Math.max(1, (st && st.trk) || t.pos) - 1 + (st && st.offAt ? 0 : p / 100)) / t.of * 100;
  return Math.floor(Math.max(0, Math.min(100, p)));
}
// YouTube's pause, in seconds, counted down from when it began.
function secs(n) { return tr(n + ' s', n + ' с'); }
function waitText(t) { return secs(Math.max(1, Math.ceil(t.wait - (performance.now() - (t.waitAt || performance.now())) / 1000))); }
// How long is left, in words that need no legend: "9 s left", "2 min left", "1 h 5 min left". A
// playlist: for all of it.
function leftText(j) {
  var s = isList(j) ? j.left || 0 : 0;
  if (!s && j.eta && !(isList(j) && j.of > 1)) s = j.eta.split(':').reduce(function (a, x) { return a * 60 + (+x || 0); }, 0);
  if (!s) return '';
  var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60;
  var t = s < 60 ? secs(s) : h ? tr(h + ' h ', h + ' ч ') + m + tr(' min', ' мин') : s < 600 ? m + ':' + pad(s % 60) : m + tr(' min', ' мин');
  return tr(t + ' left', 'ещё ' + t);
}

applyLang();
api('/api/lang', { text: LANG }).catch(function () {}); // picked in a version that didn't tell it
renderAll();
(function poll() { var next = function () { setTimeout(poll, pollDelay()); }; refresh().then(next, next); })();
if (!/^(INPUT|BUTTON)$/.test(document.activeElement.tagName)) $('links').focus({ preventScroll: true });
