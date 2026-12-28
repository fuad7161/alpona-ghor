package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/jackc/pgx/v5"
)

// The admin is plain HTML forms sent by htmx. A save answers with "no content"
// plus a message to show; a change to a list answers with the new list.

func (a *App) adminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/login", noStore(a.getLogin))
	mux.HandleFunc("POST /admin/login", noStore(a.postLogin))

	private := func(pattern string, h http.HandlerFunc) { mux.HandleFunc(pattern, noStore(a.admin(h))) }
	private("POST /admin/logout", a.postLogout)
	private("GET /admin", a.getDashboard)

	private("GET /admin/products", a.getProducts)
	private("GET /admin/products/new", a.newProduct)
	private("POST /admin/products", a.createProduct)
	private("GET /admin/products/{id}", a.editProduct)
	private("POST /admin/products/{id}", a.saveProduct)
	private("DELETE /admin/products/{id}", a.deleteProduct)
	private("POST /admin/products/{id}/toggle/{field}", a.toggleProduct)
	private("POST /admin/products/{id}/move/{dir}", a.moveProduct)
	private("POST /admin/products/{id}/media", a.addMedia)
	private("POST /admin/products/{id}/media/{file}/{dir}", a.moveMedia)
	private("DELETE /admin/products/{id}/media/{file}", a.deleteMedia)

	private("GET /admin/categories", a.getCategories)
	private("GET /admin/categories/new", a.newCategory)
	private("POST /admin/categories", a.createCategory)
	private("GET /admin/categories/{id}", a.editCategory)
	private("POST /admin/categories/{id}", a.saveCategory)
	private("DELETE /admin/categories/{id}", a.deleteCategory)
	private("POST /admin/categories/{id}/move/{dir}", a.moveCategory)

	private("GET /admin/slides", a.getSlides)
	private("GET /admin/slides/new", a.newSlide)
	private("POST /admin/slides", a.createSlide)
	private("GET /admin/slides/{id}", a.editSlide)
	private("POST /admin/slides/{id}", a.saveSlide)
	private("DELETE /admin/slides/{id}", a.deleteSlide)
	private("POST /admin/slides/{id}/move/{dir}", a.moveSlide)

	private("GET /admin/settings/{group}", a.getSettings)
	private("POST /admin/settings/{group}", a.saveSettings)
	private("POST /admin/settings/{group}/reset", a.resetSettings)

	private("POST /admin/upload", a.upload)
	private("GET /admin/account", func(w http.ResponseWriter, r *http.Request) { a.page(w, r, "account", "Password", "account", nil) })
	private("POST /admin/account", a.postPassword)
}

func noStore(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Robots-Tag", "noindex")
		next(w, r)
	}
}

// ---------- answers ----------

// userError is a problem the admin can fix; its text is shown to them.
type userError string

func (e userError) Error() string { return string(e) }

func (a *App) problem(w http.ResponseWriter, err error) {
	var u userError
	switch {
	case errors.As(err, &u):
	case errors.Is(err, errNotFound):
		u = "That item no longer exists. Reload the page."
	default:
		log.Print(err)
		trigger(w, map[string]any{"toast": map[string]any{"text": "Something went wrong. Nothing was changed.", "bad": true}})
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	trigger(w, map[string]any{"toast": map[string]any{"text": string(u), "bad": true}})
	w.WriteHeader(http.StatusUnprocessableEntity)
}

// say shows a short message, and may fire other events in the browser.
func say(w http.ResponseWriter, text string, events ...string) {
	m := map[string]any{"toast": map[string]any{"text": text}}
	for _, e := range events {
		m[e] = true
	}
	trigger(w, m)
}

func trigger(w http.ResponseWriter, events map[string]any) {
	data, _ := json.Marshal(events)
	var ascii strings.Builder // headers can't hold Bangla text directly
	for _, r := range string(data) {
		if r < 128 {
			ascii.WriteRune(r)
			continue
		}
		for _, u := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&ascii, `\u%04x`, u)
		}
	}
	w.Header().Set("HX-Trigger", ascii.String())
}

func (a *App) saved(w http.ResponseWriter, err error) {
	if err != nil {
		a.problem(w, err)
		return
	}
	say(w, "Saved. The site shows it now.", "formSaved")
	w.WriteHeader(http.StatusNoContent)
}

func goTo(w http.ResponseWriter, url string) {
	w.Header().Set("HX-Redirect", url)
	w.WriteHeader(http.StatusNoContent)
}

