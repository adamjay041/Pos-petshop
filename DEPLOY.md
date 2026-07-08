# Deploy Petshop POS (Gratis)

Panduan deploy pilot Petshop POS pakai layanan **free tier** — biaya $0, cukup akun GitHub (+ kartu untuk verifikasi Render, lihat catatan di bawah).

## Stack yang dipakai

| Komponen | Platform | Kenapa |
|---|---|---|
| PostgreSQL | [Neon](https://neon.tech) | Serverless Postgres, free tier 0.5 GB storage, tanpa kartu |
| Backend (Go) | [Render](https://render.com) | Deploy langsung dari `backend/Dockerfile`, free web service |
| Frontend (Next.js) | [Vercel](https://vercel.com) | Native support Next.js App Router, dari pembuat Next.js, tanpa kartu |

**Soal kartu kredit di Render:** saat sign up, Render melakukan **otorisasi sementara $1** ke kartu untuk verifikasi anti-fraud — bukan biaya nyata, dananya dilepas otomatis (biasanya hilang dari mutasi dalam beberapa hari). Ini praktik standar di hampir semua platform hosting compute gratis (Render, Fly.io, Railway, dll), beda dengan Neon/Vercel yang murni tidak perlu kartu sama sekali. Kartu debit umumnya bisa dipakai.

**Keterbatasan free tier (perlu tahu sebelum pilot ke klien beneran):**
- Render free service **sleep setelah 15 menit tanpa traffic** — request pertama setelah itu lambat (cold start ±30–60 detik). Untuk pilot toko fisik yang buka jam kerja, ini bisa terasa saat kasir pertama kali pakai di pagi hari.
- Neon free tier: 0.5 GB storage, compute auto-suspend saat idle (auto-wake saat ada query, delay singkat).
- Kalau nanti butuh selalu-on tanpa cold start, upgrade ke plan berbayar (Render Starter ~$7/bln) — arsitektur tidak berubah, tinggal ganti tier.

---

## 1. Database — Neon

1. Daftar di [neon.tech](https://neon.tech), buat **New Project** (pilih region terdekat, mis. Singapore).
2. Dari dashboard project, copy **Connection string** (mode "Pooled connection" untuk production). Bentuknya:
   ```
   postgresql://<user>:<password>@<host>.neon.tech/<db>?sslmode=require
   ```
3. Jalankan migration secara berurutan dari komputer lokal (butuh `psql` — sudah tersedia di WSL project ini):
   ```bash
   NEON_URL="postgresql://<user>:<password>@<host>.neon.tech/<db>?sslmode=require"
   psql "$NEON_URL" -f migrations/001_init.sql
   psql "$NEON_URL" -f migrations/002_seed.sql
   psql "$NEON_URL" -f migrations/003_sales_member_code.sql
   psql "$NEON_URL" -f migrations/004_membership_benefits_sale_services.sql
   ```
   Backend **tidak** menjalankan migration otomatis di luar `docker-entrypoint-initdb.d` (itu hanya berlaku untuk container Postgres lokal) — di Neon migration harus dijalankan manual seperti di atas, sekali saja.
4. Simpan connection string ini untuk step 2 (`DATABASE_URL`).

---

## 2. Backend — Render

1. Push repo ini ke GitHub (kalau belum).
2. Di [dashboard.render.com](https://dashboard.render.com) → **New +** → **Web Service** → connect ke repo GitHub.
3. Konfigurasi:
   | Setting | Nilai |
   |---|---|
   | Root Directory | `backend` |
   | Runtime | Docker |
   | Dockerfile Path | `Dockerfile` (relatif ke Root Directory — **jangan** isi `backend/Dockerfile`, itu akan membuat Render salah menentukan build context dan gagal dengan error `"/go.mod": not found`) |
   | Docker Build Context Directory | kosongkan / `.` (ikut Root Directory) |
   | Instance Type | Free |
4. Tambahkan **Environment Variables**:
   | Key | Value |
   |---|---|
   | `DATABASE_URL` | connection string Neon dari step 1 (pastikan `?sslmode=require`) |
   | `JWT_SECRET` | string acak panjang — generate: `openssl rand -hex 32` |
   | `JWT_REFRESH_SECRET` | string acak panjang lain (beda dari `JWT_SECRET`) |
   | `NOTIF_PROVIDER` | `log` (aman untuk pilot — tidak kirim WA sungguhan; ganti `fonnte` kalau sudah siap) |
   | `APP_ENV` | `production` |
   | `CORS_ORIGINS` | domain Vercel nanti, mis. `https://petshot-pos.vercel.app` (isi setelah step 3, lalu redeploy) |
   | `DEFAULT_TENANT_SLUG` | `petshot` |
   | `DEFAULT_ADMIN_NAME` | `Owner Petshop` |
   | `DEFAULT_ADMIN_EMAIL` | email login pertama, mis. `owner@petshot.id` |
   | `DEFAULT_ADMIN_PASSWORD` | password kuat — **ganti dari default setelah login pertama** |

   Render otomatis meng-inject `PORT` — backend sudah baca dari env ini (`config.go`), tidak perlu diisi manual.
5. Deploy. Setelah service jadi, catat URL-nya, mis. `https://petshot-backend.onrender.com`. Test:
   ```bash
   curl https://petshot-backend.onrender.com/health
   # {"status":"ok"}
   ```
6. Admin owner otomatis dibuat saat backend pertama kali connect ke DB yang sudah ada tenant `petshot` (lihat log Render: `default tenant "petshot" ready`).

---

## 3. Frontend — Vercel

1. Di [vercel.com](https://vercel.com) → **Add New** → **Project** → import repo GitHub yang sama.
2. Konfigurasi:
   | Setting | Nilai |
   |---|---|
   | Root Directory | `frontend` |
   | Framework Preset | Next.js (auto-detect) |
3. **Environment Variables**:
   | Key | Value |
   |---|---|
   | `NEXT_PUBLIC_API_URL` | `https://petshot-backend.onrender.com/api/v1` (URL Render dari step 2) |
4. Deploy. Vercel kasih domain gratis, mis. `https://petshot-pos.vercel.app`.
5. **Kembali ke Render** → update `CORS_ORIGINS` jadi domain Vercel ini (boleh lebih dari satu, pisah koma: `https://petshot-pos.vercel.app,https://petshot-pos-git-main-xxx.vercel.app` untuk preview deployments) → **Manual Deploy** ulang di Render supaya env baru kepakai.

---

## 4. Verifikasi

1. Buka domain Vercel → halaman login.
2. Login pakai `DEFAULT_ADMIN_EMAIL` / `DEFAULT_ADMIN_PASSWORD` dari step 2.
3. Cek alur inti: tambah customer → tambah pet → cetak kartu member → kasir (scan/manual) → checkout.
4. **Ganti password admin default** di halaman Karyawan setelah login pertama (fitur reset password ada di menu Karyawan → 🔑).

### Kalau ada masalah

| Gejala | Kemungkinan penyebab |
|---|---|
| Build gagal: `"/go.mod": not found` saat `COPY go.mod go.sum* ./` | Root Directory & Dockerfile Path Render saling bentrok — pastikan Root Directory = `backend` dan Dockerfile Path = `Dockerfile` saja (bukan `backend/Dockerfile`). Setelah diperbaiki, deploy ulang dengan **Clear build cache & deploy**, jangan sekadar redeploy |
| Login gagal / 401 terus | `DATABASE_URL` salah, atau migration belum lengkap dijalankan |
| Error CORS di browser console | `CORS_ORIGINS` di Render belum match domain Vercel persis (termasuk `https://`, tanpa trailing slash) |
| Loading lama di request pertama | Normal — cold start Render free tier, tunggu ±30–50 detik |
| 500 saat startup Render | Cek log Render: biasanya `connect db` gagal → cek Neon masih aktif & connection string benar |

---

## Environment Variables — ringkasan lengkap

**Render (backend):**
```
DATABASE_URL=postgresql://user:pass@host.neon.tech/db?sslmode=require
JWT_SECRET=<random-hex-32>
JWT_REFRESH_SECRET=<random-hex-32-berbeda>
NOTIF_PROVIDER=log
APP_ENV=production
CORS_ORIGINS=https://<domain-vercel>
DEFAULT_TENANT_SLUG=petshot
DEFAULT_ADMIN_NAME=Owner Petshop
DEFAULT_ADMIN_EMAIL=owner@petshot.id
DEFAULT_ADMIN_PASSWORD=<password-kuat>
```

**Vercel (frontend):**
```
NEXT_PUBLIC_API_URL=https://<domain-render>/api/v1
```

---

## Update / redeploy berikutnya

- **Frontend:** otomatis redeploy tiap push ke branch yang di-connect (Vercel).
- **Backend:** otomatis redeploy tiap push (Render), atau klik **Manual Deploy**.
- **Migration baru** (`migrations/00X_*.sql`): jalankan manual ke Neon dengan `psql` seperti step 1 — tidak otomatis, jangan lupa jalankan sebelum push kode yang bergantung pada schema baru.

## Kapan pindah dari free tier

Pertimbangkan upgrade kalau:
- Cold start Render mengganggu operasional kasir (upgrade ke Starter plan, atau pindah ke Fly.io/Railway berbayar).
- Data mendekati 0.5 GB di Neon (cek dari dashboard Neon → Storage) — upgrade Neon plan atau audit data lama.
- Butuh custom domain (`pos.petshot.id`) — baik Vercel maupun Render mendukung custom domain gratis di semua tier, tinggal tambah domain + set DNS.
