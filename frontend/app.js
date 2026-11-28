const API = () => (window.API_URL || "http://localhost:3000").replace(/\/$/, "");
const $ = (s) => document.querySelector(s);
const app = $("#app"), nav = $("#nav");

const store = {
  get token() { return localStorage.getItem("token"); },
  get user() { try { return JSON.parse(localStorage.getItem("user") || "null"); } catch { return null; } },
  set(token, user) { localStorage.setItem("token", token); localStorage.setItem("user", JSON.stringify(user)); },
  clear() { localStorage.removeItem("token"); localStorage.removeItem("user"); }
};

function esc(s) {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function toast(msg, type = "ok") {
  const d = document.createElement("div");
  d.className = "toast " + type;
  d.textContent = msg;
  $("#toast").appendChild(d);
  setTimeout(() => d.remove(), 3500);
}
function loading(v) { $("#loading").style.display = v ? "flex" : "none"; }

// Cegah double-submit saat tombol aksi sedang memanggil API.
async function withLock(btn, fn) {
  if (btn && btn.disabled) return;
  if (btn) btn.disabled = true;
  try {
    return await fn();
  } finally {
    if (btn && btn.isConnected) btn.disabled = false;
  }
}

async function api(path, opt = {}) {
  loading(true);
  try {
    const res = await fetch(API() + path, {
      ...opt,
      headers: {
        "Content-Type": "application/json",
        ...(store.token ? { Authorization: "Bearer " + store.token } : {}),
        ...(opt.headers || {})
      },
      body: opt.body ? JSON.stringify(opt.body) : undefined,
    });
    const data = await res.json().catch(() => ({}));
    if (res.status === 401) {
      // 401 pada /api/auth/login berarti kredensial salah, bukan sesi habis.
      if (path === "/api/auth/login" || path.startsWith("/api/auth/login?")) {
        const msg = data.pesan || "Email atau password salah";
        toast(msg, "err");
        throw new Error(msg);
      }
      store.clear();
      location.hash = "#/login";
      toast("Sesi habis, silakan masuk ulang", "err");
      throw new Error("401");
    }
    if (!res.ok) {
      let det = "";
      if (data.errors) {
        det = typeof data.errors === "string"
          ? " " + data.errors
          : " " + Object.values(data.errors).join("; ");
      }
      const msg = (data.pesan || "Permintaan gagal") + det;
      toast(msg, "err");
      throw new Error(msg);
    }
    return data.data;
  } finally {
    loading(false);
  }
}

function guard() {
  const pub = ["#/login", "#/register", ""];
  const h = location.hash.split("?")[0];
  if (!store.token && !pub.includes(h) && h !== "#/") {
    location.hash = "#/login";
    return false;
  }
  return true;
}

function renderNav() {
  const u = store.user;
  if (!u) {
    nav.innerHTML = `<a href="#/">Beranda</a><a href="#/login">Masuk</a><a class="cta" href="#/register">Daftar mahasiswa</a>`;
  } else {
    const first = (u.nama || "Akun").split(" ")[0];
    nav.innerHTML = `<a href="#/">Beranda</a><a href="#/dashboard">Dashboard</a><a href="#/dosen">Dosen</a><a href="#/slots">Slot</a><a href="#/bookings">Booking</a><a href="#/profil">${esc(first)} (${esc(u.role)})</a><button type="button" class="cta" onclick="logout(this)">Keluar</button>`;
  }
}
window.logout = (btn) => withLock(btn, async () => {
  try { await api("/api/auth/logout", { method: "POST" }); } catch {}
  store.clear();
  location.hash = "#/login";
  renderNav();
});

function badge(s) {
  const safe = esc(s);
  return `<span class="badge b-${safe}">${safe}</span>`;
}
function openModal(html) {
  $("#modalBox").innerHTML = html;
  $("#modal").classList.add("open");
  const f = $("#modalBox input, #modalBox textarea, #modalBox select, #modalBox button");
  if (f) f.focus();
}
function closeModal() { $("#modal").classList.remove("open"); }
window.closeModal = closeModal;
document.querySelector("#modal").addEventListener("click", (e) => { if (e.target.id === "modal") closeModal(); });
document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeModal(); });

const routes = {
  "/": vHome, "/login": vLogin, "/register": vRegister, "/dashboard": vDashboard,
  "/dosen": vDosen, "/slots": vSlots, "/bookings": vBookings, "/profil": vProfil,
};

window.addEventListener("hashchange", render);
renderNav();
render();

async function render() {
  if (!guard()) return;
  renderNav();
  const h = (location.hash.replace("#", "") || "/").split("?")[0];
  const fn = routes[h] || vHome;
  app.innerHTML = `<div class="gj-page"><div class="card sk" aria-busy="true"><b>Memuat...</b></div></div>`;
  try {
    await fn();
    const h1 = app.querySelector("h1");
    if (h1) document.title = h1.textContent + " - SiapKonsul";
  } catch (e) {
    if (e.message !== "401") {
      app.innerHTML = `<div class="gj-page"><div class="card"><h1>Gagal memuat</h1><p class="muted">Periksa koneksi atau URL API di config.js, lalu coba lagi.</p><p class="small muted">Detail: ${esc(e.message)}</p><p><a href="#/"><button type="button" class="ghost">Kembali ke beranda</button></a></p></div></div>`;
    }
  }
  const m = $("#app");
  if (m) m.focus({ preventScroll: true });
}

