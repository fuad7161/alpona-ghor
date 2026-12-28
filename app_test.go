package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

const testToken = "test-token-test-token-test-token-1234"

// memStorage stands in for Backblaze.
type memStorage struct {
	mu    sync.Mutex
	files map[string][]byte
}

type memFile struct{ *bytes.Reader }

func (memFile) Close() error { return nil }

func (m *memStorage) Put(_ context.Context, key, _ string, r io.Reader, _ int64) error {
	b, err := io.ReadAll(r)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[key] = b
	return err
}
func (m *memStorage) Get(_ context.Context, key string) (*File, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.files[key]
	if !ok {
		return nil, errNotFound
	}
	return &File{memFile{bytes.NewReader(b)}, http.DetectContentType(b), time.Now()}, nil
}
func (m *memStorage) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, key)
	return nil
}
func (m *memStorage) has(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.files[key]
	return ok
}

type site struct {
	*testing.T
	app    *App
	bucket *memStorage
	h      http.Handler
	cookie *http.Cookie
}

// newSite starts with an empty database and the real seed content.
func newSite(t *testing.T) *site {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("run with: make test")
	}
	if !strings.HasSuffix(dsn, "_test") {
		t.Fatal("refusing to empty a database whose name does not end in _test")
	}
	db, err := openDB(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Exec(t.Context(), `TRUNCATE settings, products, categories, slides, sessions, admin_password`); err != nil {
		t.Fatal(err)
	}
	bucket := &memStorage{files: map[string][]byte{}}
	if err := importSeed(t.Context(), db, bucket, "seed"); err != nil {
		t.Fatal(err)
	}
	app := &App{db: db, files: diskCache{bucket, t.TempDir()}, adminToken: testToken}
	return &site{T: t, app: app, bucket: bucket, h: app.routes()}
}

func (s *site) do(method, target string, body io.Reader, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, body)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	if s.cookie != nil {
		r.AddCookie(s.cookie)
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return w
}

func (s *site) get(target string, headers ...string) string {
	s.Helper()
	w := s.do("GET", target, nil, headers...)
	if w.Code != 200 {
		s.Fatalf("GET %s: %d %s", target, w.Code, w.Body)
	}
	return w.Body.String()
}

func (s *site) post(want int, target string, form url.Values) *httptest.ResponseRecorder {
	s.Helper()
	w := s.do("POST", target, strings.NewReader(form.Encode()), "Content-Type", "application/x-www-form-urlencoded")
	if w.Code != want {
		s.Fatalf("POST %s: got %d, want %d: %s %s", target, w.Code, want, w.Header().Get("HX-Trigger"), w.Body)
	}
	return w
}

func (s *site) upload(want int, target, content string) *httptest.ResponseRecorder {
	s.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	f, _ := m.CreateFormFile("file", "x")
	io.WriteString(f, content)
	m.Close()
	w := s.do("POST", target, &b, "Content-Type", m.FormDataContentType())
	if w.Code != want {
		s.Fatalf("upload to %s: got %d, want %d: %s", target, w.Code, want, w.Header().Get("HX-Trigger"))
	}
	return w
}

func (s *site) login() {
	s.Helper()
	w := s.post(303, "/admin/login", url.Values{"password": {testToken}})
	s.cookie = w.Result().Cookies()[0]
}

func (s *site) contains(page string, want ...string) {
	s.Helper()
	for _, x := range want {
		if !strings.Contains(page, x) {
			s.Errorf("missing %q", x)
		}
	}
}

func (s *site) lacks(page string, bad ...string) {
	s.Helper()
	for _, x := range bad {
		if strings.Contains(page, x) {
			s.Errorf("should not contain %q", x)
		}
	}
}

const (
	jpeg = "\xff\xd8\xff\xe0fake-jpeg"
	mp4  = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"
)

func productForm(change ...string) url.Values {
	v := url.Values{"name": {"নতুন শাড়ি"}, "name_en": {"New saree"}, "category": {"saree"}, "price": {"২,৫০০"}, "sizes": {"M, L, M"}, "in_stock": {"on"}}
	for i := 0; i < len(change); i += 2 {
		v.Set(change[i], change[i+1])
	}
	return v
}

