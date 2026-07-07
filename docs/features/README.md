# Feature Documentation — Petshot POS

Setiap file berisi detail lengkap per modul: schema, API, flow, UI, business rules, testing checklist.
Load file yang relevan saat mengerjakan modul tersebut.

## Build Order

```
Phase 1A — Foundation (harus pertama)
  1. Auth (M1)              → docs/features/phase1a/01-auth.md
  2. Kategori Produk (F13)  → docs/features/phase1a/02-categories.md
  3. Inventory (M3)         → docs/features/phase1a/03-inventory.md
  4. Customer (M4)          → docs/features/phase1a/04-customer.md

Phase 1B — Core Transaction
  5. Loyalty (M7)           → docs/features/phase1b/05-loyalty.md
  6. Promo & Diskon (F10)   → docs/features/phase1b/06-promo.md
  7. Sales / POS (M2)       → docs/features/phase1b/07-sales-pos.md

Phase 1C — Services & Scheduling
  8. Pet + Notes (M5)       → docs/features/phase1c/08-pet.md
  9. Services + Packages    → docs/features/phase1c/09-services-packages.md
  10. Membership (F12)      → docs/features/phase1c/10-membership.md
  11. Appointment (M6)      → docs/features/phase1c/11-appointment.md

Phase 1D — Post-Transaction & Supply
  12. Retur / Refund (F9)   → docs/features/phase1d/12-retur.md
  13. Supplier & Purchase   → docs/features/phase1d/13-supplier-purchase.md
  14. Consignment (F14)     → docs/features/phase1d/14-consignment.md
  15. Analytics (M8)        → docs/features/phase1d/15-analytics.md
```

## Cara Pakai

Saat mengerjakan satu modul:
1. Load file modul tersebut (`@docs/features/phase1x/NN-module.md`)
2. Load juga `@docs/architecture.md` untuk pattern reference
3. Ikuti schema, API, dan flow yang tertulis
4. Check testing checklist setelah selesai

## Dependencies

Panah = "depends on"

```
Auth ← (semua)
Categories ← Inventory ← Sales
Customer ← Sales, Appointment
Loyalty ← Sales
Promo ← Sales
Pet ← Appointment
Services ← Appointment, Membership
Membership ← Appointment, Sales
Sales ← Retur
Supplier ← Purchase, Consignment
(semua) ← Analytics
```
