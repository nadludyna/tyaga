package main

import (
	"runtime"
	"slices"
	"testing"
)

// The end of a go is said once, when all of it is over: by name for one download, by how many for
// several, in the page's language. What was stopped isn't counted, and a go that was only stopped
// says nothing.
func TestGoEnd(t *testing.T) {
	speak(t, "en")
	freshGo(t)
	savedSeen := goSeen
	goSeen = 0
	defer func() { goSeen = savedSeen }()

	begin := func(js ...*Job) { // a go with these downloads, new ones or put back into the queue
		mu.Lock()
		defer mu.Unlock()
		for _, j := range js {
			joinGo(j)
			j.Status = "queued"
			if !slices.Contains(jobs, j) {
				jobs = append(jobs, j)
			}
		}
	}
	end := func(j *Job, status, problem string) {
		mu.Lock()
		j.Status, j.Error = status, problem
		mu.Unlock()
	}
	says := func(what, title, text, file string) {
		t.Helper()
		if a, b, c := goEnd(); a != title || b != text || c != file {
			t.Errorf("%s:\n got %q, %q, %q\nwant %q, %q, %q", what, a, b, c, title, text, file)
		}
	}
	quiet := func(what string) { t.Helper(); says(what, "", "", "") }
	theseJobs(t)
	quiet("nothing was ever downloaded")

	song := &Job{Title: "Song & dance", paths: []string{"/music/Song & dance.m4a"}}
	begin(song)
	quiet("waiting")
	end(song, "running", "")
	quiet("downloading")
	end(song, "queued", "") // refused: it goes again in a moment
	quiet("waiting for another try")
	end(song, "done", "")
	says("done", "Downloaded", "Song & dance", "/music/Song & dance.m4a")
	quiet("asked again")

	list := &Job{Title: "[12/12] Last", List: true, ListTitle: "My list", paths: []string{"/m/1.m4a", "/m/2.m4a"}}
	begin(list)
	end(list, "done", "")
	says("a playlist: by its own name, and its last file is shown", "Downloaded", "My list", "/m/2.m4a")

	private := &Job{Title: "A Very Long Title That Would Leave No Room For The Reason It Failed"}
	begin(private)
	end(private, "error", saidPrivate)
	says("failed", "Couldn't download", "A Very Long Title That Would Leave No R…: "+saidPrivate, "")
	useLang("ru")
	begin(private)
	end(private, "error", saidPrivate)
	says("failed again after Retry", "Не скачалось", "A Very Long Title That Would Leave No R…: Это закрытое видео.", "")
	begin(private)
	end(private, "error", saidUnknown)
	says("why isn't known: there's no error to copy here", "Не скачалось", "A Very Long Title That Would Leave No R…", "")

	a, b, c, d := &Job{Title: "A"}, &Job{Title: "B"}, &Job{Title: "C"}, &Job{Title: "D"}
	begin(a, b, c, d)
	end(a, "done", "")
	end(b, "error", saidGone)
	end(c, "done", "")
	quiet("the last of four is still waiting")
	end(d, "done", "")
	says("three of four", "Скачано: 3, не скачалось: 1", "A, B, C…", "")
	begin(a, b)
	end(a, "done", "")
	end(b, "done", "")
	says("both", "Скачано: 2", "A, B", "")
	begin(a, b)
	end(a, "error", saidGone)
	end(b, "error", saidGone)
	says("neither", "Не скачалось: 2", "A, B", "")

	begin(a, b)
	stopQueue()
	quiet("everything was stopped")
	begin(a, b, c)
	end(a, "done", "")
	end(b, "cancelled", "")
	end(c, "cancelled", "")
	says("one done, the others stopped", "Скачано", "A", "")
}

// Where ТЯГА is when its window is first closed; that the downloads go on, only when there are some.
func TestClosedNotice(t *testing.T) {
	en, ru := "ТЯГА is here, by the clock", "ТЯГА спряталась сюда, к часам"
	if runtime.GOOS == "linux" {
		en, ru = "ТЯГА is here, in the tray", "ТЯГА спряталась в трее"
	}
	theseJobs(t, &Job{ID: 1, Status: "done"})
	speak(t, "en")
	if title, text := closedNotice(); title != en || text != "Click the icon to open it." {
		t.Errorf("nothing is downloading: %q, %q", title, text)
	}
	useLang("ru")
	mu.Lock()
	jobs[0].Status = "queued"
	mu.Unlock()
	if title, text := closedNotice(); title != ru || text != "Нажми на значок, чтобы открыть. Загрузки идут." {
		t.Errorf("one is waiting: %q, %q", title, text)
	}
}
