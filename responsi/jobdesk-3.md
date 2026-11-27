# jobdesk-3 - CRUD Slot, Frontend & Integrasi

**CRUD milikmu (backend + halaman): Slot**

**Branch:** `jobdesk-3` (buat setelah `jobdesk-1` merge: `git checkout main && git pull && git checkout -b jobdesk-3`; merge via PR setelah checklist hijau).

Kamu membangun CRUD Slot, kerangka frontend (nav, home, dashboard, profil, style), config deploy, README, dan verifikasi akhir. Branch dari `main` terbaru yang sudah berisi `jobdesk-1`, kerja paralel dengan `jobdesk-2`. Baca `inisialisasi.md` dulu, terutama kontrak di bagian 3.

## Langkah 1 - CRUD Slot

Daftar dengan filter tanggal/status/dosen + Preload dosen, detail, tambah (dosen otomatis memakai profil dosen miliknya, admin memilih dosen), ubah dan hapus (dosen hanya slot miliknya). **Commit:** `feat: CRUD Slot + filter + Preload` → push boleh.

**Path:** `backend/internal/handler/slot.go`

```go
package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
)

type SlotHandler struct{ DB *gorm.DB }

func (h *SlotHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	tanggal := c.Query("tanggal")
	status := c.Query("status")
	dosenID, _ := strconv.Atoi(c.Query("dosen_id", "0"))
	var data []model.Slot
	var total int64
	q := h.DB.Model(&model.Slot{}).Preload("Dosen")
	if tanggal != "" {
		q = q.Where("tanggal = ?", tanggal)
	}
	if status != "" {
		q = q.Where("slots.status = ?", status)
	}
	if dosenID > 0 {
		q = q.Where("dosen_id = ?", dosenID)
	}
	q.Count(&total)
	if err := q.Order("tanggal ASC, jam_mulai ASC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil slot", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar slot", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *SlotHandler) Detail(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.Preload("Dosen").First(&s, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	return util.Success(c, "Detail slot", s)
}

func (h *SlotHandler) Create(c fiber.Ctx) error {
	var req model.SlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	dosenID := req.DosenID
	if uid, role := middleware.CurrentUser(c); role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err == nil {
			dosenID = d.ID
		}
	}
	if dosenID == 0 {
		return util.Fail(c, "dosen_id wajib diisi", fiber.StatusBadRequest)
	}
	req.DosenID = dosenID
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var d model.Dosen
	if err := h.DB.First(&d, dosenID).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusBadRequest)
	}
	status := req.Status
	if status == "" {
		status = "buka"
	}
	s := model.Slot{DosenID: dosenID, Tanggal: req.Tanggal, JamMulai: req.JamMulai, JamSelesai: req.JamSelesai, Kuota: req.Kuota, Tersisa: req.Kuota, Lokasi: req.Lokasi, Status: status}
	if err := h.DB.Create(&s).Error; err != nil {
		return util.Fail(c, "Gagal membuat slot", fiber.StatusInternalServerError)
	}
	h.DB.Preload("Dosen").First(&s, s.ID)
	return util.Success(c, "Slot dibuat", s, fiber.StatusCreated)
}

func (h *SlotHandler) Update(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.First(&s, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	if uid, role := middleware.CurrentUser(c); role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil || d.ID != s.DosenID {
			return util.Fail(c, "Forbidden: bukan slot Anda", fiber.StatusForbidden)
		}
	}
	var req model.SlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if req.Tanggal != "" {
		s.Tanggal = req.Tanggal
	}
	if req.JamMulai != "" {
		s.JamMulai = req.JamMulai
	}
	if req.JamSelesai != "" {
		s.JamSelesai = req.JamSelesai
	}
	if req.Lokasi != "" {
		s.Lokasi = req.Lokasi
	}
	if req.Status != "" {
		s.Status = req.Status
	}
	if req.Kuota > 0 {
		selisih := req.Kuota - s.Kuota
		s.Kuota = req.Kuota
		s.Tersisa += selisih
		if s.Tersisa < 0 {
			s.Tersisa = 0
		}
	}
	h.DB.Save(&s)
	return util.Success(c, "Slot diperbarui", s)
}

func (h *SlotHandler) Delete(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.First(&s, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	if uid, role := middleware.CurrentUser(c); role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil || d.ID != s.DosenID {
			return util.Fail(c, "Forbidden: bukan slot Anda", fiber.StatusForbidden)
		}
	}
	h.DB.Delete(&s)
	return util.Success(c, "Slot dihapus", nil)
}
```

## Langkah 2 - Router: sisipkan route slot

Sisipkan kode berikut di `backend/internal/router/router.go` tepat setelah blok grup dosen (sebelum grup booking milik jobdesk-2). Tambahkan constructor `slotH` di sebelah constructor lain. **Commit:** `feat: route slot` → push boleh.

**Path:** `backend/internal/router/router.go` (sisipan)

```go
	slotH := &handler.SlotHandler{DB: db}
```

