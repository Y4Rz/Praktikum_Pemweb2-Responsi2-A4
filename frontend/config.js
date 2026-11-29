// Otomatis: lokal pakai localhost:3000, produksi pakai domain yang sama
// (frontend dan API satu domain, reverse proxy /api/ -> backend).
// Untuk override manual (mis. Vercel + Render terpisah), set window.API_URL
// sebelum file ini dimuat, contoh:
// window.API_URL = "https://siapkonsul-backend.onrender.com";
window.API_URL = window.API_URL || (["localhost", "127.0.0.1"].includes(location.hostname) ? "http://localhost:3000" : location.origin);
