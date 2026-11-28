(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const bar = Object.assign(document.createElement("div"), { id: "bar" }); document.body.prepend(bar);
  const nav = $(".gj-nav");
  addEventListener("scroll", () => {
    const h = document.documentElement, p = scrollY / Math.max(1, h.scrollHeight - innerHeight);
    bar.style.width = p * 100 + "%"; nav.classList.toggle("sc", scrollY > 12);
  }, { passive: true });
  // spotlight kartu mengikuti kursor + tilt panel hero
  document.addEventListener("pointermove", (e) => {
    const c = e.target.closest?.(".card"); if (c) { const r = c.getBoundingClientRect(); c.style.setProperty("--mx", e.clientX - r.left + "px"); c.style.setProperty("--my", e.clientY - r.top + "px"); }
    const hp = e.target.closest?.(".hero-wrap"); const p = $(".hero-panel");
    if (hp && p && !calm) { const r = hp.getBoundingClientRect(); p.style.transform = `rotateY(${((e.clientX - r.left) / r.width - .5) * 14}deg) rotateX(${-((e.clientY - r.top) / r.height - .5) * 14}deg)`; }
    else if (p) p.style.transform = "";
  });
  // ripple tombol
  document.addEventListener("click", (e) => {
    const b = e.target.closest?.(".gj-btn,button.pri"); if (!b || calm) return;
    const r = b.getBoundingClientRect(), s = Math.max(r.width, r.height), d = document.createElement("span");
    d.className = "rip"; d.style.cssText = `width:${s}px;height:${s}px;left:${e.clientX - r.left - s / 2}px;top:${e.clientY - r.top - s / 2}px`;
    b.appendChild(d); setTimeout(() => d.remove(), 600);
  });
  const io = new IntersectionObserver((es) => es.forEach((x) => { if (x.isIntersecting) { x.target.classList.add("in"); io.unobserve(x.target); } }), { threshold: .12 });
  function count(el) {
    const n = parseInt(el.textContent, 10); if (isNaN(n) || calm || n === 0) return;
    const t0 = performance.now(); (function f(t) { const k = Math.min(1, (t - t0) / 900); el.textContent = Math.round(n * (1 - Math.pow(1 - k, 3))); if (k < 1) requestAnimationFrame(f); })(t0);
  }
  function enhance() {
    $$("#app .card,#app .gj-sec,#app .steps li,#app .role-row,#app .hello,#app .auth").forEach((el, i) => { if (el.classList.contains("rv") || el.closest(".rv.in")) return; el.style.setProperty("--d", Math.min(i % 5, 4)); el.classList.add("rv"); io.observe(el); });
    $$("#app table").forEach((t) => {
      if (!t.parentElement.classList.contains("tw")) { const w = document.createElement("div"); w.className = "tw"; t.replaceWith(w); w.appendChild(t); }
      const th = $$("thead th", t).map((x) => x.textContent);
      $$("tbody tr", t).forEach((tr, i) => { tr.style.setProperty("--i", i); $$("td", tr).forEach((td, j) => td.dataset.label = th[j] || ""); });
    });
    $$("#app .stat").forEach(count);
    const cur = location.hash.split("?")[0] || "#/";
    $$(".gj-menu a").forEach((a) => a.getAttribute("href") === cur ? a.setAttribute("aria-current", "page") : a.removeAttribute("aria-current"));
  }
  new MutationObserver(enhance).observe($("#app"), { childList: true });
  new MutationObserver(() => $$(".gj-menu a").forEach((a) => a.getAttribute("href") === (location.hash.split("?")[0] || "#/") ? a.setAttribute("aria-current", "page") : a.removeAttribute("aria-current"))).observe($("#nav"), { childList: true });
  // confetti saat booking berhasil
  new MutationObserver((ms) => ms.forEach((m) => m.addedNodes.forEach((n) => { if (!calm && /Booking berhasil|selesai/i.test(n.textContent || "") && n.classList?.contains("ok")) boom(); }))).observe($("#toast"), { childList: true });
  function boom() {
    const cols = ["#7394AC", "#B8D0DE", "#FFB020", "#354B60", "#fff"];
    for (let i = 0; i < 60; i++) { const c = document.createElement("i"); c.className = "cf"; c.style.cssText = `left:${40 + Math.random() * 20}%;background:${cols[i % 5]};--x:${(Math.random() - .5) * 700}px;animation-delay:${Math.random() * .3}s;border-radius:${i % 2 ? "50%" : "2px"}`; document.body.appendChild(c); setTimeout(() => c.remove(), 2800); }
  }
  enhance();
})();
