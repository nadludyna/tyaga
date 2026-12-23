package main

// Links on the command line: tyaga <link> [more links]. The page makes cards of them as if they
// were pasted (state's given, /api/given), and nothing is downloaded until Download is pressed.
// When ТЯГА from this folder is running already, the second one hands its links over and quits: on
// Windows Wails passes its command line on (window_windows.go), elsewhere the links go with the
// request to show the page (alreadyRunning, /api/show).

import (
	"flag"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// At most this many links wait for the page, and none is longer: a whole file can end up on a
// command line.
const maxGiven, maxGivenLink = 50, 2000

// given: the links the page hasn't taken yet.
var given struct {
	sync.Mutex
	links []string
}

// parseFlags reads the start flags wherever they stand: the flag package itself stops at the first
// argument that isn't one, and -no-browser after a link was lost.
func parseFlags(fs *flag.FlagSet, args []string) error {
	for {
		if err := fs.Parse(args); err != nil || fs.NArg() == 0 {
			return err
		}
		args = fs.Args()[1:]
	}
}

// webLinks: the links among the arguments. One argument can hold several (tyaga "$(wl-paste)").
func webLinks(args []string) (links []string) {
	for _, word := range strings.Fields(strings.Join(args, " ")) {
		if len(links) < maxGiven && utf8.RuneCountInString(word) <= maxGivenLink && isWebLink(word) {
			links = append(links, word)
		}
	}
	return links
}

// giveLinks keeps the links among the arguments for the page.
func giveLinks(args []string) {
	given.Lock()
	defer given.Unlock()
	links := append(given.links, webLinks(args)...)
	given.links = links[:min(len(links), maxGiven)]
}

// giveOwnLinks: this ТЯГА is the one that stays, so the links it was started with are for its own
// page. They leave the command line: with it ТЯГА starts itself again to update (startAgain), and
// links downloaded long ago would be back as cards.
func giveOwnLinks() {
	giveLinks(os.Args[1:])
	os.Args = append(os.Args[:1:1], slices.DeleteFunc(slices.Clone(os.Args[1:]), func(arg string) bool {
		return webLinks([]string{arg}) != nil
	})...)
}

// givenLinks: how many links wait for the page.
func givenLinks() int {
	given.Lock()
	defer given.Unlock()
	return len(given.links)
}

// takeGiven hands the page the links, once.
func takeGiven() []string {
	given.Lock()
	defer given.Unlock()
	links := append([]string{}, given.links...) // [] for the page when there are none, not null
	given.links = nil
	return links
}