// Everything that touches the test database is one test, so runs can't mix.
func TestSite(t *testing.T) {
	for name, test := range map[string]func(*site){
		"storefront": testStorefront, "orders": testOrders, "security": testSecurity, "products": testProducts,
		"settings": testSettings, "collections and slides": testCollections, "password": testPassword, "import": testImport,
	} {
		t.Run(name, func(t *testing.T) { test(newSite(t)) })
	}
}

func testStorefront(s *site) {
	home := s.get("/")
	s.contains(home, "<title>আলপনা ঘর — শাড়ি", "ঐতিহ্যের আলপনা", `data-stat="30">৩০</span>&#43;`, "/media/site/hero-banner-1.jpg", "/media/site/new-collection.gif", "৳ ৩,৪৫০", `href="tel:&#43;8801700000000"`)
	s.lacks(home, "ZgotmplZ", "<no value>")

	// Every picture on every page exists.
	for _, page := range []string{"/", "/?page=shop", "/?page=shop&cat=saree", "/?product=p01"} {
		for _, m := range regexp.MustCompile(`(?:src|poster)="(/(?:media|static)/[^"]+)"`).FindAllStringSubmatch(s.get(page), -1) {
			if w := s.do("HEAD", m[1], nil); w.Code != 200 {
				s.Errorf("%s: %s gives %d", page, m[1], w.Code)
			}
		}
	}

	all := s.get("/?page=shop")
	s.contains(all, "৩৪ টি পোশাক")
	found := s.get("/?page=shop&cat=saree&q=RED&sort=low", "HX-Request", "true", "HX-Target", "shopResults")
	s.contains(found, "<title>", `id="shopTitle" hx-swap-oob="true"`, "লাল কাতান")
	s.lacks(found, "<html", "থ্রি-পিস")

	product := s.get("/?product=p01")
	s.contains(product, `<meta property="og:image" content="http://example.com/media/products/p01/product-01-1.jpg">`, `"priceCurrency":"BDT"`, "১২% ছাড়")
	part := s.get("/?product=p01", "HX-Request", "true", "HX-Boosted", "true")
	s.contains(part, "<title>লাল কাতান", `data-view="product"`)
	s.lacks(part, "<html", "<footer")
	if w := s.do("GET", "/?product=nope", nil); w.Code != 404 || !strings.Contains(w.Body.String(), "noindex") {
		s.Errorf("unknown product: %d", w.Code)
	}
	for from, to := range map[string]string{"/product.html?id=p02": "/?product=p02", "/shop.html?cat=saree": "/?page=shop&cat=saree", "/shop.html": "/?page=shop"} {
		if got := s.do("GET", from, nil).Header().Get("Location"); got != to {
			s.Errorf("%s goes to %q", from, got)
		}
	}
	s.contains(s.get("/sitemap.xml"), "<loc>http://example.com/?product=p34</loc>", "<image:loc>")
	s.contains(s.get("/robots.txt"), "Disallow: /admin")
}

func testOrders(s *site) {
	_, err := s.app.db.Exec(s.Context(), `UPDATE products SET in_stock = false WHERE id = 'p02'`)
	if err != nil {
		s.Fatal(err)
	}
	items := `[{"id":"p01","size":"<b>","qty":2},{"id":"p02","size":"x","qty":1},{"id":"gone","size":"x","qty":1}]`
	bag := s.post(200, "/bag", url.Values{"items": {items}}).Body.String()
	s.contains(bag, "৳ ৬,৯০০", `data-items="[{&#34;id&#34;:&#34;p01&#34;,&#34;size&#34;:&#34;ফ্রি সাইজ&#34;,&#34;qty&#34;:2}]"`)

	order := s.post(200, "/order", url.Values{"items": {items}}).Body.String()
	s.contains(order, "আমি অর্ডার করতে চাই", "মোট: ৳ ৬,৯০০", "https://wa.me/8801700000000?text=")
	direct := s.post(200, "/order", url.Values{"direct": {"1"}, "items": {`[{"id":"p01","size":"","qty":3}]`}}).Body.String()
	s.contains(direct, "http://example.com/?product=p01", "পরিমাণ: ৩", "৳ ১০,৩৫০")
	soldOut := s.post(200, "/order", url.Values{"direct": {"1"}, "items": {`[{"id":"p02","size":"","qty":1}]`}}).Body.String()
	s.contains(soldOut, "আবার কবে পাওয়া যাবে")
	s.post(400, "/bag", url.Values{"items": {"nonsense"}})
	s.post(422, "/order", url.Values{"items": {"[]"}})
}

