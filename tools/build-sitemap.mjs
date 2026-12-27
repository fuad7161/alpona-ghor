// Builds sitemap.xml and robots.txt from data/site.json + data/products.json.
// Run from the project folder after you set "siteUrl" (and whenever products change):
//     node tools/build-sitemap.mjs
// Needs Node.js 18+; no packages to install.
import { readFileSync, writeFileSync } from "node:fs";

const site = JSON.parse(readFileSync("data/site.json", "utf8"));
const products = JSON.parse(readFileSync("data/products.json", "utf8")).filter((p) => p && p.id && !p.hidden);

if (!site.siteUrl) {
  console.error('Set "siteUrl" in data/site.json first, e.g. "https://alponaghor.com"');
  process.exit(1);
}
const base = site.siteUrl.replace(/\/?$/, "/");
const today = new Date().toISOString().slice(0, 10);
const x = (s) => String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

const entries = [
  { loc: base, priority: "1.0", images: [] },
  { loc: base + "?page=shop", priority: "0.9", images: [] },
  ...site.categories.map((c) => ({ loc: `${base}?page=shop&cat=${c.id}`, priority: "0.8", images: c.image ? [{ src: c.image, title: c.name }] : [] })),
  ...products.map((p) => ({ loc: `${base}?product=${p.id}`, priority: "0.7", images: (p.images || []).map((src) => ({ src, title: p.name })) })),
];

const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">
${entries.map((e) => `  <url>
    <loc>${x(e.loc)}</loc>
    <lastmod>${today}</lastmod>
    <priority>${e.priority}</priority>${e.images.map((i) => `
    <image:image><image:loc>${x(new URL(i.src, base).href)}</image:loc><image:title>${x(i.title)}</image:title></image:image>`).join("")}
  </url>`).join("\n")}
</urlset>
`;
writeFileSync("sitemap.xml", xml);
writeFileSync("robots.txt", `User-agent: *\nAllow: /\n\nSitemap: ${base}sitemap.xml\n`);
console.log(`sitemap.xml written with ${entries.length} pages; robots.txt updated.`);
