package main

// ТЯГА's words outside the page: the tray's menu and its tooltip, notifications, the folder
// dialog, the sign-in window, an error at start. As on the page, the code says them in English and
// a table has them in Russian (trayText here, T() in ui/page.js). One table for both systems:
// Windows used to have an English tray and English notifications around a Russian window.

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
)

// russian: the page is in Russian. English until it says so (the owner). Not guarded by mu, so
// that the words can be looked up with mu held.
var russian atomic.Bool

// useLang: the page is in this language ("ru", else English). The Audio and Video folders of the
// next download will be named in it too, and the page and the tray open those (lastLang).
func useLang(lang string) {
	if lang != "ru" {
		lang = "en"
	}
	russian.Store(lang == "ru")
	mu.Lock()
	lastLang = lang
	mu.Unlock()
}

// setLang: the page says which language it's in (/api/lang), as it opens and when it's switched.
// Kept for the next start, when the tray and an error may speak before the page does.
func setLang(lang string) {
	if lang != "ru" && lang != "en" {
		return
	}
	useLang(lang)
	if loadSettings().Lang != lang {
		changeSettings(func(s *settings) { s.Lang = lang })
	}
}

// trayText is one of these texts in the page's language.
func trayText(en string) string {
	if ru := inRussian[en]; ru != "" && russian.Load() {
		return ru
	}
	return en
}

var inRussian = map[string]string{
	// The tray's menu. (On Windows it's a page with its own table, ui/menu.html: the same words.)
	"Open ТЯГА":        "Открыть ТЯГУ",
	"Open the folder":  "Открыть папку",
	"Another folder…":  "Другая папка…",
	"Stop":             "Остановить",
	"Stop all":         "Остановить все",
	"Resume":           "Докачать",
	"Resume all":       "Докачать все",
	"Update to %s now": "Обновить до %s сейчас",
	"Quit ТЯГА":        "Выйти из ТЯГИ",

	// What's going on: the menu's first line and the tooltip.
	"Nothing is downloading":    "Ничего не качается",
	"Getting the tackle ready":  "Готовлю снасти",
	"Unpacking":                 "Распаковываю",
	"Couldn't get the programs": "Программы не скачались",
	"Downloading %d of %d":      "Скачиваю %d из %d",
	"In the queue":              "В очереди",
	"Waiting for YouTube":       "YouTube просит подождать",
	"Getting ready":             "Готовлюсь",

	// Notifications.
	"ТЯГА is here, by the clock": "ТЯГА спряталась сюда, к часам",
	"ТЯГА is here, in the tray":  "ТЯГА спряталась в трее",
	"Click the icon to open it.": "Нажми на значок, чтобы открыть.",
	"Downloads go on.":           "Загрузки идут.",
	"Downloaded":                 "Скачано",
	"Couldn't download":          "Не скачалось",
	"Downloaded: %d":             "Скачано: %d",
	"Couldn't download: %d":      "Не скачалось: %d",
	"Downloaded: %d, failed: %d": "Скачано: %d, не скачалось: %d",
	"Show the file":              "Показать файл",
	"Couldn't open the folder":   "Не получилось открыть папку",
	"ТЯГА %s is out":             "Вышла ТЯГА %s",
	"Update with the button in the window, or it goes in at the next start.": "Обнови кнопкой в окне, или она обновится при следующем запуске.",
	"ТЯГА wasn't updated": "ТЯГА не обновилась",
	saidNoUpdate:          "Новой версии для обновления нет.",
	saidLoadsFirst:        "Дождись конца загрузок, потом обновляй.",
	saidToolsFirst:        "ТЯГА ещё докачивает нужные программы. Обновишь, когда закончит.",
	saidNotPlaced:         "Не получилось поставить новую версию. Она встанет при следующем запуске.",
	saidNotStarted:        "Новая версия не запустилась. Она встанет при следующем запуске.",

	// Why a download failed (troubles in jobs.go), after its name in the notification.
	saidPrivate:  "Это закрытое видео.",
	saidMembers:  "Это видео только для спонсоров канала.",
	saidCountry:  "Это видео недоступно в твоей стране.",
	saidUpcoming: "Ещё не началось: попробуй после премьеры.",
	saidLive:     "Сейчас идёт эфир: скачать можно, когда закончится.",
	saidTooMany:  "YouTube ограничивает запросы: попробуй позже.",
	saidSignIn:   "YouTube просит войти в аккаунт.",
	saidRobot:    "YouTube просит войти: хочет убедиться, что ты не робот.",
	saidAdults:   "YouTube просит войти: это видео только для взрослых.",
	saidBrowser:  "YouTube просит войти. ТЯГА берёт вход из браузера: поставь Firefox, войди в нём в YouTube и попробуй ещё раз.",
	saidPremium:  "Это только для YouTube Music Premium.",
	saidPaid:     "Это видео на YouTube продают или дают напрокат.",
	saidLocked:   "Это видео защищено: скачать его нельзя.",
	saidNoList:   "Этот плейлист закрыт или удалён.",
	saidNoChan:   "Этот канал удалили или он недоступен.",
	saidNoTab:    "На этой странице канала ничего нет: попробуй ссылку на его видео, Shorts или плейлисты.",
	saidNoFolder: "Папки для загрузок нет на месте: подключи диск или выбери другую.",
	saidChanged:  "YouTube что-то поменял, и ТЯГА пока не может это скачать. Попробуй позже.",
	saidGone:     "Это видео удалили или оно недоступно.",
	saidRefused:  "YouTube отказал: обычно помогает «Повторить».",
	saidGaveUp:   "YouTube несколько раз отказал. Попробуй позже.",
	saidOffline:  "Нет связи с YouTube. Проверь интернет.",
	saidNoSite:   "Сайт не отвечает. Проверь интернет.",
	saidFull:     "На диске кончилось место. Освободи немного.",
	saidNoWrite:  "В эту папку нельзя сохранять: выбери другую.",
	saidNoPage:   "С этой страницы ТЯГА качать не умеет.",
	saidNothing:  "Здесь нечего скачивать.",
	"The picked videos are no longer in the playlist.": "Выбранных видео в плейлисте больше нет.",

	// The titles of the folder dialog and of the sign-in window.
	"Where should ТЯГА save downloads?": "Куда ТЯГЕ сохранять загрузки?",
	"ТЯГА · sign in to YouTube":         "ТЯГА · вход в YouTube",

	// Errors at start.
	"ТЯГА couldn't start": "ТЯГА не запустилась",
	"ТЯГА couldn't open its window. Restart the computer and try again.":                                                                                    "ТЯГА не смогла открыть своё окно. Перезагрузи компьютер и попробуй ещё раз.",
	"ТЯГА can't write in its own folder:\n%s\n\nMove %s into a folder of your own (Desktop, Documents, a folder on another drive) and start it from there.": "ТЯГА не может сохранять файлы в своей папке:\n%s\n\nПеренеси %s в свою папку (Рабочий стол, Документы, папка на другом диске) и запусти оттуда.",
}