function vHome() {
  app.innerHTML = `
  <section class="gj-hero">
    <div>
      <span class="gj-kicker">Booking bimbingan untuk kampus</span>
      <h1>Bimbingan jelas, <em>tanpa antre berjam-jam.</em></h1>
      <p>SiapKonsul mencatat slot dosen, nomor antrean, dan hasil bimbingan dalam satu tempat. Mahasiswa memesan dari ponsel, dosen menyetujui dan menulis catatan, semua tersimpan.</p>
      <p><a class="gj-btn" href="#/register">Daftar sebagai mahasiswa</a> <a class="gj-btn ghost" href="#/login">Masuk ke akun</a></p>
    </div>
    <div class="hero-wrap"><div class="hero-panel" aria-label="Alur pemakaian">
      <h2>Alur pemakaian</h2>
      <ol>
        <li>Mahasiswa memilih slot dosen yang masih buka.</li>
        <li>Sistem memberi nomor antrean dan mengurangi kuota.</li>
        <li>Dosen menyetujui, lalu menulis catatan hasil.</li>
      </ol>
      <div class="queue-demo">Contoh status: slot <b>Senin 10.00</b>, antrean <span class="queue-no">#3 dari 5</span>, status <b>disetujui</b>.</div>
    </div></div>
  </section>
  <div class="tick" aria-hidden="true"><div><span> Booking dari ponsel</span><span> Nomor antrean otomatis</span><span> Persetujuan dosen</span><span> Catatan tersimpan</span><span> Booking dari ponsel</span><span> Nomor antrean otomatis</span><span> Persetujuan dosen</span><span> Catatan tersimpan</span></div></div>
  <section class="gj-sec" aria-label="Cara memakai">
    <h2>Cara memakai</h2>
    <p class="muted">Tiga langkah sesuai peran, bukan template umum.</p>
    <ol class="steps">
      <li><span class="n" aria-hidden="true">1</span><div class="t"><b>Mahasiswa memesan slot</b><span>Pilih tanggal, tulis topik min 5 karakter, terima nomor antrean.</span></div><a class="gj-btn ghost" href="#/register">Daftar</a></li>
      <li><span class="n" aria-hidden="true">2</span><div class="t"><b>Dosen membuka slot</b><span>Tentukan tanggal, jam, kuota, dan lokasi bimbingan.</span></div><a class="gj-btn ghost" href="#/login">Masuk dosen</a></li>
      <li><span class="n" aria-hidden="true">3</span><div class="t"><b>Hasil tercatat</b><span>Dosen menyetujui dan menulis catatan, status menjadi selesai.</span></div><a class="gj-btn ghost" href="#/slots">Lihat slot</a></li>
    </ol>
  </section>
  <section class="gj-sec" aria-label="Peran">
    <h2>Pilih peranmu</h2>
    <div class="roles">
      <div class="role-row"><span class="ico">🎓</span><div><b>Mahasiswa</b><p>Pesan slot dalam satu menit dan pantau status booking.</p></div><a class="gj-btn" href="#/register">Daftar mahasiswa</a></div>
      <div class="role-row"><span class="ico">🧑‍🏫</span><div><b>Dosen</b><p>Kelola slot milikmu dan tulis catatan hasil bimbingan.</p></div><a class="gj-btn ghost" href="#/login">Masuk dosen</a></div>
      <div class="role-row"><span class="ico">🛡️</span><div><b>Admin</b><p>Kelola data dosen dan pantau seluruh slot serta booking.</p></div><a class="gj-btn ghost" href="#/login">Masuk admin</a></div>
    </div>
  </section>`;
}

function vLogin() {
  app.innerHTML = `<div class="gj-page"><div class="auth"><div class="auth-art"><h2>Selamat datang kembali !</h2><p>Lanjutkan bimbingan tanpa antre berjam-jam.</p></div><form class="card" onsubmit="event.preventDefault(); doLogin(this.querySelector('button[type=submit]'))">
  <h1>Masuk</h1><p class="muted">Gunakan akun demo atau akun yang sudah terdaftar.</p>
  <label class="f" for="email">Email</label><input id="email" type="email" autocomplete="email" placeholder="nama@kampus.ac.id" required />
  <label class="f" for="pass">Password</label><input id="pass" type="password" autocomplete="current-password" placeholder="Password" required />
  <button type="submit" class="pri" style="width:100%">Masuk ke dashboard</button>
  <p class="small muted">Demo: admin@siapkonsul.id/admin123, dosen@siapkonsul.id/dosen123, mhs@siapkonsul.id/mhs12345</p>
  <p class="small">Belum punya akun? <a href="#/register">Daftar sebagai mahasiswa</a></p></form></div></div>`;
}
window.doLogin = (btn) => withLock(btn, async () => {
  const email = $("#email").value.trim(), password = $("#pass").value;
  try {
    const d = await api("/api/auth/login", { method: "POST", body: { email, password } });
    store.set(d.token, d.user);
    toast("Masuk berhasil sebagai " + d.user.role);
    location.hash = "#/dashboard";
  } catch {}
});

