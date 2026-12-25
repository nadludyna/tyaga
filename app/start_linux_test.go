//go:build linux

package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// started is ТЯГА as a program of its own, not started yet: the test's own program runs the test
// by this name once more, with TYAGA_TEST_START set, and there does as ТЯГА does.
func started(test string, env ...string) *exec.Cmd {
	c := exec.Command(os.Args[0], "-test.run=^"+test+"$")
	c.Env = append(append(os.Environ(), "TYAGA_TEST_START=1", "FAKE_YTDLP=1"), env...) // (it downloads no tools: ownTools)
	return c
}

// The page's language holds from the start of the next run: what ТЯГА says before the page is
// there is in it, and so are the names of the folders. English when it was never said.
func TestLangAtStart(t *testing.T) {
	if os.Getenv("TYAGA_TEST_START") != "" {
		os.Args = []string{"tyaga", "-no-browser"}
		Run(version)
		return
	}
	for lang, music := range map[string]string{"": "Audio", "ru": "Аудио"} {
		c := started("TestLangAtStart")
		c.Dir = t.TempDir()
		// (No Music folder on this desktop: the names are ТЯГА's own then.)
		c.Env = append(c.Env, "HOME="+c.Dir, "XDG_CONFIG_HOME="+c.Dir)
		os.WriteFile(filepath.Join(c.Dir, "user-dirs.dirs"), []byte(`XDG_MUSIC_DIR="$HOME/"`), 0o644)
		saved, _ := json.Marshal(settings{Lang: lang})
		os.MkdirAll(filepath.Join(c.Dir, dataName()), 0o755)
		os.WriteFile(filepath.Join(c.Dir, dataName(), "settings.json"), saved, 0o644)
		out, _ := c.StdoutPipe()
		c.Stderr = c.Stdout
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		page, lines := "", bufio.NewScanner(out)
		for page == "" && lines.Scan() {
			_, page, _ = strings.Cut(lines.Text(), "The page: ")
		}
		u, err := url.Parse(page)
		if err != nil || page == "" {
			t.Fatalf("it didn't start: %v", err)
		}
		req, _ := http.NewRequest("GET", "http://"+u.Host+"/api/state", nil)
		req.Header.Set("X-Token", u.Query().Get("t"))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var state struct{ MusicName string }
		json.NewDecoder(resp.Body).Decode(&state)
		resp.Body.Close()
		if state.MusicName != "ТЯГА › "+music {
			t.Errorf("saved language %q: music goes to %q, want %s", lang, state.MusicName, music)
		}
		c.Process.Kill()
		c.Wait()
	}
}

// A release from before 2026-12 that was started by an update starts the next one with two -after: its
// own, then the one from that update. The first is the one to wait for.
func TestStartsAfterTheFirst(t *testing.T) {
	if after := os.Getenv("TYAGA_TEST_START"); after != "" {
		os.Args = []string{"tyaga", "-after", after, "-after", "4194305", "-no-browser"}
		Run(version)
		return
	}
	before := exec.Command("sleep", "1")
	if err := before.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan time.Time, 1)
	go func() { before.Wait(); gone <- time.Now() }()
	c := started("TestStartsAfterTheFirst", fmt.Sprintf("TYAGA_TEST_START=%d", before.Process.Pid))
	c.Dir = t.TempDir()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer c.Wait()
	defer c.Process.Kill()
	lines := bufio.NewScanner(out)
	for lines.Scan() && !strings.Contains(lines.Text(), "The page: ") {
	}
	select {
	case <-gone:
	default:
		t.Errorf("it started while the one before was running: %q", lines.Text())
	}
}