func testSecurity(s *site) {
	for _, url := range []string{"/admin", "/admin/products", "/admin/products/p01", "/admin/settings/contact", "/admin/account"} {
		if w := s.do("GET", url, nil); w.Code != 303 || w.Header().Get("Location") != "/admin/login" {
			s.Errorf("%s is open: %d", url, w.Code)
		}
	}
	s.post(303, "/admin/products/p01", productForm())
	if w := s.do("DELETE", "/admin/products/p01", nil, "HX-Request", "true"); w.Code != 401 {
		s.Errorf("delete without login: %d", w.Code)
	}
	s.contains(s.get("/?product=p01"), "লাল কাতান") // unchanged
	s.post(401, "/admin/login", url.Values{"password": {"wrong"}})

	s.login()
	for _, page := range []string{"/admin", "/admin/settings/home"} {
		if n := strings.Count(s.get(page), "aria-current"); n != 1 {
			s.Errorf("%s: %d menu items are marked as current", page, n)
		}
	}
	// A form on another website can't use the admin's login.
	w := s.do("POST", "/admin/products/p01/toggle/stock", nil, "Sec-Fetch-Site", "cross-site", "Origin", "https://evil.example")
	if w.Code != 403 {
		s.Errorf("cross-site post: %d", w.Code)
	}
	// The rest of the bucket stays private.
	s.bucket.Put(s.Context(), oldCatalogKey, "", strings.NewReader("[]"), 2)
	for _, key := range []string{oldCatalogKey, "products/../" + oldCatalogKey, "products/%2e%2e/" + oldCatalogKey} {
		if w := s.do("GET", "/media/"+key, nil); w.Code == 200 {
			s.Errorf("%s is public", key)
		}
	}
	s.upload(422, "/admin/upload", "<html><script>alert(1)</script>")

	s.post(204, "/admin/products/p01", productForm("name", `<script>alert(1)</script>`))
	s.lacks(s.get("/?product=p01"), "<script>alert(1)")

	s.post(303, "/admin/logout", nil)
	if w := s.do("GET", "/admin", nil); w.Code != 303 {
		s.Error("still logged in after logging out")
	}
	s.cookie = nil
	for range 10 {
		s.do("POST", "/admin/login", strings.NewReader("password=x"), "Content-Type", "application/x-www-form-urlencoded")
	}
	s.post(429, "/admin/login", url.Values{"password": {testToken}})
}

func testProducts(s *site) {
	s.login()
	s.contains(s.get("/admin/products/new"), `value="p35"`)
	w := s.post(204, "/admin/products", productForm("id", "p35", "badge", "new"))
	if to := w.Header().Get("HX-Redirect"); to != "/admin/products/p35?new=1" {
		s.Errorf("redirect: %q", to)
	}
	s.post(422, "/admin/products", productForm("id", "p35"))
	s.post(422, "/admin/products", productForm("id", "Bad ID"))
	s.post(422, "/admin/products", productForm("id", "p36", "price", "abc"))
	s.post(422, "/admin/products", productForm("id", "p36", "category", "nope"))

	page := s.get("/?product=p35")
	s.contains(page, "৳ ২,৫০০", `data-size="M"`, `data-size="L"`, "emblem-square-cream") // no photo yet
	s.contains(s.get("/"), "নতুন শাড়ি")

	keys := regexp.MustCompile(`/media/(products/p35/[a-z0-9]+\.\w+)`)
	s.upload(200, "/admin/products/p35/media", jpeg)
	s.upload(200, "/admin/products/p35/media", jpeg)
	html := s.upload(200, "/admin/products/p35/media", mp4).Body.String()
	m := keys.FindAllStringSubmatch(html, -1)
	if len(m) != 3 {
		s.Fatalf("want 2 photos and a video, got %v", m)
	}
	first, second, video := m[0][1], m[1][1], m[2][1]
	s.post(200, "/admin/products/p35/media/"+strings.TrimPrefix(second, "products/p35/")+"/main", nil)
	s.contains(s.get("/?product=p35"), `og:image" content="http://example.com/media/`+second, "<video")
	s.post(204, "/admin/products/p35", productForm("price", "99")) // details don't touch the photos
	s.contains(s.get("/?product=p35"), first, second, video, "৳ ৯৯")

	s.upload(200, "/admin/products/p35/media", mp4)
	if s.bucket.has(video) {
		s.Error("the replaced video is still in the bucket")
	}
	if w := s.do("DELETE", "/admin/products/p35/media/"+strings.TrimPrefix(first, "products/p35/"), nil); w.Code != 200 || s.bucket.has(first) {
		s.Errorf("delete photo: %d", w.Code)
	}

	s.post(200, "/admin/products/p35/move/top", nil)
	s.post(200, "/admin/products/p35/move/down", nil)
	products, _ := s.app.db.Products(s.Context())
	if products[0].ID != "p01" || products[1].ID != "p35" || products[2].ID != "p02" {
		s.Errorf("order: %s %s %s", products[0].ID, products[1].ID, products[2].ID)
	}

	s.post(200, "/admin/products/p35/toggle/hidden", nil)
	if w := s.do("GET", "/?product=p35", nil); w.Code != 404 {
		s.Errorf("hidden product is visible: %d", w.Code)
	}
	rows := s.get("/admin/products?q=p35", "HX-Target", "items")
	s.contains(rows, "1 of 35 products", "Hidden")

	if w := s.do("DELETE", "/admin/products/p35", nil); w.Code != 204 || s.bucket.has(second) {
		s.Errorf("delete product: %d", w.Code)
	}
	w = s.do("DELETE", "/admin/products/p34?q=&cat=saree", nil, "HX-Request", "true", "HX-Target", "items") // from the list, which stays filtered
	if w.Code != 200 {
		s.Errorf("delete from the list: %d", w.Code)
	}
	s.contains(w.Body.String(), "5 of 33 products", `hx-delete="/admin/products/p01"`)
	s.lacks(w.Body.String(), "p34")
}

