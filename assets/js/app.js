/* =========================================================
   আলপনা ঘর — Single-page app (no backend, any static host)
   You normally don't need to edit this file.
     Settings, contact info, categories → data/site.json
     Products                            → data/products.json
   Routes (all served by index.html):
     ./                         home
     ./?page=shop               all products
     ./?page=shop&cat=saree     one category
     ./?product=p01             one product
   ========================================================= */
(function () {
  "use strict";
  let S = {}, P = [], C = [];
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const A = "images/alpona-ghor-website-assets/";
  const FALLBACK_IMG = A + "emblem/alpona-ghor-emblem-square-cream-1024.png";

  /* ---------- helpers ---------- */
  const BN = "০১২৩৪৫৬৭৮৯";
  const bn = (v) => String(v).replace(/\d/g, (d) => BN[d]);
  const money = (n) => S.currency + " " + bn(Number(n).toLocaleString("en-IN"));
  const byId = (id) => P.find((p) => p.id === id);
  const cat = (id) => C.find((c) => c.id === id) || {};
  const catName = (id) => cat(id).name || "";
  const off = (p) => (p.oldPrice > p.price ? Math.round((1 - p.price / p.oldPrice) * 100) : 0);
  const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const store = {
    get(k, d) { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch (e) { return d; } },
    set(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch (e) {} },
  };
  const waLink = (text) => `https://wa.me/${S.whatsapp}${text ? "?text=" + encodeURIComponent(text) : ""}`;
  const fbLink = () => `https://m.me/${S.facebookPage}`;
  const telLink = () => `tel:+${S.phoneIntl}`;
  const altOf = (p, i) => `${p.name}${p.nameEn ? ` (${p.nameEn})` : ""}${i ? ` — ছবি ${bn(i + 1)}` : ""}`;

  /* ---------- URLs ---------- */
  const href = {
    home: (hash = "") => "./" + hash,
    shop: (c) => (c && c !== "all" ? `?page=shop&cat=${encodeURIComponent(c)}` : "?page=shop"),
    product: (id) => `?product=${encodeURIComponent(id)}`,
  };
  const normPath = (p) => p.replace(/index\.html$/, "");
  // Site root used for canonical / share links. Uses "siteUrl" from site.json when set.
  const base = () => (S.siteUrl ? S.siteUrl.replace(/\/?$/, "/") : location.origin + normPath(location.pathname));
  const abs = (path) => new URL(path, base()).href;

  /* ---------- icons ---------- */
  const I = {
    bag: '<path d="M5 8h14l-1.2 12.1a1 1 0 0 1-1 .9H7.2a1 1 0 0 1-1-.9L5 8Z"/><path d="M9 8V6.5a3 3 0 0 1 6 0V8"/>',
    menu: '<path d="M4 8h16M4 16h10"/>',
    close: '<path d="M6 6l12 12M18 6 6 18"/>',
    search: '<circle cx="11" cy="11" r="6.5"/><path d="m20 20-4-4"/>',
    right: '<path d="M5 12h14M13 6l6 6-6 6"/>',
    left: '<path d="M19 12H5M11 6l-6 6 6 6"/>',
    eye: '<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z"/><circle cx="12" cy="12" r="2.8"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    minus: '<path d="M5 12h14"/>',
    phone: '<path d="M5 4h3.5l1.8 4.5-2.3 1.4a11 11 0 0 0 6.1 6.1l1.4-2.3L20 15.5V19a1 1 0 0 1-1 1A16 16 0 0 1 4 5a1 1 0 0 1 1-1Z"/>',
    truck: '<path d="M3 6h11v10H3zM14 10h4l3 3v3h-7"/><circle cx="7" cy="17.5" r="1.8"/><circle cx="17.5" cy="17.5" r="1.8"/>',
    cash: '<rect x="3" y="6" width="18" height="12" rx="2"/><circle cx="12" cy="12" r="2.6"/><path d="M6.5 9.5v5M17.5 9.5v5"/>',
    swap: '<path d="M4 9h13l-3-3M20 15H7l3 3"/>',
    check: '<path d="m5 12.5 4.5 4.5L19 7.5"/>',
    trash: '<path d="M5 7h14M10 7V5h4v2M7 7l1 12h8l1-12"/>',
    chat: '<path d="M4 5h16v11H9l-5 4V5Z"/><path d="M8 10h8M8 13h5"/>',
  };
  const ic = (n, cls = "i") => `<svg class="${cls}" viewBox="0 0 24 24" aria-hidden="true">${I[n]}</svg>`;
  const WA = '<svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor" aria-hidden="true"><path d="M12 2a10 10 0 0 0-8.6 15.1L2 22l5-1.3A10 10 0 1 0 12 2Zm0 18.2a8.2 8.2 0 0 1-4.2-1.2l-.3-.2-3 .8.8-2.9-.2-.3A8.2 8.2 0 1 1 12 20.2Zm4.5-6.1c-.2-.1-1.5-.7-1.7-.8-.2-.1-.4-.1-.6.1l-.8 1c-.1.2-.3.2-.5.1a6.7 6.7 0 0 1-3.3-2.9c-.3-.4.2-.4.7-1.4.1-.2 0-.3 0-.4l-.8-1.8c-.2-.5-.4-.4-.6-.4h-.5a1 1 0 0 0-.7.3 3 3 0 0 0-.9 2.2 5.2 5.2 0 0 0 1.1 2.7 11.8 11.8 0 0 0 4.5 4c1.7.7 2.3.8 3.2.6.5-.1 1.5-.6 1.7-1.2.2-.6.2-1.1.1-1.2l-.5-.3Z"/></svg>';
  const FB = '<svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor" aria-hidden="true"><path d="M12 2C6.4 2 2 6.1 2 11.7c0 2.9 1.2 5.5 3.2 7.2v3.5l3-1.7c1.2.3 2.4.5 3.8.5 5.6 0 10-4.1 10-9.6S17.6 2 12 2Zm1 12.9-2.6-2.7-5 2.8 5.5-5.9 2.6 2.7 4.9-2.8-5.4 5.9Z"/></svg>';

  /* alpona / mandala svg (decorative) */
  function mandala(cls = "") {
    let g = "";
    for (let k = 0; k < 4; k++) {
      const R = 95 - k * 20, n = 12 + k * 4;
      g += `<circle cx="100" cy="100" r="${R}" />`;
      for (let i = 0; i < n; i++) {
        const a = (2 * Math.PI * i) / n;
        g += `<circle cx="${(100 + Math.cos(a) * R).toFixed(1)}" cy="${(100 + Math.sin(a) * R).toFixed(1)}" r="${(3.2 - k * 0.6).toFixed(1)}" fill="currentColor" stroke="none"/>`;
      }
    }
    for (let i = 0; i < 16; i++) {
      const a = (2 * Math.PI * i) / 16;
      const p = (r, d = 0) => `${(100 + Math.cos(a + d) * r).toFixed(1)},${(100 + Math.sin(a + d) * r).toFixed(1)}`;
      g += `<path d="M${p(35)} Q${p(62, -0.28)} ${p(80)} Q${p(62, 0.28)} ${p(35)}Z"/>`;
    }
    return `<svg class="${cls}" viewBox="0 0 200 200" fill="none" stroke="currentColor" stroke-width="1" aria-hidden="true">${g}</svg>`;
  }
  const alponaLine = '<svg class="alpona-line" viewBox="0 0 150 18" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true"><path d="M2 9h52M96 9h52"/><circle cx="75" cy="9" r="5"/><circle cx="75" cy="9" r="1.8" fill="currentColor"/><path d="M60 9q7.5-8 15-8M60 9q7.5 8 15 8M90 9q-7.5-8-15-8M90 9q-7.5 8-15 8"/><circle cx="56" cy="9" r="1.6" fill="currentColor"/><circle cx="94" cy="9" r="1.6" fill="currentColor"/></svg>';
  window.AG = { mandala, alponaLine };
  // Scrolling goes through the smooth-scroll engine (assets/js/motion.js) when it is running.
  const scrollToY = (y) => (window.AG.lenis ? window.AG.lenis.scrollTo(y, { immediate: true, force: true }) : window.scrollTo(0, y));
  const scrollToEl = (el) => (window.AG.lenis ? window.AG.lenis.scrollTo(el, { force: true, duration: 1.2 }) : el.scrollIntoView({ behavior: "smooth" }));

  /* =========================================================
     DATA
     ========================================================= */
  async function getJSON(path) {
    let res;
    try { res = await fetch(path); }
    catch (e) { throw new Error(`"${path}" লোড করা যায়নি।`); }
    if (!res.ok) throw new Error(`"${path}" পাওয়া যায়নি (HTTP ${res.status})।`);
    const text = await res.text();
    try { return JSON.parse(text); }
    catch (e) { throw new Error(`"${path}" ফাইলে লেখার ভুল আছে (JSON error): ${e.message}`); }
  }

  // Fill in safe defaults so a missing field never breaks the page.
  function normalise(site, products) {
    S = Object.assign({ currency: "৳", currencyCode: "BDT", seo: {}, categories: [] }, site);
    C = S.categories;
    const seen = new Set();
    P = products.filter((p) => {
      if (!p || !p.id || !p.name) { console.warn("[products.json] Skipped a product without id or name:", p); return false; }
      if (seen.has(p.id)) { console.warn(`[products.json] Duplicate id "${p.id}" — only the first one is shown.`); return false; }
      seen.add(p.id);
      if (!C.some((c) => c.id === p.category)) console.warn(`[products.json] ${p.id}: unknown category "${p.category}"`);
      return !p.hidden;
    }).map((p) => ({
      badge: "", fabric: "", nameEn: "", colors: [], tags: [],
      ...p,
      price: Number(p.price) || 0,
      oldPrice: Number(p.oldPrice) || 0,
      inStock: p.inStock !== false,
      sizes: p.sizes && p.sizes.length ? p.sizes : ["ফ্রি সাইজ"],
      images: p.images && p.images.length ? p.images : [FALLBACK_IMG],
      description: p.description || p.desc || "",
    }));
  }

  function showError(msg) {
    const local = location.protocol === "file:";
    document.body.insertAdjacentHTML("afterbegin", `<div class="data-error" role="alert">
      <strong>সাইট লোড হয়নি</strong><p>${esc(msg)}</p>
      ${local ? `<p>ফাইলটি সরাসরি ডাবল-ক্লিক করে খুললে ব্রাউজার JSON ফাইল পড়তে দেয় না। প্রজেক্ট ফোল্ডারে টার্মিনাল খুলে <code>python3 -m http.server</code> চালান, তারপর <code>http://localhost:8000</code> খুলুন। (অনলাইনে হোস্ট করলে এই সমস্যা হবে না।)</p>` : ""}
    </div>`);
    $(".loader")?.classList.add("done");
  }

  /* =========================================================
     SEO — title, description, canonical, Open Graph, JSON-LD
     ========================================================= */
  function meta(sel, attr, val) {
    let el = $(sel, document.head);
    if (!el) {
      const m = sel.match(/^(\w+)\[(\w+(?::\w+)?)="([^"]+)"\]$/);
      el = document.createElement(m[1]);
      el.setAttribute(m[2], m[3]);
      document.head.append(el);
    }
    el.setAttribute(attr, val);
  }
  function setSEO({ title, description, image, url, type = "website", noindex = false, ld = [] }) {
    const img = abs(image || S.seo.image || A + "social/og-image-1200x630.png");
    description = String(description || "").replace(/\s+/g, " ").trim().slice(0, 300);
    document.title = title;
    meta('meta[name="description"]', "content", description);
    meta('meta[name="robots"]', "content", noindex ? "noindex, follow" : "index, follow, max-image-preview:large");
    meta('link[rel="canonical"]', "href", url);
    meta('meta[property="og:title"]', "content", title);
    meta('meta[property="og:description"]', "content", description);
    meta('meta[property="og:type"]', "content", type);
    meta('meta[property="og:url"]', "content", url);
    meta('meta[property="og:image"]', "content", img);
    meta('meta[property="og:site_name"]', "content", S.brandBn);
    meta('meta[name="twitter:title"]', "content", title);
    meta('meta[name="twitter:description"]', "content", description);
    meta('meta[name="twitter:image"]', "content", img);
    let s = $("#ld-json");
    if (!s) { s = document.createElement("script"); s.type = "application/ld+json"; s.id = "ld-json"; document.head.append(s); }
    s.textContent = JSON.stringify({ "@context": "https://schema.org", "@graph": [storeLD(), ...ld] });
  }
  const storeLD = () => ({
    "@type": "ClothingStore",
    "@id": base() + "#store",
    name: S.brandBn,
    alternateName: S.brandEn,
    description: S.seo.description,
    url: base(),
    logo: abs(A + "logo/alpona-ghor-logo-transparent-600w.png"),
    image: abs(S.seo.image || A + "social/og-image-1200x630.png"),
    telephone: "+" + S.phoneIntl,
    email: S.email,
    priceRange: "৳৬০০–৳১৫,০০০",
    currenciesAccepted: S.currencyCode,
    paymentAccepted: "Cash on delivery",
    address: { "@type": "PostalAddress", addressLocality: S.city || S.address, addressCountry: S.country || "BD" },
    sameAs: S.facebookPage ? [`https://facebook.com/${S.facebookPage}`] : [],
  });
  const crumbsLD = (items) => ({
    "@type": "BreadcrumbList",
    itemListElement: items.map(([name, url], i) => ({ "@type": "ListItem", position: i + 1, name, item: url })),
  });
  const productLD = (p) => ({
    "@type": "Product",
    "@id": abs(href.product(p.id)) + "#product",
    sku: p.id.toUpperCase(),
    name: p.name,
    alternateName: p.nameEn || undefined,
    description: p.description,
    image: p.images.map(abs),
    category: cat(p.category).nameEn || catName(p.category),
    material: p.fabric || undefined,
    color: p.colors.join(", ") || undefined,
    keywords: p.tags.join(", ") || undefined,
    brand: { "@type": "Brand", name: S.brandEn || S.brandBn },
    offers: {
      "@type": "Offer",
      url: abs(href.product(p.id)),
      priceCurrency: S.currencyCode,
      price: p.price,
      availability: p.inStock ? "https://schema.org/InStock" : "https://schema.org/OutOfStock",
      itemCondition: "https://schema.org/NewCondition",
      seller: { "@id": base() + "#store" },
    },
  });

  /* =========================================================
     SHARED LAYOUT (built once)
     ========================================================= */
  const navLinks = [
    [href.home(), "হোম", "home"],
    [href.shop(), "সব পোশাক", "shop"],
    [href.shop("saree"), "শাড়ি", "saree"],
    [href.shop("three-piece"), "থ্রি-পিস", "three-piece"],
    [href.home("#contact"), "যোগাযোগ", "contact"],
  ];
  let nav;

  function layout() {
    nav = document.createElement("header");
    nav.className = "nav";
    nav.innerHTML = `
      <div class="wrap nav__in">
        <button class="icon-btn menu-btn" aria-label="মেনু খুলুন" data-open-menu>${ic("menu")}</button>
        <a href="${href.home()}" class="nav__logo" aria-label="${esc(S.brandBn)} হোম">
          <img class="logo-light" src="${A}logo/alpona-ghor-logo-light-for-dark-bg-600w.png" alt="${esc(S.brandBn)}" width="300" height="126">
          <img class="logo-dark" src="${A}logo/alpona-ghor-logo-transparent-300w.png" srcset="${A}logo/alpona-ghor-logo-transparent-300w.png 1x, ${A}logo/alpona-ghor-logo-transparent-600w.png 2x" alt="${esc(S.brandBn)}" width="300" height="126">
        </a>
        <nav aria-label="প্রধান মেনু"><ul class="nav__links">${navLinks.map(([h, t, k]) => `<li><a href="${h}" data-k="${k}">${t}</a></li>`).join("")}</ul></nav>
        <div class="nav__actions">
          <a class="icon-btn" href="${href.shop()}#search" aria-label="খুঁজুন">${ic("search")}</a>
          <button class="icon-btn" aria-label="ব্যাগ" data-open-bag>${ic("bag")}<span class="bag-count">০</span></button>
        </div>
      </div>`;
    document.body.prepend(nav);

    // mobile menu, bag, modals, fab, toast
    const extra = document.createElement("div");
    extra.innerHTML = `
      <nav class="mmenu" aria-label="মোবাইল মেনু">
        <div class="mmenu__top">
          <img src="${A}logo/alpona-ghor-logo-light-for-dark-bg-600w.png" alt="${esc(S.brandBn)}">
          <button class="icon-btn" aria-label="বন্ধ করুন" data-close>${ic("close")}</button>
        </div>
        <ul>${navLinks.map(([h, t]) => `<li><a href="${h}">${t} ${ic("right")}</a></li>`).join("")}</ul>
        <div class="mmenu__contact">
          <a class="btn btn--wa" href="${waLink()}" target="_blank" rel="noopener">${WA} হোয়াটসঅ্যাপ</a>
          <a class="btn btn--light" href="${telLink()}">${ic("phone")} ${bn(S.phone)}</a>
        </div>
        <img class="mmenu__emblem" src="${A}emblem/alpona-ghor-emblem-transparent-512w.png" alt="">
      </nav>
      <div class="overlay" data-close></div>
      <aside class="drawer" aria-label="শপিং ব্যাগ">
        <div class="drawer__head"><h3>আপনার ব্যাগ</h3><button class="icon-btn" aria-label="বন্ধ করুন" data-close>${ic("close")}</button></div>
        <div class="drawer__body" id="bagBody"></div>
        <div class="drawer__foot" id="bagFoot"></div>
      </aside>
      <div class="modal" id="qvModal" role="dialog" aria-modal="true" aria-label="দ্রুত দেখুন"><button class="modal__close" aria-label="বন্ধ করুন" data-close>${ic("close")}</button><div id="qvBody"></div></div>
      <div class="modal modal--sm" id="orderModal" role="dialog" aria-modal="true" aria-label="অর্ডার"><button class="modal__close" aria-label="বন্ধ করুন" data-close>${ic("close")}</button><div class="order-box" id="orderBody"></div></div>
      <div class="fab" id="fab">
        <a class="fab__item" href="${fbLink()}" target="_blank" rel="noopener"><span>মেসেঞ্জার</span><i style="background:var(--fb)">${FB}</i></a>
        <a class="fab__item" href="${telLink()}"><span>কল করুন</span><i style="background:var(--maroon)">${ic("phone")}</i></a>
        <a class="fab__item" href="${waLink(`আসসালামু আলাইকুম, ${S.brandBn} থেকে কিছু জানতে চাই।`)}" target="_blank" rel="noopener"><span>হোয়াটসঅ্যাপ</span><i style="background:var(--wa)">${WA}</i></a>
        <button class="fab__main" aria-label="যোগাযোগ করুন">${ic("chat")}</button>
      </div>
      <div class="toast" id="toast" role="status">${ic("check")}<span></span></div>`;
    document.body.append(...extra.children);

    // footer
    const footer = document.createElement("footer");
    footer.className = "footer";
    footer.innerHTML = `
      <div class="wrap">
        <div class="footer__grid">
          <div>
            <img class="footer__logo" src="${A}logo/alpona-ghor-logo-light-for-dark-bg-600w.png" alt="${esc(S.brandBn)}" loading="lazy">
            <p style="margin-top:12px;max-width:30ch">${esc(S.tagline)}</p>
            <div class="socials">
              <a href="https://facebook.com/${esc(S.facebookPage)}" target="_blank" rel="noopener" aria-label="Facebook">${FB}</a>
              <a href="${waLink()}" target="_blank" rel="noopener" aria-label="WhatsApp">${WA}</a>
              <a href="${telLink()}" aria-label="Phone">${ic("phone")}</a>
            </div>
          </div>
          <div><h4>কালেকশন</h4><ul>${C.map((c) => `<li><a href="${href.shop(c.id)}">${esc(c.name)}</a></li>`).join("")}</ul></div>
          <div><h4>সহায়তা</h4><ul><li><a href="${href.home("#how")}">কীভাবে অর্ডার করবেন</a></li><li><a href="${href.home("#contact")}">যোগাযোগ</a></li><li><a href="${href.shop()}">সব পোশাক</a></li></ul></div>
          <div><h4>যোগাযোগ</h4><ul>
            <li><a href="${telLink()}">${bn(S.phone)}</a></li>
            <li><a href="https://facebook.com/${esc(S.facebookPage)}" target="_blank" rel="noopener">fb.com/${esc(S.facebookPage)}</a></li>
            <li>${esc(S.address)}</li>
            <li style="font-size:.85rem;opacity:.75">${esc(S.deliveryNote)}</li></ul></div>
        </div>
        <div class="footer__bottom"><span>© ${bn(new Date().getFullYear())} ${esc(S.brandBn)} · সর্বস্বত্ব সংরক্ষিত</span><span>ভালোবাসায় বোনা, বাংলায় ✦</span></div>
      </div>`;
    document.body.append(footer);

    // nav scroll behaviour
    let lastY = 0;
    const onScroll = () => {
      const y = window.scrollY;
      if (view === "home") nav.classList.toggle("is-solid", y > 60);
      nav.classList.toggle("is-hidden", y > 400 && y > lastY && !document.body.classList.contains("lock"));
      lastY = y;
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    layout.onScroll = onScroll;

    // open / close
    $("[data-open-menu]").addEventListener("click", () => openLayer($(".mmenu")));
    $("[data-open-bag]").addEventListener("click", openBag);
    document.addEventListener("click", (e) => { if (e.target.closest("[data-close]")) closeAll(); });
    document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeAll(); });
    $(".fab__main").addEventListener("click", () => $("#fab").classList.toggle("open"));

    // decorative svgs that live in the static html
    $$("[data-mandala]").forEach((el) => (el.outerHTML = mandala(el.dataset.mandala)));
    $$("[data-line]").forEach((el) => (el.outerHTML = alponaLine));
  }

  function openLayer(el, withOverlay = false) {
    closeAll(true);
    el.classList.add("open");
    if (withOverlay) $(".overlay").classList.add("show");
    document.body.classList.add("lock");
  }
  function closeAll(silent) {
    $$(".mmenu.open, .drawer.open, .modal.open").forEach((x) => x.classList.remove("open"));
    $(".overlay")?.classList.remove("show");
    document.body.classList.remove("lock");
    if (silent !== true) $("#fab")?.classList.remove("open");
  }

  let toastT;
  function toast(msg) {
    const t = $("#toast");
    $("span", t).textContent = msg;
    t.classList.add("show");
    clearTimeout(toastT);
    toastT = setTimeout(() => t.classList.remove("show"), 2600);
  }

  /* ---------- bag (saved in this browser only) ---------- */
  let bag = [];
  const saveBag = () => { store.set("ag_bag", bag); renderBag(); };
  function addToBag(id, size, qty = 1) {
    const p = byId(id);
    if (!p || !p.inStock) return;
    size = size || p.sizes[0];
    const ex = bag.find((x) => x.id === id && x.size === size);
    ex ? (ex.qty += qty) : bag.push({ id, size, qty });
    saveBag();
    const c = $(".bag-count");
    c.classList.remove("bump"); void c.offsetWidth; c.classList.add("bump");
    toast(`“${p.name}” ব্যাগে যোগ হয়েছে`);
  }
  function renderBag() {
    const count = bag.reduce((s, x) => s + x.qty, 0);
    const c = $(".bag-count");
    c.textContent = bn(count);
    c.classList.toggle("show", count > 0);
    const body = $("#bagBody"), foot = $("#bagFoot");
    if (!bag.length) {
      body.innerHTML = `<div class="bag-empty"><img src="${A}emblem/alpona-ghor-emblem-transparent-256w.png" alt="">ব্যাগ এখনো খালি<br><br><a class="btn btn--primary" href="${href.shop()}" data-close>কেনাকাটা শুরু করুন</a></div>`;
      foot.innerHTML = "";
      return;
    }
    body.innerHTML = bag.map((x, i) => {
      const p = byId(x.id);
      return `<div class="bag-item">
        <a href="${href.product(p.id)}" data-close><img src="${p.images[0]}" alt="${esc(p.name)}"></a>
        <div><h4>${esc(p.name)}</h4><small>সাইজ: ${esc(x.size)} · ${money(p.price)}</small><br>
          <div class="qty"><button data-q="${i}" data-d="-1" aria-label="কমান">${ic("minus")}</button><span>${bn(x.qty)}</span><button data-q="${i}" data-d="1" aria-label="বাড়ান">${ic("plus")}</button></div></div>
        <button class="bag-item__rm" data-rm="${i}" aria-label="মুছুন">${ic("trash")}</button></div>`;
    }).join("");
    const total = bag.reduce((s, x) => s + byId(x.id).price * x.qty, 0);
    foot.innerHTML = `<div class="drawer__total"><span>মোট</span><span>${money(total)}</span></div>
      <p class="drawer__note">${esc(S.deliveryNote)}</p>
      <button class="btn btn--primary btn--block" data-checkout>অর্ডার কনফার্ম করুন ${ic("right")}</button>`;
  }
  document.addEventListener("click", (e) => {
    const q = e.target.closest("[data-q]"), rm = e.target.closest("[data-rm]");
    if (q) { const it = bag[q.dataset.q]; it.qty += +q.dataset.d; if (it.qty < 1) bag.splice(q.dataset.q, 1); saveBag(); }
    if (rm) { bag.splice(rm.dataset.rm, 1); saveBag(); }
    if (e.target.closest("[data-checkout]")) {
      const lines = bag.map((x, i) => { const p = byId(x.id); return `${bn(i + 1)}. ${p.name} (${p.id}) — সাইজ: ${x.size} × ${bn(x.qty)} = ${money(p.price * x.qty)}`; });
      const total = bag.reduce((s, x) => s + byId(x.id).price * x.qty, 0);
      openOrder(`আসসালামু আলাইকুম, আমি অর্ডার করতে চাই:\n\n${lines.join("\n")}\n\nমোট: ${money(total)} (ডেলিভারি চার্জ আলাদা)\n\nনাম:\nঠিকানা:\nফোন:`);
    }
  });
  function openBag() { renderBag(); openLayer($(".drawer"), true); }

  /* ---------- order popup ---------- */
  function orderText(p, size, qty = 1) {
    if (!p.inStock) return `আসসালামু আলাইকুম, এই পোশাকটি আবার কবে পাওয়া যাবে?\n\n${p.name} (কোড: ${p.id})\n${abs(href.product(p.id))}`;
    return `আসসালামু আলাইকুম, আমি এই পোশাকটি অর্ডার করতে চাই:\n\n${p.name} (কোড: ${p.id})\nসাইজ: ${size}\nপরিমাণ: ${bn(qty)}\nদাম: ${money(p.price * qty)}\n${abs(href.product(p.id))}\n\nনাম:\nঠিকানা:\nফোন:`;
  }
  function openOrder(text) {
    $("#orderBody").innerHTML = `
      <img class="em" src="${A}emblem/alpona-ghor-emblem-transparent-256w.png" alt="">
      <h3>কীভাবে অর্ডার করবেন?</h3>
      <p>যেকোনো একটি মাধ্যমে মেসেজ দিন — আমরা দ্রুত উত্তর দেব।</p>
      <a class="btn btn--wa btn--block" href="${waLink(text)}" target="_blank" rel="noopener">${WA} হোয়াটসঅ্যাপে অর্ডার</a>
      <button class="btn btn--fb btn--block" data-fb>${FB} ফেসবুক মেসেঞ্জারে অর্ডার</button>
      <a class="btn btn--ghost btn--block" style="color:var(--maroon)" href="${telLink()}">${ic("phone")} সরাসরি কল করুন</a>
      <p class="order-box__phone">${bn(S.phone)}</p>`;
    $("[data-fb]", $("#orderBody")).addEventListener("click", async () => {
      try { await navigator.clipboard.writeText(text); toast("অর্ডারের মেসেজ কপি হয়েছে — মেসেঞ্জারে পেস্ট করুন"); } catch (e) {}
      setTimeout(() => window.open(fbLink(), "_blank", "noopener"), 600);
    });
    openLayer($("#orderModal"), true);
  }

  /* ---------- product card ---------- */
  function badgeHtml(p) {
    if (!p.inStock) return `<span class="badge badge--out">স্টক শেষ</span>`;
    if (!p.badge) return "";
    const label = { new: "নতুন", hot: "জনপ্রিয়", sale: off(p) ? `-${bn(off(p))}%` : "সেল" }[p.badge];
    return label ? `<span class="badge badge--${p.badge}">${label}</span>` : "";
  }
  const priceHtml = (p) => `${money(p.price)} ${p.oldPrice > p.price ? `<del>${money(p.oldPrice)}</del>` : ""}`;
  function card(p, i = 0) {
    return `<article class="card reveal${p.inStock ? "" : " card--out"}" style="--d:${(i % 4) * 0.08}s">
      <div class="card__top">
      <a class="card__media" href="${href.product(p.id)}" aria-label="${esc(p.name)}">
        ${badgeHtml(p)}
        <img src="${p.images[0]}" alt="${esc(altOf(p, 0))}" loading="lazy" decoding="async" width="800" height="1000">
        ${p.images[1] ? `<img class="alt" src="${p.images[1]}" alt="" loading="lazy" decoding="async" width="800" height="1000">` : ""}
      </a>
      <div class="card__actions">
        <button data-qv="${p.id}" aria-label="দ্রুত দেখুন">${ic("eye")}<span class="lbl">দেখুন</span></button>
        ${p.inStock ? `<button class="sq" data-add="${p.id}" aria-label="ব্যাগে যোগ করুন">${ic("bag")}</button>` : ""}
      </div>
      </div>
      <div class="card__body">
        <div class="card__cat">${esc(catName(p.category))}</div>
        <h3 class="card__name"><a href="${href.product(p.id)}">${esc(p.name)}</a></h3>
        <div class="price">${priceHtml(p)}</div>
      </div>
    </article>`;
  }
  document.addEventListener("click", (e) => {
    const add = e.target.closest("[data-add]"), qv = e.target.closest("[data-qv]");
    if (add) { e.preventDefault(); addToBag(add.dataset.add); }
    if (qv) { e.preventDefault(); quickView(qv.dataset.qv); }
  });

  function sizePicker(p) {
    return `<div><span class="label">সাইজ</span><div class="chips">${p.sizes.map((s, i) => `<button class="chip${i ? "" : " active"}" data-size="${esc(s)}">${esc(s)}</button>`).join("")}</div></div>`;
  }
  document.addEventListener("click", (e) => {
    const c = e.target.closest("[data-size]");
    if (!c) return;
    $$(".chip", c.parentElement).forEach((x) => x.classList.remove("active"));
    c.classList.add("active");
  });
  const chosenSize = (root) => $(".chip.active[data-size]", root)?.dataset.size;

  function quickView(id) {
    const p = byId(id);
    $("#qvBody").innerHTML = `<div class="qv">
      <div class="qv__media"><img src="${p.images[0]}" alt="${esc(altOf(p, 0))}"></div>
      <div class="qv__info">
        <span class="card__cat">${esc(catName(p.category))}${p.fabric ? " · " + esc(p.fabric) : ""}</span>
        <h3>${esc(p.name)}</h3>
        <div class="price">${priceHtml(p)}</div>
        <p>${esc(p.description)}</p>
        ${p.inStock ? sizePicker(p) : `<p class="stock-out">এই মুহূর্তে স্টকে নেই</p>`}
        <button class="btn btn--primary" data-qv-order>${p.inStock ? "অর্ডার করুন" : "আবার কবে আসবে জানুন"}</button>
        ${p.inStock ? `<button class="btn btn--ghost" style="color:var(--maroon)" data-qv-add>${ic("bag")} ব্যাগে রাখুন</button>` : ""}
        <a class="head__more" href="${href.product(p.id)}" data-close style="align-self:flex-start">বিস্তারিত দেখুন ${ic("right")}</a>
      </div></div>`;
    const root = $("#qvBody");
    $("[data-qv-order]", root).onclick = () => openOrder(orderText(p, chosenSize(root)));
    const qa = $("[data-qv-add]", root);
    if (qa) qa.onclick = () => { addToBag(p.id, chosenSize(root)); closeAll(); };
    openLayer($("#qvModal"), true);
  }

  /* ---------- reveal on scroll ---------- */
  const io = "IntersectionObserver" in window ? new IntersectionObserver((es) => es.forEach((e) => {
    if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
  }), { threshold: 0.12, rootMargin: "0px 0px -40px 0px" }) : null;
  const reveal = () => $$(".reveal:not(.in)").forEach((el) => (io ? io.observe(el) : el.classList.add("in")));

  /* ---------- rail arrows ---------- */
  function rails() {
    $$("[data-rail]").forEach((n) => {
      const rail = document.getElementById(n.dataset.rail);
      $$("button", n).forEach((b) => b.addEventListener("click", () => {
        rail.scrollBy({ left: (b.dataset.dir === "next" ? 1 : -1) * rail.clientWidth * 0.8, behavior: "smooth" });
      }));
    });
  }

  /* ---------- swipe helper ---------- */
  function swipe(el, onLeft, onRight) {
    let x0 = null, y0 = null;
    el.addEventListener("touchstart", (e) => { x0 = e.touches[0].clientX; y0 = e.touches[0].clientY; }, { passive: true });
    el.addEventListener("touchend", (e) => {
      if (x0 === null) return;
      const dx = e.changedTouches[0].clientX - x0, dy = e.changedTouches[0].clientY - y0;
      if (Math.abs(dx) > 45 && Math.abs(dx) > Math.abs(dy)) dx < 0 ? onLeft() : onRight();
      x0 = null;
    });
  }

  /* =========================================================
     VIEWS
     ========================================================= */
  let view = "";

  /* ---------- HOME ---------- */
  const hero = { cur: -1, timer: 0, go: null };
  let homeBuilt = false, syncCats = () => {};
  function buildHome() {
    homeBuilt = true;
    const HERO_MS = 8000; // keep in sync with --hero-dur
    const el = $(".hero"), slides = $$(".hero__slide"), texts = $$(".hero__text");
    const dots = $(".hero__dots"), flare = $(".hero__flare");
    dots.innerHTML = slides.map((_, i) => `<button aria-label="স্লাইড ${bn(i + 1)}"></button>`).join("");
    hero.go = (n) => {
      const next = (n + slides.length) % slides.length;
      clearTimeout(hero.timer);
      hero.timer = setTimeout(() => hero.go(hero.cur + 1), HERO_MS);
      if (next === hero.cur) return;
      const prev = slides[hero.cur];
      if (prev) {
        prev.classList.remove("active");
        prev.classList.add("leaving");
        setTimeout(() => prev.classList.remove("leaving"), 1500);
      }
      hero.cur = next;
      slides[next].classList.remove("leaving");
      slides[next].classList.add("active");
      texts.forEach((t, i) => { t.classList.remove("show"); t.hidden = i !== next; });
      void texts[next].offsetWidth;
      texts[next].classList.add("show");
      if (flare) { flare.classList.remove("run"); void flare.offsetWidth; flare.classList.add("run"); }
      const light = slides[next].classList.contains("hero__slide--light");
      el.classList.toggle("is-light", light);
      document.body.classList.toggle("hero-light", light && view === "home");
      $$("button", dots).forEach((d, i) => d.classList.toggle("active", i === next));
      document.dispatchEvent(new CustomEvent("ag:slide", { detail: { index: next } }));
    };
    $$("button", dots).forEach((d, i) => d.addEventListener("click", () => hero.go(i)));
    document.addEventListener("visibilitychange", () => {
      if (view !== "home") return;
      if (document.hidden) { clearTimeout(hero.timer); el.classList.add("paused"); }
      else { el.classList.remove("paused"); hero.go(hero.cur + 1); }
    });
    swipe(el, () => hero.go(hero.cur + 1), () => hero.go(hero.cur - 1));

    // categories
    $("#cats").innerHTML = C.map((c, i) => `<a class="cat reveal" style="--d:${i * 0.08}s" href="${href.shop(c.id)}">
      <div class="cat__img"><img src="${c.image}" alt="${esc(c.name)}${c.nameEn ? ` — ${esc(c.nameEn)}` : ""}" loading="lazy" decoding="async"></div><div class="cat__name">${esc(c.name)}</div>${c.note ? `<div class="cat__note">${esc(c.note)}</div>` : ""}${c.price ? `<div class="cat__price">${esc(c.price)}</div>` : ""}</a>`).join("");

    // category row: show ‹ › arrows only when the row is wider than the screen
    const cats = $("#cats"), wrap = cats.parentElement;
    const [prevBtn, nextBtn] = $$(".cats-arrow", wrap);
    const syncArrows = syncCats = () => {
      const max = cats.scrollWidth - cats.clientWidth;
      prevBtn.hidden = cats.scrollLeft <= 4;
      nextBtn.hidden = cats.scrollLeft >= max - 4;
      wrap.classList.toggle("can-prev", !prevBtn.hidden);
      wrap.classList.toggle("can-next", !nextBtn.hidden);
    };
    $$(".cats-arrow", wrap).forEach((b) => b.addEventListener("click", () => {
      const step = (cats.querySelector(".cat")?.offsetWidth || 160) * 2;
      cats.scrollBy({ left: +b.dataset.catsDir * step, behavior: "smooth" });
    }));
    cats.addEventListener("scroll", syncArrows, { passive: true });
    window.addEventListener("resize", syncArrows);
    $$("img", cats).forEach((img) => img.addEventListener("load", syncArrows, { once: true }));
    syncArrows();

    // new arrivals rail & bestsellers (out-of-stock items are kept off the home page)
    const live = P.filter((p) => p.inStock);
    $("#newRail").innerHTML = live.filter((p) => p.badge === "new").concat(live.filter((p) => p.badge === "sale")).slice(0, 10).map(card).join("");
    $("#bestGrid").innerHTML = live.filter((p) => p.badge === "hot").concat(live.filter((p) => !p.badge)).slice(0, 8).map(card).join("");

    // video
    const vb = $(".video-box"), v = $("video", vb);
    $(".video-box__play", vb).addEventListener("click", () => { v.muted = true; v.play(); vb.classList.add("playing"); });
    v.addEventListener("click", () => { v.paused ? v.play() : v.pause(); });
    v.addEventListener("pause", () => vb.classList.remove("playing"));
    v.addEventListener("play", () => vb.classList.add("playing"));
    if (io) new IntersectionObserver(([e]) => { if (!e.isIntersecting && !v.paused) v.pause(); }).observe(vb);

    // contact buttons
    $("#ctaWa").href = waLink(`আসসালামু আলাইকুম, ${S.brandBn} থেকে কিছু জানতে চাই।`);
    $("#ctaFb").href = fbLink();
    $("#ctaCall").href = telLink();
    $("#ctaPhone").textContent = bn(S.phone);
  }
  function showHome() {
    if (!homeBuilt) buildHome();
    hero.go(hero.cur < 0 ? 0 : hero.cur);
    requestAnimationFrame(syncCats);
    document.body.classList.toggle("hero-light", $(".hero").classList.contains("is-light"));
    setSEO({
      title: S.seo.title || `${S.brandBn} — ${S.tagline}`,
      description: S.seo.description,
      url: base(),
      ld: [{
        "@type": "WebSite", "@id": base() + "#website", name: S.brandBn, alternateName: S.brandEn, url: base(), inLanguage: "bn",
        potentialAction: { "@type": "SearchAction", target: abs("?page=shop&q={search_term_string}"), "query-input": "required name=search_term_string" },
      }],
    });
  }
  function leaveHome() {
    clearTimeout(hero.timer);
    document.body.classList.remove("hero-light");
    const v = $(".video-box video");
    if (v && !v.paused) v.pause();
  }

  /* ---------- SHOP ---------- */
  const shopState = { cat: "all", sort: "default", q: "" };
  let shopBuilt = false;
  function buildShop() {
    shopBuilt = true;
    const chips = $("#catChips");
    chips.innerHTML = [{ id: "all", name: "সব" }, ...C].map((c) => `<button class="chip" data-cat="${c.id}">${esc(c.name)}</button>`).join("");
    chips.addEventListener("click", (e) => {
      const c = e.target.closest("[data-cat]");
      if (!c) return;
      shopState.cat = c.dataset.cat;
      history.replaceState(history.state, "", href.shop(shopState.cat));
      renderShop();
      shopSEO();
    });
    $("#sort").addEventListener("change", (e) => { shopState.sort = e.target.value; renderShop(); });
    $("#q").addEventListener("input", (e) => { shopState.q = e.target.value.trim().toLowerCase(); renderShop(); });
  }
  function renderShop() {
    const { cat: c, sort, q } = shopState;
    $$("#catChips .chip").forEach((x) => x.classList.toggle("active", x.dataset.cat === c));
    $("#shopTitle").textContent = c === "all" ? "সব পোশাক" : catName(c);
    $("#shopIntro").textContent = c === "all" ? "" : cat(c).description || "";
    let list = P.filter((p) => (c === "all" || p.category === c) &&
      (!q || [p.name, p.nameEn, catName(p.category), cat(p.category).nameEn, p.fabric, p.colors.join(" "), p.tags.join(" "), p.id].join(" ").toLowerCase().includes(q)));
    if (sort === "low") list = [...list].sort((a, b) => a.price - b.price);
    if (sort === "high") list = [...list].sort((a, b) => b.price - a.price);
    if (sort === "new") list = [...list].sort((a, b) => (b.badge === "new") - (a.badge === "new"));
    list = [...list].sort((a, b) => b.inStock - a.inStock); // sold-out items go last
    $("#resultCount").textContent = `${bn(list.length)} টি পোশাক`;
    $("#shopGrid").innerHTML = list.length ? list.map(card).join("") : `<div class="empty-state">কিছু পাওয়া যায়নি। অন্য কিছু খুঁজে দেখুন।</div>`;
    reveal();
  }
  function shopSEO() {
    const c = shopState.cat, ci = cat(c), list = P.filter((p) => c === "all" || p.category === c);
    const title = c === "all"
      ? `${S.seo.shopTitle || "সব পোশাক"} | ${S.brandBn}`
      : `${ci.name}${ci.nameEn ? ` (${ci.nameEn})` : ""} — দাম ও কালেকশন | ${S.brandBn}`;
    const url = abs(href.shop(c));
    setSEO({
      title,
      description: c === "all" ? S.seo.shopDescription : `${ci.description || ci.name} ${ci.price ? `দাম ${ci.price}।` : ""} ${S.deliveryNote}।`,
      image: c === "all" ? undefined : ci.image,
      url,
      ld: [
        crumbsLD([["হোম", base()], ["সব পোশাক", abs(href.shop())], ...(c === "all" ? [] : [[ci.name, url]])]),
        { "@type": "CollectionPage", name: title, url, inLanguage: "bn",
          mainEntity: { "@type": "ItemList", numberOfItems: list.length,
            itemListElement: list.map((p, i) => ({ "@type": "ListItem", position: i + 1, url: abs(href.product(p.id)), name: p.name })) } },
      ],
    });
  }
  function showShop(params) {
    if (!shopBuilt) buildShop();
    const c = params.get("cat") || "all";
    shopState.cat = c === "all" || C.some((x) => x.id === c) ? c : "all";
    if (params.has("q")) { shopState.q = params.get("q").trim().toLowerCase(); $("#q").value = params.get("q"); }
    renderShop();
    shopSEO();
    if (location.hash === "#search") setTimeout(() => $("#q").focus(), 350);
  }

  /* ---------- PRODUCT ---------- */
  let stickyIO = null;
  function showProduct(id) {
    const p = byId(id);
    const sb = $(".sticky-buy");
    if (!p) {
      $("#pd").innerHTML = `<div class="empty-state" style="padding:80px 0"><h1 style="color:var(--maroon)">পোশাকটি পাওয়া যায়নি</h1><p>হয়তো এটি সরিয়ে নেওয়া হয়েছে।</p><a class="btn btn--primary" href="${href.shop()}">সব পোশাক দেখুন</a></div>`;
      $("#related").innerHTML = P.slice(0, 8).map(card).join("");
      sb.innerHTML = "";
      setSEO({ title: `পোশাকটি পাওয়া যায়নি | ${S.brandBn}`, description: S.seo.description, url: abs(href.product(id || "")), noindex: true });
      return;
    }
    const imgs = p.images, ci = cat(p.category);
    $("#pd").innerHTML = `
      <nav class="crumbs" aria-label="ব্রেডক্রাম্ব"><a href="${href.home()}">হোম</a>/<a href="${href.shop(p.category)}">${esc(ci.name)}</a>/<span>${esc(p.name)}</span></nav>
      <article class="pd__grid">
        <div class="gallery">
          <div class="gallery__thumbs">${imgs.map((src, i) => `<button data-i="${i}" aria-label="ছবি ${bn(i + 1)}"><img src="${src}" alt="" loading="lazy"></button>`).join("")}</div>
          <div class="gallery__main">
            <div class="gallery__track">${imgs.map((src, i) => `<img src="${src}" alt="${esc(altOf(p, i))}" width="800" height="1000" ${i ? 'loading="lazy"' : 'fetchpriority="high"'}>`).join("")}</div>
            ${imgs.length > 1 ? `<button class="gallery__arrow prev" aria-label="আগের ছবি">${ic("left")}</button><button class="gallery__arrow next" aria-label="পরের ছবি">${ic("right")}</button>` : ""}
            <span class="gallery__count"></span>
          </div>
        </div>
        <div class="pd__info">
          <div>
            <span class="head__eyebrow">${esc(ci.name)}</span>
            <h1>${esc(p.name)}</h1>
            ${p.nameEn ? `<p class="pd__en" lang="en">${esc(p.nameEn)}</p>` : ""}
          </div>
          <div class="price">${priceHtml(p)}${off(p) ? `<span class="off">${bn(off(p))}% ছাড়</span>` : ""}</div>
          <p class="pd__desc">${esc(p.description)}</p>
          ${p.inStock ? `${sizePicker(p)}
          <div><span class="label">পরিমাণ</span><div class="qty" id="pdQty"><button data-pq="-1" aria-label="কমান">${ic("minus")}</button><span>১</span><button data-pq="1" aria-label="বাড়ান">${ic("plus")}</button></div></div>` : `<p class="stock-out">এই মুহূর্তে স্টকে নেই — মেসেজ দিলে আবার এলে জানিয়ে দেব।</p>`}
          <div class="pd__buy">
            <button class="btn btn--primary" data-order>${ic("chat")} ${p.inStock ? "এখনই অর্ডার করুন" : "আবার কবে আসবে জানুন"}</button>
            ${p.inStock ? `<button class="btn btn--ghost" style="color:var(--maroon)" data-addpd>${ic("bag")} ব্যাগে রাখুন</button>` : ""}
          </div>
          <div class="pd__perks">
            <div class="perk">${ic("truck")}সারা দেশে ডেলিভারি</div>
            <div class="perk">${ic("cash")}ক্যাশ অন ডেলিভারি</div>
            <div class="perk">${ic("swap")}সহজ এক্সচেঞ্জ</div>
          </div>
          <div class="acc">
            <details open><summary>বিস্তারিত</summary><div><dl>
              <dt>কোড</dt><dd>${esc(p.id.toUpperCase())}</dd>
              ${p.fabric ? `<dt>কাপড়</dt><dd>${esc(p.fabric)}</dd>` : ""}
              ${p.colors.length ? `<dt>রঙ</dt><dd>${p.colors.map(esc).join(", ")}</dd>` : ""}
              <dt>সাইজ</dt><dd>${p.sizes.map(esc).join(", ")}</dd></dl></div></details>
            <details><summary>ডেলিভারি ও পেমেন্ট</summary><div>${esc(S.deliveryNote)}। ২–৫ দিনের মধ্যে ডেলিভারি। পণ্য হাতে পেয়ে টাকা পরিশোধ করুন।</div></details>
            <details><summary>যত্ন</summary><div>${esc(p.care || "হালকা হাতে ধুয়ে ছায়ায় শুকান। জরির কাজে সরাসরি ইস্ত্রি করবেন না।")}</div></details>
          </div>
        </div>
      </article>`;

    // gallery slider
    const main = $(".gallery__main"), track = $(".gallery__track"), thumbs = $$(".gallery__thumbs button");
    const tImgs = $$("img", track);
    let g = 0;
    const show = (n) => {
      g = (n + imgs.length) % imgs.length;
      main.classList.remove("zoom");
      track.style.transform = `translateX(-${g * 100}%)`;
      thumbs.forEach((t, i) => t.classList.toggle("active", i === g));
      tImgs.forEach((t, i) => t.classList.toggle("cur", i === g));
      $(".gallery__count").textContent = `${bn(g + 1)} / ${bn(imgs.length)}`;
    };
    thumbs.forEach((t) => t.addEventListener("click", () => show(+t.dataset.i)));
    $(".gallery__arrow.prev")?.addEventListener("click", () => show(g - 1));
    $(".gallery__arrow.next")?.addEventListener("click", () => show(g + 1));
    swipe(main, () => show(g + 1), () => show(g - 1));
    track.addEventListener("click", (e) => {
      if (window.matchMedia("(hover: none)").matches) return;
      const r = main.getBoundingClientRect();
      main.style.setProperty("--zx", ((e.clientX - r.left) / r.width) * 100 + "%");
      main.style.setProperty("--zy", ((e.clientY - r.top) / r.height) * 100 + "%");
      main.classList.toggle("zoom");
    });
    main.addEventListener("mousemove", (e) => {
      if (!main.classList.contains("zoom")) return;
      const r = main.getBoundingClientRect();
      tImgs[g].style.transformOrigin = `${((e.clientX - r.left) / r.width) * 100}% ${((e.clientY - r.top) / r.height) * 100}%`;
    });
    show(0);

    // qty + order
    let qty = 1;
    $("#pdQty")?.addEventListener("click", (e) => {
      const b = e.target.closest("[data-pq]");
      if (!b) return;
      qty = Math.max(1, qty + +b.dataset.pq);
      $("#pdQty span").textContent = bn(qty);
    });
    const info = $(".pd__info");
    const doOrder = () => openOrder(orderText(p, chosenSize(info), qty));
    const doAdd = () => addToBag(p.id, chosenSize(info), qty);
    $("[data-order]").addEventListener("click", doOrder);
    $("[data-addpd]")?.addEventListener("click", doAdd);

    // sticky buy bar (mobile)
    sb.innerHTML = p.inStock
      ? `<button class="btn btn--ghost" style="color:var(--maroon);flex:0 0 56px" aria-label="ব্যাগে রাখুন">${ic("bag")}</button><button class="btn btn--primary">অর্ডার করুন · ${money(p.price)}</button>`
      : `<button class="btn btn--primary">আবার কবে আসবে জানুন</button>`;
    const btns = $$("button", sb);
    btns[btns.length - 1].onclick = doOrder;
    if (btns.length > 1) btns[0].onclick = doAdd;
    document.body.classList.add("has-sticky");
    if (io) {
      stickyIO = new IntersectionObserver(([e]) => sb.classList.toggle("show", !e.isIntersecting && e.boundingClientRect.top < 0));
      stickyIO.observe($(".pd__buy"));
    }

    // related
    const rel = P.filter((x) => x.category === p.category && x.id !== p.id && x.inStock)
      .concat(P.filter((x) => x.category !== p.category && x.inStock)).slice(0, 8);
    $("#related").innerHTML = rel.map(card).join("");
    $("#related").scrollLeft = 0;

    setSEO({
      title: `${p.name}${p.nameEn ? ` — ${p.nameEn}` : ""} | দাম ${money(p.price)} | ${S.brandBn}`,
      description: `${p.description} দাম ${money(p.price)}। ${S.deliveryNote}।`,
      image: imgs[0],
      url: abs(href.product(p.id)),
      type: "product",
      ld: [productLD(p), crumbsLD([["হোম", base()], [ci.name || "সব পোশাক", abs(href.shop(p.category))], [p.name, abs(href.product(p.id))]])],
    });
    meta('meta[property="product:price:amount"]', "content", String(p.price));
    meta('meta[property="product:price:currency"]', "content", S.currencyCode);
  }
  function leaveProduct() {
    stickyIO?.disconnect();
    stickyIO = null;
    const sb = $(".sticky-buy");
    sb.classList.remove("show");
    document.body.classList.remove("has-sticky");
  }

  /* =========================================================
     ROUTER (History API, query-string routes → works on any static host)
     ========================================================= */
  function route({ restoreY = null } = {}) {
    const params = new URLSearchParams(location.search);
    const next = params.has("product") ? "product" : params.get("page") === "shop" || params.has("cat") ? "shop" : "home";

    if (view === "home" && next !== "home") leaveHome();
    if (view === "product") leaveProduct();
    view = next;
    closeAll();
    $$("[data-view]").forEach((v) => (v.hidden = v.dataset.view !== next));
    document.body.dataset.page = next;
    nav.classList.toggle("nav--solid", next !== "home");
    if (next !== "home") nav.classList.remove("is-solid");

    if (next === "home") showHome();
    else if (next === "shop") showShop(params);
    else showProduct(params.get("product"));

    // active menu item
    const key = next === "home" ? (location.hash === "#contact" ? "contact" : "home") : next === "shop" ? (shopState.cat === "all" ? "shop" : shopState.cat) : "";
    $$(".nav__links a").forEach((a) => a.classList.toggle("active", a.dataset.k === key));

    // scroll position
    if (restoreY !== null) scrollToY(restoreY);
    else if (location.hash && location.hash !== "#search" && document.getElementById(location.hash.slice(1))) {
      requestAnimationFrame(() => scrollToEl(document.getElementById(location.hash.slice(1))));
    } else scrollToY(0);
    layout.onScroll();
    reveal();
    document.dispatchEvent(new CustomEvent("ag:route", { detail: { view: next } }));
  }

  function navigate(url) {
    // remember where we were, so "back" returns to the same spot
    history.replaceState({ y: window.scrollY }, "");
    if (url.search === location.search && url.hash && normPath(url.pathname) === normPath(location.pathname)) {
      history.pushState({ y: 0 }, "", url.href);
      const t = document.getElementById(url.hash.slice(1));
      if (t) { closeAll(); scrollToEl(t); return; }
    } else {
      history.pushState({ y: 0 }, "", url.href);
    }
    route();
  }

  // intercept internal links so the page never reloads
  document.addEventListener("click", (e) => {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    const a = e.target.closest("a[href]");
    if (!a || (a.target && a.target !== "_self") || a.hasAttribute("download")) return;
    const url = new URL(a.href, location.href);
    if (url.origin !== location.origin || normPath(url.pathname) !== normPath(location.pathname)) return;
    e.preventDefault();
    navigate(url);
  });
  window.addEventListener("popstate", (e) => route({ restoreY: e.state && typeof e.state.y === "number" ? e.state.y : 0 }));
  if ("scrollRestoration" in history) history.scrollRestoration = "manual";

  /* =========================================================
     BOOT
     ========================================================= */
  (function loader() {
    const l = $(".loader");
    if (l && !$(".loader__ring", l)) $(".loader__mark", l).insertAdjacentHTML("afterbegin", mandala("loader__ring"));
  })();

  Promise.all([getJSON("data/site.json"), getJSON("data/products.json")])
    .then(([site, products]) => {
      normalise(site, products);
      Object.assign(window.AG, { data: { S, P, C }, bn, money, href });
      layout();
      bag = store.get("ag_bag", []).filter((x) => byId(x.id) && byId(x.id).inStock);
      renderBag();
      rails();
      route();
      const hide = () => $(".loader")?.classList.add("done");
      if (document.readyState === "complete") setTimeout(hide, 200);
      else { window.addEventListener("load", () => setTimeout(hide, 300)); setTimeout(hide, 2500); }
    })
    .catch((err) => { console.error(err); showError(err.message); });
})();
