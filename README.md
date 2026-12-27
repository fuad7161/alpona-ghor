# আলপনা ঘর (Alpona Ghor) — Static Fashion Shop

A **single-page app (SPA)** with no backend and no build step. Customers browse products and order through **WhatsApp**, **Facebook Messenger** or a **phone call**.
All products and settings are kept in **JSON files**. To change a price or add a dress, edit the JSON and refresh.

## Pages (all served by `index.html`)
| Address | What it shows |
|---|---|
| `./` | Home: hero slider, collections, new arrivals, video, bestsellers, how to order, contact |
| `./?page=shop` | All products, with category filter, search and sort |
| `./?page=shop&cat=saree` | One category |
| `./?product=p01` | One product: photo slider, size and quantity, order button |

Moving between pages never reloads the page. Back and forward buttons work, and every view has its own address you can share.
Old links (`shop.html…`, `product.html?id=…`) redirect to the new ones automatically.

## What to edit (you never need to touch `app.js`)
| What | File |
|---|---|
| Products: price, name, photos, sizes, description, stock | `data/products.json` |
| Phone, WhatsApp, Facebook, delivery note, SEO text, categories | `data/site.json` |
| Photos, video, GIF | Replace the file and keep the same name (see `IMAGE-LIST.md`) |
| Hero slide text | `index.html`, search for `hero__text` |
| Animations & smooth scrolling | `assets/js/motion.js` + `assets/css/motion.css` (libraries in `assets/vendor/`). Delete those lines in `index.html` to turn them off. The site still works without them |

A field-by-field guide with examples is in **[`data/HOW-TO-EDIT.md`](data/HOW-TO-EDIT.md)**.

## Testing on your computer
Browsers don't let a page read `.json` files when you **double-click** `index.html` (a `file://` address). Start a tiny local server instead:
```bash
cd ecommerce-spa
python3 -m http.server 8000
```
Then open http://localhost:8000. (VS Code's "Live Server" extension also works.) Once the site is hosted online this isn't needed.
If a JSON file has a typing mistake, the page shows a box that names the file and the error.

---

## SEO built in
- Each view gets its own `<title>`, meta description, canonical URL, Open Graph and Twitter tags, built from the JSON.
- Google structured data (JSON-LD):
  - `ClothingStore` and `WebSite` with a search box on the home page.
  - `CollectionPage` and `ItemList` on the shop and category pages.
  - `Product` and `Offer` (price in BDT, stock status) plus `BreadcrumbList` on each product.
- Bangla and English product names, keyword tags and descriptive image `alt` text.
- `robots.txt`, `site.webmanifest`, and `tools/build-sitemap.mjs`, which builds `sitemap.xml` with every product and image.

### After you have a domain
1. Set `"siteUrl": "https://alponaghor.com"` in `data/site.json`.
2. Run `node tools/build-sitemap.mjs` (needs Node.js 18+). It writes `sitemap.xml` and `robots.txt`. Run it again whenever you add or remove products.
3. Add the site in **Google Search Console** and submit `https://alponaghor.com/sitemap.xml`.
4. In `index.html`, change the `og:image` line to the full URL so Facebook and WhatsApp previews show your logo.

> **Limitation to know about:** Google runs JavaScript, so it sees each product's own title, description and price.
> **Facebook and WhatsApp link previews don't run JavaScript.** When someone shares a product link, the preview shows the site's general title and logo rather than that product's photo.
> Fixing that would need a build step that writes one HTML file per product. Ask if you want it later.

---

## Put it online for free

### Option A: Cloudflare Pages (recommended: free, fast in Bangladesh, unlimited traffic)
1. Create a free account at **github.com** and make a new repository called `alpona-ghor`.
2. Upload all files in this folder (drag and drop on the GitHub website, using "Add file → Upload files").
3. Create a free account at **dash.cloudflare.com**. Go to **Workers & Pages → Create → Pages → Connect to Git** and pick the repo.
   - Framework preset: **None**. Leave the build command empty. Output directory: `/`
4. Click Deploy. Your site will be live at `https://alpona-ghor.pages.dev`.
5. To update prices or products later, edit `data/products.json` on GitHub (click the file, then the ✏️ pencil) and commit. The site updates within about a minute.

*No-GitHub shortcut:* in Cloudflare Pages choose **"Upload assets"** and drag in this folder.

### Option B: Netlify (easiest)
Go to **app.netlify.com/drop** and drag in this folder.

### Option C: GitHub Pages
In the repo, open Settings → Pages → Branch: `main` / root. All routes use `?…` addresses, so no extra setup is needed.

## Your own domain (alponaghor.com)
Hosting is free, but **a domain costs a yearly fee** (about $10–12 per year for `.com`).
1. Buy `alponaghor.com`. **Cloudflare Registrar** sells at cost. Namecheap and Porkbun also work.
2. In Cloudflare Pages, open your project, go to **Custom domains → Set up a domain** and enter `alponaghor.com`.
3. Follow "After you have a domain" above.

## Before you launch
- [ ] Real phone, WhatsApp and Facebook page in `data/site.json`
- [ ] Real product photos, names and prices in `data/products.json`
- [ ] Delivery charges in `data/site.json` → `deliveryNote`
- [ ] Test the WhatsApp order button from your phone
- [ ] Set `siteUrl`, build the sitemap, submit it to Google Search Console

## Photo credits
Product, category and banner photos and the showcase video are from **Pexels** (free for commercial use, credit not required). IDs are in `IMAGE-LIST.md`.
These are stock photos. Replace them with photos of **your own stock** before you sell, because customers expect to receive exactly what they see.