// trayLine is what's going on in one line, the menu's first; "" when nothing is.
func trayLine(t trayInfo) string {
	switch {
	case t.Setup.Busy && !t.Ready:
		switch pct := t.Setup.Pct; {
		case pct >= 100 && t.Setup.Unpack > 0:
			return fmt.Sprintf("%s · %d%%", trayText("Unpacking"), t.Setup.Unpack)
		case pct >= 100:
			return trayText("Unpacking")
		case pct >= 0:
			return fmt.Sprintf("%s · %d%%", trayText("Getting the tackle ready"), pct)
		}
		return trayText("Getting the tackle ready")
	case t.Problem != "":
		return trayText("Couldn't get the programs")
	case t.Busy == 0:
		return ""
	case t.Of > 1:
		return fmt.Sprintf(trayText("Downloading %d of %d"), t.N, t.Of) + fmt.Sprintf(" · %d%%", int(t.All))
	case t.Running == 0:
		return trayText("In the queue") + " · " + shortName(t.Title)
	case t.Progress > 0:
		return fmt.Sprintf("%d%% · %s", int(t.Progress), shortName(t.Title))
	case t.Wait > 0:
		return trayText("Waiting for YouTube") + " · " + shortName(t.Title)
	}
	return trayText("Getting ready") + " · " + shortName(t.Title)
}

// trayTip is the icon's tooltip: what's going on; when nothing is, which version of ТЯГА this is.
func trayTip(t trayInfo) string {
	line := trayLine(t)
	if line == "" {
		return named()
	}
	if t.Ready && t.Busy > 0 && t.Of > 1 {
		line = fmt.Sprintf("%s, %d%%", downloadsText(t.Of), int(t.All))
	}
	return "ТЯГА · " + line
}

// trayStop is what the menu's Stop says now. When everything is stopped it's the way back (resume);
// "": there's nothing to stop or to go on with, and no such item.
func trayStop(t trayInfo) (words string, resume bool) {
	switch {
	case t.Busy > 1:
		return trayText("Stop all"), false
	case t.Busy == 1:
		return trayText("Stop"), false
	case t.Stopped > 1:
		return trayText("Resume all"), true
	case t.Stopped == 1:
		return trayText("Resume"), true
	}
	return "", false
}

// downloadsText: "3 downloads", in Russian "3 загрузки", "5 загрузок".
func downloadsText(n int) string {
	word := "downloads"
	if russian.Load() {
		word = "загрузок"
		if tens := n / 10 % 10; tens != 1 {
			switch n % 10 {
			case 1:
				word = "загрузка"
			case 2, 3, 4:
				word = "загрузки"
			}
		}
	}
	return strconv.Itoa(n) + " " + word
}

// shortName cuts a name so that it fits into a menu, a tooltip or a list of names: YouTube's are
// up to 100 characters long, and the desktop makes a menu as wide as its longest line.
func shortName(s string) string {
	const most = 40
	if r := []rune(s); len(r) > most {
		return strings.TrimSpace(string(r[:most-1])) + "…"
	}
	return s
}
