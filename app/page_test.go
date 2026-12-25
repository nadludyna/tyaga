package app

import (
	"strings"
	"testing"

	"github.com/nadludyna/tyaga/ui"
)

// The page is three files in ui/ and one document when served (inlinePage): the style and
// the script are inside it, nothing is left to load, and nothing in them ends the tag they
// were put into early.
func TestPage(t *testing.T) {
	html := string(page)
	for _, left := range []string{`href="page.css"`, `src="page.js"`} {
		if strings.Contains(html, left) {
			t.Errorf("the served page still loads %s", left)
		}
	}
	if strings.Count(html, "<style>") != 1 || strings.Count(html, "<script>") != 1 {
		t.Errorf("the served page should have one <style> and one <script>")
	}
	if !strings.Contains(html, "var TOKEN") || !strings.Contains(html, "@font-face") {
		t.Errorf("the served page lacks its script or its style")
	}
	for name, end := range map[string]string{"page.css": "</style", "page.js": "</script"} {
		b, err := ui.Page.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(b)), end) {
			t.Errorf("ui/%s has %s> in it: inlined, it would end the page's %s early", name, end, end[2:])
		}
	}
	if _, err := ui.Fonts.ReadFile("fonts/onest-latin.woff2"); err != nil {
		t.Errorf("the font isn't inside the program: %v", err)
	}
}