// formOf returns the values a settings page would send when saved unchanged.
func (s *site) formOf(group string) url.Values {
	g, _ := findGroup(group)
	now, err := s.app.db.Settings(s.Context())
	if err != nil {
		s.Fatal(err)
	}
	v := url.Values{}
	for _, set := range g.all() {
		if set.Kind != Toggle || now[set.Key] != "" {
			v.Set(set.Key, now[set.Key])
		}
	}
	return v
}

func testSettings(s *site) {
	s.login()
	before := s.get("/")
	for _, g := range settingGroups { // saving without changes changes nothing
		s.lacks(s.get("/admin/settings/"+g.ID), "ZgotmplZ")
		s.post(204, "/admin/settings/"+g.ID, s.formOf(g.ID))
	}
	if s.get("/") != before {
		s.Error("saving unchanged settings changed the home page")
	}

	contact := s.formOf("contact")
	contact.Set("whatsapp", "+880 1812-345678")
	contact.Set("site_url", "https://alponaghor.com/")
	s.post(204, "/admin/settings/contact", contact)
	s.contains(s.get("/"), "https://wa.me/8801812345678", `<link rel="canonical" href="https://alponaghor.com/">`)
	contact.Set("whatsapp", "call me")
	s.post(422, "/admin/settings/contact", contact)

	home := s.formOf("home")
	home.Del("show_story")
	home.Set("new_heading", "একদম নতুন")
	image := s.upload(200, "/admin/upload", jpeg)
	var up struct{ Key string }
	json.Unmarshal(image.Body.Bytes(), &up)
	old := home.Get("gif_image")
	home.Set("gif_image", up.Key)
	s.post(204, "/admin/settings/home", home)
	page := s.get("/")
	s.contains(page, "একদম নতুন")
	s.lacks(page, "video-box")
	if s.bucket.has(old) || !s.bucket.has(up.Key) {
		s.Error("the replaced picture should be deleted and the new one kept")
	}
	s.post(204, "/admin/settings/home/reset", nil)
	s.contains(s.get("/"), "নতুন সংযোজন", up.Key) // texts are back, the picture stays

	look := s.formOf("brand")
	look.Set("color_maroon", "#123456")
	s.post(204, "/admin/settings/brand", look)
	s.contains(s.get("/"), "<style>:root{--maroon:#123456;}</style>")
	look.Set("color_maroon", "red;}body{display:none")
	s.post(422, "/admin/settings/brand", look)

	menu := s.formOf("menu")
	menu.Set("nav_links", "ঈদ | /?page=shop&cat=saree")
	s.post(204, "/admin/settings/menu", menu)
	s.contains(s.get("/"), `<li><a href="/?page=shop&amp;cat=saree">ঈদ</a></li>`)
	menu.Set("nav_links", "x | javascript:alert(1)")
	s.post(422, "/admin/settings/menu", menu)
}

