package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Every text, picture and colour on the shop that isn't a product, category or
// slide is listed here. The admin builds its settings pages from this list, and
// templates read a value with {{.S.key}}. To add a setting, add one line.

type Kind string

const (
	Text   Kind = "text"
	Area   Kind = "area"  // several lines
	Links  Kind = "links" // one "label | address" per line
	Image  Kind = "image"
	Video  Kind = "video"
	Color  Kind = "color"
	Toggle Kind = "toggle" // "1" or ""
	Number Kind = "number"
	Phone  Kind = "phone" // digits only, with country code
	URL    Kind = "url"
)

type Setting struct {
	Key, Label string
	Kind       Kind
	Default    string
	Help       string
}

type Section struct {
	Title    string
	Settings []Setting
}

type Group struct {
	ID, Title, Intro string
	Sections         []Section
}

const brand = "static/brand/"

var settingGroups = []Group{
	{"contact", "Shop & contact", "Your name, phone, WhatsApp, Facebook page and delivery note. Used everywhere on the site.", []Section{
		{"Shop", []Setting{
			{"brand_bn", "Shop name (Bangla)", Text, "আলপনা ঘর", ""},
			{"brand_en", "Shop name (English)", Text, "Alpona Ghor", ""},
			{"tagline", "Tagline", Text, "ঐতিহ্যের রঙে আধুনিক সাজ", "Shown in the footer."},
			{"site_url", "Website address", URL, "", "Your domain once the site is live, e.g. https://alponaghor.com. Used in shared links and for Google."},
		}},
		{"Contact", []Setting{
			{"phone", "Phone (as shown)", Text, "01700-000000", ""},
			{"phone_intl", "Phone (for calling)", Phone, "8801700000000", "Country code first, digits only, e.g. 8801700000000."},
			{"whatsapp", "WhatsApp number", Phone, "8801700000000", "Country code first, digits only."},
			{"facebook_page", "Facebook page name", Text, "alponaghor.demo", "The part after facebook.com/"},
			{"email", "Email", Text, "hello@alponaghor.com", ""},
			{"address", "Address", Text, "ঢাকা, বাংলাদেশ", ""},
			{"city", "City (English, for Google)", Text, "Dhaka", ""},
			{"country", "Country code", Text, "BD", ""},
		}},
		{"Money & delivery", []Setting{
			{"delivery_note", "Delivery note", Text, "ঢাকার ভিতরে ৳৮০ · ঢাকার বাইরে ৳১৩০ · ক্যাশ অন ডেলিভারি", "Shown in the footer, the bag and on product pages."},
			{"currency", "Currency sign", Text, "৳", ""},
			{"currency_code", "Currency code", Text, "BDT", ""},
		}},
	}},
	{"brand", "Logo & colours", "Replace the logo, the icons and the site's colours.", []Section{
		{"Logo", []Setting{
			{"logo_light", "Logo for dark backgrounds", Image, brand + "logo/alpona-ghor-logo-light-for-dark-bg-600w.png", "Shown over the hero, in the mobile menu and in the footer."},
			{"logo_dark", "Logo for light backgrounds", Image, brand + "logo/alpona-ghor-logo-transparent-600w.png", "Shown in the menu bar after scrolling."},
			{"emblem", "Emblem", Image, brand + "emblem/alpona-ghor-emblem-transparent-256w.png", "Loading screen, empty bag and order popup."},
			{"emblem_large", "Large emblem", Image, brand + "emblem/alpona-ghor-emblem-transparent-512w.png", "Background of the mobile menu, and moving behind the shop page title."},
			{"no_photo", "Picture for products without photos", Image, brand + "emblem/alpona-ghor-emblem-square-cream-1024.png", ""},
			{"favicon", "Browser tab icon", Image, brand + "favicon/favicon-32x32.png", "A small square PNG."},
			{"touch_icon", "Phone home-screen icon", Image, brand + "favicon/apple-touch-icon.png", "A square PNG, 180×180 or larger."},
		}},
		{"Colours", []Setting{
			{"color_maroon", "Main colour", Color, "#6B0F14", ""},
			{"color_maroon_2", "Main colour, hover", Color, "#7A0E12", ""},
			{"color_maroon_deep", "Main colour, darkest", Color, "#3A0709", ""},
			{"color_red", "Red accent", Color, "#A11116", ""},
			{"color_gold", "Gold", Color, "#C9973F", ""},
			{"color_gold_soft", "Soft gold", Color, "#E8C98A", ""},
			{"color_cream", "Page background", Color, "#FDF7EB", ""},
			{"color_cream_2", "Background, second", Color, "#F6EBD6", ""},
			{"color_sand", "Sand", Color, "#EADBC0", ""},
			{"color_ink", "Text", Color, "#2B1112", ""},
			{"color_muted", "Soft text", Color, "#7C5E57", ""},
		}},
	}},
	{"home", "Home page", "Texts, pictures and video on the home page. The big pictures at the top are under Hero slides.", []Section{
		{"Show or hide sections", []Setting{
			{"show_marquee", "Moving text strip", Toggle, "1", ""},
			{"show_stats", "Numbers", Toggle, "1", ""},
			{"show_categories", "Collections", Toggle, "1", ""},
			{"show_new", "New arrivals", Toggle, "1", ""},
			{"show_story", "Video & GIF", Toggle, "1", ""},
			{"show_best", "Popular products", Toggle, "1", ""},
			{"show_how", "How to order", Toggle, "1", ""},
			{"show_contact", "Contact", Toggle, "1", ""},
		}},
		{"Hero", []Setting{
			{"hero_seconds", "Seconds per slide", Number, "8", "Between 3 and 60."},
			{"hero_chip", "Floating note", Text, "ক্যাশ অন ডেলিভারি · সারা দেশে", "Wide screens only. Leave empty to hide it."},
			{"hero_peek", "Floating product label", Text, "এই কালেকশন থেকে", ""},
			{"hero_scroll", "Scroll hint", Text, "নিচে দেখুন", ""},
		}},
		{"Moving text strip", []Setting{
			{"marquee", "Texts, one per line", Area, "নতুন কালেকশন\nসারা দেশে ডেলিভারি\nক্যাশ অন ডেলিভারি\nহাতে বাছাই করা কাপড়\nসহজ এক্সচেঞ্জ", ""},
		}},
		{"Numbers", []Setting{
			{"stat1_value", "1: number", Text, "{products}+", "Write {products} or {categories} to count them automatically."},
			{"stat1_unit", "1: small unit", Text, "", ""},
			{"stat1_label", "1: label", Text, "হাতে বাছাই করা ডিজাইন", ""},
			{"stat2_value", "2: number", Text, "{categories}", ""},
			{"stat2_unit", "2: small unit", Text, "", ""},
			{"stat2_label", "2: label", Text, "আলাদা কালেকশন", ""},
			{"stat3_value", "3: number", Text, "64", ""},
			{"stat3_unit", "3: small unit", Text, "", ""},
			{"stat3_label", "3: label", Text, "জেলায় ডেলিভারি", ""},
			{"stat4_value", "4: number", Text, "২–৫", ""},
			{"stat4_unit", "4: small unit", Text, "দিন", ""},
			{"stat4_label", "4: label", Text, "দোরগোড়ায় পৌঁছায়", ""},
		}},
		{"Collections", []Setting{
			{"cats_eyebrow", "Small title", Text, "আপনার পছন্দ", ""},
			{"cats_heading", "Title", Text, "কালেকশন", ""},
		}},
		{"New arrivals", []Setting{
			{"new_eyebrow", "Small title", Text, "এইমাত্র এলো", ""},
			{"new_heading", "Title", Text, "নতুন সংযোজন", "Shows products with the New badge, then Sale."},
			{"new_count", "How many products", Number, "10", ""},
		}},
		{"Video & GIF", []Setting{
			{"story_video", "Video", Video, "", "MP4, up to 50 MB. Keep it short and compressed."},
			{"story_poster", "Picture before the video plays", Image, "", ""},
			{"story_video_label", "Video description", Text, "নেভি-গোলাপি লেহেঙ্গায় মডেলের ভিডিও", "For screen readers."},
			{"story_heading", "Title", Text, "রঙ, সুতো আর", ""},
			{"story_script", "Title, decorative part", Text, "গল্প", ""},
			{"story_text", "Text", Area, "দেশের তাঁতি ও কারিগরদের হাতে তৈরি পোশাক — বেছে নেওয়া হয় যত্ন করে।", ""},
			{"gif_image", "GIF or picture", Image, "", ""},
			{"gif_alt", "GIF description", Text, "নতুন কালেকশনের শাড়ি, কুর্তি, লেহেঙ্গা ও ফ্রকের ঝলক", ""},
			{"gif_tag", "GIF label", Text, "নতুন কালেকশন", ""},
			{"gif_link", "GIF link", URL, "/?page=shop", ""},
		}},
		{"Popular products", []Setting{
			{"best_eyebrow", "Small title", Text, "সবার প্রিয়", ""},
			{"best_heading", "Title", Text, "জনপ্রিয় পোশাক", "Shows products with the Popular badge, then ones without a badge."},
			{"best_more", "Link text", Text, "সব দেখুন", ""},
			{"best_count", "How many products", Number, "8", ""},
		}},
		{"How to order", []Setting{
			{"how_eyebrow", "Small title", Text, "খুব সহজ", ""},
			{"how_heading", "Title", Text, "কীভাবে অর্ডার করবেন", ""},
			{"step1_title", "Step 1", Text, "পছন্দ করুন", ""},
			{"step1_text", "Step 1 text", Text, "পোশাক ও সাইজ বেছে নিন", ""},
			{"step2_title", "Step 2", Text, "মেসেজ দিন", ""},
			{"step2_text", "Step 2 text", Text, "হোয়াটসঅ্যাপ, মেসেঞ্জার বা কল", ""},
			{"step3_title", "Step 3", Text, "হাতে বুঝে নিন", ""},
			{"step3_text", "Step 3 text", Text, "পণ্য পেয়ে টাকা দিন", ""},
		}},
		{"Contact", []Setting{
			{"cta_heading", "Title", Text, "কথা বলুন", ""},
			{"cta_script", "Title, decorative part", Text, "আমাদের সাথে", ""},
			{"cta_text", "Text", Text, "সাইজ, রঙ বা অর্ডার — যেকোনো প্রশ্নে আমরা আছি।", ""},
			{"cta_wa_note", "Note on the WhatsApp button", Text, "দ্রুত উত্তর", ""},
			{"cta_fb_note", "Note on the Messenger button", Text, "পেজে মেসেজ", ""},
		}},
	}},
	{"menu", "Menu & footer", "Links at the top of the site and in the footer.", []Section{
		{"Menu", []Setting{
			{"nav_links", "Menu links", Links, "হোম | /\nসব পোশাক | /?page=shop\nশাড়ি | /?page=shop&cat=saree\nথ্রি-পিস | /?page=shop&cat=three-piece\nযোগাযোগ | /#contact",
				"One link per line: text | address. For a collection use /?page=shop&cat= and the collection's ID."},
		}},
		{"Footer", []Setting{
			{"footer_cats", "Collections title", Text, "কালেকশন", ""},
			{"footer_help", "Help title", Text, "সহায়তা", ""},
			{"footer_help_links", "Help links", Links, "কীভাবে অর্ডার করবেন | /#how\nযোগাযোগ | /#contact\nসব পোশাক | /?page=shop", "One link per line: text | address."},
			{"footer_contact", "Contact title", Text, "যোগাযোগ", ""},
			{"footer_rights", "Copyright text", Text, "সর্বস্বত্ব সংরক্ষিত", "The year and shop name are added in front."},
			{"footer_end", "Closing line", Text, "ভালোবাসায় বোনা, বাংলায় ✦", ""},
		}},
	}},
	{"product", "Shop & product pages", "Texts on the shop page, product pages, the bag and order messages.", []Section{
		{"Shop page", []Setting{
			{"shop_heading", "Title", Text, "সব পোশাক", ""},
			{"shop_all", "\"All\" filter", Text, "সব", ""},
			{"shop_search", "Search box", Text, "খুঁজুন…", ""},
			{"shop_count", "Result count", Text, "{n} টি পোশাক", "{n} is the number."},
			{"shop_empty", "Nothing found", Text, "কিছু পাওয়া যায়নি। অন্য কিছু খুঁজে দেখুন।", ""},
		}},
		{"Badges", []Setting{
			{"badge_new", "New", Text, "নতুন", ""},
			{"badge_hot", "Popular", Text, "জনপ্রিয়", ""},
			{"badge_sale", "Sale (when there is no old price)", Text, "সেল", ""},
			{"badge_out", "Sold out", Text, "স্টক শেষ", ""},
		}},
		{"Product page", []Setting{
			{"btn_order", "Order button", Text, "এখনই অর্ডার করুন", ""},
			{"btn_order_short", "Order button, short", Text, "অর্ডার করুন", "Quick view and mobile."},
			{"btn_bag", "Bag button", Text, "ব্যাগে রাখুন", ""},
			{"btn_restock", "Button when sold out", Text, "আবার কবে আসবে জানুন", ""},
			{"out_of_stock", "Sold out text", Text, "এই মুহূর্তে স্টকে নেই — মেসেজ দিলে আবার এলে জানিয়ে দেব।", ""},
			{"out_of_stock_short", "Sold out text, short", Text, "এই মুহূর্তে স্টকে নেই", "Quick view."},
			{"perk1", "Promise 1", Text, "সারা দেশে ডেলিভারি", ""},
			{"perk2", "Promise 2", Text, "ক্যাশ অন ডেলিভারি", ""},
			{"perk3", "Promise 3", Text, "সহজ এক্সচেঞ্জ", ""},
			{"delivery_details", "Delivery & payment", Area, "{delivery_note}। ২–৫ দিনের মধ্যে ডেলিভারি। পণ্য হাতে পেয়ে টাকা পরিশোধ করুন।", "{delivery_note} is replaced by your delivery note."},
			{"default_care", "Care instructions", Area, "হালকা হাতে ধুয়ে ছায়ায় শুকান। জরির কাজে সরাসরি ইস্ত্রি করবেন না।", "Used when a product has none of its own."},
			{"related_eyebrow", "More products, small title", Text, "আরও দেখুন", ""},
			{"related_heading", "More products, title", Text, "আপনার পছন্দ হতে পারে", ""},
		}},
		{"Bag & order popup", []Setting{
			{"bag_title", "Bag title", Text, "আপনার ব্যাগ", ""},
			{"bag_empty", "Empty bag", Text, "ব্যাগ এখনো খালি", ""},
			{"bag_start", "Empty bag button", Text, "কেনাকাটা শুরু করুন", ""},
			{"bag_total", "Total", Text, "মোট", ""},
			{"bag_checkout", "Checkout button", Text, "অর্ডার কনফার্ম করুন", ""},
			{"order_title", "Order popup title", Text, "কীভাবে অর্ডার করবেন?", ""},
			{"order_text", "Order popup text", Text, "যেকোনো একটি মাধ্যমে মেসেজ দিন — আমরা দ্রুত উত্তর দেব।", ""},
			{"order_wa", "WhatsApp button", Text, "হোয়াটসঅ্যাপে অর্ডার", ""},
			{"order_fb", "Messenger button", Text, "ফেসবুক মেসেঞ্জারে অর্ডার", ""},
			{"order_call", "Call button", Text, "সরাসরি কল করুন", ""},
		}},
		{"Messages customers send you", []Setting{
			{"msg_ask", "Question", Area, "আসসালামু আলাইকুম, {shop} থেকে কিছু জানতে চাই।", "{shop} is your shop name."},
			{"msg_order", "Order, one product", Area, "আসসালামু আলাইকুম, আমি এই পোশাকটি অর্ডার করতে চাই:", "The product, size, quantity and price are added below."},
			{"msg_bag", "Order from the bag", Area, "আসসালামু আলাইকুম, আমি অর্ডার করতে চাই:", "The products and total are added below."},
			{"msg_restock", "Asking about a sold-out product", Area, "আসসালামু আলাইকুম, এই পোশাকটি আবার কবে পাওয়া যাবে?", ""},
			{"msg_form", "Details to fill in", Area, "নাম:\nঠিকানা:\nফোন:", "Added at the end of an order."},
		}},
	}},
	{"seo", "Google & sharing", "What Google, Facebook and WhatsApp show for your site.", []Section{
		{"Home page", []Setting{
			{"seo_title", "Title", Text, "আলপনা ঘর — শাড়ি, থ্রি-পিস, কুর্তি, লেহেঙ্গা ও গাউন | Alpona Ghor", ""},
			{"seo_description", "Description", Area, "আলপনা ঘর (Alpona Ghor) — মেয়েদের হাফ-সিল্ক শাড়ি, কটন থ্রি-পিস, পাকিস্তানি লন, কুর্তি, লেহেঙ্গা, গাউন ও ফ্রক। হোয়াটসঅ্যাপ বা মেসেঞ্জারে অর্ডার, সারা বাংলাদেশে ক্যাশ অন ডেলিভারি।", ""},
			{"seo_image", "Picture for shared links", Image, brand + "social/og-image-1200x630.png", "1200×630. Product links use the product's own photo."},
		}},
		{"Shop page", []Setting{
			{"seo_shop_title", "Title", Text, "সব পোশাক — শাড়ি, থ্রি-পিস, কুর্তি ও আরও", ""},
			{"seo_shop_description", "Description", Area, "আলপনা ঘরের সব পোশাক এক জায়গায় — শাড়ি, থ্রি-পিস, পাকিস্তানি লন, কুর্তি, লেহেঙ্গা, গাউন ও ফ্রক। দাম দেখুন, সাইজ বেছে নিন, সহজে অর্ডার করুন।", ""},
		}},
		{"Other", []Setting{
			{"price_range", "Price range", Text, "৳৬০০–৳১৫,০০০", ""},
			{"google_verification", "Google Search Console code", Text, "", "Only the code from the content=\"…\" part."},
		}},
	}},
}