// inList reports whether a button in a list was pressed, so only the list is sent back.
func inList(r *http.Request) bool { return r.Header.Get("HX-Target") == "items" }

type AdminPage struct {
	Title, Active, Body string
	Groups              []Group
	Data                any
}

func (a *App) page(w http.ResponseWriter, r *http.Request, active, title, body string, data any) {
	a.render(w, http.StatusOK, "admin", AdminPage{title, active, body, settingGroups, data})
}

// ---------- dashboard ----------

func (a *App) getDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	products, err1 := a.db.Products(ctx)
	cats, err2 := a.db.Categories(ctx)
	slides, err3 := a.db.Slides(ctx)
	settings, err4 := a.db.Settings(ctx)
	var ownPassword bool
	err5 := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM admin_password)`).Scan(&ownPassword)
	if err := errors.Join(err1, err2, err3, err4, err5); err != nil {
		a.fail(w, err)
		return
	}
	type todo struct{ Text, Link string }
	var todos []todo
	add := func(when bool, text, link string) {
		if when {
			todos = append(todos, todo{text, link})
		}
	}
	defaults := defaultSettings()
	same := func(key string) bool { return settings[key] == defaults[key] }
	add(!ownPassword, "Choose your own admin password", "/admin/account")
	add(same("phone") || same("phone_intl") || same("whatsapp"), "Replace the demo phone and WhatsApp number", "/admin/settings/contact")
	add(same("facebook_page"), "Replace the demo Facebook page", "/admin/settings/contact")
	add(settings["site_url"] == "", "Add your website address once you have a domain", "/admin/settings/contact")
	count := func(keep func(Product) bool) int { return len(filter(products, keep)) }
	noPhoto := count(func(p Product) bool { return len(p.Images) == 0 })
	add(noPhoto > 0, fmt.Sprintf("Add photos to %d products without any", noPhoto), "/admin/products")
	a.page(w, r, "overview", "Overview", "dashboard", map[string]any{
		"Products": len(products), "Categories": len(cats), "Slides": len(slides), "Todos": todos,
		"SoldOut": count(func(p Product) bool { return !p.InStock }), "Hidden": count(func(p Product) bool { return p.Hidden }),
	})
}

// ---------- products ----------

type ProductList struct {
	Items      []Product
	Categories []Category
	Q, Cat     string
	Total      int
}

func (l ProductList) CatName(id string) string {
	for _, c := range l.Categories {
		if c.ID == id {
			return c.Name
		}
	}
	return id
}

// Filtered: moving up and down only makes sense when every product is listed.
func (l ProductList) Filtered() bool { return l.Q != "" || l.Cat != "" }

func (a *App) productList(r *http.Request) (ProductList, error) {
	l := ProductList{Q: strings.TrimSpace(r.FormValue("q")), Cat: r.FormValue("cat")}
	products, err := a.db.Products(r.Context())
	if err != nil {
		return l, err
	}
	if l.Categories, err = a.db.Categories(r.Context()); err != nil {
		return l, err
	}
	l.Total = len(products)
	want := strings.ToLower(l.Q)
	l.Items = filter(products, func(p Product) bool {
		text := strings.ToLower(strings.Join([]string{p.ID, p.Name, p.NameEn, strings.Join(p.Tags, " ")}, " "))
		return (l.Cat == "" || p.Category == l.Cat) && strings.Contains(text, want)
	})
	return l, nil
}

func (a *App) getProducts(w http.ResponseWriter, r *http.Request) {
	l, err := a.productList(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	if r.Header.Get("HX-Target") == "items" {
		a.render(w, http.StatusOK, "product-rows", l)
		return
	}
	a.page(w, r, "products", "Products", "products", l)
}

// productRows answers a button in the list with the updated list.
func (a *App) productRows(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		a.problem(w, err)
		return
	}
	l, err := a.productList(r)
	if err != nil {
		a.problem(w, err)
		return
	}
	a.render(w, http.StatusOK, "product-rows", l)
}

type ProductForm struct {
	P          Product
	New        bool
	Categories []Category
}

func (a *App) newProduct(w http.ResponseWriter, r *http.Request) {
	cats, err := a.db.Categories(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	products, err := a.db.Products(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	last := 0
	for _, p := range products { // suggest the next code: p34 → p35
		if n, err := strconv.Atoi(strings.TrimPrefix(p.ID, "p")); err == nil {
			last = max(last, n)
		}
	}
	p := Product{ID: fmt.Sprintf("p%02d", last+1), InStock: true, Badge: "new", Sizes: []string{freeSize}}
	a.page(w, r, "products", "New product", "product", ProductForm{p, true, cats})
}

func (a *App) editProduct(w http.ResponseWriter, r *http.Request) {
	p, err := one[Product](r.Context(), a.db, `SELECT * FROM products WHERE id = $1`, r.PathValue("id"))
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	cats, err2 := a.db.Categories(r.Context())
	if err := errors.Join(err, err2); err != nil {
		a.fail(w, err)
		return
	}
	a.page(w, r, "products", p.Name, "product", ProductForm{p, false, cats})
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func readProduct(r *http.Request) (Product, error) {
	p := Product{
		Name: field(r, "name"), NameEn: field(r, "name_en"), Category: field(r, "category"), Badge: field(r, "badge"),
		InStock: r.FormValue("in_stock") != "", Hidden: r.FormValue("hidden") != "", Fabric: field(r, "fabric"),
		Sizes: commaList(r, "sizes"), Colors: commaList(r, "colors"), Tags: commaList(r, "tags"),
		Description: field(r, "description"), Care: field(r, "care"),
	}
	if p.Name == "" {
		return p, userError("The product needs a name.")
	}
	if p.Category == "" {
		return p, userError("Choose a collection.")
	}
	if !slices.Contains([]string{"", "new", "hot", "sale"}, p.Badge) {
		return p, userError("Choose a badge from the list.")
	}
	var err error
	if p.Price, err = price(r, "price"); err != nil {
		return p, err
	}
	p.OldPrice, err = price(r, "old_price")
	return p, err
}

func (a *App) createProduct(w http.ResponseWriter, r *http.Request) {
	p, err := readProduct(r)
	p.ID = field(r, "id")
	if err == nil && !validID.MatchString(p.ID) {
		err = userError("The product code can only have small letters a-z, numbers and -.")
	}
	if err == nil {
		err = friendly(insertProduct(r.Context(), a.db, p, true), "That product code is already used.", "That collection no longer exists.")
	}
	if err != nil {
		a.problem(w, err)
		return
	}
	goTo(w, "/admin/products/"+p.ID+"?new=1")
}

func (a *App) saveProduct(w http.ResponseWriter, r *http.Request) {
	p, err := readProduct(r)
	p.ID = r.PathValue("id")
	if err == nil {
		err = friendly(updateProduct(r.Context(), a.db, p), "", "That collection no longer exists.")
	}
	a.saved(w, err)
}

func (a *App) deleteProduct(w http.ResponseWriter, r *http.Request) {
	p, err := one[Product](r.Context(), a.db, `DELETE FROM products WHERE id = $1 RETURNING *`, r.PathValue("id"))
	if err != nil {
		a.problem(w, err)
		return
	}
	a.removeFiles(r.Context(), append(p.Images, p.Video)...)
	if inList(r) {
		a.productRows(w, r, nil)
		return
	}
	goTo(w, "/admin/products")
}

func (a *App) toggleProduct(w http.ResponseWriter, r *http.Request) {
	column, ok := map[string]string{"stock": "in_stock", "hidden": "hidden"}[r.PathValue("field")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.productRows(w, r, changed(a.db.Exec(r.Context(), `UPDATE products SET `+column+` = NOT `+column+` WHERE id = $1`, r.PathValue("id"))))
}

func (a *App) moveProduct(w http.ResponseWriter, r *http.Request) {
	a.productRows(w, r, a.db.move(r.Context(), "products", r.PathValue("id"), r.PathValue("dir")))
}

// ---------- product photos and video ----------

func (a *App) mediaChanged(w http.ResponseWriter, p Product, err error) {
	if err != nil {
		a.problem(w, err)
		return
	}
	a.render(w, http.StatusOK, "product-media", p)
}

// addMedia stores one file. Photos are added at the end; a video replaces the old one.
func (a *App) addMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := one[Product](r.Context(), a.db, `SELECT * FROM products WHERE id = $1`, id); err != nil {
		a.problem(w, err)
		return
	}
	key, contentType, err := a.receive(w, r, "products/"+id)
	if err != nil {
		a.problem(w, err)
		return
	}
	old := ""
	p, err := a.db.editProductMedia(r.Context(), id, func(p *Product) error {
		if contentType == "video/mp4" {
			old, p.Video = p.Video, key
		} else {
			p.Images = append(p.Images, key)
		}
		return nil
	})
	if err != nil {
		old = key // the upload isn't used by anything
	}
	a.removeFiles(r.Context(), old)
	a.mediaChanged(w, p, err)
}

func findImage(p *Product, file string) int {
	return slices.IndexFunc(p.Images, func(key string) bool { return path.Base(key) == file })
}

func (a *App) moveMedia(w http.ResponseWriter, r *http.Request) {
	p, err := a.db.editProductMedia(r.Context(), r.PathValue("id"), func(p *Product) error {
		from := findImage(p, r.PathValue("file"))
		if from < 0 {
			return errNotFound
		}
		to := from
		switch r.PathValue("dir") {
		case "main":
			to = 0
		case "left":
			to = max(0, from-1)
		case "right":
			to = min(len(p.Images)-1, from+1)
		}
		key := p.Images[from]
		p.Images = slices.Insert(slices.Delete(p.Images, from, from+1), to, key)
		return nil
	})
	a.mediaChanged(w, p, err)
}

func (a *App) deleteMedia(w http.ResponseWriter, r *http.Request) {
	file, key := r.PathValue("file"), ""
	p, err := a.db.editProductMedia(r.Context(), r.PathValue("id"), func(p *Product) error {
		if p.Video != "" && path.Base(p.Video) == file {
			key, p.Video = p.Video, ""
			return nil
		}
		i := findImage(p, file)
		if i < 0 {
			return errNotFound
		}
		key = p.Images[i]
		p.Images = slices.Delete(p.Images, i, i+1)
		return nil
	})
	if err == nil {
		a.removeFiles(r.Context(), key)
	}
	a.mediaChanged(w, p, err)
}

// ---------- categories ----------

func (a *App) getCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := a.db.Categories(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	a.page(w, r, "categories", "Collections", "categories", cats)
}

func (a *App) categoryRows(w http.ResponseWriter, r *http.Request, err error) {
	cats, err2 := a.db.Categories(r.Context())
	if err := errors.Join(err, err2); err != nil {
		a.problem(w, err)
		return
	}
	a.render(w, http.StatusOK, "category-rows", cats)
}

type CategoryForm struct {
	C   Category
	New bool
}

func (a *App) newCategory(w http.ResponseWriter, r *http.Request) {
	a.page(w, r, "categories", "New collection", "category", CategoryForm{New: true})
}

func (a *App) editCategory(w http.ResponseWriter, r *http.Request) {
	c, err := one[Category](r.Context(), a.db, `SELECT * FROM categories WHERE id = $1`, r.PathValue("id"))
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.page(w, r, "categories", c.Name, "category", CategoryForm{C: c})
}

func readCategory(r *http.Request) (Category, error) {
	c := Category{Name: field(r, "name"), NameEn: field(r, "name_en"), Note: field(r, "note"),
		PriceText: field(r, "price_text"), Image: field(r, "image"), Description: field(r, "description")}
	if c.Name == "" {
		return c, userError("The collection needs a name.")
	}
	return c, checkMedia(c.Image)
}

func (a *App) createCategory(w http.ResponseWriter, r *http.Request) {
	c, err := readCategory(r)
	c.ID = field(r, "id")
	if err == nil && !validID.MatchString(c.ID) {
		err = userError("The collection ID can only have small letters a-z, numbers and -.")
	}
	if err == nil {
		err = friendly(insertCategory(r.Context(), a.db, c), "That collection ID is already used.", "")
	}
	if err != nil {
		a.problem(w, err)
		return
	}
	goTo(w, "/admin/categories")
}

func (a *App) saveCategory(w http.ResponseWriter, r *http.Request) {
	c, err := readCategory(r)
	c.ID = r.PathValue("id")
	a.saveReplacing(w, r, err, `SELECT image FROM categories WHERE id = $1 FOR UPDATE`, c.ID, c.Image,
		func(tx pgx.Tx) error { return updateCategory(r.Context(), tx, c) })
}

func (a *App) deleteCategory(w http.ResponseWriter, r *http.Request) {
	c, err := one[Category](r.Context(), a.db, `DELETE FROM categories WHERE id = $1 RETURNING *`, r.PathValue("id"))
	if err != nil {
		a.problem(w, friendly(err, "", "This collection still has products. Move or delete them first."))
		return
	}
	a.dropUnused(r.Context(), c.Image)
	if inList(r) {
		a.categoryRows(w, r, nil)
		return
	}
	goTo(w, "/admin/categories")
}

func (a *App) moveCategory(w http.ResponseWriter, r *http.Request) {
	a.categoryRows(w, r, a.db.move(r.Context(), "categories", r.PathValue("id"), r.PathValue("dir")))
}

// ---------- hero slides ----------

func (a *App) getSlides(w http.ResponseWriter, r *http.Request) {
	slides, err := a.db.Slides(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	a.page(w, r, "slides", "Hero slides", "slides", slides)
}

func (a *App) slideRows(w http.ResponseWriter, r *http.Request, err error) {
	slides, err2 := a.db.Slides(r.Context())
	if err := errors.Join(err, err2); err != nil {
		a.problem(w, err)
		return
	}
	a.render(w, http.StatusOK, "slide-rows", slides)
}

type SlideForm struct {
	S          Slide
	New        bool
	Categories []Category
}

func (a *App) slideForm(w http.ResponseWriter, r *http.Request, title string, s Slide, isNew bool) {
	cats, err := a.db.Categories(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	a.page(w, r, "slides", title, "slide", SlideForm{s, isNew, cats})
}

func (a *App) newSlide(w http.ResponseWriter, r *http.Request) {
	a.slideForm(w, r, "New slide", Slide{Focus: 60, FocusMobile: 60, ButtonLink: "/?page=shop", ButtonStyle: "light"}, true)
}

func slideID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id // 0 never exists
}

func (a *App) editSlide(w http.ResponseWriter, r *http.Request) {
	s, err := one[Slide](r.Context(), a.db, `SELECT * FROM slides WHERE id = $1`, slideID(r))
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.slideForm(w, r, "Edit slide", s, false)
}

func readSlide(r *http.Request) (Slide, error) {
	s := Slide{Hidden: r.FormValue("hidden") != "", Light: r.FormValue("light") != "", Image: field(r, "image"), Alt: field(r, "alt"),
		Kicker: field(r, "kicker"), Heading: field(r, "heading"), Script: field(r, "script"),
		ButtonText: field(r, "button_text"), ButtonLink: field(r, "button_link"), ButtonStyle: field(r, "button_style")}
	var err1, err2 error
	s.Focus, err1 = strconv.Atoi(r.FormValue("focus"))
	s.FocusMobile, err2 = strconv.Atoi(r.FormValue("focus_mobile"))
	switch {
	case s.Image == "":
		return s, userError("Upload a picture for the slide.")
	case errors.Join(err1, err2) != nil || s.Focus < 0 || s.Focus > 100 || s.FocusMobile < 0 || s.FocusMobile > 100:
		return s, userError("The focus must be between 0 and 100.")
	case s.ButtonStyle != "light" && s.ButtonStyle != "primary":
		return s, userError("Choose a button style.")
	case s.ButtonText != "" && !validLink(s.ButtonLink):
		return s, userError("The button link must start with / or https://")
	}
	return s, checkMedia(s.Image)
}

func (a *App) createSlide(w http.ResponseWriter, r *http.Request) {
	s, err := readSlide(r)
	if err == nil {
		err = insertSlide(r.Context(), a.db, s)
	}
	if err != nil {
		a.problem(w, err)
		return
	}
	goTo(w, "/admin/slides")
}

func (a *App) saveSlide(w http.ResponseWriter, r *http.Request) {
	s, err := readSlide(r)
	s.ID = slideID(r)
	a.saveReplacing(w, r, err, `SELECT image FROM slides WHERE id = $1 FOR UPDATE`, s.ID, s.Image,
		func(tx pgx.Tx) error { return updateSlide(r.Context(), tx, s) })
}

func (a *App) deleteSlide(w http.ResponseWriter, r *http.Request) {
	s, err := one[Slide](r.Context(), a.db, `DELETE FROM slides WHERE id = $1 RETURNING *`, slideID(r))
	if err != nil {
		a.problem(w, err)
		return
	}
	a.dropUnused(r.Context(), s.Image)
	if inList(r) {
		a.slideRows(w, r, nil)
		return
	}
	goTo(w, "/admin/slides")
}

func (a *App) moveSlide(w http.ResponseWriter, r *http.Request) {
	a.slideRows(w, r, a.db.move(r.Context(), "slides", r.PathValue("id"), r.PathValue("dir")))
}

// ---------- settings ----------

// SettingValue is one input on a form.
type SettingValue struct {
	Setting
	Value string
}

type SettingsForm struct {
	Group
	Values map[string]string
}

func (a *App) getSettings(w http.ResponseWriter, r *http.Request) {
	g, ok := findGroup(r.PathValue("group"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	values, err := a.db.Settings(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	a.page(w, r, g.ID, g.Title, "settings", SettingsForm{g, values})
}

func (a *App) saveSettings(w http.ResponseWriter, r *http.Request) {
	g, ok := findGroup(r.PathValue("group"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	old, err := a.db.Settings(ctx)
	if err != nil {
		a.problem(w, err)
		return
	}
	if err := r.ParseForm(); err != nil {
		a.problem(w, userError("The form could not be read."))
		return
	}
	next := map[string]string{}
	for _, s := range g.all() {
		if !r.PostForm.Has(s.Key) && s.Kind != Toggle { // an unticked box is simply not sent
			a.problem(w, userError("The form was incomplete. Reload the page and try again."))
			return
		}
		v, err := s.clean(r.PostForm.Get(s.Key))
		if err != nil {
			a.problem(w, userError(err.Error()))
			return
		}
		next[s.Key] = v
	}
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		for key, v := range next {
			if v != old[key] {
				if err := saveSetting(ctx, tx, key, v); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err == nil {
		a.dropReplaced(ctx, g, old, next)
	}
	a.saved(w, err)
}

// resetSettings puts the texts and colours of a page back to how the site came. Uploaded pictures stay.
func (a *App) resetSettings(w http.ResponseWriter, r *http.Request) {
	g, ok := findGroup(r.PathValue("group"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	var keys []string
	for _, s := range g.all() {
		if s.Kind != Image && s.Kind != Video {
			keys = append(keys, s.Key)
		}
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM settings WHERE key = ANY($1)`, keys); err != nil {
		a.problem(w, err)
		return
	}
	goTo(w, "/admin/settings/"+g.ID)
}

