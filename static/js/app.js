/* =========================================================
   আলপনা ঘর — Storefront behaviour
   The server sends ready-made HTML (templates/shop/). Links, search and
   popups load through htmx; this file adds what happens in the browser:
   hero slider, photo gallery, bag, popups and scrolling.
   ========================================================= */
(function () {
  "use strict";
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const BN = "০১২৩৪৫৬৭৮৯";
  const bn = (v) => String(v).replace(/\d/g, (d) => BN[d]);
  const store = {
    get(k, d) { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch (e) { return d; } },
    set(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch (e) {} },
  };
  const AG = (window.AG = { bn });

  // Scrolling goes through the smooth-scroll engine (motion.js) when it is running.
  const scrollToY = (y) => {
    if (!AG.lenis) return window.scrollTo({ top: y, behavior: "instant" });
    AG.lenis.resize(); // the page may have just changed height
    AG.lenis.scrollTo(y, { immediate: true, force: true });
  };
  const scrollToEl = (el) => (AG.lenis ? AG.lenis.scrollTo(el, { force: true, duration: 1.2 }) : el.scrollIntoView({ behavior: "smooth" }));

  /* ---------- menu, drawer, popups, toast ---------- */
  function openLayer(el, withOverlay = false) {
    closeAll(true);
    el.classList.add("open");
    if (withOverlay) $(".overlay").classList.add("show");
    document.body.classList.add("lock");
  }
  function closeAll(silent) {
    $$(".mmenu.open, .drawer.open, .modal.open").forEach((x) => x.classList.remove("open"));
    $(".overlay").classList.remove("show");
    document.body.classList.remove("lock");
    if (silent !== true) $("#fab").classList.remove("open");
  }
  let toastT;
  function toast(msg) {
    const t = $("#toast");
    $("span", t).textContent = msg;
    t.classList.add("show");
    clearTimeout(toastT);
    toastT = setTimeout(() => t.classList.remove("show"), 2600);
  }

  // Loads a piece of HTML from the server into an element. Gives true when it worked.
  function load(method, url, target, values) {
    return new Promise((resolve) => {
      const el = $(target);
      el.addEventListener("htmx:afterRequest", function done(e) {
        if (e.target !== el) return;
        el.removeEventListener("htmx:afterRequest", done);
        resolve(!!e.detail.successful);
      });
      htmx.ajax(method, url, { source: el, target: el, swap: "innerHTML", values }).catch(() => {}); // told through "failed" below
    });
  }

  /* ---------- bag (saved in this browser; names and prices come from the server) ---------- */
  let bag = store.get("ag_bag", []);
  if (!Array.isArray(bag)) bag = [];
  function countBag() {
    const count = bag.reduce((s, x) => s + x.qty, 0), c = $(".bag-count");
    c.textContent = bn(count);
    c.classList.toggle("show", count > 0);
  }
  function saveBag() {
    store.set("ag_bag", bag);
    countBag();
    refreshBag();
  }
  // One request at a time; a change made meanwhile is sent right after.
  let refreshing = false, again = false;
  async function refreshBag() {
    if (refreshing) { again = true; return; }
    refreshing = true;
    do {
      again = false;
      const ok = await load("POST", "/bag", "#bagBody", { items: JSON.stringify(bag) });
      if (!ok || again) continue;
      bag = JSON.parse($("#bagFoot").dataset.items); // products that are gone or sold out have been left out
      store.set("ag_bag", bag);
      countBag();
    } while (again);
    refreshing = false;
  }
  function addToBag(id, name, size, qty = 1) {
    const ex = bag.find((x) => x.id === id && x.size === size);
    ex ? (ex.qty += qty) : bag.push({ id, size, qty });
    saveBag();
    const c = $(".bag-count");
    c.classList.remove("bump"); void c.offsetWidth; c.classList.add("bump");
    toast(`“${name}” ব্যাগে যোগ হয়েছে`);
  }
  async function order(items, direct) {
    if (await load("POST", "/order", "#orderBody", { items: JSON.stringify(items), direct: direct ? "1" : "" })) openLayer($("#orderModal"), true);
  }
  // The product a button belongs to: the quick view, or the product page.
  function chosen(btn) {
    const root = btn.closest("[data-product]") || $(".pd__info");
    return {
      id: root.dataset.product, name: root.dataset.name,
      size: $(".chip.active[data-size]", root)?.dataset.size || "", qty: Number(root.dataset.qty) || 1,
    };
  }

  /* ---------- clicks ---------- */
  document.addEventListener("click", async (e) => {
    const hit = (sel) => e.target.closest(sel);
    let b;
    if (hit("[data-close]")) closeAll();
    if (hit("[data-open-menu]")) openLayer($(".mmenu"));
    if (hit("[data-open-bag]")) openLayer($(".drawer"), true);
    if (hit(".fab__main")) $("#fab").classList.toggle("open");

    if ((b = hit("[data-add]"))) addToBag(b.dataset.add, b.dataset.name, b.dataset.firstSize);
    if ((b = hit("[data-qv]")) && (await load("GET", "/quick/" + encodeURIComponent(b.dataset.qv), "#qvBody"))) openLayer($("#qvModal"), true);

    if ((b = hit("[data-size]"))) {
      $$(".chip", b.parentElement).forEach((x) => x.classList.toggle("active", x === b));
    }
    if ((b = hit("[data-pq]"))) {
      const info = b.closest("[data-product]");
      info.dataset.qty = Math.min(99, Math.max(1, (Number(info.dataset.qty) || 1) + +b.dataset.pq));
      $("span", b.parentElement).textContent = bn(info.dataset.qty);
    }
    if ((b = hit("[data-to-bag]"))) {
      const p = chosen(b);
      addToBag(p.id, p.name, p.size, p.qty);
      if (b.closest(".modal")) closeAll();
    }
    if ((b = hit("[data-order]"))) { const { id, size, qty } = chosen(b); order([{ id, size, qty }], true); }

    if ((b = hit("[data-q]")) && bag[b.dataset.q]) {
      const it = bag[b.dataset.q];
      it.qty = Math.min(99, it.qty + +b.dataset.d);
      if (it.qty < 1) bag.splice(b.dataset.q, 1);
      saveBag();
    }
    if ((b = hit("[data-rm]"))) { bag.splice(b.dataset.rm, 1); saveBag(); }
    if (hit("[data-checkout]")) order(bag);
    if ((b = hit("[data-messenger]"))) {
      try { await navigator.clipboard.writeText(b.dataset.text); toast("অর্ডারের মেসেজ কপি হয়েছে — মেসেঞ্জারে পেস্ট করুন"); } catch (err) {}
      setTimeout(() => window.open(b.dataset.messenger, "_blank", "noopener"), 600);
    }

    // shop: category buttons
    if ((b = hit("[data-cat]"))) {
      $$("#catChips .chip").forEach((x) => x.classList.toggle("active", x === b));
      const form = $("#shopForm");
      form.elements.cat.value = b.dataset.cat;
      form.requestSubmit();
    }
    // sliding rows
    if ((b = hit("[data-rail] button"))) {
      const rail = document.getElementById(b.parentElement.dataset.rail);
      rail.scrollBy({ left: (b.dataset.dir === "next" ? 1 : -1) * rail.clientWidth * 0.8, behavior: "smooth" });
    }
  });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeAll(); });

  // A link to a place on the page we're already on: just scroll there.
  document.addEventListener("click", (e) => {
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    const a = e.target.closest("a[href]");
    if (!a || a.target) return;
    const url = new URL(a.href);
    if (!url.hash || url.origin !== location.origin || url.pathname !== location.pathname || url.search !== location.search) return;
    e.preventDefault();
    e.stopPropagation(); // before htmx sees it
    if (url.hash !== location.hash) history.pushState({ htmx: true }, "", url.href);
    closeAll();
    goToHash();
    markMenu();
  }, true);
  function goToHash() {
    if (location.hash === "#search") return setTimeout(() => $("#q")?.focus(), 350);
    const el = document.getElementById(location.hash.slice(1));
    if (el) requestAnimationFrame(() => scrollToEl(el));
  }

  /* ---------- helpers for the views ---------- */
  const io = new IntersectionObserver((es) => es.forEach((e) => {
    if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
  }), { threshold: 0.12, rootMargin: "0px 0px -40px 0px" });
  const reveal = () => $$(".reveal:not(.in)").forEach((el) => io.observe(el));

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

  /* ---------- HOME ----------
     "leaving" is an AbortSignal: it fires when the visitor goes to another view. */
  function initHero(leaving) {
    const el = $(".hero");
    if (!el) return;
    const ms = Number(el.dataset.seconds) * 1000;
    const slides = $$(".hero__slide", el), texts = $$(".hero__text", el), dots = $$(".hero__dots button", el), flare = $(".hero__flare", el);
    let cur = -1, timer = 0;
    const go = (n) => {
      const next = (n + slides.length) % slides.length;
      clearTimeout(timer);
      timer = setTimeout(() => go(cur + 1), ms);
      if (next === cur) return;
      const prev = slides[cur];
      if (prev) {
        prev.classList.remove("active");
        prev.classList.add("leaving");
        setTimeout(() => prev.classList.remove("leaving"), 1500);
      }
      cur = next;
      slides[next].classList.remove("leaving");
      slides[next].classList.add("active");
      texts.forEach((t, i) => { t.classList.remove("show"); t.hidden = i !== next; });
      void texts[next].offsetWidth;
      texts[next].classList.add("show");
      flare.classList.remove("run"); void flare.offsetWidth; flare.classList.add("run");
      const light = slides[next].classList.contains("hero__slide--light");
      el.classList.toggle("is-light", light);
      document.body.classList.toggle("hero-light", light);
      dots.forEach((d, i) => d.classList.toggle("active", i === next));
      document.dispatchEvent(new CustomEvent("ag:slide", { detail: { index: next } }));
    };
    dots.forEach((d, i) => d.addEventListener("click", () => go(i)));
    document.addEventListener("visibilitychange", () => {
      if (document.hidden) { clearTimeout(timer); el.classList.add("paused"); }
      else { el.classList.remove("paused"); go(cur + 1); }
    }, { signal: leaving });
    swipe(el, () => go(cur + 1), () => go(cur - 1));
    leaving.addEventListener("abort", () => { clearTimeout(timer); document.body.classList.remove("hero-light"); });
    go(0);
  }

  function initHome(leaving) {
    initHero(leaving);

    // category row: show ‹ › arrows only when the row is wider than the screen
    const cats = $("#cats");
    if (cats) {
      const wrap = cats.parentElement, [prevBtn, nextBtn] = $$(".cats-arrow", wrap);
      const sync = () => {
        const max = cats.scrollWidth - cats.clientWidth;
        prevBtn.hidden = cats.scrollLeft <= 4;
        nextBtn.hidden = cats.scrollLeft >= max - 4;
        wrap.classList.toggle("can-prev", !prevBtn.hidden);
        wrap.classList.toggle("can-next", !nextBtn.hidden);
      };
      [prevBtn, nextBtn].forEach((b) => b.addEventListener("click", () => {
        cats.scrollBy({ left: +b.dataset.catsDir * ($(".cat", cats)?.offsetWidth || 160) * 2, behavior: "smooth" });
      }));
      cats.addEventListener("scroll", sync, { passive: true });
      window.addEventListener("resize", sync, { signal: leaving });
      $$("img", cats).forEach((img) => img.addEventListener("load", sync, { once: true }));
      requestAnimationFrame(sync);
    }

    const box = $(".video-box");
    if (box) {
      const v = $("video", box);
      $(".video-box__play", box).addEventListener("click", () => { v.muted = true; v.play(); box.classList.add("playing"); });
      v.addEventListener("click", () => { v.paused ? v.play() : v.pause(); });
      v.addEventListener("pause", () => box.classList.remove("playing"));
      v.addEventListener("play", () => box.classList.add("playing"));
      const seen = new IntersectionObserver(([e]) => { if (!e.isIntersecting && !v.paused) v.pause(); });
      seen.observe(box);
      leaving.addEventListener("abort", () => seen.disconnect());
    }
  }

  /* ---------- PRODUCT ---------- */
  function initProduct(leaving) {
    const main = $(".gallery__main");
    if (!main) return; // product not found
    const track = $(".gallery__track", main), thumbs = $$(".gallery__thumbs button"), items = [...track.children];
    let g = 0;
    const show = (n) => {
      g = (n + items.length) % items.length;
      main.classList.remove("zoom");
      track.style.transform = `translateX(-${g * 100}%)`;
      thumbs.forEach((t, i) => t.classList.toggle("active", i === g));
      items.forEach((t, i) => { t.classList.toggle("cur", i === g); if (i !== g && t.pause) t.pause(); });
      $(".gallery__count", main).textContent = `${bn(g + 1)} / ${bn(items.length)}`;
      $(".gallery__count", main).hidden = items[g].tagName === "VIDEO"; // it would cover the video controls
    };
    thumbs.forEach((t) => t.addEventListener("click", () => show(+t.dataset.i)));
    $(".gallery__arrow.prev", main)?.addEventListener("click", () => show(g - 1));
    $(".gallery__arrow.next", main)?.addEventListener("click", () => show(g + 1));
    swipe(main, () => show(g + 1), () => show(g - 1));
    const at = (e) => {
      const r = main.getBoundingClientRect();
      return [((e.clientX - r.left) / r.width) * 100 + "%", ((e.clientY - r.top) / r.height) * 100 + "%"];
    };
    track.addEventListener("click", (e) => {
      if (window.matchMedia("(hover: none)").matches || e.target.tagName === "VIDEO") return;
      const [x, y] = at(e);
      main.style.setProperty("--zx", x);
      main.style.setProperty("--zy", y);
      main.classList.toggle("zoom");
    });
    main.addEventListener("mousemove", (e) => { if (main.classList.contains("zoom")) items[g].style.transformOrigin = at(e).join(" "); });
    show(0);

    // buy bar on phones, once the main button has scrolled away
    const bar = $(".sticky-buy");
    document.body.classList.add("has-sticky");
    const seen = new IntersectionObserver(([e]) => bar.classList.toggle("show", !e.isIntersecting && e.boundingClientRect.top < 0));
    seen.observe($(".pd__buy"));
    leaving.addEventListener("abort", () => { seen.disconnect(); document.body.classList.remove("has-sticky"); });
  }

  /* ---------- moving between views ---------- */
  const nav = $(".nav");
  let view = "", lastY = 0, leave = null;
  const overHero = () => view === "home" && !!$(".hero");
  function onScroll() {
    const y = window.scrollY;
    if (overHero()) nav.classList.toggle("is-solid", y > 60);
    nav.classList.toggle("is-hidden", y > 400 && y > lastY && !document.body.classList.contains("lock"));
    lastY = y;
  }
  window.addEventListener("scroll", onScroll, { passive: true });

  // Which menu link is the current page?
  function markMenu() {
    const key = (u) => {
      const q = u.searchParams;
      return q.has("product") ? "product" : q.get("page") === "shop" || q.has("cat") ? "shop/" + (q.get("cat") || "") : "home" + u.hash;
    };
    const links = $$(".nav__links a"), here = key(new URL(location.href));
    const is = (k) => links.some((a) => key(new URL(a.href)) === k);
    const want = !is(here) && here.startsWith("home") ? "home" : here;
    links.forEach((a) => a.classList.toggle("active", key(new URL(a.href)) === want));
  }

  function leaveView() {
    leave?.abort();
    leave = null;
    document.dispatchEvent(new CustomEvent("ag:leave"));
  }
  function initView(y) {
    const el = $("#view > [data-view]");
    if (!el || el.dataset.ready) return;
    el.dataset.ready = "1";
    leave = new AbortController();
    view = el.dataset.view;
    closeAll();
    document.body.dataset.page = view;
    nav.classList.toggle("nav--solid", !overHero());
    if (!overHero()) nav.classList.remove("is-solid");
    if (view === "home") initHome(leave.signal);
    if (view === "product") initProduct(leave.signal);
    markMenu();
    scrollToY(y || 0);
    if (location.hash && !y) goToHash();
    onScroll();
    reveal();
    AG.view = view;
    document.dispatchEvent(new CustomEvent("ag:route", { detail: { view } }));
  }

  // Remember how far down each page was, so "back" returns to the same spot.
  const places = {};
  if ("scrollRestoration" in history) history.scrollRestoration = "manual";
  document.addEventListener("htmx:beforeHistorySave", (e) => (places[e.detail.path] = window.scrollY));
  document.addEventListener("htmx:historyCacheMissLoad", leaveView);
  document.addEventListener("htmx:historyRestore", (e) => initView(places[e.detail.path]));

  document.addEventListener("htmx:beforeSwap", (e) => { if (e.detail.target.id === "view" && e.detail.shouldSwap) leaveView(); });
  document.addEventListener("htmx:afterSwap", (e) => {
    if (e.detail.target?.id === "view") initView();
    if (e.detail.target?.id === "shopResults") { reveal(); markMenu(); }
  });
  // If something goes wrong with a link, open it the ordinary way.
  const failed = (e) => {
    if (e.detail.boosted) location.href = e.detail.pathInfo.finalRequestPath;
    else toast("কিছু একটা সমস্যা হয়েছে। আবার চেষ্টা করুন।");
  };
  document.addEventListener("htmx:responseError", failed);
  document.addEventListener("htmx:sendError", failed);

  /* ---------- start ---------- */
  countBag();
  initView();
  // htmx is ready to load things only after the page has finished parsing
  document.addEventListener("DOMContentLoaded", refreshBag);
  const hide = () => $(".loader").classList.add("done");
  window.addEventListener("load", () => setTimeout(hide, 300));
  setTimeout(hide, 2500);
})();
