# Design System — Petshot POS

Referensi warna, typography, spacing, dan pola komponen untuk Claude Code.
File token lengkap: `frontend/assets/css/tokens.css` dan `frontend/tailwind.config.js`

---

## Color Palette

Gunakan **Tailwind class** atau **CSS variable** — jangan hardcode hex.

### Primary — Transformative Teal
| Token | Tailwind class | Hex | Digunakan untuk |
|---|---|---|---|
| primary-50  | `bg-primary-50`  | `#F0FDFA` | hover background ringan |
| primary-100 | `bg-primary-100` | `#CCFBF1` | active background |
| primary-500 | `bg-primary-500` | `#0F766E` | tombol utama, link, badge |
| primary-600 | `bg-primary-600` | `#0D6B62` | hover state tombol utama |
| primary-700 | `bg-primary-700` | `#0B5E56` | pressed state |
| primary-900 | `bg-primary-900` | `#134E4A` | dark text on light bg |

### Accent — Burnt Sienna
| Token | Tailwind | Hex | Digunakan untuk |
|---|---|---|---|
| accent-400 | `bg-accent-400` | `#E07B5A` | notifikasi, warning badge |
| accent-500 | `bg-accent-500` | `#C8553D` | tombol destructive, alert |
| accent-600 | `bg-accent-600` | `#B24835` | hover destructive |

### Surface — Cloud Dancer
| Token | Tailwind | Hex | Digunakan untuk |
|---|---|---|---|
| surface-50  | `bg-surface-50`  | `#FFFEF9` | page background |
| surface-100 | `bg-surface-100` | `#FAF7F2` | card background |
| surface-200 | `bg-surface-200` | `#F0EDE6` | input background, divider |
| surface-300 | `bg-surface-300` | `#E5E1D8` | border, separator |

### Sage — Warm Eucalyptus
| Token | Tailwind | Hex | Digunakan untuk |
|---|---|---|---|
| sage-100 | `bg-sage-100` | `#E8F0EC` | success bg ringan |
| sage-400 | `bg-sage-400` | `#7BAE94` | success icon |
| sage-500 | `bg-sage-500` | `#5C9478` | success badge |

### Neutral — Warm Espresso
| Token | Tailwind | Hex | Digunakan untuk |
|---|---|---|---|
| neutral-50  | `bg-neutral-50`  | `#F9F6F3` | subtle bg |
| neutral-200 | `bg-neutral-200` | `#E8E2DC` | border |
| neutral-400 | `bg-neutral-400` | `#9C8E84` | placeholder, muted text |
| neutral-600 | `bg-neutral-600` | `#6B5E54` | secondary text |
| neutral-800 | `bg-neutral-800` | `#3D2F28` | primary text |
| neutral-900 | `bg-neutral-900` | `#2A1F1A` | heading, emphasis |

---

## Typography

Font: **Inter** (Google Fonts, variable font)

```html
<!-- di nuxt.config.ts via @nuxtjs/google-fonts atau link tag -->
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
```

| Kelas Tailwind | Digunakan untuk |
|---|---|
| `text-xs` (12px)   | label kecil, badge, metadata |
| `text-sm` (14px)   | body text, tabel, form helper |
| `text-base` (16px) | body default, input text |
| `text-lg` (18px)   | subheading, card title |
| `text-xl` (20px)   | section heading |
| `text-2xl` (24px)  | page title |
| `text-3xl` (30px)  | metric angka besar (dashboard) |
| `font-medium` (500) | label, button |
| `font-semibold` (600) | heading, card title |
| `font-bold` (700)  | metric angka, emphasis kuat |

---

## Spacing Scale

Gunakan Tailwind default spacing. Panduan konteks:

| Konteks | Class | px |
|---|---|---|
| Gap dalam komponen kecil | `gap-1`, `gap-2` | 4, 8 |
| Padding card / input | `p-3`, `p-4` | 12, 16 |
| Gap antar section | `gap-4`, `gap-6` | 16, 24 |
| Padding halaman | `px-6 py-4` | 24, 16 |
| Gap antar kartu besar | `gap-6`, `gap-8` | 24, 32 |