function vRegister() {
  app.innerHTML = `<div class="gj-page"><div class="auth"><div class="auth-art"><h2>Mulai dalam satu menit...</h2><p>Buat akun, pilih slot dosen, dapatkan nomor antrean.</p></div><form class="card" onsubmit="event.preventDefault(); doReg(this.querySelector('button[type=submit]'))">
  <h1>Daftar mahasiswa</h1><p class="muted">Pendaftaran publik selalu menjadi peran mahasiswa.</p>
  <label class="f" for="nama">Nama lengkap</label><input id="nama" autocomplete="name" placeholder="Nama lengkap" required />
  <label class="f" for="nim">NIM</label><input id="nim" placeholder="NIM" />
  <label class="f" for="email">Email</label><input id="email" type="email" autocomplete="email" placeholder="nama@kampus.ac.id" required />
  <label class="f" for="pass">Password</label><input id="pass" type="password" autocomplete="new-password" placeholder="Minimal 8 karakter" required />
  <button type="submit" class="pri" style="width:100%">Buat akun mahasiswa</button><p class="small"><a href="#/login">Sudah punya akun? Masuk</a></p></form></div></div>`;
}
window.doReg = (btn) => withLock(btn, async () => {
  try {
    await api("/api/auth/register", {
      method: "POST",
      body: { nama: $("#nama").value, nim: $("#nim").value, email: $("#email").value, password: $("#pass").value }
    });
    toast("Pendaftaran berhasil, silakan masuk");
    location.hash = "#/login";
  } catch {}
});

async function vProfil() {
  const d = await api("/api/auth/profil");
  app.innerHTML = `<div class="gj-page"><div class="card"><div class="pf"><span class="ava xl">${esc((d.nama || "?")[0].toUpperCase())}</span><div><h1>${esc(d.nama)}</h1><p>${badge(d.role)}</p><p class="muted">${esc(d.email)} • NIM: ${esc(d.nim || "-")}</p></div></div></div></div>`;
}

async function vDashboard() {
  const u = store.user;
  const [dos, slo, bok] = await Promise.all([
    api("/api/dosen?limit=1").catch(() => ({ total: 0 })),
    api("/api/slots?limit=1").catch(() => ({ total: 0 })),
    api("/api/bookings?limit=1").catch(() => ({ total: 0 })),
  ]);
  let fokus = "";
  if (u.role === "mahasiswa") {
    const open = await api("/api/slots?status=buka&limit=20").catch(() => ({ items: [] }));
    const today = new Date().toISOString().slice(0, 10);
    const up = (open.items || []).filter(x => x.tanggal >= today && x.tersisa > 0).slice(0, 5);
    const rows = up.map(x => `<tr><td>${esc(x.tanggal)}<br><span class="small muted">${esc(x.jam_mulai)} sampai ${esc(x.jam_selesai)}</span></td><td>${esc(x.dosen?.nama || "-")}</td><td>${esc(x.tersisa)} dari ${esc(x.kuota)}</td><td><button type="button" class="pri" onclick="bookingSlot(${x.id})">Pesan</button></td></tr>`).join("");
    fokus = `<h2>Slot buka terdekat</h2>` + (rows ? `<table><thead><tr><th>Jadwal</th><th>Dosen</th><th>Sisa</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table><p><a href="#/slots">Lihat semua slot</a></p>` : `<div class="empty"><b>Tidak ada slot buka terdekat.</b><p class="small">Pantau halaman Slot untuk jadwal baru.</p></div>`);
  } else {
    const wait = await api("/api/bookings?status=menunggu&limit=5").catch(() => ({ items: [] }));
    const rows = (wait.items || []).map(x => `<tr><td><span class="no-antrean">#${esc(x.no_antrean)}</span></td><td>${esc(x.mahasiswa?.nama || "-")}<br><span class="small muted">${esc(x.topik)}</span></td><td>${esc(x.slot?.tanggal || "-")} ${esc(x.slot?.jam_mulai || "")}</td><td><button type="button" class="ghost" onclick="setStatus(${x.id},'disetujui',this)">Setujui</button> <button type="button" class="ghost" onclick="setStatus(${x.id},'ditolak',this)">Tolak</button></td></tr>`).join("");
    fokus = `<h2>Menunggu persetujuan</h2>` + (rows ? `<table><thead><tr><th>Antrean</th><th>Pengaju</th><th>Slot</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Tidak ada antrean menunggu.</b><p class="small">Semua booking sudah ditindaklanjuti.</p></div>`);
  }
  const recent = await api("/api/bookings?limit=5").catch(() => ({ items: [] }));
  const rrows = (recent.items || []).map(x => `<tr><td><span class="no-antrean">#${esc(x.no_antrean)}</span></td><td>${esc(x.topik)}<br><span class="small muted">${esc(x.mahasiswa?.nama || "")} • ${esc(x.slot?.tanggal || "")}</span></td><td>${badge(x.status)}</td></tr>`).join("");
  const riwayat = `<h2>Booking terbaru</h2>` + (rrows ? `<table><thead><tr><th>Antrean</th><th>Topik</th><th>Status</th></tr></thead><tbody>${rrows}</tbody></table><p><a href="#/bookings">Lihat semua booking</a></p>` : `<div class="empty"><b>Belum ada booking.</b><p class="small">${u.role === "mahasiswa" ? "Pesan slot dari halaman Slot untuk mulai." : "Booking mahasiswa akan muncul di sini."}</p></div>`);
  app.innerHTML = `<div class="gj-page"><div class="hello"><h1>Halo, ${esc(u.nama)} </h1><p style="margin:0">${badge(u.role)}</p></div><div class="card">
  <div class="grid grid-3">
    <div class="card"><div class="stat">${esc(dos.total ?? 0)}</div><div class="muted">🧑‍🏫 Dosen</div><p><a href="#/dosen"><button type="button" class="ghost">Kelola dosen</button></a></p></div>
    <div class="card"><div class="stat">${esc(slo.total ?? 0)}</div><div class="muted">📅 Slot</div><p><a href="#/slots"><button type="button" class="ghost">Kelola slot</button></a></p></div>
    <div class="card"><div class="stat">${esc(bok.total ?? 0)}</div><div class="muted">🎟️ Booking</div><p><a href="#/bookings"><button type="button" class="ghost">Kelola booking</button></a></p></div>
  </div>
  ${fokus}
  ${riwayat}
  </div></div>`;
}

