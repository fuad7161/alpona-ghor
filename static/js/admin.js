/* Admin pages: messages, uploads and "unsaved changes". Everything else is plain HTML and htmx. */
(function () {
  "use strict";
  const $ = (s, r = document) => r.querySelector(s);
  let timer, dirty = false, uploading = false;

  function say(text, error) {
    const el = $("#message");
    clearTimeout(timer);
    el.textContent = text;
    el.className = error ? "error" : "";
    el.hidden = false;
    timer = setTimeout(() => (el.hidden = true), error ? 9000 : 3500);
  }
  document.addEventListener("toast", (e) => say(e.detail.text, e.detail.bad)); // sent by the server
  document.addEventListener("htmx:sendError", () => say("Could not reach the server. Check your connection.", true));

  /* ---------- unsaved changes ---------- */
  const guarded = (e) => e.target.closest("[data-guard]") && e.target.type !== "file";
  document.addEventListener("input", (e) => { if (guarded(e)) dirty = true; });
  document.addEventListener("formSaved", () => (dirty = false));
  document.addEventListener("formReset", (e) => e.target.closest("form")?.reset());
  // Saving a new item, or deleting one, opens another page.
  document.addEventListener("htmx:beforeOnLoad", (e) => { if (e.detail.xhr.getResponseHeader("HX-Redirect")) dirty = false; });
  window.addEventListener("beforeunload", (e) => { if (dirty || uploading) e.preventDefault(); });
  document.addEventListener("htmx:beforeRequest", (e) => {
    if (!e.detail.boosted || !(dirty || uploading)) return;
    if (confirm(uploading ? "An upload is still running. Leave anyway?" : "You have unsaved changes. Leave without saving?")) dirty = false;
    else e.preventDefault();
  });

  /* ---------- uploads ---------- */
  // Makes a photo at most 1920px. GIFs, videos and small files are sent as they are.
  async function shrink(file) {
    if (!/^image\/(jpeg|png|webp)$/.test(file.type)) return file;
    try {
      const img = await createImageBitmap(file);
      const scale = Math.min(1, 1920 / Math.max(img.width, img.height));
      const canvas = Object.assign(document.createElement("canvas"), { width: Math.round(img.width * scale), height: Math.round(img.height * scale) });
      canvas.getContext("2d").drawImage(img, 0, 0, canvas.width, canvas.height);
      const save = (type) => new Promise((done) => canvas.toBlob(done, type, 0.84));
      let out = await save("image/webp"); // keeps see-through parts of logos
      if (out?.type !== "image/webp" && file.type === "image/jpeg") out = await save("image/jpeg"); // older Safari
      return out && out.size < file.size ? out : file;
    } catch { return file; }
  }
  async function send(url, file) {
    const data = new FormData();
    data.append("file", await shrink(file), "upload");
    let res;
    try { res = await fetch(url, { method: "POST", body: data, headers: { "HX-Request": "true" } }); }
    catch { throw new Error("Could not reach the server. Check your connection."); }
    if (res.status === 401) { dirty = uploading = false; location.href = "/admin/login"; throw new Error("Please log in again."); }
    if (!res.ok) throw new Error(JSON.parse(res.headers.get("HX-Trigger") || "{}").toast?.text || "The upload failed.");
    return res;
  }
  async function busy(work) {
    if (uploading) return say("Wait for the current upload to finish.", true);
    uploading = true;
    document.body.classList.add("busy");
    try { await work(); }
    catch (e) { say(e.message, true); }
    finally { uploading = false; document.body.classList.remove("busy"); }
  }

  document.addEventListener("change", (e) => {
    const input = e.target;
    if (input.type !== "file") return;
    const files = [...input.files];
    input.value = "";
    if (!files.length) return;

    if (input.dataset.media) { // product photos: saved straight away
      const url = input.dataset.media;
      if (files.some((f) => f.type.startsWith("video/")) && "hasVideo" in input.dataset && !confirm("This replaces the current video. Continue?")) return;
      busy(async () => {
        for (const [i, file] of files.entries()) {
          say(`Uploading ${i + 1} of ${files.length}…`);
          clearTimeout(timer);
          let html;
          try { html = await (await send(url, file)).text(); }
          catch (err) { throw new Error(`${file.name}: ${err.message}`); }
          htmx.swap("#media", html, { swapStyle: "outerHTML" });
        }
        say(files.length > 1 ? "All files added." : "Added.");
      });
      return;
    }
    const picker = input.closest("[data-picker]"); // one picture in a form: saved with the form
    busy(async () => {
      say("Uploading…");
      clearTimeout(timer);
      const { key, url } = await (await send("/admin/upload", files[0])).json();
      choose(picker, key, url);
      say("Uploaded. Press Save to use it.");
    });
  });

  function choose(picker, key, url) {
    $("input[type=hidden]", picker).value = key;
    const box = $(".preview", picker);
    box.replaceChildren();
    if (url) box.append(Object.assign(document.createElement(picker.dataset.picker === "video" ? "video" : "img"), { src: url, controls: true, alt: "" }));
    dirty = true;
    document.querySelectorAll(".crop").forEach((c) => {
      c.replaceChildren();
      if (url) c.append(Object.assign(document.createElement("img"), { src: url, alt: "" }));
    });
    crops();
  }
  document.addEventListener("click", (e) => {
    const use = e.target.closest("[data-use]");
    if (use) choose(use.closest("[data-picker]"), use.dataset.use, use.dataset.url);
    if (e.target.closest("[data-menu]")) {
      e.target.closest("[data-menu]").setAttribute("aria-expanded", document.body.classList.toggle("menu-open"));
    } else if (e.target.closest(".side a")) document.body.classList.remove("menu-open");
  });

  /* ---------- hero slides: preview of the visible part ---------- */
  function crops() {
    document.querySelectorAll("[data-focus]").forEach((r) => {
      const img = $(r.dataset.focus + " img");
      if (img) img.style.objectPosition = r.value + "% 70%";
    });
  }
  document.addEventListener("input", (e) => { if (e.target.dataset.focus) crops(); });
  document.addEventListener("htmx:afterSettle", crops);
  crops();
})();
