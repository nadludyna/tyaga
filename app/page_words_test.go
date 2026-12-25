package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nadludyna/tyaga/ui"
)

// TestPageHasRussian: every sentence the server can send has a Russian one in ui/page.js (RU), or
// a user of the Russian window reads English in the middle of it. A sentence here is a string that
// begins with a capital letter, has a space in it and ends with a full stop. What a download is
// doing (logLine, addLog) is on its row too, without the full stop.
func TestPageHasRussian(t *testing.T) {
	ru := pageRussian(t)
	sentence := regexp.MustCompile(`^[A-ZА-Я][^\n%]* [^\n%]*\.$`)
	pkgs, err := parser.ParseDir(token.NewFileSet(), ".", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range pkgs["app"].Files {
		if strings.HasSuffix(name, "_test.go") || name == "words.go" { // (words.go: what's outside the page)
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && notForPage[funcName(call.Fun)] {
				return false
			}
			if fn, ok := n.(*ast.FuncDecl); ok && (fn.Name.Name == "logLine" || fn.Name.Name == "addLog") {
				for _, s := range said(fn) {
					if ru[s] == "" && !byRule.MatchString(s) {
						t.Errorf("%s: no Russian in ui/page.js for the step %q", name, s)
					}
				}
			}
			if e, ok := n.(ast.Expr); ok {
				if s := text(e); sentence.MatchString(s) && ru[s] == "" {
					t.Errorf("%s: no Russian in ui/page.js for %q", name, s)
				}
			}
			return true
		})
	}
}

// TestSameRussian: what both the page and the tray (or a notification) say is said the same way.
func TestSameRussian(t *testing.T) {
	ru := pageRussian(t)
	for en, r := range inRussian {
		if p := ru[en]; p != "" && p != r {
			t.Errorf("%q: %q on the page, %q in words.go", en, p, r)
		}
	}
}

// text is a string literal's value, "" for anything else.
func text(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	s, _ := strconv.Unquote(lit.Value)
	return s
}

// notForPage: what these get goes to the log, the terminal, the tray or the desktop.
var notForPage = map[string]bool{"logf": true, "fatal": true, "trayText": true, "Println": true, "Printf": true, "Fprintln": true, "Fprintf": true}

// byRule: steps with a name in them, which the page translates with a rule (RU_RE).
var byRule = regexp.MustCompile(`^(Converting to|Playlist: )`)

// said: the texts a function returns or puts into a variable.
func said(fn *ast.FuncDecl) (all []string) {
	ast.Inspect(fn, func(n ast.Node) bool {
		var from []ast.Expr
		switch n := n.(type) {
		case *ast.ReturnStmt:
			from = n.Results
		case *ast.AssignStmt:
			from = n.Rhs
		}
		for _, e := range from {
			if s := text(e); s != "" {
				all = append(all, s)
			}
		}
		return true
	})
	return all
}

func funcName(f ast.Expr) string {
	switch f := f.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// pageRussian: the RU table of ui/page.js, read the way JavaScript reads strings.
func pageRussian(t *testing.T) map[string]string {
	b, err := ui.Page.ReadFile("page.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	from := strings.Index(src, "var RU = {")
	to := strings.Index(src[max(from, 0):], "\n};")
	if from < 0 || to < 0 {
		t.Fatal("no RU table in ui/page.js")
	}
	src = src[from : from+to]
	ru := map[string]string{}
	key := ""
	for i := 0; i < len(src); i++ {
		if strings.HasPrefix(src[i:], "//") {
			i += strings.IndexByte(src[i:]+"\n", '\n')
			continue
		}
		q := src[i]
		if q != '\'' && q != '"' {
			continue
		}
		var s strings.Builder
		for i++; i < len(src) && src[i] != q; i++ {
			if src[i] == '\\' {
				i++
			}
			s.WriteByte(src[i])
		}
		if strings.HasPrefix(strings.TrimLeft(src[min(i+1, len(src)):], " "), ":") {
			key = s.String()
		} else {
			ru[key] = s.String()
		}
	}
	return ru
}
