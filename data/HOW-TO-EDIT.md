# How to edit products and settings

You only ever edit two files:

| File | What's in it |
|---|---|
| `data/products.json` | Every product: name, price, photos, sizes, description |
| `data/site.json` | Phone, WhatsApp, Facebook page, delivery note, SEO text, categories |

Save the file and refresh the website. Changes appear right away, with no build step.

---

## One product

```json
{
  "id": "p01",
  "name": "লাল উৎসব সিল্ক শাড়ি",
  "nameEn": "Red Festive Half-Silk Saree",
  "category": "saree",
  "price": 3450,
  "oldPrice": 3900,
  "badge": "hot",
  "inStock": true,
  "images": [
    "images/products/product-01-1.jpg",
    "images/products/product-01-2.jpg",
    "images/products/product-01-3.jpg"
  ],
  "fabric": "হাফ সিল্ক",
  "sizes": ["ফ্রি সাইজ"],
  "colors": ["লাল", "সোনালি"],
  "description": "টকটকে লাল হাফ-সিল্ক জমিনে সোনালি জরির ছড়ানো বুটি…",
  "tags": ["saree", "half silk", "red saree", "festive", "শাড়ি"]
}
```

| Field | Required? | What it does |
|---|---|---|
| `id` | **yes** | Unique product code. It appears in the page address (`?product=p01`) and in order messages. **Don't change it after launch**, because old shared links would break. |
| `name` | **yes** | Bangla name shown on the site. |
| `nameEn` | recommended | English name. It shows under the title and helps Google match English searches such as "red silk saree". |
| `category` | **yes** | Must be one of the category `id`s in `site.json`: `saree`, `three-piece`, `pakistani`, `kurti`, `frock`, `lehenga`, `gown`. |
| `price` | **yes** | Selling price in Taka, as a plain number with no `৳` and no comma: `3450`. |
| `oldPrice` | optional | Price before the discount. It shows crossed out and the "% ছাড়" badge is worked out for you. Delete the line when there's no discount. |
| `badge` | optional | `"new"` puts the product in **নতুন সংযোজন** on the home page. `"hot"` puts it in **জনপ্রিয় পোশাক**. `"sale"` shows a red discount badge. Use `""` for no badge. |
| `inStock` | optional | Set it to `false` when the product sells out. The product stays on the site with a "স্টক শেষ" badge, the order button becomes "আবার কবে আসবে জানুন", and the product drops off the home page. |
| `hidden` | optional | Set `"hidden": true` to hide a product completely without deleting it. |
| `images` | **yes** | Photo paths. The first one is the main photo and the second appears on hover. You can add as many as you like. |
| `fabric` | optional | Fabric, shown in details. |
| `sizes` | optional | Size buttons. Defaults to `["ফ্রি সাইজ"]`. |
| `colors` | optional | Colours, shown in details. |
| `description` | **yes** | 2–3 sentences in Bangla. Google uses this as the snippet, so describe the colour, fabric, work and occasion. |
| `tags` | optional | Extra search words, in English and Bangla. They help both the site's search box and SEO. |
| `care` | optional | Care instructions for this product. If you leave it out, a general care note is shown. |

### Common tasks
- **Change a price:** edit `"price": 3450`, then save.
- **Start a discount:** set `"price"` to the new price, add `"oldPrice": <old price>,` and set `"badge": "sale"`.
- **Mark as sold out:** set `"inStock": false`.
- **Add a product:**
  1. Copy a whole `{ … }` block, including the `,` between blocks.
  2. Give it a new `id` (`p35`).
  3. Put its photos in `images/products/` (`product-35-1.jpg`, …) and list them in `images`.
- **Remove a product:** delete its `{ … }` block, or add `"hidden": true`.

### JSON rules (the site shows an error box if one is broken)
- Text goes in `"double quotes"`. Numbers have no quotes.
- Put a comma **between** items, and **no comma after the last item** in a list or block.
- Don't write comments (`//`) inside `.json` files.
- To check the file, paste it into https://jsonlint.com before uploading.

---

## site.json
- `phone`, `phoneIntl`, `whatsapp`, `facebookPage`, `email`, `address`, `deliveryNote` are your contact details, used everywhere on the site.
- `siteUrl`: set this to your domain after launch, e.g. `"https://alponaghor.com"`. Share links and Google data use it. Then run `node tools/build-sitemap.mjs` to create `sitemap.xml` (see README).
- `seo`: the home and shop page title and description that Google shows.
- `categories`: the collection list. The order here is the order on the site. Each category has a `description` shown at the top of its page, which is also good for SEO.
