package main

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A newer yt-dlp comes while ТЯГА runs: nobody waits for it, and nobody has its files changed under
// it.

// newYtdlp publishes this yt-dlp and brings it in.
func newYtdlp(t *testing.T, g *fakeGitHub, body string) {
	t.Helper()
	g.releaseYtdlp(body)
	b, _ := ytdlpUnpacked()
	if _, err := setupUnpackedYtdlp(b); err != nil {
		t.Error(err)
	}
}

// soon waits a few seconds for it to become true.
func soon(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not reached: %s", what)
		}
	}
}

func TestSwapWhileRunning(t *testing.T) {
	g := setupSandbox(t)
	b, _ := ytdlpUnpacked()
	place := filepath.Join(ytdlpDir(), b.exe)
	// It reads a part of itself late, as the real one does.
	body := func(v string) string {
		return "#!/bin/sh\nv=" + v + "\n[ -z \"$1\" ] || while [ ! -e \"$1\" ]; do sleep 0.01; done\necho \"$v and part $(sed -n s/^v=//p \"${0%/*}/_internal/part\")\"\n"
	}
	g.releaseYtdlp(body("1"))
	if err := getTools(); err != nil || ytdlpNow() != place {
		t.Fatalf("%v, yt-dlp is %s, want %s", err, ytdlpNow(), place)
	}
	exe, over := useYtdlp()
	goOn := filepath.Join(t.TempDir(), "go on")
	cmd := exec.Command(exe, goOn)
	cmd.Env = toolEnv()
	var out strings.Builder
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	// While the new one is being downloaded, a look runs with the one there is.
	asked, in := make(chan bool), make(chan bool)
	goAhead, open := gate(t)
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == ytdlpPath() {
			close(asked)
			<-goAhead
		}
		return false
	})
	go func() { newYtdlp(t, g, body("2")); close(in) }()
	<-asked
	looked := make(chan string)
	go func() { exe, over := useYtdlp(); over(); looked <- exe }()
	select {
	case p := <-looked:
		if p != exe || !tools.ready() {
			t.Errorf("a look meanwhile runs %s, want %s", p, exe)
		}
	case <-time.After(5 * time.Second):
		t.Error("a look waits for the download")
	}
	open()
	<-in

	// It's there and used, but the folder of the one that runs is as it was.
	now, over2 := useYtdlp()
	works(t, now, "2 and part 2")
	over2()
	works(t, exe, "1 and part 1")
	if err := getTools(); err != nil || ytdlpNow() != now {
		t.Errorf("another look at the tools: %v, %s, want %s", err, ytdlpNow(), now)
	}
	g.answer(nil)
	g.releaseYtdlp(body("3")) // the next one already: it can't have this one's folder yet
	if _, err := setupUnpackedYtdlp(b); err == nil || ytdlpNow() != now {
		t.Errorf("a third while the second waits: %v, %s", err, ytdlpNow())
	}
	works(t, now, "2 and part 2")
	os.WriteFile(goOn, nil, 0o644)
	if err := cmd.Wait(); err != nil || out.String() != "1 and part 1\n" {
		t.Errorf("the one that was running: %v, %q", err, out.String())
	}
	over()

	// It has ended: the new one takes its place, and nothing else is left.
	soon(t, "the new yt-dlp in its place", func() bool { return ytdlpNow() == place })
	works(t, place, "2 and part 2")
	soon(t, "nothing else", func() bool { return slices.Equal(inBinNow(), []string{"ffmpeg", "ffmpeg.files", "ffprobe", "yt-dlp"}) })
}

// The new yt-dlp loses a file while it waits for its place: it doesn't get it, and the one before is
// used again.
func TestSwapSpoilt(t *testing.T) {
	g := setupSandbox(t)
	b, _ := ytdlpUnpacked()
	place := filepath.Join(ytdlpDir(), b.exe)
	newYtdlp(t, g, program("1", ""))
	_, over := useYtdlp()
	newYtdlp(t, g, program("2", ""))
	if ytdlpNow() == place {
		t.Fatal("it's in place already")
	}
	os.Remove(filepath.Join(ytdlpDir()+".new", "_internal", "part"))
	if !ytdlpBroken() {
		t.Error("nobody notices")
	}
	over()
	soon(t, "no more waiting", func() bool { return !ytdlpWaits.Load() })
	if err := getTools(); err != nil || ytdlpNow() != place || ytdlpBroken() {
		t.Errorf("%v, yt-dlp is %s", err, ytdlpNow())
	}
	works(t, place, "1")
}

