package main

import (
	"bytes"
	"cmp"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
)

const outDir = "public"

// Page is one Markdown file. Everything except Slug, URL and Body comes from the
// "key: value" lines between the --- markers at the top of the file.
type Page struct {
	Title     string // browser tab, and the default for Heading and Caption
	Heading   string // heading at the top of a project page
	Caption   string // text under the thumbnail on the projects page
	Thumbnail string // image on the projects page
	Order     int    // higher numbers come first on the projects page
	Layout    string // which file in templates/ to use; "project" if not set

	Slug string
	URL  string
	Body template.HTML
}

// Raw HTML is allowed in Markdown because all content is our own.
var markdown = goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))

func main() {
	serve := flag.Bool("serve", false, "preview the site, rebuilding on every page load")
	addr := flag.String("addr", "localhost:8080", "address for -serve")
	flag.Parse()

	if err := build(); err != nil {
		log.Fatal(err)
	}
	if !*serve {
		return
	}

	files := http.FileServer(http.Dir(outDir))
	log.Printf("serving http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			if err := build(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})))
}

// build regenerates the whole site. Content is read before the old output is
// removed, so a mistake in a Markdown file leaves the last good build in place.
func build() error {
	pages, err := readDir("content", "/")
	if err != nil {
		return err
	}
	projects, err := readDir("content/projects", "/projects/")
	if err != nil {
		return err
	}
	slices.SortStableFunc(projects, func(a, b Page) int { return cmp.Compare(b.Order, a.Order) })

	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.CopyFS(outDir, os.DirFS("static")); err != nil {
		return err
	}
	for _, p := range slices.Concat(pages, projects) {
		if err := render(p, projects); err != nil {
			return err
		}
	}
	return nil
}

// readDir reads every Markdown file directly inside dir. A file called about.md
// gets the URL base + "about/", except home.md, which is the front page.
func readDir(dir, base string) ([]Page, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var pages []Page
	for _, path := range paths {
		p, err := readPage(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		p.Slug = strings.TrimSuffix(filepath.Base(path), ".md")
		p.URL = base + p.Slug + "/"
		if p.URL == "/home/" {
			p.URL = "/"
		}
		pages = append(pages, p)
	}
	return pages, nil
}

func readPage(path string) (Page, error) {
	p := Page{Layout: "project"}
	src, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	meta, body, closed := strings.Cut(rest, "\n---\n")
	if !ok || !closed {
		return p, errors.New("must start with a block between two --- lines")
	}
	for line := range strings.Lines(meta) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		switch key = strings.TrimSpace(key); key {
		case "title":
			p.Title = value
		case "heading":
			p.Heading = value
		case "caption":
			p.Caption = value
		case "thumbnail":
			p.Thumbnail = value
		case "layout":
			p.Layout = value
		case "order":
			if p.Order, err = strconv.Atoi(value); err != nil {
				return p, fmt.Errorf("order must be a number, not %q", value)
			}
		default:
			return p, fmt.Errorf("unknown key %q", key)
		}
	}
	if p.Title == "" {
		return p, errors.New("missing title")
	}
	p.Heading = cmp.Or(p.Heading, p.Title)
	p.Caption = cmp.Or(p.Caption, p.Title)

	var buf bytes.Buffer
	if err := markdown.Convert([]byte(body), &buf); err != nil {
		return p, err
	}
	p.Body = template.HTML(buf.String())
	return p, nil
}

// render fills in templates/base.html using the page's layout, and saves the
// result as index.html in the directory matching the page's URL.
func render(page Page, projects []Page) error {
	t, err := template.ParseFiles("templates/base.html", "templates/"+page.Layout+".html")
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	data := struct {
		Page
		Projects []Page
	}{page, projects}
	if err := t.Execute(&buf, data); err != nil {
		return err
	}
	dir := filepath.Join(outDir, filepath.FromSlash(page.URL))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.html"), buf.Bytes(), 0o644)
}
