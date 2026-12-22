// Package web holds the page templates, the static files and the EN/FR translations. They are embedded in the
// executable; with reload, every use reads them again from the given files, so edits on disk show at once.
package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
)

//go:embed templates static translations
var embedded embed.FS

var Embedded fs.FS = embedded

// Langs are the UI languages; each has its file in translations/.
var Langs = []string{"en", "fr"}

type Web struct {
	files   fs.FS
	reload  bool
	version string
	loaded  *assets
}

type assets struct {
	pages        map[string]*template.Template
	translations map[string]map[string]string
}

// New loads the files at once, so a broken template or translation file stops the app at start. The version is the
// app's, which the pages show.
func New(files fs.FS, reload bool, version string) (*Web, error) {
	loaded, err := load(files)
	if err != nil {
		return nil, err
	}
	return &Web{files: files, reload: reload, version: version, loaded: loaded}, nil
}

func (w *Web) assets() (*assets, error) {
	if w.reload {
		return load(w.files)
	}
	return w.loaded, nil
}

// Render executes templates/<page>.html inside templates/layout.html, in the given language.
func (w *Web) Render(out io.Writer, lang, page string, data any) error {
	return w.RenderPart(out, lang, page, "layout", data)
}

// RenderPart executes one template defined in templates/<page>.html, without the layout: a fragment that a live view
// fetches again and swaps in.
func (w *Web) RenderPart(out io.Writer, lang, page, part string, data any) error {
	a, err := w.assets()
	if err != nil {
		return err
	}
	tmpl, ok := a.pages[page]
	if !ok {
		return fmt.Errorf("no page %q", page)
	}
	tmpl, err = tmpl.Clone()
	if err != nil {
		return err
	}
	tmpl.Funcs(template.FuncMap{
		"t":       func(key string, args ...any) (string, error) { return a.translate(lang, key, args...) },
		"lang":    func() string { return lang },
		"version": func() string { return w.version },
	})
	return tmpl.ExecuteTemplate(out, part, data)
}

// Translate gives a key's text with its named placeholders filled from name, value pairs:
// Translate("fr", "contests.delete_text", "name", "Puzzle day").
func (w *Web) Translate(lang, key string, args ...any) (string, error) {
	a, err := w.assets()
	if err != nil {
		return "", err
	}
	return a.translate(lang, key, args...)
}

// Texts gives every text of a language whose key starts with prefix, by key: a page that words things in the browser
// embeds them.
func (w *Web) Texts(lang, prefix string) (map[string]string, error) {
	a, err := w.assets()
	if err != nil {
		return nil, err
	}
	texts, ok := a.translations[lang]
	if !ok {
		return nil, fmt.Errorf("no language %q", lang)
	}
	found := map[string]string{}
	for key, text := range texts {
		if strings.HasPrefix(key, prefix) {
			found[key] = text
		}
	}
	return found, nil
}

// Placeholders names the placeholders of a key's text; false when no text has that key.
func (w *Web) Placeholders(lang, key string) ([]string, bool) {
	a, err := w.assets()
	if err != nil {
		return nil, false
	}
	text, ok := a.translations[lang][key]
	var names []string
	for _, found := range placeholder.FindAllString(text, -1) {
		names = append(names, strings.Trim(found, "{}"))
	}
	return names, ok
}

func (w *Web) Static() http.Handler {
	static, err := fs.Sub(w.files, "static")
	if err != nil {
		panic(err)
	}
	return http.FileServerFS(static)
}

var placeholder = regexp.MustCompile(`\{[a-z_]+\}`)

func (a *assets) translate(lang, key string, args ...any) (string, error) {
	text, ok := a.translations[lang][key]
	if !ok {
		return "", fmt.Errorf("no translation for %q in %q", key, lang)
	}
	if len(args)%2 != 0 {
		return "", fmt.Errorf("%q: placeholder arguments must be name, value pairs", key)
	}
	for i := 0; i < len(args); i += 2 {
		name := "{" + fmt.Sprint(args[i]) + "}"
		if !strings.Contains(text, name) {
			return "", fmt.Errorf("%q in %q has no placeholder %s", key, lang, name)
		}
		text = strings.ReplaceAll(text, name, fmt.Sprint(args[i+1]))
	}
	if missing := placeholder.FindString(text); missing != "" {
		return "", fmt.Errorf("%q in %q: no value for %s", key, lang, missing)
	}
	return text, nil
}

func load(files fs.FS) (*assets, error) {
	a := &assets{pages: map[string]*template.Template{}, translations: map[string]map[string]string{}}
	for _, lang := range Langs {
		data, err := fs.ReadFile(files, "translations/"+lang+".json")
		if err != nil {
			return nil, err
		}
		var texts map[string]string
		if err := json.Unmarshal(data, &texts); err != nil {
			return nil, fmt.Errorf("translations/%s.json: %w", lang, err)
		}
		a.translations[lang] = texts
	}
	names, err := fs.Glob(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	// The funcs are set in Render; parsing only needs them to exist.
	funcs := template.FuncMap{
		"t":       func(string, ...any) (string, error) { return "", nil },
		"lang":    func() string { return "" },
		"version": func() string { return "" },
	}
	for _, name := range names {
		if path.Base(name) == "layout.html" {
			continue
		}
		tmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(files, "templates/layout.html", name)
		if err != nil {
			return nil, err
		}
		a.pages[strings.TrimSuffix(path.Base(name), ".html")] = tmpl
	}
	return a, nil
}