```go
	slot := api.Group("/slots", middleware.Auth(cfg.JWTSecret))
	slot.Get("/", slotH.List)
	slot.Get("/:id", slotH.Detail)
	slot.Post("/", middleware.HanyaPeran("dosen", "admin"), slotH.Create)
	slot.Put("/:id", middleware.HanyaPeran("dosen", "admin"), slotH.Update)
	slot.Delete("/:id", middleware.HanyaPeran("dosen", "admin"), slotH.Delete)
```

Kalau jobdesk-2 belum merge saat kamu mengerjakan langkah ini, grup booking belum ada: letakkan grup slot tepat setelah grup dosen, dan biarkan jobdesk-2 menambahkan grup booking setelahnya saat merge. Hasil akhir di `main` harus memuat ketiga grup.

## Langkah 3 - Kerangka frontend: index.html, config.js, styles.css

Kamu pemilik file-file ini. Tulis penuh, jangan diubah jobdesk lain. **Commit:** `feat: kerangka frontend + style` → push boleh.

**Path:** `frontend/config.js`

```js
// GANTI dengan URL backend produksi saat deploy, contoh:
// window.API_URL = "https://siapkonsul-backend.onrender.com";
window.API_URL = window.API_URL || "http://localhost:3000";
```

**Path:** `frontend/index.html`

```html
<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>SiapKonsul: Booking Bimbingan Dosen</title>
<link rel="stylesheet" href="styles.css" />
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Ccircle cx='50' cy='50' r='42' fill='%23006E0F'/%3E%3Ctext x='50' y='66' font-size='48' text-anchor='middle' fill='white' font-family='Arial' font-weight='bold'%3ES%3C/text%3E%3C/svg%3E" />
</head>
<body>
<a class="skip" href="#app">Lewati ke konten</a>
<header class="gj-nav">
  <div class="gj-nav-inner">
    <a href="#/" class="gj-logo" aria-label="SiapKonsul, ke beranda">siap<span>konsul</span><i aria-hidden="true"></i></a>
    <nav class="gj-menu" id="nav" aria-label="Navigasi utama"></nav>
    <div class="gj-lang" aria-hidden="true">ID</div>
  </div>
</header>
<div id="loading" role="status" aria-live="polite">Memuat...</div>
<main id="app" tabindex="-1"></main>
<div id="toast" aria-live="polite"></div>
<div class="modal" id="modal"><div class="box" id="modalBox" role="dialog" aria-modal="true" aria-label="Dialog"></div></div>
<script src="config.js"></script>
<script src="app.js" defer></script>
</body>
</html>
```

**Path:** `frontend/styles.css`

Isi final sama persis dengan yang ada di repo sekarang (tema hijau, tombol pill untuk aksi, input radius 12px, kartu 20px, lencana status, tabel, modal, empty state, pager, responsif + `prefers-reduced-motion`). Salin dari `main` terbaru setelah semua jobdesk merge, jangan tulis ulang dari nol. Aturan radius: pill hanya untuk tombol aksi, input dan kartu tidak pill.

**Path:** `frontend/vercel.json` (SPA fallback agar refresh tidak 404)

```json
{
  "rewrites": [{ "source": "/(.*)", "destination": "/index.html" }]
}
```

## Langkah 4 - Kerangka app.js: store, api, nav, render, home, dashboard, profil

Kamu pemilik kerangka `app.js`: bagian atas sampai peta `routes` + fungsi `render()`, plus view `vHome`, `vDashboard`, `vProfil`. Jobdesk-1 menambahkan fungsi view Dosen setelah `vDashboard`, jobdesk-2 menambahkan fungsi view auth + Booking. Jangan ubah fungsi milik jobdesk lain. **Commit:** `feat: kerangka app.js + home + dashboard` → push boleh.

```js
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
```

Fungsi view milikmu (`vHome`, `vDashboard`, `vProfil`, `vSlots` + `formSlot`, `saveSlot`, `delSlot`, `cariSlot`) salin dari `main` terbaru setelah semua jobdesk merge. Aturannya: tiap view tepat satu `h1`, tiap input berlabel, tiap daftar punya empty state, tombol yang tidak berhak disembunyikan total, tidak ada teks teknis di halaman publik.

## Langkah 5 - Halaman Daftar Slot

Tambahkan fungsi berikut di `app.js` setelah view Dosen milik jobdesk-1. Slot penuh (`tersisa` 0) tampil lencana `penuh` dan tombol Pesan diganti tulisan, bukan tombol mati yang bisa diklik. Fungsi `bookingSlot` milik jobdesk-2, pastikan namanya sama persis. **Commit:** `feat: halaman Daftar Slot` → push boleh, lalu `node --check app.js`.

```js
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
```

## Langkah 6 - Deploy + README

Backend deploy di Render (atau VPS), database Postgres gratis (Neon), frontend di Vercel. **Commit:** `chore: config deploy + README` → push boleh.

**Path:** `render.yaml` (root repo)

