# Plan: Rebrand "Petshot" → "Petshop" + PWA

Status: **Bagian 1a + Fase A + B + C sudah dikerjakan** (2026-07-08). Fase C butuh
migration `005_sales_client_ref.sql` dijalankan di Neon SEBELUM deploy backend baru.
Konteks: aplikasi sudah live (Neon + Render + Vercel), jadi rename harus hati-hati
terhadap identifier yang sudah tersimpan di database production.

---

## Bagian 1 — Perbaiki typo brand: Petshot → Petshop

### Prinsip
Pisahkan **teks tampilan** (aman, ganti kapan saja) dari **identifier teknis**
(tersimpan di DB production / jadi kontrak antar sistem — mengganti butuh langkah koordinasi).

### 1a. Teks tampilan — aman, kerjakan langsung

| Lokasi | Sekarang | Jadi |
|---|---|---|
| `frontend/app/layout.tsx` | title/metadata "Petshop POS" | "Petshop POS" |
| `frontend/components/Shell.tsx` | logo sidebar + topbar "Petshop POS" | "Petshop POS" |
| `frontend/app/login/page.tsx` | heading "Petshop POS" | "Petshop POS" |
| `frontend/components/MemberCard.tsx` | header kartu "🐾 Petshot" | "🐾 Petshop" |
| `frontend/app/(app)/kasir/page.tsx` | struk cetak "🐾 Petshot" | "🐾 Petshop" |
| `frontend/package.json` | name `petshot-pos-frontend` | `petshop-pos-frontend` |
| `README.md`, `DEPLOY.md`, `CLAUDE.md`, `docs/` | penyebutan "Petshot" | "Petshop" |
| `backend` log startup (`main.go`) | "Petshop POS API listening" | "Petshop POS API" |

Verifikasi: build frontend + backend, cek UI login/sidebar/kartu member/struk.
Deploy: push → Vercel & Render auto-deploy. **Tidak menyentuh database.**

### 1b. Identifier teknis — JANGAN ikut diganti (atau ganti dengan prosedur khusus)

| Identifier | Nilai | Rekomendasi |
|---|---|---|
| Tenant slug di DB | `petshot` | **Biarkan.** Tidak pernah dilihat user (login page mengirimnya hardcoded). Mengganti = harus serentak: `UPDATE tenants SET slug='petshop'` di Neon + env `DEFAULT_TENANT_SLUG` di Render + hardcode di `login/page.tsx` + redeploy — kalau tidak serentak, semua orang tidak bisa login. |
| Go module path | `github.com/petshot/pos-backend` | **Biarkan.** Internal murni, tidak tampil di mana pun. Rename menyentuh ±35 file import tanpa manfaat user. Boleh dirapikan nanti saat sepi. |
| DB user/nama lokal | `petshot` (docker-compose) | **Biarkan.** Ganti = volume Docker lama tidak cocok, harus reset data lokal. |
| Email admin default | `admin@petshot.local` | Ganti hanya kalau mau — akun sudah terlanjur dibuat di DB; ganti via menu Karyawan, bukan via env. |

> Kalau suatu saat memang mau rename total (slug + module), jadwalkan sebagai
> maintenance window tersendiri dengan checklist urutan: DB dulu → env Render →
> kode login → deploy — dan siapkan rollback.

**Estimasi 1a: kecil** — satu sesi kerja, risiko rendah.

---

## Bagian 2 — Jadikan PWA (installable + offline)

Tujuan bertahap — tiap fase bernilai sendiri, tidak harus semua sekaligus:

### Fase A — Installable (dampak terbesar, usaha terkecil)
Kasir bisa "Install app" dari Chrome Android/desktop → muncul di home screen,
buka fullscreen tanpa address bar, terasa seperti aplikasi native.

1. **Manifest** — `frontend/public/manifest.json`:
   - `name: "Petshop POS"`, `short_name: "Petshop"`
   - `display: "standalone"`, `start_url: "/kasir"` (kasir = layar utama sehari-hari)
   - `theme_color` & `background_color` dari warna brand (teal `#0d9488`)
2. **Ikon** — `icon-192.png`, `icon-512.png` (+ `maskable`) di `public/`; sementara bisa generate dari logo 🐾 di kanvas, nanti diganti logo asli toko.
3. **Metadata layout.tsx** — `manifest`, `themeColor`, `appleWebApp` (supaya iOS "Add to Home Screen" juga bagus).
4. Syarat HTTPS sudah terpenuhi (Vercel). BarcodeDetector kamera juga sudah butuh HTTPS — cocok.

Verifikasi: Lighthouse → kategori PWA hijau; uji install di HP Android.

### Fase B — App shell offline + cache pintar
Aplikasi tetap terbuka (tidak white-screen) saat internet putus; data terakhir masih terbaca.

1. **Service worker** via **Serwist** (`@serwist/next` — penerus next-pwa yang masih dirawat aktif, kompatibel App Router Next 14):
   - Precache: static assets, halaman shell.
   - Runtime cache API **GET** (`/products`, `/services`, `/customers`) → `StaleWhileRevalidate`, supaya katalog kasir tetap tampil saat offline.
   - **Jangan pernah** cache: `POST/PUT/DELETE`, `/auth/*`, `/sales`.
2. Halaman fallback offline sederhana ("Tidak ada koneksi — data terakhir ditampilkan").
3. Indikator status online/offline kecil di Shell (kasir tahu kondisi jaringan sebelum checkout).

### Fase C — Transaksi offline (opsional, paling berat — putuskan setelah A & B terbukti dipakai)
Checkout tetap bisa saat internet putus, tersinkron otomatis saat online lagi.

- Antrian transaksi di **IndexedDB**; saat online, worker mengirim ulang ke `/sales`.
- Butuh perubahan backend: **idempotency key** per transaksi (supaya retry tidak dobel catat), dan kebijakan konflik stok (stok bisa sudah berubah saat offline).
- Nomor invoice tidak bisa dijamin urut saat offline — perlu keputusan bisnis (invoice sementara → final saat sync?).
- Risiko paling tinggi; hanya layak kalau koneksi toko memang sering putus.

### Urutan pengerjaan yang disarankan
1. **Bagian 1a** (rebrand teks) + **Fase A** (manifest & ikon) — bisa digabung satu deploy, sekalian nama di manifest sudah "Petshop"
2. **Fase B** setelah A terpasang & teruji di HP kasir
3. **Fase C** — evaluasi dulu apakah benar dibutuhkan

**Estimasi:** A = kecil (satu sesi), B = sedang (satu–dua sesi + pengujian di HP), C = besar (butuh desain backend tambahan).