func (a *App) dropReplaced(ctx context.Context, g Group, old, next map[string]string) {
	for _, s := range g.all() {
		if (s.Kind == Image || s.Kind == Video) && old[s.Key] != next[s.Key] {
			a.dropUnused(ctx, old[s.Key])
		}
	}
}

// ---------- pictures for settings, collections and slides ----------

// upload stores a file and returns its key. The form it belongs to saves the key.
func (a *App) upload(w http.ResponseWriter, r *http.Request) {
	key, _, err := a.receive(w, r, "site")
	if err != nil {
		a.problem(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"key": key, "url": mediaURL(key)})
}

// saveReplacing saves a row and then deletes the picture it had before, if that changed.
func (a *App) saveReplacing(w http.ResponseWriter, r *http.Request, err error, oldImage string, id any, image string, save func(pgx.Tx) error) {
	if err != nil {
		a.problem(w, err)
		return
	}
	var old string
	err = pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), oldImage, id).Scan(&old); errors.Is(err, pgx.ErrNoRows) {
			return errNotFound
		} else if err != nil {
			return err
		}
		return save(tx)
	})
	if err == nil && old != image {
		a.dropUnused(r.Context(), old)
	}
	a.saved(w, err)
}

// dropUnused deletes a replaced picture from the bucket, unless something still shows it.
func (a *App) dropUnused(ctx context.Context, key string) {
	var used bool
	err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM settings WHERE value = $1) OR EXISTS (SELECT 1 FROM categories WHERE image = $1)
		OR EXISTS (SELECT 1 FROM slides WHERE image = $1) OR EXISTS (SELECT 1 FROM products WHERE video = $1 OR $1 = ANY(images))`, key).Scan(&used)
	if err != nil || used {
		return
	}
	a.removeFiles(ctx, key)
}

func checkMedia(key string) error {
	if key != "" && !validMedia(key) {
		return userError("Upload the picture again.")
	}
	return nil
}

// ---------- reading forms ----------

func field(r *http.Request, name string) string {
	return strings.TrimSpace(strings.ReplaceAll(r.PostFormValue(name), "\r\n", "\n"))
}

func commaList(r *http.Request, name string) []string {
	out := []string{}
	for _, v := range strings.Split(field(r, name), ",") {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// price accepts 3450, 3,450 and Bangla digits. Empty means 0 for the old price.
func price(r *http.Request, name string) (int, error) {
	v := strings.NewReplacer(",", "", " ", "", "৳", "", "০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9").Replace(field(r, name))
	if v == "" && name == "old_price" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 100_000_000 {
		return 0, userError("Write the price as a whole number, like 3450.")
	}
	return n, nil
}

// friendly turns the two database errors an admin can cause into plain words.
func friendly(err error, duplicate, missing string) error {
	switch {
	case pgCode(err) == codeDuplicate && duplicate != "":
		return userError(duplicate)
	case pgCode(err) == codeForeignKey && missing != "":
		return userError(missing)
	}
	return err
}