// --- View Dosen (Jobdesk 1: Faizal) ---
async function vDosen() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const search = q.get("search") || "", page = Math.max(1, Number(q.get("page") || 1));
  const d = await api(`/api/dosen?search=${encodeURIComponent(search)}&page=${page}&limit=10`);
  const u = store.user;
  const perPage = d.limit || 10;
  const totalPages = Math.max(1, Math.ceil((d.total || 0) / perPage));
  const rows = (d.items || []).map(x => `<tr>
    <td>${esc(x.nip)}</td>
    <td><span class="ava">${esc((x.nama || "?")[0].toUpperCase())}</span><b>${esc(x.nama)}</b></td>
    <td>${esc(x.jurusan || "-")}</td>
    <td>${esc(x.ruangan || "-")}</td>
    <td>
      <button type="button" class="ghost" onclick="detailDosen(${x.id})">Detail</button>
      ${u.role === "admin" ? `<button type="button" class="ghost" onclick="formDosen(${x.id})">Ubah</button> <button type="button" class="danger" onclick="delDosen(${x.id},this)">Hapus</button>` : ""}
    </td>
  </tr>`).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Data dosen (${esc(d.total)})</h1>
  <form class="toolbar" onsubmit="event.preventDefault(); cariDosen()"><label class="small muted" for="s">Cari</label><input id="s" placeholder="Nama, NIP, atau jurusan" value="${esc(search)}"/><button type="submit" class="pri">Cari dosen</button>
  ${u.role === "admin" ? `<button type="button" class="ghost" onclick="formDosen()">Tambah dosen</button>` : ""}</form>
  ${rows ? `<table><thead><tr><th>NIP</th><th>Nama</th><th>Jurusan</th><th>Ruangan</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Belum ada dosen yang cocok.</b><p class="small">Ubah kata kunci atau tambah data baru jika kamu admin.</p></div>`}
  <div class="pager"><button type="button" class="ghost" ${d.page <= 1 ? "disabled" : ""} onclick="pageDosen(-1)">Halaman sebelum</button> <span class="small muted" style="align-self:center">Halaman ${esc(d.page)} dari ${esc(totalPages)}</span> <button type="button" class="ghost" ${Number(d.page) >= totalPages ? "disabled" : ""} onclick="pageDosen(1)">Halaman berikut</button></div></div></div>`;
  window._dosenPage = Number(d.page || page);
  window._dosenPages = totalPages;
}
window.cariDosen = () => { location.hash = "#/dosen?search=" + encodeURIComponent($("#s").value) + "&page=1"; };
window.pageDosen = (n) => {
  const max = window._dosenPages || 1;
  const p = Math.min(max, Math.max(1, (window._dosenPage || 1) + n));
  const s = ($("#s")?.value || "");
  location.hash = `#/dosen?search=${encodeURIComponent(s)}&page=${p}`;
};
window.detailDosen = async (id) => {
  const d = await api("/api/dosen/" + id);
  openModal(`<h2 style="font-size:22px;margin-top:0">Detail dosen</h2>
  <p><b>${esc(d.nama)}</b></p>
  <p class="small"><b>NIP:</b> ${esc(d.nip)}</p>
  <p class="small"><b>Jurusan:</b> ${esc(d.jurusan || "-")}</p>
  <p class="small"><b>Ruangan:</b> ${esc(d.ruangan || "-")}</p>
  <p class="small"><b>Minat bimbingan:</b> ${esc(d.minat || "-")}</p>
  <p class="small"><b>Email akun terhubung:</b> ${esc(d.user?.email || "-")}</p>
  <button type="button" class="ghost" onclick="closeModal()">Tutup</button>`);
};
window.formDosen = async (id) => {
  let v = { nip: "", nama: "", jurusan: "", ruangan: "", minat: "" };
  if (id) { v = await api("/api/dosen/" + id); }
  const akunField = !id ? `
  <hr style="border:none;border-top:1px solid var(--line);margin:14px 0"/>
  <p class="small muted" style="margin:0 0 8px">Akun login dosen (opsional, agar dosen bisa masuk tanpa seeder):</p>
  <div class="form-row">
    <div><label class="f" for="f-email">Email dosen</label><input id="f-email" type="email" placeholder="dosen.baru@kampus.ac.id"/></div>
    <div><label class="f" for="f-pass">Password (min 8 karakter)</label><input id="f-pass" type="password" placeholder="Minimal 8 karakter"/></div>
  </div>` : "";
  openModal(`<form onsubmit="event.preventDefault(); saveDosen(${id || "null"}, this.querySelector('button[type=submit]'))">
  <h2 style="font-size:22px;margin-top:0">${id ? "Ubah" : "Tambah"} dosen</h2>
  <label class="f" for="f-nip">NIP</label><input id="f-nip" value="${esc(v.nip || "")}" required/>
  <label class="f" for="f-nama">Nama</label><input id="f-nama" value="${esc(v.nama || "")}" required/>
  <label class="f" for="f-jur">Jurusan</label><input id="f-jur" value="${esc(v.jurusan || "")}"/>
  <label class="f" for="f-ruang">Ruangan</label><input id="f-ruang" value="${esc(v.ruangan || "")}"/>
  <label class="f" for="f-minat">Minat bimbingan</label><input id="f-minat" value="${esc(v.minat || "")}"/>
  ${akunField}
  <button type="submit" class="pri">Simpan dosen</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button></form>`);
};
window.saveDosen = (id, btn) => withLock(btn, async () => {
  const body = {
    nip: $("#f-nip").value.trim(),
    nama: $("#f-nama").value.trim(),
    jurusan: $("#f-jur").value.trim(),
    ruangan: $("#f-ruang").value.trim(),
    minat: $("#f-minat").value.trim()
  };
  if (!id && $("#f-email") && ($("#f-email").value.trim() || $("#f-pass").value)) {
    body.email = $("#f-email").value.trim();
    body.password = $("#f-pass").value;
  }
  try {
    if (id) await api("/api/dosen/" + id, { method: "PUT", body });
    else await api("/api/dosen", { method: "POST", body });
    closeModal();
    toast("Dosen tersimpan");
    render();
  } catch {}
});
window.delDosen = (id, btn) => {
  if (!confirm("Hapus dosen ini?")) return;
  withLock(btn, async () => {
    try {
      await api("/api/dosen/" + id, { method: "DELETE" });
      toast("Dosen dihapus");
      render();
    } catch {}
  });
};