// The hero slides the shop starts with. "import" uploads the pictures.
var defaultSlides = []Slide{
	{Image: "images/banners/hero-banner-1.jpg", Alt: "লাল-সবুজ হাফ-সিল্ক শাড়িতে মডেল", Focus: 60, FocusMobile: 56,
		Kicker: "উৎসব কালেকশন ২০২৬", Heading: "প্রতিটি সুতোয়", Script: "ঐতিহ্যের আলপনা", ButtonText: "কালেকশন দেখুন", ButtonLink: "/?page=shop", ButtonStyle: "light"},
	{Image: "images/banners/hero-banner-2.jpg", Alt: "প্রিন্টেড কটন থ্রি-পিসে মডেল", Light: true, Focus: 70, FocusMobile: 72,
		Kicker: "প্রতিদিনের সাজ", Heading: "আরামে আর রঙে", Script: "নতুন থ্রি-পিস", ButtonText: "থ্রি-পিস দেখুন", ButtonLink: "/?page=shop&cat=three-piece", ButtonStyle: "primary"},
	{Image: "images/banners/hero-banner-3.jpg", Alt: "জরির কাজের লাল লেহেঙ্গায় কনে", Focus: 65, FocusMobile: 65,
		Kicker: "বিয়ে ও পার্টি", Heading: "রাজকীয় সন্ধ্যার", Script: "লেহেঙ্গা ও গাউন", ButtonText: "লেহেঙ্গা দেখুন", ButtonLink: "/?page=shop&cat=lehenga", ButtonStyle: "light"},
	{Image: "images/banners/hero-banner-4.jpg", Alt: "লাল পাড়ের ঐতিহ্যবাহী বাঙালি শাড়ি", Focus: 60, FocusMobile: 60,
		Kicker: "বাঙালি ঐতিহ্য", Heading: "লাল পাড়ের গল্পে", Script: "হাফ-সিল্ক শাড়ি", ButtonText: "শাড়ি দেখুন", ButtonLink: "/?page=shop&cat=saree", ButtonStyle: "light"},
}

