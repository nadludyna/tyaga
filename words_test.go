package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// speak: ТЯГА's words are in this language for one test.
func speak(t *testing.T, lang string) {
	was := russian.Load()
	mu.Lock()
	folders := lastLang
	mu.Unlock()
	t.Cleanup(func() {
		russian.Store(was)
		mu.Lock()
		lastLang = folders
		mu.Unlock()
	})
	useLang(lang)
}

// ownData gives the test a tyaga-data of its own.
func ownData(t *testing.T) {
	saved := dataDir
	dataDir = t.TempDir()
	t.Cleanup(func() { dataDir = saved })
}

// The page's language is that of everything outside it, at once and at the next start, and the
// folders of the next download are named in it. Anything that isn't one of the two changes nothing.
func TestLang(t *testing.T) {
	speak(t, "en")
	ownData(t)
	mu.Lock()
	savedOut, savedPicked := outDir, outPicked
	outDir, outPicked = filepath.Join(t.TempDir(), "ТЯГА"), true
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); outDir, outPicked = savedOut, savedPicked; mu.Unlock() })
	changeSettings(func(s *settings) { s.Out = "/music" })

	check := func(what, saved, stop, music string) {
		t.Helper()
		if s := loadSettings(); s.Lang != saved || s.Out != "/music" {
			t.Errorf("%s: saved %+v, want the language %q", what, s, saved)
		}
		if got := trayText("Stop all"); got != stop {
			t.Errorf("%s: the tray says %q, want %q", what, got, stop)
		}
		mu.Lock()
		lang := lastLang
		mu.Unlock()
		if got := folderName(dirNow(true, lang)); got != "ТЯГА › "+music {
			t.Errorf("%s: music goes to %v, want %s", what, got, music)
		}
	}
	check("nothing said yet", "", "Stop all", "Audio")
	askPage(t, "/api/lang", `{"text":"ru"}`)
	check("switched to Russian", "ru", "Остановить все", "Аудио")
	askPage(t, "/api/lang", `{"text":"fr"}`)
	askPage(t, "/api/lang", `{}`)
	check("not a language", "ru", "Остановить все", "Аудио")
	askPage(t, "/api/lang", `{"text":"en"}`)
	check("switched back", "en", "Stop all", "Audio")
}

// Everything the code says outside the page is in the table, with the same %s and %d in the same
// order in both languages: the texts given to trayText, and why a download failed (said… in
// jobs.go), but not the sentences that send people to the row's "Copy the error" (a notification
// has none), nor what's only a note on a finished download. And the table has nothing else.
func TestWords(t *testing.T) {
	used := map[string]bool{"The picked videos are no longer in the playlist.": true}
	words := regexp.MustCompile(`\b(?:trayText\(|said[A-Z]\w* *= *)("(?:[^"\\]|\\.)*")`)
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, m := range words.FindAllStringSubmatch(string(b), -1) {
			en, err := strconv.Unquote(m[1])
			if err == nil && en != saidWhole && en != saidFileGone && !strings.Contains(en, "Copy the error") {
				used[en] = true
			}
		}
	}
	verb := regexp.MustCompile(`%[a-z%]`)
	for en := range used {
		ru := inRussian[en]
		if ru == "" {
			t.Errorf("no Russian for %q (words.go)", en)
		} else if a, b := verb.FindAllString(en, -1), verb.FindAllString(ru, -1); !slices.Equal(a, b) {
			t.Errorf("%q has %q, its Russian has %q", en, a, b)
		}
	}
	for en := range inRussian {
		if !used[en] {
			t.Errorf("nothing says %q", en)
		}
	}
}