// --- View Slot (Jobdesk 3: Bahtiar) ---
async function vSlots() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const tanggal = q.get("tanggal") || "", status = q.get("status") || "", page = Math.max(1, Number(q.get("page") || 1));
  const dosenList = await api("/api/dosen?limit=100").catch(() => ({ items: [] }));
  window._slotDosenList = dosenList.items || [];
  const d = await api(`/api/slots?tanggal=${encodeURIComponent(tanggal)}&status=${encodeURIComponent(status)}&page=${page}&limit=10`);
  const u = store.user;
  const perPage = d.limit || 10;
  const totalPages = Math.max(1, Math.ceil((d.total || 0) / perPage));
  const rows = (d.items || []).map(x => {
    const bisaPesan = x.status === "buka" && x.tersisa > 0;
    const lencana = !bisaPesan && x.status === "buka" ? badge("penuh") : badge(x.status);
    const aksiMhs = (u.role === "mahasiswa")
      ? (bisaPesan ? `<button type="button" class="pri" onclick="bookingSlot(${x.id})">Pesan slot ini</button>` : `<span class="small muted">${x.tersisa <= 0 ? "Penuh" : "Tutup"}</span>`)
      : "";
    const bisaKelola = u.role === "admin" || (u.role === "dosen" && x.dosen && x.dosen.user_id === u.id);
    const aksiKelola = bisaKelola ? `<button type="button" class="ghost" onclick="formSlot(${x.id})">Ubah</button> <button type="button" class="danger" onclick="delSlot(${x.id},this)">Hapus</button>` : "";
    return `<tr><td>${esc(x.tanggal)}<br><span class="small muted">${esc(x.jam_mulai)} sampai ${esc(x.jam_selesai)}</span></td><td>${esc(x.dosen?.nama || "-")}<br><span class="small muted">${esc(x.lokasi || "")}</span></td><td>${esc(x.tersisa)} dari ${esc(x.kuota)}</td><td>${lencana}</td>
  <td><button type="button" class="ghost" onclick="detailSlot(${x.id})">Detail</button> ${aksiMhs} ${aksiKelola}</td></tr>`;
  }).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Slot bimbingan (${esc(d.total)})</h1>
  <form class="toolbar" onsubmit="event.preventDefault(); cariSlot()"><label class="small muted" for="f-tgl">Tanggal</label><input id="f-tgl" type="date" value="${esc(tanggal)}"/>
  <label class="small muted" for="f-st">Status</label><select id="f-st"><option value="">Semua status</option><option ${status === "buka" ? "selected" : ""} value="buka">buka</option><option ${status === "tutup" ? "selected" : ""} value="tutup">tutup</option></select>
  <button type="submit" class="pri">Filter slot</button>
  ${(u.role === "dosen" || u.role === "admin") ? `<button type="button" class="ghost" onclick="formSlot()">Buat slot</button>` : ""}</form>
  ${rows ? `<table><thead><tr><th>Jadwal</th><th>Dosen</th><th>Kuota</th><th>Status</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Tidak ada slot pada filter ini.</b><p class="small">Ubah tanggal atau status, atau buat slot baru jika kamu dosen.</p></div>`}
  <div class="pager"><button type="button" class="ghost" ${d.page <= 1 ? "disabled" : ""} onclick="pageSlot(-1)">Halaman sebelum</button> <span class="small muted" style="align-self:center">Halaman ${esc(d.page)} dari ${esc(totalPages)}</span> <button type="button" class="ghost" ${Number(d.page) >= totalPages ? "disabled" : ""} onclick="pageSlot(1)">Halaman berikut</button></div></div></div>`;
  window._slotPage = Number(d.page || page);
  window._slotPages = totalPages;
}
window.cariSlot = () => { location.hash = `#/slots?tanggal=${encodeURIComponent($("#f-tgl").value)}&status=${encodeURIComponent($("#f-st").value)}&page=1`; };
window.pageSlot = (n) => {
  const max = window._slotPages || 1;
  const p = Math.min(max, Math.max(1, (window._slotPage || 1) + n));
  const t = $("#f-tgl")?.value || "", s = $("#f-st")?.value || "";
  location.hash = `#/slots?tanggal=${encodeURIComponent(t)}&status=${encodeURIComponent(s)}&page=${p}`;
};
window.detailSlot = async (id) => {
  const s = await api("/api/slots/" + id);
  openModal(`<h2 style="font-size:22px;margin-top:0">Detail slot bimbingan</h2>
  <p>${badge(s.status)}</p>
  <p class="small"><b>Dosen:</b> ${esc(s.dosen?.nama || "-")} (${esc(s.dosen?.nip || "-")})</p>
  <p class="small"><b>Tanggal:</b> ${esc(s.tanggal)}</p>
  <p class="small"><b>Jam:</b> ${esc(s.jam_mulai)} - ${esc(s.jam_selesai)}</p>
  <p class="small"><b>Lokasi:</b> ${esc(s.lokasi || "-")}</p>
  <p class="small"><b>Kuota tersisa:</b> ${esc(s.tersisa)} dari ${esc(s.kuota)}</p>
  <button type="button" class="ghost" onclick="closeModal()">Tutup</button>`);
};
window.formSlot = async (id) => {
  const u = store.user;
  const dosenList = window._slotDosenList || [];
  let v = { dosen_id: dosenList[0]?.id || 0, tanggal: "", jam_mulai: "10:00", jam_selesai: "12:00", kuota: 5, lokasi: "", status: "buka" };
  if (id) { v = await api("/api/slots/" + id); }
  const opts = dosenList.map(x => `<option value="${esc(x.id)}" ${Number(v.dosen_id) === Number(x.id) ? "selected" : ""}>${esc(x.nama)} (${esc(x.nip)})</option>`).join("");
  const dosenField = u.role === "admin"
    ? `<label class="f" for="s-dosen">Dosen</label><select id="s-dosen">${opts}</select>`
    : `<p class="small muted">Dosen: <b>${esc(u.nama)}</b> (otomatis memakai profil dosen Anda).</p><input type="hidden" id="s-dosen" value="${esc(v.dosen_id || 0)}"/>`;
  openModal(`<form onsubmit="event.preventDefault(); saveSlot(${id || "null"}, this.querySelector('button[type=submit]'))">
  <h2 style="font-size:22px;margin-top:0">${id ? "Ubah slot" : "Buat slot"}</h2>
  ${dosenField}
  <label class="f" for="s-tgl">Tanggal</label><input id="s-tgl" type="date" value="${esc(v.tanggal || "")}" required/>
  <div class="form-row">
    <div><label class="f" for="s-mulai">Jam mulai</label><input id="s-mulai" type="time" value="${esc(v.jam_mulai || "10:00")}" required/></div>
    <div><label class="f" for="s-sel">Jam selesai</label><input id="s-sel" type="time" value="${esc(v.jam_selesai || "12:00")}" required/></div>
  </div>
  <div class="form-row">
    <div><label class="f" for="s-kuota">Kuota (1-50)</label><input id="s-kuota" type="number" min="1" max="50" value="${esc(v.kuota ?? 5)}" required/></div>
    <div><label class="f" for="s-lok">Lokasi</label><input id="s-lok" value="${esc(v.lokasi || "")}" placeholder="Ruang R-204"/></div>
  </div>
  <label class="f" for="s-status">Status slot</label>
  <select id="s-status">
    <option value="buka" ${v.status === "buka" ? "selected" : ""}>buka</option>
    <option value="tutup" ${v.status === "tutup" ? "selected" : ""}>tutup</option>
  </select>
  <button type="submit" class="pri">Simpan slot</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button></form>`);
};
window.saveSlot = (id, btn) => withLock(btn, async () => {
  const body = {
    dosen_id: Number($("#s-dosen")?.value || 0),
    tanggal: $("#s-tgl").value,
    jam_mulai: $("#s-mulai").value,
    jam_selesai: $("#s-sel").value,
    kuota: Number($("#s-kuota").value),
    lokasi: $("#s-lok").value.trim(),
    status: $("#s-status").value
  };
  try {
    if (id) {
      await api("/api/slots/" + id, { method: "PUT", body });
      toast("Slot diperbarui");
    } else {
      await api("/api/slots", { method: "POST", body });
      toast("Slot dibuat");
    }
    closeModal();
    render();
  } catch {}
});
window.delSlot = (id, btn) => {
  if (!confirm("Hapus slot ini?")) return;
  withLock(btn, async () => {
    try {
      await api("/api/slots/" + id, { method: "DELETE" });
      toast("Slot dihapus");
      render();
    } catch {}
  });
};

