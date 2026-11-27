const API = () => (window.API_URL || "http://localhost:3000").replace(/\/$/, "");
const $ = (s) => document.querySelector(s);
const app = $("#app"), nav = $("#nav");

const store = {
  get token() { return localStorage.getItem("token"); },
  get user() { try { return JSON.parse(localStorage.getItem("user") || "null"); } catch { return null; } },
  set(token, user) { localStorage.setItem("token", token); localStorage.setItem("user", JSON.stringify(user)); },
  clear() { localStorage.removeItem("token"); localStorage.removeItem("user"); }
};

function esc(s) { return String(s ?? "").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;"); }
function toast(msg, type = "ok") {
  const d = document.createElement("div");
  d.className = "toast " + type;
  d.textContent = msg;
  $("#toast").appendChild(d);
  setTimeout(() => d.remove(), 3500);
}
function loading(v) { $("#loading").style.display = v ? "flex" : "none"; }

async function api(path, opt = {}) {
  loading(true);
  try {
    const res = await fetch(API() + path, {
      ...opt,
      headers: { "Content-Type": "application/json", ...(store.token ? { Authorization: "Bearer " + store.token } : {}), ...(opt.headers || {}) },
      body: opt.body ? JSON.stringify(opt.body) : undefined,
    });
    const data = await res.json().catch(() => ({}));
    if (res.status === 401) { store.clear(); location.hash = "#/login"; toast("Sesi habis, silakan masuk ulang", "err"); throw new Error("401"); }
    if (!res.ok) {
      const det = data.errors ? " " + Object.values(data.errors).join("; ") : "";
      toast((data.pesan || "Permintaan gagal") + det, "err");
      throw new Error(data.pesan || "err");
    }
    return data.data;
  } finally { loading(false); }
}

function guard() {
  const pub = ["#/login", "#/register", ""];
  const h = location.hash.split("?")[0];
  if (!store.token && !pub.includes(h) && h !== "#/") { location.hash = "#/login"; return false; }
  return true;
}

function renderNav() {
  const u = store.user;
  if (!u) {
    nav.innerHTML = `<a href="#/">Beranda</a><a href="#/login">Masuk</a><a class="cta" href="#/register">Daftar mahasiswa</a>`;
  } else {
    const first = (u.nama || "Akun").split(" ")[0];
    nav.innerHTML = `<a href="#/">Beranda</a><a href="#/dashboard">Dashboard</a><a href="#/dosen">Dosen</a><a href="#/slots">Slot</a><a href="#/bookings">Booking</a><a href="#/profil">${first} (${u.role})</a><button type="button" class="cta" onclick="logout()">Keluar</button>`;
  }
}
window.logout = async () => { try { await api("/api/auth/logout", { method: "POST" }); } catch {} store.clear(); location.hash = "#/login"; renderNav(); };

function badge(s) { return `<span class="badge b-${s}">${s}</span>`; }
function openModal(html) { $("#modalBox").innerHTML = html; $("#modal").classList.add("open"); const f = $("#modalBox input, #modalBox textarea, #modalBox button"); if (f) f.focus(); }
function closeModal() { $("#modal").classList.remove("open"); }
window.closeModal = closeModal;
document.querySelector("#modal").addEventListener("click", (e) => { if (e.target.id === "modal") closeModal(); });
document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeModal(); });

const routes = {
  "/": vHome, "/login": vLogin, "/register": vRegister, "/dashboard": vDashboard,
  "/dosen": vDosen, "/slots": vSlots, "/bookings": vBookings, "/profil": vProfil,
};

window.addEventListener("hashchange", render);
renderNav(); render();

