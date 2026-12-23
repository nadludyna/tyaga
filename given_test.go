package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
)

// askPage sends the page's API a request, as the page does (body "": a GET), and returns the answer.
func askPage(t *testing.T, path, body string) (answer map[string]any) {
	t.Helper()
	method := "POST"
	if body == "" {
		method = "GET"
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Token", "tok")
	rec := httptest.NewRecorder()
	handler("tok").ServeHTTP(rec, req)
	if err := json.NewDecoder(rec.Body).Decode(&answer); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%s %s: %d, %v", path, body, rec.Code, err)
	}
	return answer
}

// Start flags count before, between and after links.
func TestParseFlags(t *testing.T) {
	for _, args := range []string{
		"-no-browser -out /music https://youtu.be/dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ -no-browser -out /music",
		"-out /music https://youtu.be/dQw4w9WgXcQ word https://vimeo.com/1 --no-browser",
		"https://youtu.be/dQw4w9WgXcQ -out=/music https://vimeo.com/1 -no-browser https://vimeo.com/2",
	} {
		fs := flag.NewFlagSet("tyaga", flag.ContinueOnError)
		out, noBrowser := fs.String("out", "", ""), fs.Bool("no-browser", false, "")
		if err := parseFlags(fs, strings.Fields(args)); err != nil || *out != "/music" || !*noBrowser {
			t.Errorf("%s: out %q, no-browser %v, %v", args, *out, *noBrowser, err)
		}
	}
	fs := flag.NewFlagSet("tyaga", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if parseFlags(fs, []string{"https://youtu.be/dQw4w9WgXcQ", "-nonsense"}) == nil {
		t.Error("an unknown flag after a link must be an error, as it is before one")
	}
}

// Only web links are taken from a command line, not too many and none too long.
func TestWebLinks(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("ы", maxGivenLink-20)
	got := webLinks([]string{
		"-out", "/music", "word", "ftp://example.com/a", "file:///etc/passwd", `C:\Users\me\link.url`, "javascript:alert(1)", "https://",
		"https://youtu.be/dQw4w9WgXcQ", "смотри\nhttps://vimeo.com/1 https://vimeo.com/2 класс", long, long + "x",
	})
	if want := []string{"https://youtu.be/dQw4w9WgXcQ", "https://vimeo.com/1", "https://vimeo.com/2", long}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	if n := len(webLinks(slices.Repeat([]string{"https://vimeo.com/1"}, 60))); n != 50 {
		t.Errorf("%d links of 60, want 50", n)
	}
}

// ТЯГА started again with links: they go to the one that's running, which has them before its window
// comes up; its page sees how many there are and takes them, once.
func TestSecondLaunch(t *testing.T) {
	savedData, savedShow, savedArgs := dataDir, showPage, os.Args
	t.Cleanup(func() { dataDir, showPage, os.Args = savedData, savedShow, savedArgs; takeGiven() })
	dataDir = t.TempDir()
	shown := make(chan int) // (the second launch isn't kept waiting until the page is up)
	showPage = func() { shown <- givenLinks() }

	os.Args = []string{"tyaga", "https://youtu.be/dQw4w9WgXcQ"}
	if alreadyRunning() {
		t.Fatal("nothing is running yet")
	}
	srv := httptest.NewServer(handler("tok"))
	defer srv.Close()
	os.WriteFile(instanceFile(), []byte(srv.URL+"/?t=tok"), 0o600)

	links := []any{"https://youtu.be/dQw4w9WgXcQ", "https://www.youtube.com/watch?v=Kl9mNo1Pq3R&list=PLx", "https://vimeo.com/76979871"}
	os.Args = []string{"tyaga", links[0].(string), "-no-browser", links[1].(string), "word"}
	if !alreadyRunning() || <-shown != 2 {
		t.Fatal("the running one should come up with both links")
	}
	os.Args = []string{"tyaga", links[2].(string)}
	if !alreadyRunning() || <-shown != 3 {
		t.Fatal("a third link should join them")
	}
	if n := askPage(t, "/api/state", "")["given"]; n != 3.0 {
		t.Errorf("the state says %v links are given, want 3", n)
	}
	if got, _ := askPage(t, "/api/given", "{}")["links"].([]any); !slices.Equal(got, links) {
		t.Errorf("the page took %v, want %v", got, links)
	}
	if n := askPage(t, "/api/state", "")["given"]; n != 0.0 {
		t.Errorf("the state still says %v links are given", n)
	}
	if got, ok := askPage(t, "/api/given", "{}")["links"].([]any); !ok || len(got) != 0 {
		t.Errorf("taken again: %v, want an empty list", got)
	}

	os.Args = []string{"tyaga"}
	if !alreadyRunning() || <-shown != 0 {
		t.Error("without links the running one should just come up")
	}
	for range 3 { // at most maxGiven wait, however often it's started
		giveLinks(slices.Repeat([]string{"https://vimeo.com/1"}, 40))
	}
	if n := givenLinks(); n != maxGiven {
		t.Errorf("%d links wait, want %d", n, maxGiven)
	}
	// Someone without the token can't put links into the window.
	resp, err := http.Post(srv.URL+"/api/show", "application/json", bytes.NewReader([]byte(`{"text":"https://vimeo.com/1"}`)))
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("without the token: %v, %v", resp, err)
	}
}

// The first ТЯГА keeps its own links for its page, and an update's restart doesn't bring them back.
func TestOwnLinks(t *testing.T) {
	savedArgs := os.Args
	t.Cleanup(func() { os.Args = savedArgs; takeGiven() })
	started := []string{"tyaga", "-out", "/music", "https://youtu.be/dQw4w9WgXcQ", "word", "https://vimeo.com/1 https://vimeo.com/2", "-no-browser"}
	os.Args = slices.Clone(started)
	giveOwnLinks()
	if got, want := takeGiven(), []string{"https://youtu.be/dQw4w9WgXcQ", "https://vimeo.com/1", "https://vimeo.com/2"}; !slices.Equal(got, want) {
		t.Errorf("given %q, want %q", got, want)
	}
	if want := []string{"tyaga", "-out", "/music", "word", "-no-browser"}; !slices.Equal(os.Args, want) {
		t.Errorf("a restart would get %q, want %q", os.Args, want)
	}
}
