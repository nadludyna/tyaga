package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// "Update to vX" when it can't be done: it says so, and what's left is a ТЯГА that works, with the new
// version still waiting for the next start.
func TestUpdateNow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in programs are shell scripts")
	}
	const good = "#!/bin/sh\nexec sleep 1\n"
	for _, c := range []struct {
		name, program string
		before        func() (after func())
		says          string
	}{
		{"it goes in", good, nil, ""},
		{"ТЯГА can't be moved aside", good, func() func() {
			os.MkdirAll(filepath.Join(updateOld(), "in the way"), 0o755)
			return func() { os.RemoveAll(updateOld()) }
		}, "The new version couldn't be put in place. It goes in at the next start."},
		{"it isn't a program", "\x7fELF", nil, "The new version couldn't be started. It goes in at the next start."},
		{"it ends at once", "#!/bin/sh\nexit 1\n", nil, "The new version couldn't be started. It goes in at the next start."},
		{"it ends at once as if all was well", "#!/bin/sh\nexit 0\n", nil, "The new version couldn't be started. It goes in at the next start."},
		{"the tools are still coming", good, func() func() {
			tools.busy = true
			return func() { tools.busy = false }
		}, "ТЯГА is still getting what it needs to work. Update once that's done."},
	} {
		t.Run(c.name, func(t *testing.T) {
			exe := updateSandbox(t)
			fakeTyagaRelease(t, "v2.7.6", packProgram(t, c.program), "")
			if err := checkUpdate(); err != nil {
				t.Fatal(err)
			}
			after := func() {}
			if c.before != nil {
				after = c.before()
			}
			said := updateNow()
			after()
			if said != c.says {
				t.Errorf("it says %q, want %q", said, c.says)
			}
			now, _ := os.ReadFile(exe)
			if c.says == "" {
				if string(now) != c.program || updateReady() != "" {
					t.Errorf("ТЯГА is %q now, and %q waits", now, updateReady())
				}
				return
			}
			if string(now) != "old" || updateReady() != "v2.7.6" {
				t.Errorf("ТЯГА is %q now, and %q waits: want the old one and v2.7.6", now, updateReady())
			}
			if !applyUpdate() { // the next start
				t.Error("the next start doesn't put it in place")
			}
			if now, _ := os.ReadFile(exe); string(now) != c.program {
				t.Errorf("after the next start ТЯГА is %q", now)
			}
		})
	}
}

// A ТЯГА that an update started has that update's -after on its command line. At the next update the new
// version must wait for this one, not for the one before: it found this one still running, handed over
// to it and was gone, and then this one quit too.
func TestUpdateTwice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in program is a shell script")
	}
	exe := updateSandbox(t)
	saved := os.Args
	t.Cleanup(func() { os.Args = saved })
	os.Args = []string{exe, "-after", "4194305", "-no-browser"}
	fakeTyagaRelease(t, "v2.7.6", packProgram(t, "#!/bin/sh\necho \"$@\" > \"$0.args\"\nexec sleep 1\n"), "")
	if err := checkUpdate(); err != nil {
		t.Fatal(err)
	}
	if said := updateNow(); said != "" {
		t.Fatal(said)
	}
	want := fmt.Sprintf("-after %d -no-browser\n", os.Getpid())
	if got, _ := os.ReadFile(exe + ".args"); string(got) != want {
		t.Errorf("the new version is started with %q, want %q", got, want)
	}
}

// At a start, a new version that can't run mustn't keep ТЯГА from starting: this one goes on.
func TestUpdateCantStart(t *testing.T) {
	exe := updateSandbox(t)
	fakeTyagaRelease(t, "v2.7.6", packProgram(t, "not a program"), "")
	if err := checkUpdate(); err != nil {
		t.Fatal(err)
	}
	if !applyUpdate() || startAgain(false) == nil {
		t.Fatal("it was started")
	}
	if now, _ := os.ReadFile(exe); string(now) != "old" || waitingUpdate() != "v2.7.6" {
		t.Errorf("ТЯГА is %q now, and %q waits", now, waitingUpdate())
	}
}

// From the tray's menu there's no window to say it in: a notification does, in the page's language.
func TestUpdateFromTray(t *testing.T) {
	updateSandbox(t)
	theseJobs(t)
	var told []string
	saved := desktopNotice
	desktopNotice = func(title, text string) { told = append(told, title+": "+text) }
	t.Cleanup(func() { desktopNotice = saved })
	for _, lang := range []string{"en", "ru"} {
		speak(t, lang)
		restartToUpdate()
	}
	if len(told) != 2 || told[0] != "ТЯГА wasn't updated: There's no new version to update to." || told[1] != "ТЯГА не обновилась: Новой версии для обновления нет." {
		t.Errorf("notifications: %q", told)
	}
}
