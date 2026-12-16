package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) *handler {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"index.md":     "# 안내\n\n[Guide](guide.md)\n\n## 첫날 할 일\n\n## 첫날 할 일\n\n주소 (https://example.com) 에\n",
		"guide.md":     "# Guide\n",
		"img.txt":      "plain",
		"_notes/a.md":  "# secret\n",
		".git/config":  "secret",
		"sub/inner.md": "# inner\n",
	}
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		err := os.MkdirAll(filepath.Dir(p), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(p, []byte(body), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}
	return &handler{root: root, entry: "index.md"}
}

func get(h http.Handler, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
	return rec
}

func TestRootRedirectsToEntry(t *testing.T) {
	rec := get(newTestHandler(t), "/")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/index.md" {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRenderMarkdown(t *testing.T) {
	rec := get(newTestHandler(t), "/index.md")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"<title>안내</title>",
		`<a href="guide.md">Guide</a>`,
		`<a href="https://example.com">https://example.com</a>`,
		`id="첫날-할-일"`,
		`id="첫날-할-일-1"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in:\n%s", want, body)
		}
	}
}

func TestServeOtherFiles(t *testing.T) {
	rec := get(newTestHandler(t), "/img.txt")
	if rec.Code != http.StatusOK || rec.Body.String() != "plain" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestBlocked(t *testing.T) {
	h := newTestHandler(t)
	for _, url := range []string{
		"/_notes/a.md",
		"/.git/config",
		"/sub",
		"/../index.md/../../etc/passwd",
		"/missing.md",
	} {
		rec := get(h, url)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: got %d", url, rec.Code)
		}
	}
}

func TestTitle(t *testing.T) {
	for _, c := range []struct{ src, name, want string }{
		{"# 안내\n", "index.md", "안내"},
		{"text\n", "read-wiki.md", "Read Wiki"},
		{"text\n", "read_wiki.md", "Read Wiki"},
		{"text\n", "onboarding.md", "Onboarding"},
	} {
		got := title([]byte(c.src), c.name)
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.name, got, c.want)
		}
	}
}
