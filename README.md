# Petshop POS

POS pet shop (Soreang, Bandung) — Go + Next.js + PostgreSQL, clean architecture, multi-tenant.

## Fitur

- 📅 **Appointment grooming** — booking customer → pet → layanan → groomer → waktu, status flow (pending → confirmed → in progress → done / cancelled)
- 🎁 **Promo grooming gratis** — punch card: setiap N× grooming selesai gratis 1 (N bisa diatur di Pengaturan)
- 📦 **Input/output stok** — produk + riwayat pergerakan stok (pembelian, penjualan, rusak, retur, penyesuaian) + alert stok menipis
- 🏷️ **Diskon/promo** — persentase, nominal, minimum belanja; per kategori/semua produk; periode & max diskon
- 🐈 **Biodata pet** — nama, jenis, ras, kelamin, warna, tanggal lahir, berat, catatan khusus per customer
- 📣 **Pengingat admin** — dashboard menampilkan appointment H-2 yang belum dikonfirmasi ke client, tombol "sudah dihubungi" + link WA; plus outbox WhatsApp otomatis (reminder H-1) via provider (Fonnte)
- 🎫 **Membership** — paket prepaid (misal 10× grooming bayar 8×), kuota berkurang saat grooming selesai, masa berlaku otomatis expire

## Menjalankan (Docker)

```bash
docker compose up --build
```

| Layanan | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend API | http://localhost:8080/api/v1 |
| PostgreSQL | localhost:5432 (petshot/petshot) |

**Login default:** `admin@petshot.local` / `password123` (ubah via `.env`, lihat `.env.example`).

Migrations di `migrations/` otomatis dijalankan saat volume DB pertama kali dibuat.
Reset database: `docker compose down -v` lalu `up` lagi.

## Struktur

```
backend/    Go + Gin + pgx — clean architecture (domain → usecase → repository → delivery)
frontend/   Next.js 14 (App Router) + Tailwind
migrations/ SQL migrations + seed
docs/       Perencanaan fitur per modul
```