// What the tray says is going on: the menu's first line and the tooltip.
func TestTrayWords(t *testing.T) {
	speak(t, "en")
	long := "The Longest Title On YouTube Is A Hundred Characters Long And A Menu Gets As Wide As It"
	one := func(status trayInfo) trayInfo {
		status.Ready, status.Busy, status.Of, status.N = true, 1, 1, 1
		if status.Title == "" {
			status.Title = "Song"
		}
		return status
	}
	for _, c := range []struct {
		what                     string
		t                        trayInfo
		line, tip, ruLine, ruTip string
	}{
		{"nothing", trayInfo{Ready: true}, "", named(), "", named()},
		{"the first start", trayInfo{Setup: toolSetup{Busy: true, Pct: 45, First: true}},
			"Getting the tackle ready · 45%", "ТЯГА · Getting the tackle ready · 45%", "Готовлю снасти · 45%", "ТЯГА · Готовлю снасти · 45%"},
		{"the first start, sizes not known yet, with links waiting", trayInfo{Busy: 2, Of: 2, N: 1, Title: "Song", Setup: toolSetup{Busy: true, Pct: -1}},
			"Getting the tackle ready", "ТЯГА · Getting the tackle ready", "Готовлю снасти", "ТЯГА · Готовлю снасти"},
		{"unpacking", trayInfo{Setup: toolSetup{Busy: true, Pct: 100}}, "Unpacking", "ТЯГА · Unpacking", "Распаковываю", "ТЯГА · Распаковываю"},
		{"no tools", trayInfo{Busy: 1, Of: 1, Problem: "no network"}, "Couldn't get the programs", "ТЯГА · Couldn't get the programs", "Программы не скачались", "ТЯГА · Программы не скачались"},
		{"a tool's update while downloading", one(trayInfo{Running: 1, Progress: 32.9, Setup: toolSetup{Busy: true, Pct: 10}}), "32% · Song", "ТЯГА · 32% · Song", "32% · Song", "ТЯГА · 32% · Song"},
		{"waiting in the queue", one(trayInfo{}), "In the queue · Song", "ТЯГА · In the queue · Song", "В очереди · Song", "ТЯГА · В очереди · Song"},
		{"starting", one(trayInfo{Running: 1}), "Getting ready · Song", "ТЯГА · Getting ready · Song", "Готовлюсь · Song", "ТЯГА · Готовлюсь · Song"},
		{"YouTube's pause", one(trayInfo{Running: 1, Wait: 5}), "Waiting for YouTube · Song", "ТЯГА · Waiting for YouTube · Song", "YouTube просит подождать · Song", "ТЯГА · YouTube просит подождать · Song"},
		{"a pause in the middle of a playlist", one(trayInfo{Running: 1, Wait: 5, Progress: 50}), "50% · Song", "ТЯГА · 50% · Song", "50% · Song", "ТЯГА · 50% · Song"},
		{"a long title", one(trayInfo{Running: 1, Progress: 7, Title: long}), "7% · The Longest Title On YouTube Is A Hundr…", "ТЯГА · 7% · The Longest Title On YouTube Is A Hundr…",
			"7% · The Longest Title On YouTube Is A Hundr…", "ТЯГА · 7% · The Longest Title On YouTube Is A Hundr…"},
		{"several", trayInfo{Ready: true, Busy: 2, Running: 1, N: 2, Of: 3, All: 40.6, Title: "Song", Progress: 20},
			"Downloading 2 of 3 · 40%", "ТЯГА · 3 downloads, 40%", "Скачиваю 2 из 3 · 40%", "ТЯГА · 3 загрузки, 40%"},
	} {
		useLang("en")
		if line, tip := trayLine(c.t), trayTip(c.t); line != c.line || tip != c.tip {
			t.Errorf("%s:\n got %q, %q\nwant %q, %q", c.what, line, tip, c.line, c.tip)
		}
		useLang("ru")
		if line, tip := trayLine(c.t), trayTip(c.t); line != c.ruLine || tip != c.ruTip {
			t.Errorf("%s:\n got %q, %q\nwant %q, %q", c.what, line, tip, c.ruLine, c.ruTip)
		}
	}
	for n, want := range map[int]string{2: "2 загрузки", 5: "5 загрузок", 11: "11 загрузок", 12: "12 загрузок", 21: "21 загрузка", 24: "24 загрузки", 111: "111 загрузок"} {
		if got := downloadsText(n); got != want {
			t.Errorf("%d: %s, want %s", n, got, want)
		}
	}
}

// Stop in the tray's menu, by what there is to stop or to go on with.
func TestTrayStop(t *testing.T) {
	speak(t, "ru")
	for _, c := range []struct {
		t      trayInfo
		words  string
		resume bool
	}{
		{trayInfo{}, "", false},
		{trayInfo{Busy: 1}, "Остановить", false},
		{trayInfo{Busy: 1, Stopped: 3}, "Остановить", false},
		{trayInfo{Busy: 2}, "Остановить все", false},
		{trayInfo{Stopped: 1}, "Докачать", true},
		{trayInfo{Stopped: 2}, "Докачать все", true},
	} {
		if words, resume := trayStop(c.t); words != c.words || resume != c.resume {
			t.Errorf("%d busy, %d stopped: %q %v, want %q %v", c.t.Busy, c.t.Stopped, words, resume, c.words, c.resume)
		}
	}
}