```yaml
services:
  - type: web
    name: siapkonsul-backend
    env: go
    buildCommand: cd backend && go build -o /tmp/server ./cmd/api
    startCommand: /tmp/server
    envVars:
      - key: PORT
        value: 10000
      - key: DB_DRIVER
        value: postgres
      - key: DATABASE_URL
        sync: false
      - key: JWT_SECRET
        generateValue: true
      - key: FRONTEND_URL
        sync: false
      - key: GO_VERSION
        value: 1.23.0
```

Isi manual di dashboard hosting: `DATABASE_URL` (dari Neon), `FRONTEND_URL` (URL Vercel), `JWT_SECRET` acak 32+ karakter. Jangan commit nilai aslinya.

**Path:** `frontend/config.js` produksi: ganti `window.API_URL` ke URL backend produksi sebelum deploy frontend.

Checklist deploy (wajib hijau sebelum kumpul):

- `GET /api/status` menjawab 200 di URL produksi.
- Frontend produksi memanggil URL API produksi, bukan localhost.
- CORS mengizinkan origin frontend produksi (`FRONTEND_URL`).
- Keduanya HTTPS, migrasi DB produksi jalan, `JWT_SECRET` acak dan panjang.
- Aplikasi membaca `PORT` dari env (bukan cuma `APP_PORT`).
- Register, login 3 role, 3 CRUD, dan penolakan 403 sudah diuji dari URL produksi di jendela incognito.
- Refresh halaman selain beranda tidak 404 (sudah ditangani `vercel.json`).

Isi tabel anggota di `README.md` dengan nama sesuai jobdesk masing-masing, plus URL deploy, akun demo tiap role, tabel API, dan tautan video setelah diunggah.

## Langkah 7 - Verifikasi akhir (semua jobdesk sudah merge)

Jalankan dari basis data kosong (hapus `backend/siapkonsul.db`) supaya seed berjalan penuh:

```bash
cd backend
go build ./...
go vet ./...
go run ./cmd/api   # API jalan di http://localhost:3000

# frontend di terminal lain
cd frontend
npx serve . -l 5173   # buka http://localhost:5173
```

Cek dengan curl (ganti TOKEN_* dengan token dari login):

```bash
# Status + seed (2 dosen, 2 slot, 3 akun demo)
curl -s http://localhost:3000/api/status
curl -s -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@siapkonsul.id","password":"admin123"}'
curl -s "http://localhost:3000/api/dosen?page=1&limit=10" -H "Authorization: Bearer TOKEN_ADMIN"
# total 2
curl -s "http://localhost:3000/api/slots?page=1&limit=10" -H "Authorization: Bearer TOKEN_ADMIN"
# total 2, tiap item membawa dosen (Preload)
curl -s "http://localhost:3000/api/bookings?limit=20" -H "Authorization: Bearer TOKEN_ADMIN"
# tiap item membawa slot, dosen, dan mahasiswa (Preload)

# Pencarian dosen
curl -s "http://localhost:3000/api/dosen?search=budi" -H "Authorization: Bearer TOKEN_ADMIN"
# total 1 (Dr. Budi Santoso)

# Mahasiswa tidak boleh tulis dosen (403), tapi boleh booking (201)
curl -s -X POST http://localhost:3000/api/dosen \
  -H "Authorization: Bearer TOKEN_MHS" -H "Content-Type: application/json" \
  -d '{"nip":"009","nama":"Uji","jurusan":"TI"}'
# {"sukses":false,"pesan":"Forbidden: role tidak diizinkan"}

# Validasi dijawab 422 dengan peta field
curl -s -X POST http://localhost:3000/api/slots \
  -H "Authorization: Bearer TOKEN_ADMIN" -H "Content-Type: application/json" \
  -d '{"tanggal":"","jam_mulai":"","jam_selesai":"","kuota":0}'
# {"sukses":false,"pesan":"Validasi gagal","errors":{...}}
```

Cek di browser (http://localhost:5173): register (role selalu mahasiswa), login 3 role, halaman Dosen/Slot/Booking bisa tambah-ubah-hapus sesuai role, tombol tulis disembunyikan untuk role yang tidak berhak, slot penuh tampil lencana `penuh` tanpa tombol Pesan, booking dari modal (bukan popup browser), catatan dosen mengubah status jadi selesai, profil menampilkan data benar, token basi dilempar ke login.

## Checklist serah terima

- [ ] `go build ./...` dan `go vet ./...` hijau di folder `backend/`
- [ ] `node --check app.js` hijau di folder `frontend/`
- [ ] Seed dari basis data kosong menghasilkan 3 akun demo, 2 dosen, 2 slot
- [ ] Register, login, profil, logout, dan 403 lolos curl
- [ ] Ketiga CRUD bisa dijalankan dari frontend (daftar, tambah, ubah, hapus)
- [ ] Pagination tampil di tabel dosen; filter slot dan filter booking bekerja
- [ ] Refresh di route selain beranda tidak 404
- [ ] README sudah berisi nama + jobdesk tiap anggota, URL deploy, akun demo, dan tautan video
- [ ] Merge ke `main` via PR, 1 approve teman
