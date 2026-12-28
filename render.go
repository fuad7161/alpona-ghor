package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"path"
	"strings"
)

//go:embed static
var static embed.FS

//go:embed templates
var templateFiles embed.FS

// A misspelled setting in a template is an error, not a blank space.
var templates = template.Must(template.New("").Option("missingkey=error").Funcs(template.FuncMap{
	"asset": func(name string) string { return assetURL("static/" + name) },
	"media": mediaURL,
	"icon":  icon,
	"mandala": func(class string) template.HTML {
		return template.HTML(`<svg class="` + template.HTMLEscapeString(class) + `" ` + mandalaBody)
	},
	"base":     path.Base,
	"bn":       bn,
	"add":      func(a, b int) int { return a + b },
	"delay":    delay,
	"join":     strings.Join,
	"on":       func(v string) bool { return v != "" },
	"selected": func(a, b string) template.HTMLAttr { return attr(a == b, "selected") },
	"setting":  func(s Setting, value string) SettingValue { return SettingValue{s, value} },
	"picture": func(name, label, value, help string) SettingValue {
		return SettingValue{Setting{Key: name, Label: label, Kind: Image, Help: help}, value}
	},
	"checked": func(v bool) template.HTMLAttr { return attr(v, "checked") },
}).ParseFS(templateFiles, "templates/shop/*.html", "templates/admin/*.html"))

func attr(on bool, name string) template.HTMLAttr {
	if on {
		return template.HTMLAttr(name)
	}
	return ""
}

// render builds the whole answer first, so an error never leaves half a page.
func (a *App) render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		a.fail(w, err)
		return
	}
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// ---------- files that ship with the program ----------

// Each file's address contains a fingerprint of its content, so browsers can
// keep it forever and still see a new version immediately.
var fingerprints = func() map[string]string {
	out := map[string]string{}
	err := fs.WalkDir(static, "static", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := static.ReadFile(name)
		sum := sha256.Sum256(data)
		out[name] = hex.EncodeToString(sum[:5])
		return err
	})
	if err != nil {
		panic(err)
	}
	return out
}()

func assetURL(name string) string { return "/" + name + "?v=" + fingerprints[name] }

// mediaURL is the address of a picture or video: one from the bucket, or one that ships with the program.
func mediaURL(key string) string {
	switch {
	case key == "":
		return ""
	case strings.HasPrefix(key, "static/"):
		return assetURL(key)
	}
	return "/media/" + key
}

func getStatic(w http.ResponseWriter, r *http.Request) {
	name := path.Join("static", r.PathValue("file"))
	print, ok := fingerprints[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("v") == print {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	http.ServeFileFS(w, r, static, name)
}

// ---------- drawings ----------

var icons = map[string]string{
	"bag":    `<path d="M5 8h14l-1.2 12.1a1 1 0 0 1-1 .9H7.2a1 1 0 0 1-1-.9L5 8Z"/><path d="M9 8V6.5a3 3 0 0 1 6 0V8"/>`,
	"menu":   `<path d="M4 8h16M4 16h10"/>`,
	"close":  `<path d="M6 6l12 12M18 6 6 18"/>`,
	"search": `<circle cx="11" cy="11" r="6.5"/><path d="m20 20-4-4"/>`,
	"right":  `<path d="M5 12h14M13 6l6 6-6 6"/>`,
	"left":   `<path d="M19 12H5M11 6l-6 6 6 6"/>`,
	"eye":    `<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z"/><circle cx="12" cy="12" r="2.8"/>`,
	"plus":   `<path d="M12 5v14M5 12h14"/>`,
	"minus":  `<path d="M5 12h14"/>`,
	"phone":  `<path d="M5 4h3.5l1.8 4.5-2.3 1.4a11 11 0 0 0 6.1 6.1l1.4-2.3L20 15.5V19a1 1 0 0 1-1 1A16 16 0 0 1 4 5a1 1 0 0 1 1-1Z"/>`,
	"truck":  `<path d="M3 6h11v10H3zM14 10h4l3 3v3h-7"/><circle cx="7" cy="17.5" r="1.8"/><circle cx="17.5" cy="17.5" r="1.8"/>`,
	"cash":   `<rect x="3" y="6" width="18" height="12" rx="2"/><circle cx="12" cy="12" r="2.6"/><path d="M6.5 9.5v5M17.5 9.5v5"/>`,
	"swap":   `<path d="M4 9h13l-3-3M20 15H7l3 3"/>`,
	"check":  `<path d="m5 12.5 4.5 4.5L19 7.5"/>`,
	"trash":  `<path d="M5 7h14M10 7V5h4v2M7 7l1 12h8l1-12"/>`,
	"chat":   `<path d="M4 5h16v11H9l-5 4V5Z"/><path d="M8 10h8M8 13h5"/>`,
	"hand":   `<path d="M9 11V5.5a1.5 1.5 0 0 1 3 0V11m0-1.5a1.5 1.5 0 0 1 3 0V11m0-.5a1.5 1.5 0 0 1 3 0V15a6 6 0 0 1-6 6h-.5a6 6 0 0 1-5.2-3L4.5 14.6a1.5 1.5 0 0 1 2.5-1.6L9 15"/>`,
}

func icon(name string) (template.HTML, error) {
	body, ok := icons[name]
	if !ok {
		return "", fmt.Errorf("no icon called %q", name)
	}
	return template.HTML(`<svg class="i" viewBox="0 0 24 24" aria-hidden="true">` + body + `</svg>`), nil
}

// mandalaBody is the round alpona pattern used behind headings and in the loader.
var mandalaBody = func() string {
	var g strings.Builder
	g.WriteString(`viewBox="0 0 200 200" fill="none" stroke="currentColor" stroke-width="1" aria-hidden="true">`)
	for k := range 4 {
		r, n := float64(95-k*20), 12+k*4
		fmt.Fprintf(&g, `<circle cx="100" cy="100" r="%g" />`, r)
		for i := range n {
			a := 2 * math.Pi * float64(i) / float64(n)
			fmt.Fprintf(&g, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="currentColor" stroke="none"/>`, 100+math.Cos(a)*r, 100+math.Sin(a)*r, 3.2-float64(k)*0.6)
		}
	}
	for i := range 16 {
		a := 2 * math.Pi * float64(i) / 16
		p := func(r, d float64) string {
			return fmt.Sprintf("%.1f,%.1f", 100+math.Cos(a+d)*r, 100+math.Sin(a+d)*r)
		}
		fmt.Fprintf(&g, `<path d="M%s Q%s %s Q%s %sZ"/>`, p(35, 0), p(62, -0.28), p(80, 0), p(62, 0.28), p(35, 0))
	}
	return g.String() + `</svg>`
}()