// --- View Booking (Jobdesk 2: Kaira) ---
window.bookingSlot = (id) => {
  openModal(`<form onsubmit="event.preventDefault(); saveBooking(${id}, this.querySelector('button[type=submit]'))">
  <h2 style="font-size:22px;margin-top:0">Pesan slot ini</h2><p class="small muted">Nomor antrean diberikan otomatis setelah booking tersimpan.</p>
  <label class="f" for="b-topik">Topik bimbingan</label><input id="b-topik" placeholder="Contoh: Revisi BAB 3 Skripsi" required />
  <label class="f" for="b-desk">Deskripsi singkat (opsional)</label><textarea id="b-desk" rows="3" placeholder="Ceritakan kebutuhan bimbinganmu"></textarea>
  <button type="submit" class="pri">Kirim booking</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button></form>`);
};
window.saveBooking = (id, btn) => withLock(btn, async () => {
  const topik = $("#b-topik").value.trim();
  if (topik.length < 5) { toast("Topik minimal 5 karakter", "err"); $("#b-topik").focus(); return; }
  const deskripsi = $("#b-desk").value.trim();
  try {
    await api("/api/bookings", { method: "POST", body: { slot_id: id, topik, deskripsi } });
    closeModal();
    toast("Booking berhasil. Cek menu Booking.");
    location.hash = "#/bookings";
  } catch {}
});