// yt-dlp is there: ТЯГА is ready with it at once, and looks for a newer one behind, when it starts
// and once a day.
func TestYtdlpKeptNew(t *testing.T) {
	g := setupSandbox(t)
	newYtdlp(t, g, program("1", ""))
	g.releaseYtdlp(program("2", ""))
	sums := "/yt-dlp/SHA2-256SUMS"
	asked := g.asked(sums)
	go keepYtdlpNew() // (it goes on every hour, as long as the tests run)
	time.Sleep(100 * time.Millisecond)
	if g.asked(sums) != asked {
		t.Error("it was the newest a moment ago, and it's asked again")
	}
	ytdlpNewAt.Store(time.Now().Add(-25 * time.Hour).Unix())
	go keepYtdlpNew()
	soon(t, "the newer yt-dlp", func() bool { b, _ := os.ReadFile(ytdlpNow()); return string(b) == program("2", "") })
	soon(t, "that being known", func() bool { return time.Now().Unix()-ytdlpNewAt.Load() < 60 })
}

// Another yt-dlp on this computer does until ТЯГА has its own, unless it's too old for YouTube; if
// ТЯГА's own can't be had, that one too.
func TestOtherYtdlp(t *testing.T) {
	recent := time.Now().Add(-20 * 24 * time.Hour).Format("2006.01.02")
	for _, c := range []struct {
		name, version string
		closed        bool // GitHub doesn't answer
		own           bool // ТЯГА's own is used after the first go
		fails         bool
	}{
		{"recent", recent, false, false, false},
		{"recent, a nightly build", recent + ".232943", false, false, false},
		{"recent, GitHub is closed", recent, true, false, false},
		{"old", "2023.03.04", false, true, false},
		{"old, GitHub is closed", "2023.03.04", true, false, false},
		{"it doesn't run", "", false, true, false},
		{"it doesn't run, GitHub is closed", "", true, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setupSandbox(t)
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			body := program(c.version, "")
			if c.version == "" {
				body = "#!/bin/sh\nexit 1\n"
			}
			other := filepath.Join(dir, "yt-dlp")
			os.WriteFile(other, []byte(body), 0o755)
			if c.closed {
				g.answer(func(w http.ResponseWriter, r *http.Request) bool {
					if strings.HasPrefix(r.URL.Path, "/yt-dlp/") {
						panic(http.ErrAbortHandler)
					}
					return false
				})
			}
			err := getTools()
			if (err != nil) != c.fails {
				t.Fatalf("%v", err)
			}
			b, _ := ytdlpUnpacked()
			want := other
			if c.own {
				want = filepath.Join(ytdlpDir(), b.exe)
			} else if c.fails {
				want = ""
			}
			if tools.ytdlp != want {
				t.Errorf("yt-dlp is %q, want %q", tools.ytdlp, want)
			}
			if asked := g.asked("/yt-dlp/SHA2-256SUMS") > 0; asked != (c.version != recent && c.version != recent+".232943") {
				t.Errorf("GitHub was asked: %v", asked)
			}
			if c.own || c.closed {
				return
			}
			err = b.update(context.Background()) // what keepYtdlpNew does then
			if err != nil || tools.ytdlp != filepath.Join(ytdlpDir(), b.exe) {
				t.Errorf("and then: %v, %s", err, tools.ytdlp)
			}
		})
	}
}

// An older ТЯГА's yt-dlp has no list of its files: it's run once. One that lost a file, or doesn't
// run, is fetched again.
func TestYtdlpOfBefore(t *testing.T) {
	b, _ := ytdlpUnpacked()
	for _, c := range []struct {
		name  string
		spoil func()
		again bool
	}{
		{"it works", func() {}, false},
		{"half of it", func() { os.WriteFile(filepath.Join(ytdlpDir(), b.exe), []byte("\x7fELF"), 0o755) }, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setupSandbox(t)
			newYtdlp(t, g, "#!/bin/sh\necho x >> \"$0.ran\"\necho 2026.12.12\n")
			os.Remove(filepath.Join(ytdlpDir(), ytdlpListFile))
			c.spoil()
			for range 2 {
				tools.ytdlp, tools.ok = "", false
				if err := getTools(); err != nil {
					t.Fatal(err)
				}
			}
			if n := g.asked(ytdlpPath()) - 1; (n == 1) != c.again || n > 1 {
				t.Errorf("downloaded again %d times", n)
			}
			if ran, _ := os.ReadFile(filepath.Join(ytdlpDir(), b.exe+".ran")); !c.again && string(ran) != "x\n" {
				t.Errorf("run %d times to see that it works", len(ran)/2)
			}
		})
	}
	t.Run("a file of it has gone", func(t *testing.T) {
		g := setupSandbox(t)
		newYtdlp(t, g, program("1", ""))
		os.Remove(filepath.Join(ytdlpDir(), "_internal", "part"))
		if !ytdlpBroken() {
			t.Error("nobody notices")
		}
		if err := getTools(); err != nil || g.asked(ytdlpPath()) != 2 || ytdlpBroken() {
			t.Errorf("%v, downloaded %d times", err, g.asked(ytdlpPath()))
		}
	})
}