async function render() {
  if (!guard()) return;
  renderNav();
  const h = (location.hash.replace("#", "") || "/").split("?")[0];
  const fn = routes[h] || vHome;
  app.innerHTML = `<div class="gj-page"><div class="card" aria-busy="true">Memuat...</div></div>`;
  try { await fn(); const h1 = app.querySelector("h1"); if (h1) document.title = h1.textContent + " - SiapKonsul"; } catch (e) { if (e.message !== "401") app.innerHTML = `<div class="gj-page"><div class="card"><h1>Gagal memuat</h1><p class="muted">Periksa koneksi atau URL API di config.js, lalu coba lagi.</p><p class="small muted">Detail: ${esc(e.message)}</p><p><a href="#/"><button type="button" class="ghost">Kembali ke beranda</button></a></p></div></div>`; }
  const m = $("#app"); if (m) m.focus({ preventScroll: true });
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
    <div class="hero-panel" aria-label="Alur pemakaian">
      <h2>Alur pemakaian</h2>
      <ol>
        <li>Mahasiswa memilih slot dosen yang masih buka.</li>
        <li>Sistem memberi nomor antrean dan mengurangi kuota.</li>
        <li>Dosen menyetujui, lalu menulis catatan hasil.</li>
      </ol>
      <div class="queue-demo">Contoh status: slot <b>Senin 10.00</b>, antrean <span class="queue-no">#3 dari 5</span>, status <b>disetujui</b>.</div>
    </div>
  </section>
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
      <div class="role-row"><div><b>Mahasiswa</b><p>Pesan slot dalam satu menit dan pantau status booking.</p></div><a class="gj-btn" href="#/register">Daftar mahasiswa</a></div>
      <div class="role-row"><div><b>Dosen</b><p>Kelola slot milikmu dan tulis catatan hasil bimbingan.</p></div><a class="gj-btn ghost" href="#/login">Masuk dosen</a></div>
      <div class="role-row"><div><b>Admin</b><p>Kelola data dosen dan pantau seluruh slot serta booking.</p></div><a class="gj-btn ghost" href="#/login">Masuk admin</a></div>
    </div>
  </section>`;
}

function vLogin() {
  app.innerHTML = `<div class="gj-page"><div class="card" style="max-width:480px;margin:40px auto;">
  <h1>Masuk</h1><p class="muted">Gunakan akun demo atau akun yang sudah terdaftar.</p>
  <label class="f" for="email">Email</label><input id="email" type="email" autocomplete="email" placeholder="nama@kampus.ac.id" />
  <label class="f" for="pass">Password</label><input id="pass" type="password" autocomplete="current-password" placeholder="Password" />
  <button type="button" class="pri" style="width:100%" onclick="doLogin()">Masuk ke dashboard</button>
  <p class="small muted">Demo: admin@siapkonsul.id/admin123, dosen@siapkonsul.id/dosen123, mhs@siapkonsul.id/mhs12345</p>
  <p class="small">Belum punya akun? <a href="#/register">Daftar sebagai mahasiswa</a></p></div></div>`;
}
window.doLogin = async () => {
  const email = $("#email").value, password = $("#pass").value;
  const d = await api("/api/auth/login", { method: "POST", body: { email, password } });
  store.set(d.token, d.user); toast("Masuk berhasil sebagai " + d.user.role); location.hash = "#/dashboard";
};
function vRegister() {
  app.innerHTML = `<div class="gj-page"><div class="card" style="max-width:480px;margin:40px auto;">
  <h1>Daftar mahasiswa</h1><p class="muted">Pendaftaran publik selalu menjadi peran mahasiswa.</p>
  <label class="f" for="nama">Nama lengkap</label><input id="nama" autocomplete="name" placeholder="Nama lengkap" />
  <label class="f" for="nim">NIM</label><input id="nim" placeholder="NIM" />
  <label class="f" for="email">Email</label><input id="email" type="email" autocomplete="email" placeholder="nama@kampus.ac.id" />
  <label class="f" for="pass">Password</label><input id="pass" type="password" autocomplete="new-password" placeholder="Minimal 8 karakter" />
  <button type="button" class="pri" style="width:100%" onclick="doReg()">Buat akun mahasiswa</button><p class="small"><a href="#/login">Sudah punya akun? Masuk</a></p></div></div>`;
}
window.doReg = async () => {
  await api("/api/auth/register", { method: "POST", body: { nama: $("#nama").value, nim: $("#nim").value, email: $("#email").value, password: $("#pass").value } });
  toast("Pendaftaran berhasil, silakan masuk"); location.hash = "#/login";
};
async function vProfil() {
  const d = await api("/api/auth/profil");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Profil</h1><p><b>${d.nama}</b> ${badge(d.role)}</p><p class="muted">${d.email} • NIM: ${d.nim || "-"}</p></div></div>`;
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
    const rows = up.map(x => `<tr><td>${x.tanggal}<br><span class="small muted">${x.jam_mulai} sampai ${x.jam_selesai}</span></td><td>${x.dosen?.nama || "-"}</td><td>${x.tersisa} dari ${x.kuota}</td><td><button type="button" class="pri" onclick="bookingSlot(${x.id})">Pesan</button></td></tr>`).join("");
    fokus = `<h2>Slot buka terdekat</h2>` + (rows ? `<table><thead><tr><th>Jadwal</th><th>Dosen</th><th>Sisa</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table><p><a href="#/slots">Lihat semua slot</a></p>` : `<div class="empty"><b>Tidak ada slot buka terdekat.</b><p class="small">Pantau halaman Slot untuk jadwal baru.</p></div>`);
  } else {
    const wait = await api("/api/bookings?status=menunggu&limit=5").catch(() => ({ items: [] }));
    const rows = (wait.items || []).map(x => `<tr><td><span class="no-antrean">#${x.no_antrean}</span></td><td>${x.mahasiswa?.nama || "-"}<br><span class="small muted">${x.topik}</span></td><td>${x.slot?.tanggal || "-"} ${x.slot?.jam_mulai || ""}</td><td><button type="button" class="ghost" onclick="setStatus(${x.id},'disetujui')">Setujui</button> <button type="button" class="ghost" onclick="setStatus(${x.id},'ditolak')">Tolak</button></td></tr>`).join("");
    fokus = `<h2>Menunggu persetujuan</h2>` + (rows ? `<table><thead><tr><th>Antrean</th><th>Pengaju</th><th>Slot</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Tidak ada antrean menunggu.</b><p class="small">Semua booking sudah ditindaklanjuti.</p></div>`);
  }
  const recent = await api("/api/bookings?limit=5").catch(() => ({ items: [] }));
  const rrows = (recent.items || []).map(x => `<tr><td><span class="no-antrean">#${x.no_antrean}</span></td><td>${x.topik}<br><span class="small muted">${x.mahasiswa?.nama || ""} • ${x.slot?.tanggal || ""}</span></td><td>${badge(x.status)}</td></tr>`).join("");
  const riwayat = `<h2>Booking terbaru</h2>` + (rrows ? `<table><thead><tr><th>Antrean</th><th>Topik</th><th>Status</th></tr></thead><tbody>${rrows}</tbody></table><p><a href="#/bookings">Lihat semua booking</a></p>` : `<div class="empty"><b>Belum ada booking.</b><p class="small">${u.role === "mahasiswa" ? "Pesan slot dari halaman Slot untuk mulai." : "Booking mahasiswa akan muncul di sini."}</p></div>`);
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Halo, ${u.nama}</h1><p>${badge(u.role)}</p>
  <div class="grid grid-3">
    <div class="card"><div class="stat">${dos.total ?? 0}</div><div class="muted">Dosen</div><p><a href="#/dosen"><button type="button" class="ghost">Kelola dosen</button></a></p></div>
    <div class="card"><div class="stat">${slo.total ?? 0}</div><div class="muted">Slot</div><p><a href="#/slots"><button type="button" class="ghost">Kelola slot</button></a></p></div>
    <div class="card"><div class="stat">${bok.total ?? 0}</div><div class="muted">Booking</div><p><a href="#/bookings"><button type="button" class="ghost">Kelola booking</button></a></p></div>
  </div>
  ${fokus}
  ${riwayat}
  </div></div>`;
}

async function vDosen() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const search = q.get("search") || "", page = q.get("page") || 1;
  const d = await api(`/api/dosen?search=${encodeURIComponent(search)}&page=${page}&limit=10`);
  const u = store.user;
  const perPage = 10;
  const totalPages = Math.max(1, Math.ceil((d.total || 0) / perPage));
  const rows = (d.items || []).map(x => `<tr><td>${x.nip}</td><td>${x.nama}</td><td>${x.jurusan || "-"}</td><td>${x.ruangan || "-"}</td>
  <td>${u.role === "admin" ? `<button type="button" class="ghost" onclick='formDosen(${JSON.stringify(x.id)})'>Ubah</button> <button type="button" class="danger" onclick="delDosen(${x.id})">Hapus</button>` : `<span class="muted small">${x.minat || ""}</span>`}</td></tr>`).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Data dosen (${d.total})</h1>
  <div class="toolbar"><label class="small muted" for="s">Cari</label><input id="s" placeholder="Nama, NIP, atau jurusan" value="${search}"/><button type="button" class="pri" onclick="cariDosen()">Cari dosen</button>
  ${u.role === "admin" ? `<button type="button" class="ghost" onclick="formDosen()">Tambah dosen</button>` : ""}</div>
  ${rows ? `<table><thead><tr><th>NIP</th><th>Nama</th><th>Jurusan</th><th>Ruangan</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Belum ada dosen yang cocok.</b><p class="small">Ubah kata kunci atau tambah data baru jika kamu admin.</p></div>`}
  <div class="pager"><button type="button" class="ghost" ${d.page <= 1 ? "disabled" : ""} onclick="pageDosen(-1)">Halaman sebelum</button> <button type="button" class="ghost" ${Number(d.page) >= totalPages ? "disabled" : ""} onclick="pageDosen(1)">Halaman berikut</button></div></div></div>`;
  window._dosenPage = Number(page);
  window._dosenPages = totalPages;
}
window.cariDosen = () => { location.hash = "#/dosen?search=" + encodeURIComponent($("#s").value) + "&page=1"; };
window.pageDosen = (n) => { const max = window._dosenPages || 1; const p = Math.min(max, Math.max(1, (window._dosenPage || 1) + n)); const s = ($("#s")?.value || ""); location.hash = `#/dosen?search=${encodeURIComponent(s)}&page=${p}`; };
window.formDosen = async (id) => {
  let v = { nip: "", nama: "", jurusan: "", ruangan: "", minat: "" };
  if (id) { const d = await api("/api/dosen/" + id); v = d; }
  openModal(`<h2 style="font-size:22px;margin-top:0">${id ? "Ubah" : "Tambah"} dosen</h2>
  <label class="f" for="f-nip">NIP</label><input id="f-nip" value="${v.nip || ""}"/>
  <label class="f" for="f-nama">Nama</label><input id="f-nama" value="${v.nama || ""}"/>
  <label class="f" for="f-jur">Jurusan</label><input id="f-jur" value="${v.jurusan || ""}"/>
  <label class="f" for="f-ruang">Ruangan</label><input id="f-ruang" value="${v.ruangan || ""}"/>
  <label class="f" for="f-minat">Minat bimbingan</label><input id="f-minat" value="${v.minat || ""}"/>
  <button type="button" class="pri" onclick="saveDosen(${id || "null"})">Simpan dosen</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`);
};
window.saveDosen = async (id) => {
  const body = { nip: $("#f-nip").value, nama: $("#f-nama").value, jurusan: $("#f-jur").value, ruangan: $("#f-ruang").value, minat: $("#f-minat").value };
  if (id) await api("/api/dosen/" + id, { method: "PUT", body }); else await api("/api/dosen", { method: "POST", body });
  closeModal(); toast("Dosen tersimpan"); render();
};
window.delDosen = async (id) => { if (!confirm("Hapus dosen ini?")) return; await api("/api/dosen/" + id, { method: "DELETE" }); toast("Dosen dihapus"); render(); };