async function vBookings() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const status = q.get("status") || "", page = Math.max(1, Number(q.get("page") || 1));
  const d = await api(`/api/bookings?status=${encodeURIComponent(status)}&page=${page}&limit=10`);
  const u = store.user;
  const perPage = d.limit || 10;
  const totalPages = Math.max(1, Math.ceil((d.total || 0) / perPage));
  const rows = (d.items || []).map(x => {
    const isOwnerMhs = u.role === "mahasiswa" && x.mahasiswa_id === u.id;
    const isOwnerDosen = u.role === "dosen" && x.slot?.dosen?.user_id === u.id;
    const canApprove = (u.role === "admin" || isOwnerDosen) && x.status === "menunggu";
    const canCatatan = (u.role === "admin" || isOwnerDosen) && x.status === "disetujui";
    const canEdit = (u.role === "admin" || isOwnerMhs) && x.status === "menunggu";
    const canCancel = (u.role === "admin" || isOwnerMhs || isOwnerDosen) && (x.status === "menunggu" || x.status === "disetujui");
    return `<tr><td><span class="no-antrean">#${esc(x.no_antrean)}</span></td><td>${esc(x.slot?.tanggal || "-")} ${esc(x.slot?.jam_mulai || "")}<br><span class="small muted">${esc(x.slot?.dosen?.nama || "")}</span></td>
    <td>${esc(x.mahasiswa?.nama || "-")}<br><span class="small muted">${esc(x.mahasiswa?.email || "")}</span></td>
    <td><b>${esc(x.topik)}</b><br><span class="small muted">${esc((x.deskripsi || "").slice(0, 60))}</span>${x.catatan_dosen ? `<br><span class="small">Catatan: ${esc(x.catatan_dosen)}</span>` : ""}</td>
    <td>${badge(x.status)}</td><td>
    <button type="button" class="ghost" onclick="detailBooking(${x.id})">Detail</button>
    ${canEdit ? `<button type="button" class="ghost" onclick="formEditBooking(${x.id})">Ubah</button>` : ""}
    ${canApprove ? `<button type="button" class="ghost" onclick="setStatus(${x.id},'disetujui',this)">Setujui</button> <button type="button" class="ghost" onclick="setStatus(${x.id},'ditolak',this)">Tolak</button>` : ""}
    ${canCatatan ? `<button type="button" class="ghost" onclick="formCatatan(${x.id})">Tulis catatan</button>` : ""}
    ${canCancel ? `<button type="button" class="danger" onclick="delBooking(${x.id},this)">Batalkan</button>` : ""}
    </td></tr>`;
  }).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Booking dan antrean (${esc(d.total)})</h1>
  <form class="toolbar" onsubmit="event.preventDefault(); cariBooking()"><label class="small muted" for="b-st">Status</label><select id="b-st"><option value="">Semua</option>${["menunggu", "disetujui", "ditolak", "selesai", "dibatalkan"].map(s => `<option ${status === s ? "selected" : ""} value="${esc(s)}">${esc(s)}</option>`).join("")}</select>
  <button type="submit" class="pri">Filter booking</button></form>
  ${rows ? `<table><thead><tr><th>Antrean</th><th>Slot</th><th>Mahasiswa</th><th>Topik</th><th>Status</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Belum ada booking.</b><p class="small">Mahasiswa memesan dari halaman Slot. Dosen menyetujui dari halaman ini.</p><p><a href="#/slots"><button type="button" class="ghost">Lihat slot tersedia</button></a></p></div>`}
  <div class="pager"><button type="button" class="ghost" ${d.page <= 1 ? "disabled" : ""} onclick="pageBooking(-1)">Halaman sebelum</button> <span class="small muted" style="align-self:center">Halaman ${esc(d.page)} dari ${esc(totalPages)}</span> <button type="button" class="ghost" ${Number(d.page) >= totalPages ? "disabled" : ""} onclick="pageBooking(1)">Halaman berikut</button></div></div></div>`;
  window._bookingPage = Number(d.page || page);
  window._bookingPages = totalPages;
}
window.cariBooking = () => { location.hash = `#/bookings?status=${encodeURIComponent($("#b-st").value)}&page=1`; };
window.pageBooking = (n) => {
  const max = window._bookingPages || 1;
  const p = Math.min(max, Math.max(1, (window._bookingPage || 1) + n));
  const st = $("#b-st")?.value || "";
  location.hash = `#/bookings?status=${encodeURIComponent(st)}&page=${p}`;
};
window.detailBooking = async (id) => {
  const b = await api("/api/bookings/" + id);
  openModal(`<h2 style="font-size:22px;margin-top:0">Detail booking #${esc(b.no_antrean)}</h2>
  <p>${badge(b.status)}</p>
  <p class="small"><b>Topik:</b> ${esc(b.topik)}</p>
  <p class="small"><b>Deskripsi:</b> ${esc(b.deskripsi || "-")}</p>
  <p class="small"><b>Jadwal slot:</b> ${esc(b.slot?.tanggal || "-")} (${esc(b.slot?.jam_mulai || "-")} - ${esc(b.slot?.jam_selesai || "-")})</p>
  <p class="small"><b>Dosen:</b> ${esc(b.slot?.dosen?.nama || "-")} • Lokasi: ${esc(b.slot?.lokasi || "-")}</p>
  <p class="small"><b>Mahasiswa:</b> ${esc(b.mahasiswa?.nama || "-")} (${esc(b.mahasiswa?.email || "-")})</p>
  <p class="small"><b>Catatan dosen:</b> ${esc(b.catatan_dosen || "-")}</p>
  <button type="button" class="ghost" onclick="closeModal()">Tutup</button>`);
};
window.formEditBooking = async (id) => {
  const b = await api("/api/bookings/" + id);
  openModal(`<form onsubmit="event.preventDefault(); saveEditBooking(${id}, this.querySelector('button[type=submit]'))">
  <h2 style="font-size:22px;margin-top:0">Ubah booking #${esc(b.no_antrean)}</h2>
  <label class="f" for="eb-topik">Topik bimbingan</label><input id="eb-topik" value="${esc(b.topik || "")}" required />
  <label class="f" for="eb-desk">Deskripsi singkat</label><textarea id="eb-desk" rows="3">${esc(b.deskripsi || "")}</textarea>
  <button type="submit" class="pri">Simpan perubahan</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button></form>`);
};
window.saveEditBooking = (id, btn) => withLock(btn, async () => {
  const topik = $("#eb-topik").value.trim();
  if (topik.length < 5) { toast("Topik minimal 5 karakter", "err"); $("#eb-topik").focus(); return; }
  try {
    await api("/api/bookings/" + id, { method: "PUT", body: { topik, deskripsi: $("#eb-desk").value.trim() } });
    closeModal();
    toast("Booking diperbarui");
    render();
  } catch {}
});
window.setStatus = (id, s, btn) => withLock(btn, async () => {
  try {
    await api(`/api/bookings/${id}/status`, { method: "PUT", body: { status: s } });
    toast("Status menjadi " + s);
    render();
  } catch {}
});
window.formCatatan = (id) => {
  openModal(`<form onsubmit="event.preventDefault(); saveCatatan(${id}, this.querySelector('button[type=submit]'))">
  <h2 style="font-size:22px;margin-top:0">Catatan hasil bimbingan</h2>
  <label class="f" for="c-note">Hasil dan tindak lanjut</label><textarea id="c-note" rows="4" placeholder="Tulis hasil dan tindak lanjut" required></textarea><br>
  <button type="submit" class="pri">Simpan dan selesaikan</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button></form>`);
};
window.saveCatatan = (id, btn) => withLock(btn, async () => {
  try {
    await api(`/api/bookings/${id}/catatan`, { method: "PUT", body: { catatan_dosen: $("#c-note").value.trim() } });
    closeModal();
    toast("Catatan disimpan");
    render();
  } catch {}
});
window.delBooking = (id, btn) => {
  if (!confirm("Batalkan booking ini?")) return;
  withLock(btn, async () => {
    try {
      await api("/api/bookings/" + id, { method: "DELETE" });
      toast("Booking dibatalkan");
      render();
    } catch {}
  });
};
