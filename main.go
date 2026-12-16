// readwiki is a simple web server that renders the Markdown files in a folder
// as HTML.
//
//	readwiki -addr :8000 ~/wiki/welcome.md
//
// The given file becomes the front page, and its folder becomes the root.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: readwiki [-addr :8000] entry.md")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	entry, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	_, err = os.Stat(entry)
	if err != nil {
		log.Fatal(err)
	}
	h := &handler{root: filepath.Dir(entry), entry: filepath.Base(entry)}
	log.Printf("serving %s on %s", h.root, *addr)
	log.Fatal(http.ListenAndServe(*addr, h))
}

// handler serves the files in the root folder.
// It renders .md files on every request, so edits show up right away.
type handler struct {
	root  string
	entry string
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Clean folds .. into the root, so a request cannot leave it.
	p := path.Clean("/" + r.URL.Path)
	if p == "/" {
		http.Redirect(w, r, "/"+h.entry, http.StatusFound)
		return
	}
	if hidden(p) {
		http.NotFound(w, r)
		return
	}
	file := filepath.Join(h.root, filepath.FromSlash(p))
	fi, err := os.Stat(file)
	if err != nil || fi.IsDir() {
		// Do not list folders.
		http.NotFound(w, r)
		return
	}
	if !strings.HasSuffix(p, ".md") {
		http.ServeFile(w, r, file)
		return
	}
	src, err := os.ReadFile(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page, err := render(src, path.Base(p))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

// hidden reports whether any part of the path starts with _ or .
// This blocks private notes and dotfiles such as .git.
func hidden(p string) bool {
	for _, name := range strings.Split(p, "/") {
		if strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			return true
		}
	}
	return false
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

var pageTmpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="ko">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
body { max-width: 50rem; margin: 2rem auto; padding: 0 1rem;
  font-family: sans-serif; line-height: 1.7; color: #222; }
a { color: #0b5cad; }
code { background: #f2f2f2; padding: 0 .2em; }
pre { background: #f2f2f2; padding: .8rem; overflow-x: auto; }
pre code { padding: 0; }
table { border-collapse: collapse; }
th, td { border: 1px solid #ccc; padding: .3rem .6rem; }
</style>
</head>
<body>
{{.Body}}
</body>
</html>
`))

// render turns Markdown into a full HTML page.
// name is the file name, used for the page title when the file has none.
func render(src []byte, name string) ([]byte, error) {
	var body bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(&headingIDs{seen: map[string]bool{}}))
	err := md.Convert(src, &body, parser.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	var page bytes.Buffer
	err = pageTmpl.Execute(&page, map[string]any{
		"Title": title(src, name),
		"Body":  template.HTML(body.String()),
	})
	if err != nil {
		return nil, err
	}
	return page.Bytes(), nil
}

// headingIDs makes heading IDs the way GitHub does.
// The goldmark default drops non-ASCII letters such as Korean.
// It keeps letters, digits, - and _, lowercases them, and turns spaces into -.
// A repeated ID gets -1, -2 and so on.
type headingIDs struct {
	seen map[string]bool
}

func (g *headingIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(string(value))) {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	id := b.String()
	if id == "" {
		id = "heading"
	}
	uniq := id
	for i := 1; g.seen[uniq]; i++ {
		uniq = fmt.Sprintf("%s-%d", id, i)
	}
	g.seen[uniq] = true
	return []byte(uniq)
}

func (g *headingIDs) Put(value []byte) {
	g.seen[string(value)] = true
}

// title returns the first # heading of the document.
// Without one, it builds a title from the file name: it drops .md, splits
// words at - and _, and capitalizes each word. read-wiki.md becomes Read Wiki.
func title(src []byte, name string) string {
	for _, line := range strings.Split(string(src), "\n") {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(line[2:])
		}
	}
	words := strings.FieldsFunc(strings.TrimSuffix(name, ".md"), func(r rune) bool {
		return r == '-' || r == '_'
	})
	for i, w := range words {
		r, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(r)) + w[size:]
	}
	return strings.Join(words, " ")
}