async function vSlots() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const tanggal = q.get("tanggal") || "", status = q.get("status") || "", page = q.get("page") || 1;
  const dosenList = await api("/api/dosen?limit=100").catch(() => ({ items: [] }));
  const d = await api(`/api/slots?tanggal=${tanggal}&status=${status}&page=${page}&limit=10`);
  const u = store.user;
  const safe = JSON.stringify(dosenList.items || []).replace(/</g, "\\u003c");
  const rows = (d.items || []).map(x => {
    const bisaPesan = x.status === "buka" && x.tersisa > 0;
    const lencana = !bisaPesan && x.status === "buka" ? badge("penuh") : badge(x.status);
    const aksiMhs = (u.role === "mahasiswa") ? (bisaPesan ? `<button type="button" class="pri" onclick="bookingSlot(${x.id})">Pesan slot ini</button>` : `<span class="small muted">${x.tersisa <= 0 ? "Penuh" : "Tutup"}</span>`) : "";
    return `<tr><td>${x.tanggal}<br><span class="small muted">${x.jam_mulai} sampai ${x.jam_selesai}</span></td><td>${x.dosen?.nama || "-"}<br><span class="small muted">${x.lokasi || ""}</span></td><td>${x.tersisa} dari ${x.kuota}</td><td>${lencana}</td>
  <td>${aksiMhs} ${(u.role !== "mahasiswa") ? `<button type="button" class="danger" onclick="delSlot(${x.id})">Hapus</button>` : ""}</td></tr>`;
  }).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Slot bimbingan (${d.total})</h1>
  <div class="toolbar"><label class="small muted" for="f-tgl">Tanggal</label><input id="f-tgl" type="date" value="${tanggal}"/>
  <label class="small muted" for="f-st">Status</label><select id="f-st"><option value="">Semua status</option><option ${status === "buka" ? "selected" : ""} value="buka">buka</option><option ${status === "tutup" ? "selected" : ""} value="tutup">tutup</option></select>
  <button type="button" class="pri" onclick="cariSlot()">Filter slot</button>
  ${(u.role === "dosen" || u.role === "admin") ? `<button type="button" class="ghost" onclick='formSlot(${safe})'>Buat slot</button>` : ""}</div>
  ${rows ? `<table><thead><tr><th>Jadwal</th><th>Dosen</th><th>Kuota</th><th>Status</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Tidak ada slot pada filter ini.</b><p class="small">Ubah tanggal atau status, atau buat slot baru jika kamu dosen.</p></div>`}</div></div>`;
}
window.cariSlot = () => { location.hash = `#/slots?tanggal=${$("#f-tgl").value}&status=${$("#f-st").value}&page=1`; };
window.formSlot = (dosenList) => {
  const opts = (dosenList || []).map(x => `<option value="${x.id}">${x.nama} (${x.nip})</option>`).join("");
  openModal(`<h2 style="font-size:22px;margin-top:0">Buat slot</h2><p class="small muted">Dosen otomatis memakai profil sendiri, admin memilih dosen.</p>
  <label class="f" for="s-dosen">Dosen</label><select id="s-dosen">${opts}</select>
  <label class="f" for="s-tgl">Tanggal</label><input id="s-tgl" type="date"/>
  <div class="form-row"><div><label class="f" for="s-mulai">Jam mulai</label><input id="s-mulai" placeholder="10.00"/></div><div><label class="f" for="s-sel">Jam selesai</label><input id="s-sel" placeholder="12.00"/></div></div>
  <div class="form-row"><div><label class="f" for="s-kuota">Kuota</label><input id="s-kuota" type="number" value="5"/></div><div><label class="f" for="s-lok">Lokasi</label><input id="s-lok" placeholder="Ruang R-204"/></div></div>
  <button type="button" class="pri" onclick="saveSlot()">Simpan slot</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`);
};
window.saveSlot = async () => {
  await api("/api/slots", { method: "POST", body: { dosen_id: Number($("#s-dosen").value), tanggal: $("#s-tgl").value, jam_mulai: $("#s-mulai").value, jam_selesai: $("#s-sel").value, kuota: Number($("#s-kuota").value), lokasi: $("#s-lok").value } });
  closeModal(); toast("Slot dibuat"); render();
};
window.delSlot = async (id) => { if (!confirm("Hapus slot ini?")) return; await api("/api/slots/" + id, { method: "DELETE" }); toast("Slot dihapus"); render(); };
window.bookingSlot = (id) => {
  openModal(`<h2 style="font-size:22px;margin-top:0">Pesan slot ini</h2><p class="small muted">Nomor antrean diberikan otomatis setelah booking tersimpan.</p>
  <label class="f" for="b-topik">Topik bimbingan</label><input id="b-topik" placeholder="Contoh: Revisi BAB 3 Skripsi" />
  <label class="f" for="b-desk">Deskripsi singkat (opsional)</label><textarea id="b-desk" rows="3" placeholder="Ceritakan kebutuhan bimbinganmu"></textarea>
  <button type="button" class="pri" onclick="saveBooking(${id})">Kirim booking</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`);
};
window.saveBooking = async (id) => {
  const topik = $("#b-topik").value.trim();
  if (topik.length < 5) { toast("Topik minimal 5 karakter", "err"); $("#b-topik").focus(); return; }
  const deskripsi = $("#b-desk").value.trim();
  await api("/api/bookings", { method: "POST", body: { slot_id: id, topik, deskripsi } });
  closeModal(); toast("Booking berhasil. Cek menu Booking."); location.hash = "#/bookings";
};