---

## Component Patterns

### Tombol (Button)

```html
<!-- Primary -->
<button class="bg-primary-500 hover:bg-primary-600 text-white font-medium px-4 py-2 rounded-lg transition-colors">
  Bayar
</button>

<!-- Secondary -->
<button class="border border-primary-500 text-primary-500 hover:bg-primary-50 font-medium px-4 py-2 rounded-lg transition-colors">
  Batal
</button>

<!-- Destructive -->
<button class="bg-accent-500 hover:bg-accent-600 text-white font-medium px-4 py-2 rounded-lg transition-colors">
  Void
</button>

<!-- Ghost -->
<button class="text-neutral-600 hover:bg-surface-200 px-4 py-2 rounded-lg transition-colors">
  Tutup
</button>
```

### Card
```html
<div class="bg-surface-100 border border-surface-300 rounded-xl p-4 shadow-sm">
  <!-- content -->
</div>
```

### Input
```html
<input
  class="w-full bg-surface-200 border border-surface-300 focus:border-primary-500 focus:ring-2 focus:ring-primary-100 rounded-lg px-3 py-2 text-neutral-900 placeholder-neutral-400 outline-none transition"
  placeholder="Cari produk..."
/>
```

### Badge / Status
```html
<!-- Active / Success -->
<span class="bg-sage-100 text-sage-500 text-xs font-medium px-2 py-0.5 rounded-full">Aktif</span>

<!-- Warning -->
<span class="bg-accent-100 text-accent-500 text-xs font-medium px-2 py-0.5 rounded-full">Perlu Perhatian</span>

<!-- Neutral -->
<span class="bg-neutral-100 text-neutral-600 text-xs font-medium px-2 py-0.5 rounded-full">Draft</span>
```

### Tabel
```html
<table class="w-full text-sm">
  <thead>
    <tr class="border-b border-surface-300">
      <th class="text-left font-semibold text-neutral-600 py-3 px-4">Produk</th>
    </tr>
  </thead>
  <tbody>
    <tr class="border-b border-surface-200 hover:bg-surface-100 transition-colors">
      <td class="py-3 px-4 text-neutral-900">...</td>
    </tr>
  </tbody>
</table>
```

---

## Page Layout

```
┌─────────────────────────────────────────────────────┐
│ Sidebar (240px, bg-neutral-900, text-white)         │
│ ┌─────────────────────────────────────────────────┐ │
│ │ Logo Petshot POS                                 │ │
│ │ ─────────────────                                │ │
│ │ 🏠 Dashboard                                     │ │
│ │ 🛒 Kasir                                         │ │
│ │ 📦 Inventory                                     │ │
│ │ 👥 Pelanggan                                     │ │
│ │ ✂️  Appointment                                  │ │
│ │ 📊 Laporan           (owner only)                │ │
│ │ ⚙️  Pengaturan       (owner only)                │ │
│ └─────────────────────────────────────────────────┘ │
│                                                      │
│ Main Content Area (flex-1, bg-surface-50)           │
│ ┌───────────────────────────────────────────────── ┐ │
│ │ Top Bar: breadcrumb + user avatar                 │ │
│ │ ──────────────────                                │ │
│ │ Page Content (px-6 py-4)                         │ │
│ └─────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────┘
```

Nuxt layout file: `layouts/default.vue`  
Route auth guard: `middleware/auth.ts`  
Route role guard: `middleware/role.ts`

---

## Formatting Helpers (TypeScript)

```ts
// utils/format.ts

export const formatRupiah = (amount: number): string =>
  new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
  }).format(amount)
// 12500 → "Rp 12.500"

export const formatDate = (iso: string): string =>
  new Intl.DateTimeFormat('id-ID', {
    day: 'numeric', month: 'long', year: 'numeric',
  }).format(new Date(iso))
// "15 Juni 2024"

export const formatDateTime = (iso: string): string =>
  new Intl.DateTimeFormat('id-ID', {
    day: 'numeric', month: 'short', year: 'numeric',
    hour: '2-digit', minute: '2-digit',
  }).format(new Date(iso))
// "15 Jun 2024, 10.30"
```
