package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/sync/errgroup"
)

const freeSize = "ফ্রি সাইজ"

// Shop is everything a storefront page needs, read fresh for each request so
// that a change in the admin shows on the next page view.
type Shop struct {
	S    map[string]string // settings
	Cats []Category
	All  []Product // visible products only
	Base string    // site address ending in "/", for shared links
}

func (a *App) loadShop(r *http.Request) (*Shop, error) {
	// Asked at the same time, because the database may be far away.
	var settings map[string]string
	var cats []Category
	var products []Product
	jobs, ctx := errgroup.WithContext(r.Context())
	jobs.Go(func() (err error) { settings, err = a.db.Settings(ctx); return })
	jobs.Go(func() (err error) { cats, err = a.db.Categories(ctx); return })
	jobs.Go(func() (err error) { products, err = a.db.Products(ctx); return })
	if err := jobs.Wait(); err != nil {
		return nil, err
	}
	products = slices.DeleteFunc(products, func(p Product) bool { return p.Hidden })
	for i := range products {
		p := &products[i]
		if len(p.Images) == 0 {
			p.Images = []string{settings["no_photo"]}
		}
		if len(p.Sizes) == 0 {
			p.Sizes = []string{freeSize}
		}
	}
	base := settings["site_url"]
	if base == "" {
		base = "http://" + r.Host
		if isHTTPS(r) {
			base = "https://" + r.Host
		}
	}
	return &Shop{S: settings, Cats: cats, All: products, Base: strings.TrimRight(base, "/") + "/"}, nil
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

// ---------- values used by the templates ----------

func (s *Shop) Money(n int) string { return s.S["currency"] + " " + bn(groupIndian(n)) }

func (s *Shop) Find(id string) *Product {
	if i := slices.IndexFunc(s.All, func(p Product) bool { return p.ID == id }); i >= 0 {
		return &s.All[i]
	}
	return nil
}

func (s *Shop) Cat(id string) Category {
	if i := slices.IndexFunc(s.Cats, func(c Category) bool { return c.ID == id }); i >= 0 {
		return s.Cats[i]
	}
	return Category{}
}

func (s *Shop) Abs(path string) string { return s.Base + strings.TrimPrefix(path, "/") }

func (s *Shop) Wa(text string) string {
	link := "https://wa.me/" + s.S["whatsapp"]
	if text != "" {
		link += "?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
	}
	return link
}
func (s *Shop) WaAsk() string {
	return s.Wa(strings.ReplaceAll(s.S["msg_ask"], "{shop}", s.S["brand_bn"]))
}
func (s *Shop) Messenger() string { return "https://m.me/" + url.PathEscape(s.S["facebook_page"]) }
func (s *Shop) Facebook() string {
	return "https://facebook.com/" + url.PathEscape(s.S["facebook_page"])
}
func (s *Shop) Tel() template.URL {
	if !validPhone.MatchString(s.S["phone_intl"]) {
		return ""
	}
	return template.URL("tel:+" + s.S["phone_intl"])
}
func (s *Shop) Year() string { return bn(strconv.Itoa(time.Now().Year())) }
func (s *Shop) DeliveryDetails() string {
	return strings.ReplaceAll(s.S["delivery_details"], "{delivery_note}", s.S["delivery_note"])
}

// Theme overrides the colours of style.css, but only the ones changed in the admin.
func (s *Shop) Theme() template.CSS {
	var css strings.Builder
	group, _ := findGroup("brand")
	for _, set := range group.all() {
		if v := s.S[set.Key]; set.Kind == Color && v != set.Default && validColor.MatchString(v) {
			name := strings.ReplaceAll(strings.TrimPrefix(set.Key, "color_"), "_", "-")
			fmt.Fprintf(&css, "--%s:%s;", name, v)
		}
	}
	if css.Len() == 0 {
		return ""
	}
	return template.CSS(":root{" + css.String() + "}")
}

type Link struct{ Text, URL string }

func (s *Shop) Links(key string) []Link {
	var out []Link
	for _, line := range strings.Split(s.S[key], "\n") {
		if text, link, ok := strings.Cut(line, "|"); ok {
			out = append(out, Link{strings.TrimSpace(text), strings.TrimSpace(link)})
		}
	}
	return out
}

func (s *Shop) Lines(key string) []string {
	return slices.DeleteFunc(strings.Split(s.S[key], "\n"), func(l string) bool { return strings.TrimSpace(l) == "" })
}

func (s *Shop) number(key string) int {
	n, _ := strconv.Atoi(s.S[key])
	return n
}

// Stat is one figure on the home page. Count is set when the number can count up.
type Stat struct{ Count, Value, Rest, Unit, Label string }

var statNumber = regexp.MustCompile(`^(\d+)(.*)$`)

func (s *Shop) Stats() []Stat {
	products := len(s.All)
	if products >= 20 {
		products = products / 10 * 10 // "30+", not "34+"
	}
	fill := strings.NewReplacer("{products}", strconv.Itoa(products), "{categories}", strconv.Itoa(len(s.Cats)))
	var out []Stat
	for i := 1; i <= 4; i++ {
		k := fmt.Sprintf("stat%d_", i)
		st := Stat{Unit: s.S[k+"unit"], Label: s.S[k+"label"]}
		v := fill.Replace(s.S[k+"value"])
		if v == "" && st.Label == "" {
			continue
		}
		if m := statNumber.FindStringSubmatch(v); m != nil {
			st.Count, st.Value, st.Rest = m[1], bn(m[1]), bn(m[2])
		} else {
			st.Value = bn(v)
		}
		out = append(out, st)
	}
	return out
}

func (p Product) Off() int {
	if p.OldPrice <= p.Price {
		return 0
	}
	return int((1-float64(p.Price)/float64(p.OldPrice))*100 + 0.5)
}

func (p Product) Link() string { return "/?product=" + url.QueryEscape(p.ID) }
func (p Product) Code() string { return strings.ToUpper(p.ID) }
func (p Product) Alt(i int) string {
	alt := p.Name
	if p.NameEn != "" {
		alt += " (" + p.NameEn + ")"
	}
	if i > 0 {
		alt += " — ছবি " + bn(strconv.Itoa(i+1))
	}
	return alt
}

func (c Category) Link() string { return "/?page=shop&cat=" + url.QueryEscape(c.ID) }

// Card is a product shown in a grid or a sliding row.
type Card struct {
	*Shop
	P     Product
	Delay string
}

func (s *Shop) cards(products []Product, limit int) []Card {
	var out []Card
	for i, p := range products[:min(limit, len(products))] {
		out = append(out, Card{s, p, delay(i % 4)})
	}
	return out
}

func (c Card) Badge() string {
	switch {
	case !c.P.InStock:
		return c.S["badge_out"]
	case c.P.Badge == "sale" && c.P.Off() > 0:
		return "-" + bn(strconv.Itoa(c.P.Off())) + "%"
	case c.P.Badge != "":
		return c.S["badge_"+c.P.Badge]
	}
	return ""
}

func (c Card) BadgeClass() string {
	if !c.P.InStock {
		return "out"
	}
	return c.P.Badge
}

func filter(list []Product, keep func(Product) bool) []Product {
	var out []Product
	for _, p := range list {
		if keep(p) {
			out = append(out, p)
		}
	}
	return out
}

// ---------- pages ----------

type Page struct {
	*Shop
	View                                 string // home, shop or product
	Title, Description, Image, URL, Type string
	NoIndex                              bool
	LD                                   map[string]any // structured data for Google

	// home
	Slides    []Slide
	Peeks     []*Peek
	New, Best []Card
	// shop
	CatID, Query, Sort, Heading, Intro, Count string
	List                                      []Card
	// product
	P       *Product
	Cat     Category
	Related []Card
}

// getPage serves the three views. They share the address "/" so that links
// shared from the old site keep working.
func (a *App) getPage(w http.ResponseWriter, r *http.Request) {
	shop, err := a.loadShop(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	q := r.URL.Query()
	pg := &Page{Shop: shop, Type: "website", Image: shop.S["seo_image"]}
	status := http.StatusOK
	switch {
	case q.Has("product"):
		if !pg.product(q.Get("product")) {
			status = http.StatusNotFound
		}
	case q.Get("page") == "shop" || q.Has("cat"):
		pg.shop(q)
	default:
		if pg.Slides, err = a.db.Slides(r.Context()); err != nil {
			a.fail(w, err)
			return
		}
		pg.home()
	}
	if utf8.RuneCountInString(pg.Description) > 300 {
		pg.Description = string([]rune(pg.Description)[:300])
	}

	// htmx asks for only the part of the page that changes.
	h := w.Header()
	h.Add("Vary", "HX-Boosted, HX-Target, HX-History-Restore-Request")
	name := "layout"
	switch {
	case r.Header.Get("HX-History-Restore-Request") == "true":
	case r.Header.Get("HX-Target") == "shopResults" && pg.View == "shop":
		name = "results"
		h.Set("HX-Replace-Url", pg.shopLink())
	case r.Header.Get("HX-Boosted") == "true":
		name = "view"
		if status == http.StatusNotFound {
			status = http.StatusOK // htmx ignores error pages
		}
	}
	h.Set("Cache-Control", "no-cache")
	a.render(w, status, name, pg)
}

func (pg *Page) home() {
	s := pg.Shop
	pg.View = "home"
	pg.Title = s.S["seo_title"]
	if pg.Title == "" {
		pg.Title = s.S["brand_bn"] + " — " + s.S["tagline"]
	}
	pg.Description, pg.URL = s.S["seo_description"], s.Base
	pg.Slides = slices.DeleteFunc(pg.Slides, func(sl Slide) bool { return sl.Hidden })
	pg.Peeks = s.peeks(pg.Slides)

	// Sold-out products are kept off the home page.
	badge := func(want string) []Product {
		return filter(s.All, func(p Product) bool { return p.InStock && p.Badge == want })
	}
	pg.New = s.cards(append(badge("new"), badge("sale")...), s.number("new_count"))
	pg.Best = s.cards(append(badge("hot"), badge("")...), s.number("best_count"))

	pg.LD = s.graph(map[string]any{
		"@type": "WebSite", "@id": s.Base + "#website", "name": s.S["brand_bn"], "alternateName": s.S["brand_en"], "url": s.Base, "inLanguage": "bn",
		"potentialAction": map[string]any{"@type": "SearchAction", "target": s.Abs("?page=shop&q={search_term_string}"), "query-input": "required name=search_term_string"},
	})
}

// Peek is the small product card that floats over a hero slide.
type Peek struct {
	Href  string `json:"href"`
	Name  string `json:"name"`
	Price string `json:"price"`
	Image string `json:"image"`
}

// peeks picks a product for each slide from the collection its button links to.
func (s *Shop) peeks(all []Slide) []*Peek {
	used := map[string]bool{}
	out := make([]*Peek, len(all))
	for i, slide := range all {
		cat := ""
		if u, err := url.Parse(slide.ButtonLink); err == nil {
			cat = u.Query().Get("cat")
		}
		pool := filter(s.All, func(p Product) bool { return p.InStock && (cat == "" || p.Category == cat) })
		var ranked []Product
		for _, b := range []string{"hot", "new"} {
			ranked = append(ranked, filter(pool, func(p Product) bool { return p.Badge == b })...)
		}
		ranked = append(ranked, pool...)
		if len(ranked) == 0 {
			continue
		}
		p := ranked[max(0, slices.IndexFunc(ranked, func(p Product) bool { return !used[p.ID] }))]
		used[p.ID] = true
		out[i] = &Peek{p.Link(), p.Name, s.Money(p.Price), mediaURL(p.Images[0])}
	}
	return out
}

func (pg *Page) shop(q url.Values) {
	s := pg.Shop
	pg.View, pg.Query, pg.Sort = "shop", strings.TrimSpace(q.Get("q")), q.Get("sort")
	pg.Cat = s.Cat(q.Get("cat"))
	pg.CatID = pg.Cat.ID // empty when showing everything

	inCat := filter(s.All, func(p Product) bool { return pg.CatID == "" || p.Category == pg.CatID })
	found := inCat
	if want := strings.ToLower(pg.Query); want != "" {
		found = filter(inCat, func(p Product) bool {
			c := s.Cat(p.Category)
			text := strings.Join([]string{p.Name, p.NameEn, c.Name, c.NameEn, p.Fabric, strings.Join(p.Colors, " "), strings.Join(p.Tags, " "), p.ID}, " ")
			return strings.Contains(strings.ToLower(text), want)
		})
	}
	found = slices.Clone(found)
	first := func(a, b bool) int { // true sorts before false
		if a == b {
			return 0
		}
		if a {
			return -1
		}
		return 1
	}
	slices.SortStableFunc(found, func(a, b Product) int {
		if c := first(a.InStock, b.InStock); c != 0 { // sold-out products go last
			return c
		}
		switch pg.Sort {
		case "low":
			return a.Price - b.Price
		case "high":
			return b.Price - a.Price
		case "new":
			return first(a.Badge == "new", b.Badge == "new")
		}
		return 0
	})
	pg.List = s.cards(found, len(found))
	pg.Count = strings.ReplaceAll(s.S["shop_count"], "{n}", bn(strconv.Itoa(len(found))))

	crumbs := [][2]string{{"হোম", s.Base}, {s.S["shop_heading"], s.Abs("?page=shop")}}
	if pg.CatID == "" {
		pg.Heading = s.S["shop_heading"]
		pg.Title = s.S["seo_shop_title"] + " | " + s.S["brand_bn"]
		pg.Description = s.S["seo_shop_description"]
		pg.URL = s.Abs("?page=shop")
	} else {
		c := pg.Cat
		pg.Heading, pg.Intro = c.Name, c.Description
		pg.Title = c.Name
		if c.NameEn != "" {
			pg.Title += " (" + c.NameEn + ")"
		}
		pg.Title += " — দাম ও কালেকশন | " + s.S["brand_bn"]
		pg.Description = c.Description
		if pg.Description == "" {
			pg.Description = c.Name
		}
		if c.PriceText != "" {
			pg.Description += " দাম " + c.PriceText + "।"
		}
		pg.Description += " " + s.S["delivery_note"] + "।"
		pg.URL = s.Abs(c.Link())
		if c.Image != "" {
			pg.Image = c.Image
		}
		crumbs = append(crumbs, [2]string{c.Name, pg.URL})
	}
	items := []any{}
	for i, p := range inCat {
		items = append(items, map[string]any{"@type": "ListItem", "position": i + 1, "url": s.Abs(p.Link()), "name": p.Name})
	}
	pg.LD = s.graph(crumbsLD(crumbs), map[string]any{
		"@type": "CollectionPage", "name": pg.Title, "url": pg.URL, "inLanguage": "bn",
		"mainEntity": map[string]any{"@type": "ItemList", "numberOfItems": len(items), "itemListElement": items},
	})
}

// shopLink is the address of the current filter, without the parts left at their default.
func (pg *Page) shopLink() string {
	link := "/?page=shop"
	for _, f := range [][2]string{{"cat", pg.CatID}, {"q", pg.Query}, {"sort", pg.Sort}} {
		if f[1] != "" {
			link += "&" + f[0] + "=" + url.QueryEscape(f[1])
		}
	}
	return link
}

func (pg *Page) product(id string) bool {
	s := pg.Shop
	pg.View, pg.P = "product", s.Find(id)
	if pg.P == nil {
		pg.Title = "পোশাকটি পাওয়া যায়নি | " + s.S["brand_bn"]
		pg.Description, pg.NoIndex, pg.URL = s.S["seo_description"], true, s.Abs("?product="+url.QueryEscape(id))
		pg.Related = s.cards(s.All, 8)
		pg.LD = s.graph()
		return false
	}
	p := pg.P
	pg.Cat, pg.Type, pg.URL, pg.Image = s.Cat(p.Category), "product", s.Abs(p.Link()), p.Images[0]
	name := p.Name
	if p.NameEn != "" {
		name += " — " + p.NameEn
	}
	pg.Title = fmt.Sprintf("%s | দাম %s | %s", name, s.Money(p.Price), s.S["brand_bn"])
	pg.Description = fmt.Sprintf("%s দাম %s। %s।", p.Description, s.Money(p.Price), s.S["delivery_note"])

	related := filter(s.All, func(x Product) bool { return x.InStock && x.Category == p.Category && x.ID != p.ID })
	related = append(related, filter(s.All, func(x Product) bool { return x.InStock && x.Category != p.Category })...)
	pg.Related = s.cards(related, 8)

	images := []string{}
	for _, key := range p.Images {
		images = append(images, s.Abs(mediaURL(key)))
	}
	stock := "https://schema.org/InStock"
	if !p.InStock {
		stock = "https://schema.org/OutOfStock"
	}
	ld := map[string]any{
		"@type": "Product", "@id": pg.URL + "#product", "sku": p.Code(), "name": p.Name, "description": p.Description,
		"image": images, "category": pg.Cat.NameEn, "brand": map[string]any{"@type": "Brand", "name": s.S["brand_en"]},
		"offers": map[string]any{
			"@type": "Offer", "url": pg.URL, "priceCurrency": s.S["currency_code"], "price": p.Price, "availability": stock,
			"itemCondition": "https://schema.org/NewCondition", "seller": map[string]any{"@id": s.Base + "#store"},
		},
	}
	for key, v := range map[string]string{"alternateName": p.NameEn, "material": p.Fabric, "color": strings.Join(p.Colors, ", "), "keywords": strings.Join(p.Tags, ", ")} {
		if v != "" {
			ld[key] = v
		}
	}
	pg.LD = s.graph(ld, crumbsLD([][2]string{{"হোম", s.Base}, {pg.Cat.Name, s.Abs(pg.Cat.Link())}, {p.Name, pg.URL}}))
	return true
}

func (s *Shop) graph(items ...map[string]any) map[string]any {
	store := map[string]any{
		"@type": "ClothingStore", "@id": s.Base + "#store", "name": s.S["brand_bn"], "alternateName": s.S["brand_en"],
		"description": s.S["seo_description"], "url": s.Base, "logo": s.Abs(mediaURL(s.S["logo_dark"])), "image": s.Abs(mediaURL(s.S["seo_image"])),
		"telephone": "+" + s.S["phone_intl"], "email": s.S["email"], "priceRange": s.S["price_range"],
		"currenciesAccepted": s.S["currency_code"], "paymentAccepted": "Cash on delivery", "sameAs": []string{s.Facebook()},
		"address": map[string]any{"@type": "PostalAddress", "addressLocality": s.S["city"], "addressCountry": s.S["country"]},
	}
	return map[string]any{"@context": "https://schema.org", "@graph": append([]map[string]any{store}, items...)}
}

func crumbsLD(items [][2]string) map[string]any {
	list := []any{}
	for i, c := range items {
		list = append(list, map[string]any{"@type": "ListItem", "position": i + 1, "name": c[0], "item": c[1]})
	}
	return map[string]any{"@type": "BreadcrumbList", "itemListElement": list}
}

// ---------- quick view, bag and order popup ----------

func (a *App) getQuickView(w http.ResponseWriter, r *http.Request) {
	shop, err := a.loadShop(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	p := shop.Find(r.PathValue("id"))
	if p == nil {
		http.NotFound(w, r)
		return
	}
	a.render(w, http.StatusOK, "quick", Card{Shop: shop, P: *p})
}

// BagItem is what the browser remembers. Names and prices always come from the database.
type BagItem struct {
	ID   string `json:"id"`
	Size string `json:"size"`
	Qty  int    `json:"qty"`
}

type BagLine struct {
	BagItem
	P Product
}

func (l BagLine) Total() int { return l.P.Price * l.Qty }

type Bag struct {
	*Shop
	Lines []BagLine
	Total int
}

// Items goes back to the browser, so products that are gone or sold out leave its bag.
func (b Bag) Items() string {
	items := []BagItem{}
	for _, l := range b.Lines {
		items = append(items, l.BagItem)
	}
	out, _ := json.Marshal(items)
	return string(out)
}

func (a *App) readBag(w http.ResponseWriter, r *http.Request) (*Bag, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var items []BagItem
	if err := json.Unmarshal([]byte(r.FormValue("items")), &items); err != nil || len(items) > 100 {
		http.Error(w, "bad bag", http.StatusBadRequest)
		return nil, false
	}
	shop, err := a.loadShop(r)
	if err != nil {
		a.fail(w, err)
		return nil, false
	}
	bag := &Bag{Shop: shop}
	for _, it := range items {
		p := shop.Find(it.ID)
		if p == nil {
			continue
		}
		if !slices.Contains(p.Sizes, it.Size) {
			it.Size = p.Sizes[0]
		}
		it.Qty = min(max(it.Qty, 1), 99)
		bag.Lines = append(bag.Lines, BagLine{it, *p})
	}
	return bag, true
}

func (b *Bag) dropSoldOut() {
	b.Lines = slices.DeleteFunc(b.Lines, func(l BagLine) bool { return !l.P.InStock })
	for _, l := range b.Lines {
		b.Total += l.Total()
	}
}

func (a *App) postBag(w http.ResponseWriter, r *http.Request) {
	if bag, ok := a.readBag(w, r); ok {
		bag.dropSoldOut()
		a.render(w, http.StatusOK, "bag", bag)
	}
}

// postOrder builds the message the customer sends by WhatsApp or Messenger.
func (a *App) postOrder(w http.ResponseWriter, r *http.Request) {
	bag, ok := a.readBag(w, r)
	if !ok {
		return
	}
	s := bag.Shop
	var text string
	if r.FormValue("direct") != "" && len(bag.Lines) == 1 { // the order button of one product
		l := bag.Lines[0]
		link := s.Abs(l.P.Link())
		if l.P.InStock {
			text = fmt.Sprintf("%s\n\n%s (কোড: %s)\nসাইজ: %s\nপরিমাণ: %s\nদাম: %s\n%s\n\n%s",
				s.S["msg_order"], l.P.Name, l.P.ID, l.Size, bn(strconv.Itoa(l.Qty)), s.Money(l.Total()), link, s.S["msg_form"])
		} else {
			text = fmt.Sprintf("%s\n\n%s (কোড: %s)\n%s", s.S["msg_restock"], l.P.Name, l.P.ID, link)
		}
	} else {
		bag.dropSoldOut()
		if len(bag.Lines) == 0 {
			http.Error(w, "the bag is empty", http.StatusUnprocessableEntity)
			return
		}
		var lines []string
		for i, l := range bag.Lines {
			n := func(v int) string { return bn(strconv.Itoa(v)) }
			lines = append(lines, fmt.Sprintf("%s. %s (%s) — সাইজ: %s × %s = %s", n(i+1), l.P.Name, l.P.ID, l.Size, n(l.Qty), s.Money(l.Total())))
		}
		text = fmt.Sprintf("%s\n\n%s\n\nমোট: %s (ডেলিভারি চার্জ আলাদা)\n\n%s", s.S["msg_bag"], strings.Join(lines, "\n"), s.Money(bag.Total), s.S["msg_form"])
	}
	a.render(w, http.StatusOK, "order", struct {
		*Shop
		Text string
	}{s, text})
}

// ---------- files for search engines and phones ----------

func (a *App) getRobots(w http.ResponseWriter, r *http.Request) {
	shop, err := a.loadShop(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /admin\n\nSitemap: %ssitemap.xml\n", shop.Base)
}

func (a *App) getSitemap(w http.ResponseWriter, r *http.Request) {
	shop, err := a.loadShop(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	type image struct{ URL, Title string }
	type entry struct {
		URL, Priority string
		Images        []image
	}
	list := []entry{{URL: shop.Base, Priority: "1.0"}, {URL: shop.Abs("?page=shop"), Priority: "0.9"}}
	for _, c := range shop.Cats {
		e := entry{URL: shop.Abs(c.Link()), Priority: "0.8"}
		if c.Image != "" {
			e.Images = []image{{shop.Abs(mediaURL(c.Image)), c.Name}}
		}
		list = append(list, e)
	}
	for _, p := range shop.All {
		e := entry{URL: shop.Abs(p.Link()), Priority: "0.7"}
		for _, key := range p.Images {
			e.Images = append(e.Images, image{shop.Abs(mediaURL(key)), p.Name})
		}
		list = append(list, e)
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	a.render(w, http.StatusOK, "sitemap", list)
}

func (a *App) getManifest(w http.ResponseWriter, r *http.Request) {
	shop, err := a.loadShop(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	icon := func(file, size, purpose string) map[string]string {
		m := map[string]string{"src": mediaURL(brand + "favicon/" + file), "sizes": size, "type": "image/png"}
		if purpose != "" {
			m["purpose"] = purpose
		}
		return m
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	json.NewEncoder(w).Encode(map[string]any{
		"name": shop.S["brand_bn"] + " — " + shop.S["brand_en"], "short_name": shop.S["brand_bn"], "lang": "bn", "start_url": "/", "scope": "/",
		"display": "standalone", "theme_color": shop.S["color_maroon"], "background_color": shop.S["color_cream"],
		"icons": []any{icon("android-chrome-192x192.png", "192x192", ""), icon("android-chrome-512x512.png", "512x512", ""), icon("maskable-icon-512x512.png", "512x512", "maskable")},
	})
}

// ---------- number formats ----------

var bnDigits = strings.NewReplacer("0", "০", "1", "১", "2", "২", "3", "৩", "4", "৪", "5", "৫", "6", "৬", "7", "৭", "8", "৮", "9", "৯")

func bn(s string) string { return bnDigits.Replace(s) }

// groupIndian writes 1234567 as 12,34,567.
func groupIndian(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	out := s[len(s)-3:]
	for s = s[:len(s)-3]; len(s) > 2; s = s[:len(s)-2] {
		out = s[len(s)-2:] + "," + out
	}
	return s + "," + out
}

func delay(step int) string {
	return strings.TrimSuffix(strconv.FormatFloat(float64(step)*0.08, 'f', 2, 64), ".00") + "s"
}
