/* =========================================================
   আলপনা ঘর — Motion layer
   Smooth scrolling (Lenis) + scroll-linked animation (GSAP ScrollTrigger)
   on top of app.js. Every effect here is optional: if this file or the
   libraries in assets/vendor/ are missing, the site still works.

   Rules this file follows:
   - Only transform / opacity / clip-path are animated.
   - Parallax, scrubbing, smooth wheel and magnetic buttons run on desktop only.
   - "Reduce motion" in the visitor's system settings turns all of it off.
   ========================================================= */
(function () {
  "use strict";
  const AG = (window.AG = window.AG || {});
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const mq = (q) => window.matchMedia(q).matches;
  const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  const reduce = mq("(prefers-reduced-motion: reduce)");
  const finePointer = mq("(hover: hover) and (pointer: fine)");
  const animate = !!(window.gsap && window.ScrollTrigger) && !reduce;
  const DESKTOP = "(min-width: 901px)";
  if (animate) gsap.registerPlugin(ScrollTrigger);

  /* ---------- Smooth scrolling (mouse wheel / trackpad only; touch stays native) ---------- */
  let lenis = null;
  if (animate && finePointer && window.Lenis) {
    lenis = new Lenis({
      lerp: 0.12,
      smoothWheel: true,
      // menus, the bag drawer and popups scroll on their own
      prevent: (node) => !!(node && node.closest && node.closest(".drawer, .modal, .mmenu, [data-lenis-prevent]")),
    });
    AG.lenis = lenis;
    lenis.on("scroll", ScrollTrigger.update);
    gsap.ticker.add((t) => lenis.raf(t * 1000));
    gsap.ticker.lagSmoothing(0);
    // app.js adds body.lock while a menu / drawer / popup is open
    new MutationObserver(() => (document.body.classList.contains("lock") ? lenis.stop() : lenis.start()))
      .observe(document.body, { attributes: true, attributeFilter: ["class"] });
  }

  /* ---------- Magnetic pull for a few key buttons (desktop) ---------- */
  function magnetic(el, strength = 0.28, max = 10) {
    if (!finePointer || reduce || el.dataset.magnetic !== undefined) return;
    el.dataset.magnetic = "";
    el.addEventListener("pointermove", (e) => {
      const r = el.getBoundingClientRect();
      const x = Math.max(-max, Math.min(max, (e.clientX - r.left - r.width / 2) * strength));
      const y = Math.max(-max, Math.min(max, (e.clientY - r.top - r.height / 2) * strength));
      el.style.translate = `${x.toFixed(1)}px ${y.toFixed(1)}px`;
    });
    el.addEventListener("pointerleave", () => (el.style.translate = ""));
  }

  /* ---------- Things that live on every page ---------- */
  function initGlobal() {
    const S = AG.data.S;
    const footer = $(".footer");
    if (footer && !$(".footer__mark", footer)) footer.insertAdjacentHTML("afterbegin", `<div class="footer__mark" aria-hidden="true">${esc(S.brandBn)}</div>`);

    $$(".rail-nav button, .head__more").forEach((b) => magnetic(b, 0.3, 6));

    if (!animate) return;
    gsap.matchMedia().add(DESKTOP, () => {
      gsap.fromTo(".footer__mark", { yPercent: 35 }, {
        yPercent: 0, ease: "none",
        scrollTrigger: { trigger: ".footer", start: "top bottom", end: "bottom bottom", scrub: true },
      });
    });
    window.addEventListener("load", () => ScrollTrigger.refresh());
  }

  /* ---------- Home ---------- */
  function initHome() {
    stats();
    heroFloats();
    ctaGlow();
    $$(".hero__text .btn").forEach((b) => magnetic(b));

    if (!animate) return;
    const mm = gsap.matchMedia();

    // Parallax depth in the hero: photo drifts slower than the text, floating cards faster.
    mm.add(DESKTOP, () => {
      const st = { trigger: ".hero", start: "top top", end: "bottom top", scrub: true };
      gsap.to(".hero__slide", { yPercent: 14, ease: "none", scrollTrigger: st });
      gsap.to(".hero__content .wrap", { y: -110, opacity: 0.15, ease: "none", scrollTrigger: { ...st } });
      gsap.to(".hero-float--peek", { y: -170, ease: "none", scrollTrigger: { ...st } });
      gsap.to(".hero-float--chip", { y: -90, ease: "none", scrollTrigger: { ...st } });
      gsap.to(".hero__dots, .hero__scroll", { opacity: 0, ease: "none", scrollTrigger: { ...st, end: "30% top" } });

      // Story: the video frame opens up, the GIF drifts inside its arch, the emblem turns.
      gsap.fromTo(".video-box", { clipPath: "inset(7% 6% 7% 6% round 24px)" }, {
        clipPath: "inset(0% 0% 0% 0% round 24px)", ease: "none",
        scrollTrigger: { trigger: ".story", start: "top 85%", end: "top 20%", scrub: 0.6 },
      });
      gsap.fromTo(".gif-card img", { yPercent: -6, scale: 1.14 }, {
        yPercent: 6, scale: 1.14, ease: "none",
        scrollTrigger: { trigger: ".gif-card", start: "top bottom", end: "bottom top", scrub: true },
      });
      gsap.to(".story__emblem", { rotate: 75, ease: "none", scrollTrigger: { trigger: ".story", start: "top bottom", end: "bottom top", scrub: true } });
      gsap.to(".cta__mandala", { rotate: -60, ease: "none", scrollTrigger: { trigger: ".cta", start: "top bottom", end: "bottom top", scrub: true } });
    });

    // "How to order": the dotted connector fills as you scroll past the steps.
    mm.add("(min-width: 721px)", () => {
      gsap.fromTo(".steps__line i", { scaleX: 0 }, {
        scaleX: 1, ease: "none",
        scrollTrigger: { trigger: ".steps", start: "top 78%", end: "bottom 62%", scrub: 0.5 },
      });
    });
  }

  /* At-a-glance numbers: filled from the JSON and counted up once when they come into view. */
  function stats() {
    const { P, C } = AG.data;
    const vals = { products: P.length >= 20 ? Math.floor(P.length / 10) * 10 : P.length, categories: C.length };
    $$("[data-stat]").forEach((el) => {
      const key = el.dataset.stat;
      const n = key in vals ? vals[key] : Number(key);
      if (!Number.isFinite(n)) return;
      el.textContent = AG.bn(n);
      if (!animate) return;
      // reserve the final width so nothing shifts while counting
      el.style.display = "inline-block";
      el.style.minWidth = el.getBoundingClientRect().width + "px";
      el.style.textAlign = "right";
      el.textContent = AG.bn(0);
      const o = { v: 0 };
      gsap.to(o, {
        v: n, duration: 1.8, ease: "power3.out",
        scrollTrigger: { trigger: el, start: "top 92%", once: true },
        onUpdate: () => (el.textContent = AG.bn(Math.round(o.v))),
      });
    });
  }

  /* Floating cards over the hero (wide screens): a product from the current slide's
     collection, plus a delivery chip. Both bob gently and follow the mouse a little. */
  function heroFloats() {
    const hero = $(".hero");
    if (!hero || $(".hero-float", hero)) return;
    const { P } = AG.data;
    const used = new Set();
    const picks = $$(".hero__text").map((t) => {
      const a = $("a[href]", t);
      const c = a ? new URL(a.getAttribute("href"), location.href).searchParams.get("cat") : null;
      const pool = P.filter((p) => p.inStock && (!c || p.category === c));
      const ranked = [...pool.filter((p) => p.badge === "hot"), ...pool.filter((p) => p.badge === "new"), ...pool];
      const pick = ranked.find((p) => !used.has(p.id)) || ranked[0] || null;
      if (pick) used.add(pick.id);
      return pick;
    });

    hero.insertAdjacentHTML("beforeend", `
      <div class="hero-float hero-float--chip" data-depth="22"><div class="hero-float__bob">
        <div class="hero-chip"><i><svg class="i" viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5"/></svg></i>ক্যাশ অন ডেলিভারি · সারা দেশে</div>
      </div></div>
      <div class="hero-float hero-float--peek" data-depth="12"><div class="hero-float__bob">
        <a class="hero-peek" href="./"></a>
      </div></div>`);
    const peek = $(".hero-peek", hero), chip = $(".hero-chip", hero);

    const fill = (i) => {
      const p = picks[i];
      peek.parentElement.hidden = !p;
      if (!p) return;
      peek.href = AG.href.product(p.id);
      peek.setAttribute("aria-label", `${p.name} — ${AG.money(p.price)}`);
      peek.innerHTML = `<span class="hero-peek__img"><img src="${esc(p.images[0])}" alt="" decoding="async" width="62" height="78"></span>
        <span class="hero-peek__txt"><small>এই কালেকশন থেকে</small><b>${esc(p.name)}</b><span>${AG.money(p.price)}</span></span>
        <span class="hero-peek__go"><svg class="i" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg></span>`;
    };
    const current = () => Math.max(0, $$(".hero__slide").findIndex((s) => s.classList.contains("active")));
    fill(current());
    // enter after the headline and button have landed
    setTimeout(() => chip.classList.add("in"), reduce ? 0 : 1900);
    setTimeout(() => peek.classList.add("in"), reduce ? 0 : 2250);

    let swapT;
    document.addEventListener("ag:slide", (e) => {
      if (!peek.classList.contains("in")) return fill(e.detail.index);
      clearTimeout(swapT);
      peek.classList.add("swap");
      swapT = setTimeout(() => { fill(e.detail.index); peek.classList.remove("swap"); }, 450);
    });

    // gentle mouse depth (desktop only); the loop stops itself once settled
    if (!finePointer || reduce) return;
    const floats = $$(".hero-float", hero).map((el) => ({ el, d: +el.dataset.depth, x: 0, y: 0 }));
    let tx = 0, ty = 0, raf = 0;
    const tick = () => {
      let moving = false;
      floats.forEach((f) => {
        f.x += (tx * f.d - f.x) * 0.08;
        f.y += (ty * f.d - f.y) * 0.08;
        if (Math.abs(tx * f.d - f.x) > 0.05 || Math.abs(ty * f.d - f.y) > 0.05) moving = true;
        f.el.style.translate = `${f.x.toFixed(2)}px ${f.y.toFixed(2)}px`;
      });
      raf = moving ? requestAnimationFrame(tick) : 0;
    };
    const kick = () => { if (!raf) raf = requestAnimationFrame(tick); };
    hero.addEventListener("pointermove", (e) => {
      tx = (e.clientX / window.innerWidth - 0.5) * -2;
      ty = (e.clientY / window.innerHeight - 0.5) * -2;
      kick();
    });
    hero.addEventListener("pointerleave", () => { tx = ty = 0; kick(); });
  }

  /* Contact panel: a soft gold light follows the pointer. */
  function ctaGlow() {
    const cta = $(".cta");
    if (!cta || !finePointer || reduce) return;
    let raf = 0, x = 0, y = 0;
    cta.addEventListener("pointermove", (e) => {
      const r = cta.getBoundingClientRect();
      x = e.clientX - r.left; y = e.clientY - r.top;
      if (!raf) raf = requestAnimationFrame(() => { cta.style.setProperty("--mx", x + "px"); cta.style.setProperty("--my", y + "px"); raf = 0; });
    });
  }

  /* ---------- Wire up to app.js's router ---------- */
  let globalDone = false, homeDone = false;
  function onRoute(view) {
    if (!AG.data) return;
    if (!globalDone) { globalDone = true; initGlobal(); }
    if (view === "home" && !homeDone) { homeDone = true; initHome(); }
    // page height changes with every view: re-measure scroll positions
    if (lenis) lenis.resize();
    if (animate) requestAnimationFrame(() => ScrollTrigger.refresh());
  }
  document.addEventListener("ag:route", (e) => onRoute(e.detail.view));
  // app.js may have finished loading before this file ran
  if (AG.data && $(".nav")) onRoute(document.body.dataset.page);
})();
