// pixel site: the compare slider, the contact sheet, and the install copy button.
(() => {
  const $ = (s) => document.querySelector(s);
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;

  // ---- compare ------------------------------------------------------------------
  const stage = $("#stage");
  let pos = 50, dragging = false, touched = false;
  const set = (p) => {
    pos = Math.max(0, Math.min(100, p));
    stage.style.setProperty("--x", pos + "%");
    stage.setAttribute("aria-valuenow", Math.round(pos));
    $(".tag-l").style.opacity = pos < 30 ? 0 : 1;
    $(".tag-r").style.opacity = pos > 70 ? 0 : 1;
  };
  const fromEvent = (e) => {
    const r = stage.getBoundingClientRect();
    return ((e.clientX - r.left) / r.width) * 100;
  };
  stage.addEventListener("pointerdown", (e) => { dragging = touched = true; stage.setPointerCapture(e.pointerId); set(fromEvent(e)); });
  stage.addEventListener("pointermove", (e) => { if (dragging) set(fromEvent(e)); });
  stage.addEventListener("pointerup", () => { dragging = false; });
  stage.addEventListener("pointercancel", () => { dragging = false; });
  stage.addEventListener("keydown", (e) => {
    if (e.key === "ArrowLeft") { touched = true; set(pos - 5); e.preventDefault(); }
    if (e.key === "ArrowRight") { touched = true; set(pos + 5); e.preventDefault(); }
  });
  // a gentle hint of movement until someone touches it
  if (!reduce) {
    const t0 = performance.now();
    const drift = (t) => {
      if (touched) return;
      set(50 + Math.sin((t - t0) / 1400) * 14);
      requestAnimationFrame(drift);
    };
    setTimeout(() => requestAnimationFrame(drift), 1400);
  }
  set(50);

  // ---- install ------------------------------------------------------------------
  const copy = $("#copy");
  document.querySelectorAll(".ways button").forEach((b) => {
    b.addEventListener("click", () => {
      document.querySelectorAll(".ways button").forEach((x) => x.setAttribute("aria-selected", x === b));
      $("#cmd").textContent = b.dataset.cmd;
    });
  });
  copy.addEventListener("click", async () => {
    try { await navigator.clipboard.writeText($("#cmd").textContent); } catch (_) { /* ignore */ }
    copy.textContent = "copied";
    copy.classList.add("done");
    setTimeout(() => { copy.textContent = "copy"; copy.classList.remove("done"); }, 1600);
  });

  // ---- contact sheet ------------------------------------------------------------
  const I = {
    web: '<circle cx="13" cy="13" r="9"/><path d="M4 13h18M13 4c3 3 3 15 0 18M13 4c-3 3-3 15 0 18"/>',
    convert: '<path d="M5 9h13l-3-3M21 17H8l3 3"/>',
    resize: '<rect x="4" y="9" width="13" height="13"/><path d="M13 4h9v9M22 4l-7 7"/>',
    compress: '<path d="M13 3v8m0 0-3-3m3 3 3-3M13 23v-8m0 0-3 3m3-3 3 3M5 13h16"/>',
    crop: '<path d="M7 3v16h16M3 7h16v16"/>',
    rotate: '<path d="M20 13a7 7 0 1 1-2-5M20 4v5h-5"/>',
    strip: '<path d="M13 22s-7-6.2-7-12a7 7 0 0 1 14 0c0 5.8-7 12-7 12z"/><path d="M5 5l16 16"/>',
    favicon: '<rect x="4" y="4" width="18" height="18" rx="4"/><rect x="9" y="9" width="8" height="8" rx="2"/>',
    grid: '<rect x="4" y="4" width="7" height="7"/><rect x="15" y="4" width="7" height="7"/><rect x="4" y="15" width="7" height="7"/><rect x="15" y="15" width="7" height="7"/>',
    info: '<circle cx="13" cy="13" r="9"/><path d="M13 12v6M13 8.5v.5"/>',
  };
  const OPS = [
    ["web", "resize, strip, webp", "magick photo.jpg -auto-orient -resize '1920x7680>' -strip -quality 80 photo-web.webp"],
    ["convert", "webp avif jpg png", "magick logo.png -auto-orient -background white -flatten -quality 80 logo.jpg"],
    ["resize", "only ever shrinks", "magick hero.png -auto-orient -resize '1280x5120>' hero-1280.png"],
    ["compress", "same look, lighter", "magick shot.jpg -sampling-factor 4:2:0 -interlace JPEG -quality 78 shot-small.jpg"],
    ["crop", "1:1 · 4:5 · 16:9", "magick avatar.jpg -auto-orient -gravity center -crop 2000x2000+0+0 +repage avatar-1x1.jpg"],
    ["rotate", "fix sideways photos", "magick IMG_2041.jpg -auto-orient IMG_2041-rotated.jpg"],
    ["strip", "no GPS, no camera", "exiftool -all= -o IMG_2041-clean.jpg IMG_2041.jpg"],
    ["favicon", "every icon a site needs", "magick logo.png -background none -resize 256x256 -gravity center -extent 256x256 -define icon:auto-resize=48,32,16 favicon.ico"],
    ["grid", "a contact sheet", "magick -background '#141414' ( ( a.jpg … ) ( b.jpg … ) +append ) -append grid.jpg"],
    ["info", "size, camera, location", "magick identify -ping -format '%m|%w|%h|%[EXIF:GPSLatitude]' IMG_2041.jpg"],
  ];
  const tiles = $("#tiles"), peek = $("#peek");
  OPS.forEach(([name, what, cmd], i) => {
    const li = document.createElement("li");
    li.className = "tile" + (i === 0 ? " on" : "");
    li.dataset.n = String(i + 1).padStart(2, "0");
    li.innerHTML = `<svg viewBox="0 0 26 26" aria-hidden="true">${I[name]}</svg><span><b>${name}</b><small>${what}</small></span>`;
    const show = () => {
      tiles.querySelectorAll(".on").forEach((t) => t.classList.remove("on"));
      li.classList.add("on");
      peek.textContent = cmd;
    };
    li.addEventListener("mouseenter", show);
    li.addEventListener("click", show);
    tiles.appendChild(li);
  });

  // ---- reveal -------------------------------------------------------------------
  const io = new IntersectionObserver((es) => es.forEach((e) => {
    if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
  }), { threshold: 0.12 });
  document.querySelectorAll(".install, .sheet, .notes, .foot").forEach((el) => { el.classList.add("reveal"); io.observe(el); });
})();