func testCollections(s *site) {
	s.login()
	s.post(204, "/admin/categories", url.Values{"id": {"hijab"}, "name": {"হিজাব"}})
	s.post(200, "/admin/categories/hijab/move/up", nil)
	s.contains(s.get("/"), "হিজাব", `data-stat="8"`)
	s.post(204, "/admin/categories/hijab", url.Values{"name": {"নতুন হিজাব"}})
	s.contains(s.get("/?page=shop&cat=hijab"), "নতুন হিজাব", "কিছু পাওয়া যায়নি")
	if w := s.do("DELETE", "/admin/categories/saree", nil); w.Code != 422 {
		s.Errorf("deleted a collection that has products: %d", w.Code)
	}
	if w := s.do("DELETE", "/admin/categories/hijab", nil); w.Code != 204 {
		s.Errorf("delete collection: %d", w.Code)
	}

	slides, _ := s.app.db.Slides(s.Context())
	edit := url.Values{"image": {slides[0].Image}, "focus": {"10"}, "focus_mobile": {"20"}, "heading": {"ঈদ মোবারক"}, "button_text": {"দেখুন"}, "button_link": {"/?page=shop&cat=gown"}, "button_style": {"light"}}
	path := "/admin/slides/" + regexp.MustCompile(`/admin/slides/(\d+)`).FindStringSubmatch(s.get("/admin/slides"))[1]
	s.get(path)
	s.post(204, path, edit)
	s.contains(s.get("/"), "ঈদ মোবারক", "--pos:10%;--pos-m:20%")
	edit.Set("image", "")
	s.post(422, path, edit)
	for _, sl := range slides {
		if _, err := s.app.db.Exec(s.Context(), `UPDATE slides SET hidden = true WHERE id = $1`, sl.ID); err != nil {
			s.Fatal(err)
		}
	}
	page := s.get("/") // still a working page
	s.contains(page, "nav--solid", "কালেকশন")
	s.lacks(page, `class="hero"`)
}

func testPassword(s *site) {
	s.login()
	old := s.cookie
	s.post(422, "/admin/account", url.Values{"current": {"nope"}, "new": {"long enough 1"}, "again": {"long enough 1"}})
	s.post(422, "/admin/account", url.Values{"current": {testToken}, "new": {"short"}, "again": {"short"}})
	w := s.post(204, "/admin/account", url.Values{"current": {testToken}, "new": {"long enough 1"}, "again": {"long enough 1"}})
	if got := s.do("GET", "/admin", nil).Code; got != 303 {
		s.Errorf("the old login still works: %d", got)
	}
	s.cookie = w.Result().Cookies()[0]
	s.get("/admin")
	s.cookie = nil
	s.post(401, "/admin/login", url.Values{"password": {testToken}})
	s.post(303, "/admin/login", url.Values{"password": {"long enough 1"}})
	if err := resetPassword(s.Context(), s.app.db); err != nil {
		s.Fatal(err)
	}
	s.cookie = old
	s.post(303, "/admin/login", url.Values{"password": {testToken}})
}

func testImport(s *site) {
	if err := importSeed(s.Context(), s.app.db, s.bucket, "seed"); err == nil {
		s.Error("import ran again over existing content")
	}
	// Products the first version of the API saved in the bucket win over seed/products.json.
	if _, err := s.app.db.Exec(s.Context(), `TRUNCATE settings, products, categories, slides`); err != nil {
		s.Fatal(err)
	}
	s.bucket.files[oldCatalogKey] = []byte(`[{"id":"p01","name":"Edited","category":"saree","price":5,"images":["products/p01/a.jpg"]}]`)
	if err := importSeed(s.Context(), s.app.db, s.bucket, "seed"); err != nil {
		s.Fatal(err)
	}
	products, _ := s.app.db.Products(s.Context())
	if len(products) != 1 || products[0].Name != "Edited" || !products[0].InStock || products[0].Images[0] != "products/p01/a.jpg" {
		s.Errorf("got %+v", products)
	}
}