// Started twice at the same moment (a key pressed twice): the second one waits for the first one's page
// and hands its links over, instead of running next to it on the same folder.
func TestStartedTwice(t *testing.T) {
	if os.Getenv("TYAGA_TEST_START") != "" {
		os.Args = []string{"tyaga", "-no-browser", "https://youtu.be/abc123def45"}
		Run(version)
		return
	}
	c := started("TestStartedTwice")
	c.Dir = t.TempDir()
	saved := dataDir
	dataDir = filepath.Join(c.Dir, dataName())
	defer func() { folderLock.Close(); folderLock, dataDir = nil, saved }()
	os.MkdirAll(dataDir, 0o755)
	if folderTaken() { // from here on this test is the first one, which has no page yet
		t.Fatal("somebody has the new folder")
	}
	asked := make(chan string, 1)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		asked <- r.URL.Path + " " + string(b)
	}))
	defer first.Close()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	over := make(chan error, 1)
	go func() { over <- c.Wait() }()
	defer c.Process.Kill()
	time.Sleep(500 * time.Millisecond)
	if b, err := os.ReadFile(instanceFile()); err == nil {
		t.Fatalf("it runs next to the first one: %s", b)
	}
	os.WriteFile(instanceFile(), []byte(first.URL+"/?t=1"), 0o600)
	if got := comes(t, "the first one is asked", asked); got != `/api/show {"text":"https://youtu.be/abc123def45"}` {
		t.Errorf("the first one is asked %s", got)
	}
	if err := comes(t, "the second one ends", over); err != nil {
		t.Errorf("the second one: %v", err)
	}
}

// ТЯГА can't write in its own folder: it says so and what to do about it, in the language it was
// used in before it got there, if it was.
func TestCantWrite(t *testing.T) {
	if os.Getenv("TYAGA_TEST_START") != "" {
		os.Args = []string{"tyaga", "-no-browser"}
		Run(version)
		return
	}
	for lang, want := range map[string]string{
		"":   "ТЯГА can't write in its own folder:\n%s\n\nMove tyaga into a folder of your own (Desktop,",
		"ru": "ТЯГА не может сохранять файлы в своей папке:\n%s\n\nПеренеси tyaga в свою папку (Рабочий стол,",
	} {
		dir := t.TempDir()
		if data := filepath.Join(dir, dataName()); lang != "" {
			os.MkdirAll(data, 0o755)
			os.WriteFile(filepath.Join(data, "settings.json"), []byte(`{"lang": "`+lang+`"}`), 0o644)
			os.Chmod(data, 0o555)
			defer os.Chmod(data, 0o755)
		}
		os.Chmod(dir, 0o555)
		defer os.Chmod(dir, 0o755)
		if writable(dir) {
			t.Skip("this user can write anywhere (root)")
		}
		c := started("TestCantWrite", "DBUS_SESSION_BUS_ADDRESS=unix:path=/nonexistent")
		c.Dir = dir
		out, err := c.CombinedOutput()
		if want = fmt.Sprintf(want, dir); err == nil || !strings.Contains(string(out), want) {
			t.Errorf("%v, it said\n%s\nwant\n%s…", err, out, want)
		}
	}
}

// An error at start reaches the person: in a terminal it's printed there and waits for Enter;
// from a launcher, where nobody sees that, it's a notification, and ТЯГА is gone at once.
func TestErrorAtStart(t *testing.T) {
	if os.Getenv("TYAGA_TEST_START") != "" {
		useLang("ru")
		fail("no room")
	}
	f := notifications(t)
	out, err := started("TestErrorAtStart").CombinedOutput()
	if n := f.next(t); n.title != "ТЯГА не запустилась" || n.text != "no room" || len(n.actions) != 0 {
		t.Errorf("the notification: %+v", n)
	}
	if err == nil || !strings.Contains(string(out), "no room") || strings.Contains(string(out), "Press Enter") {
		t.Errorf("without a terminal: %v, printed %q", err, out)
	}

	term, side := terminal(t)
	c := started("TestErrorAtStart")
	c.Stdin, c.Stdout, c.Stderr = side, side, side
	c.SysProcAttr = &unix.SysProcAttr{Setsid: true, Setctty: true}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	side.Close()
	var printed strings.Builder
	b := make([]byte, 1024)
	for !strings.Contains(printed.String(), "Press Enter to close.") {
		n, err := term.Read(b)
		if err != nil {
			t.Fatalf("in a terminal: %v, printed %q", err, printed.String())
		}
		printed.Write(b[:n])
	}
	if !strings.Contains(printed.String(), "no room") {
		t.Errorf("in a terminal it printed %q", printed.String())
	}
	fmt.Fprintln(term)
	if err := c.Wait(); err == nil {
		t.Error("it ended as if all was well")
	}
	f.none(t, "it was read in the terminal")
}

// terminal opens a pseudo-terminal: this side of it, and the one for the program in it.
func terminal(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	this, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { this.Close() })
	unix.IoctlSetPointerInt(int(this.Fd()), unix.TIOCSPTLCK, 0)
	n, err := unix.IoctlGetInt(int(this.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	other, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	return this, other
}
