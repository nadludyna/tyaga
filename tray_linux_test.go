//go:build linux

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fakeTray stands in for what shows the tray icons (waybar, KDE's panel).
type fakeTray struct{ came chan string }

func (f *fakeTray) RegisterStatusNotifierItem(sender dbus.Sender, path string) *dbus.Error {
	f.came <- string(sender)
	return nil
}

// The tray on a desktop's bus, as the desktop sees it: a click on the icon opens the window, its
// tooltip and its menu say what's going on, Stop turns into Resume and is gone when there's
// nothing to do either with. ТЯГА runs as a program of its own here, for the tray can be started
// once: its downloads are made up, and each line it's sent changes them.
func TestTrayOnDesktop(t *testing.T) {
	if os.Getenv("TYAGA_TEST_TRAY") != "" {
		trayProgram(t)
		return
	}
	conn := ownBus(t)
	f := &fakeTray{came: make(chan string, 1)}
	conn.Export(f, "/StatusNotifierWatcher", "org.kde.StatusNotifierWatcher")
	ownName(t, conn, "org.kde.StatusNotifierWatcher")
	prog := exec.Command(os.Args[0], "-test.run=^TestTrayOnDesktop$")
	opened := filepath.Join(t.TempDir(), "opened")
	prog.Env = append(os.Environ(), "TYAGA_TEST_TRAY="+opened)
	in, _ := prog.StdinPipe()
	prog.Stdout, prog.Stderr = os.Stdout, os.Stderr
	if err := prog.Start(); err != nil {
		t.Fatal(err)
	}
	defer prog.Wait()
	defer in.Close()
	next := func() { fmt.Fprintln(in) }
	var item dbus.BusObject
	select {
	case name := <-f.came:
		item = conn.Object(name, "/StatusNotifierItem")
	case <-time.After(10 * time.Second):
		t.Fatal("no icon came")
	}

	property := func(name string) any {
		v, err := item.GetProperty("org.kde.StatusNotifierItem." + name)
		if err != nil {
			t.Fatal(name, err)
		}
		return v.Value()
	}
	if id := property("Id"); id != "tyaga" {
		t.Errorf("the icon's id is %v: the desktop won't know it at the next start", id)
	}
	if property("ItemIsMenu") != false {
		t.Error("the desktop is told that a click opens the menu, not the window")
	}
	if err := item.Call("org.kde.StatusNotifierItem.Activate", 0, int32(0), int32(0)).Err; err != nil || !fileExists(opened) {
		t.Errorf("a click on the icon: %v, the window opened: %v", err, fileExists(opened))
	}

	// line is one item of the menu as it's seen: a disabled one in brackets, a separator "-".
	ids := map[string]int32{}
	menu := func() (lines []string) {
		var rev uint32
		var root struct {
			ID    int32
			Props map[string]dbus.Variant
			Items []dbus.Variant
		}
		if err := conn.Object(item.Destination(), "/StatusNotifierItem/menu").Call("com.canonical.dbusmenu.GetLayout", 0,
			int32(0), int32(-1), []string{}).Store(&rev, &root); err != nil {
			t.Fatal(err)
		}
		for _, v := range root.Items {
			x := v.Value().([]any)
			props := x[1].(map[string]dbus.Variant)
			label, _ := props["label"].Value().(string)
			ids[label] = x[0].(int32)
			switch on, _ := props["enabled"].Value().(bool); {
			case props["visible"].Value() == false:
				continue
			case props["type"].Value() == "separator":
				label = "-"
			case !on:
				label = "(" + label + ")"
			}
			lines = append(lines, label)
		}
		return lines
	}
	shows := func(what, tip, status string, rest ...string) {
		t.Helper()
		want := slices.Concat([]string{"(" + status + ")", "-", "Открыть ТЯГУ", "Открыть папку", "Другая папка…"}, rest)
		var got []string
		var said, title any
		for range 300 {
			got, title = menu(), property("Title")
			if tt, ok := property("ToolTip").([]any); ok {
				said = tt[2]
			}
			if slices.Equal(got, want) && said == tip && title == noMarkup.Replace(tip) {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("%s:\n got %q, tooltip %q, title %q\nwant %q, %q", what, got, said, title, want, tip)
	}
	click := func(label string) {
		menu()
		conn.Object(item.Destination(), "/StatusNotifierItem/menu").Call("com.canonical.dbusmenu.Event", 0,
			ids[label], "clicked", dbus.MakeVariant(""), uint32(0))
	}

	shows("nothing yet", named(), "Ничего не качается", "-", "Выйти из ТЯГИ")
	next()
	shows("two downloads", "ТЯГА · 2 загрузки, 20%", "Скачиваю 1 из 2 · 20%", "Остановить все", "-", "Выйти из ТЯГИ")
	click("Остановить все")
	shows("stopped", named(), "Ничего не качается", "Докачать все", "-", "Выйти из ТЯГИ")
	click("Докачать все")
	shows("resumed", "ТЯГА · 2 загрузки, 20%", "Скачиваю 1 из 2 · 20%", "Остановить все", "-", "Выйти из ТЯГИ")
	next()
	shows("one, with a new version waiting", "ТЯГА · 40% · Tom & <Jerry>_1", "40% · Tom & <Jerry>__1", "Остановить", "-", "(Обновить до v9.9.9 сейчас)", "Выйти из ТЯГИ")
	next()
	shows("all done", named(), "Ничего не качается", "-", "Обновить до v9.9.9 сейчас", "Выйти из ТЯГИ")
}

// Started before the desktop's bar was (right after signing in, or while the bar restarts), ТЯГА gets its
// icon once the bar is there.
func TestTrayComesLater(t *testing.T) {
	if os.Getenv("TYAGA_TEST_TRAY") != "" {
		if startTray() {
			t.Error("a tray, with nothing there to show it")
		}
		fmt.Println("started")
		io.ReadAll(os.Stdin)
		os.Exit(0)
	}
	conn := ownBus(t)
	prog := exec.Command(os.Args[0], "-test.run=^TestTrayComesLater$")
	prog.Env = append(os.Environ(), "TYAGA_TEST_TRAY=1")
	in, _ := prog.StdinPipe()
	out, _ := prog.StdoutPipe()
	if err := prog.Start(); err != nil {
		t.Fatal(err)
	}
	defer prog.Wait()
	defer in.Close()
	for lines := bufio.NewScanner(out); lines.Scan() && lines.Text() != "started"; {
	}
	f := &fakeTray{came: make(chan string, 1)}
	conn.Export(f, "/StatusNotifierWatcher", "org.kde.StatusNotifierWatcher")
	ownName(t, conn, "org.kde.StatusNotifierWatcher")
	comes(t, "the icon", f.came)
}

// trayProgram is ТЯГА for TestTrayOnDesktop.
func trayProgram(t *testing.T) {
	line := make([]byte, 1)
	wait := func() {
		if _, err := os.Stdin.Read(line); err == io.EOF {
			os.Exit(0) // the test is over
		}
	}
	useLang("ru")
	gtkOpen = func() { os.WriteFile(os.Getenv("TYAGA_TEST_TRAY"), nil, 0o644) } // the window
	tools.ok, quitting = true, true                                             // yt-dlp is here, but nothing really starts
	if !startTray() {
		t.Fatal("no tray")
	}
	wait()
	first := &Job{ID: 1, Status: "running", Title: "Tom & <Jerry>_1", Progress: 40, work: "/music/.tyaga-1"}
	second := &Job{ID: 2, Status: "queued", Title: "Second"}
	mu.Lock()
	joinGo(first)
	jobs = []*Job{first, second}
	second.goNo = goNow
	mu.Unlock()
	wait()
	upd.Lock()
	upd.tag = "v9.9.9"
	upd.Unlock()
	mu.Lock()
	first.Status = "running"
	jobs = jobs[:1]
	mu.Unlock()
	wait()
	mu.Lock()
	first.Status = "done"
	mu.Unlock()
	wait()
}