async function vBookings() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const status = q.get("status") || "";
  const d = await api(`/api/bookings?status=${status}&limit=20`);
  const u = store.user;
  const rows = (d.items || []).map(x => `<tr><td><span class="no-antrean">#${x.no_antrean}</span></td><td>${x.slot?.tanggal} ${x.slot?.jam_mulai}<br><span class="small muted">${x.slot?.dosen?.nama || ""}</span></td>
  <td>${x.mahasiswa?.nama || "-"}<br><span class="small muted">${x.mahasiswa?.email || ""}</span></td>
  <td><b>${x.topik}</b><br><span class="small muted">${(x.deskripsi || "").slice(0, 60)}</span>${x.catatan_dosen ? `<br><span class="small">Catatan: ${x.catatan_dosen}</span>` : ""}</td>
  <td>${badge(x.status)}</td><td>
  ${(u.role !== "mahasiswa") ? `<button type="button" class="ghost" onclick="setStatus(${x.id},'disetujui')">Setujui</button> <button type="button" class="ghost" onclick="setStatus(${x.id},'ditolak')">Tolak</button> <button type="button" class="ghost" onclick="formCatatan(${x.id})">Tulis catatan</button>` : ""}
  <button type="button" class="danger" onclick="delBooking(${x.id})">Batalkan</button></td></tr>`).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Booking dan antrean (${d.total})</h1>
  <div class="toolbar"><label class="small muted" for="b-st">Status</label><select id="b-st"><option value="">Semua</option>${["menunggu", "disetujui", "ditolak", "selesai", "dibatalkan"].map(s => `<option ${status === s ? "selected" : ""}>${s}</option>`).join("")}</select>
  <button type="button" class="pri" onclick="location.hash='#/bookings?status='+document.querySelector('#b-st').value">Filter booking</button></div>
  ${rows ? `<table><thead><tr><th>Antrean</th><th>Slot</th><th>Mahasiswa</th><th>Topik</th><th>Status</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Belum ada booking.</b><p class="small">Mahasiswa memesan dari halaman Slot. Dosen menyetujui dari halaman ini.</p><p><a href="#/slots"><button type="button" class="ghost">Lihat slot tersedia</button></a></p></div>`}</div></div>`;
}
window.setStatus = async (id, s) => { await api(`/api/bookings/${id}/status`, { method: "PUT", body: { status: s } }); toast("Status menjadi " + s); render(); };
window.formCatatan = (id) => { openModal(`<h2 style="font-size:22px;margin-top:0">Catatan hasil bimbingan</h2><label class="f" for="c-note">Hasil dan tindak lanjut</label><textarea id="c-note" rows="4" placeholder="Tulis hasil dan tindak lanjut"></textarea><br><button type="button" class="pri" onclick="saveCatatan(${id})">Simpan dan selesaikan</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`); };
window.saveCatatan = async (id) => { await api(`/api/bookings/${id}/catatan`, { method: "PUT", body: { catatan_dosen: $("#c-note").value } }); closeModal(); toast("Catatan disimpan"); render(); };
window.delBooking = async (id) => { if (!confirm("Batalkan atau hapus booking ini?")) return; await api("/api/bookings/" + id, { method: "DELETE" }); toast("Booking dibatalkan"); render(); };