func defaultSettings() map[string]string {
	out := map[string]string{}
	for _, g := range settingGroups {
		for _, s := range g.all() {
			out[s.Key] = s.Default
		}
	}
	return out
}

func (g Group) all() []Setting {
	var out []Setting
	for _, s := range g.Sections {
		out = append(out, s.Settings...)
	}
	return out
}

func findGroup(id string) (Group, bool) {
	for _, g := range settingGroups {
		if g.ID == id {
			return g, true
		}
	}
	return Group{}, false
}

var (
	validColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	validPhone = regexp.MustCompile(`^[0-9]{8,15}$`)
)

// clean tidies a submitted value and checks that it fits the setting.
func (s Setting) clean(v string) (string, error) {
	v = strings.TrimSpace(strings.ReplaceAll(v, "\r\n", "\n"))
	bad := func(want string) (string, error) { return "", fmt.Errorf("%s: %s", s.Label, want) }
	switch s.Kind {
	case Toggle:
		if v != "" {
			v = "1"
		}
	case Color:
		if !validColor.MatchString(v) {
			return bad("choose a colour like #6B0F14")
		}
	case Number:
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 60 {
			return bad("must be a number from 1 to 60")
		}
	case Phone:
		v = strings.NewReplacer("+", "", " ", "", "-", "").Replace(v)
		if !validPhone.MatchString(v) {
			return bad("use the country code and digits only, e.g. 8801700000000")
		}
	case URL:
		if v != "" && !validLink(v) {
			return bad("must start with https:// or /")
		}
	case Links:
		for _, line := range strings.Split(v, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			label, url, ok := strings.Cut(line, "|")
			if !ok || strings.TrimSpace(label) == "" || !validLink(strings.TrimSpace(url)) {
				return bad(fmt.Sprintf("%q should look like: text | /?page=shop", line))
			}
		}
	case Image, Video:
		if v != "" && !validMedia(v) {
			return bad("upload the file again")
		}
	}
	switch s.Key {
	case "site_url":
		if v != "" && !strings.HasPrefix(v, "http") {
			return bad("must start with https://")
		}
		v = strings.TrimRight(v, "/")
	case "hero_seconds":
		if n, _ := strconv.Atoi(v); n < 3 {
			return bad("must be at least 3")
		}
	}
	return v, nil
}

// validLink allows web addresses and paths on this site, but not "//other.site" or "javascript:".
func validLink(v string) bool {
	return strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "http://") ||
		(strings.HasPrefix(v, "/") && !strings.HasPrefix(v, "//") && !strings.HasPrefix(v, `/\`))
}
