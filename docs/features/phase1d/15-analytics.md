# Module: Analytics / Reporting (M8)

> **Phase:** 1D — Post-Transaction & Supply  
> **Priority:** #15 (terakhir — query dari semua data yang sudah ada)  
> **Go Package:** `internal/analytics`  
> **Nuxt Pages:** `/dashboard`, `/reports`  
> **Terhubung dengan:** Semua modul (read-only queries)

---

## Tujuan / Kegunaan

Dashboard dan laporan untuk owner:
1. Dashboard: overview bisnis hari ini
2. Sales report: breakdown penjualan per periode
3. Top products
4. Revenue analysis
5. Low-stock & expiring membership alerts

---

## Koneksi ke Modul Lain

| Modul | Data yang di-query |
|-------|-------------------|
| Sales (M2) | Revenue, transaction count, payment method breakdown |
| Inventory (M3) | Low stock alerts, cost analysis |
| Appointment (M6) | Appointments today, service revenue |
| Customer (M4) | Top customers, new customers |
| Loyalty (M7) | Points issued/redeemed |
| Membership (F12) | Expiring memberships |
| Purchase (F15) | Total pengeluaran, profit margin |
| Consignment (F14) | Outstanding amount due |

---

## API Endpoints

```
GET /api/v1/analytics/dashboard              # main dashboard
GET /api/v1/analytics/sales-report           # detailed sales report
GET /api/v1/analytics/top-products           # top selling products
GET /api/v1/analytics/revenue                # revenue over time (chart data)
GET /api/v1/analytics/expenses               # purchase/consignment costs
```

---

## Detail API

### GET /api/v1/analytics/dashboard

**Response (200):**
```json
{
  "data": {
    "revenue": {
      "today": 1250000,
      "this_week": 8500000,
      "this_month": 32000000,
      "vs_last_month_pct": 12.5
    },
    "transactions": {
      "today": 15,
      "this_week": 95,
      "avg_per_day": 13
    },
    "appointments_today": [
      {
        "id": "uuid",
        "time": "09:00",
        "customer_name": "Budi",
        "pet_name": "Max",
        "service_name": "Grooming Lengkap",
        "groomer_name": "Ahmad",
        "status": "pending"
      }
    ],
    "top_products": [
      { "name": "Royal Canin 1kg", "qty_sold": 45, "revenue": 5625000 },
      { "name": "Whiskas Tuna", "qty_sold": 38, "revenue": 1064000 }
    ],
    "low_stock_alerts": [
      { "id": "uuid", "name": "Whiskas Tuna 400g", "stock": 2, "min_stock": 5 }
    ],
    "expiring_memberships": [
      { "customer_name": "Budi", "membership": "10x Grooming", "expires_in_days": 5 }
    ],
    "consignment_due": 570000,
    "unpaid_purchases": 500000
  }
}
```

### GET /api/v1/analytics/sales-report

**Query Params:**
```
?from=2026-06-01&to=2026-06-30
&group_by=day      # 'day' | 'week' | 'month'
```

**Response (200):**
```json
{
  "data": {
    "period": { "from": "2026-06-01", "to": "2026-06-30" },
    "summary": {
      "total_revenue": 32000000,
      "total_transactions": 380,
      "total_items_sold": 1250,
      "total_discount": 2500000,
      "total_cost": 22000000,
      "gross_profit": 10000000,
      "avg_transaction": 84210
    },
    "payment_breakdown": {
      "cash": 18000000,
      "qris": 8000000,
      "transfer": 4000000,
      "card": 2000000
    },
    "daily_breakdown": [
      { "date": "2026-06-01", "revenue": 1250000, "transactions": 15, "profit": 380000 },
      { "date": "2026-06-02", "revenue": 980000, "transactions": 12, "profit": 290000 }
    ]
  }
}
```

### GET /api/v1/analytics/top-products

**Query Params:**
```
?from=2026-06-01&to=2026-06-30
&limit=10
&sort_by=revenue    # 'revenue' | 'quantity'
```

**Response (200):**
```json
{
  "data": [
    {
      "product_id": "uuid",
      "name": "Royal Canin Adult 1kg",
      "category": "Makanan > Anjing > Dry Food",
      "qty_sold": 45,
      "revenue": 5625000,
      "cost": 4275000,
      "profit": 1350000,
      "profit_margin_pct": 24
    }
  ]
}
```

### GET /api/v1/analytics/revenue

**Query Params:**
```
?from=2026-01-01&to=2026-06-30
&group_by=month
```

**Response (for chart):**
```json
{
  "data": {
    "labels": ["Jan", "Feb", "Mar", "Apr", "May", "Jun"],
    "revenue": [28000000, 30000000, 27000000, 32000000, 35000000, 32000000],
    "expenses": [19000000, 20000000, 18000000, 22000000, 24000000, 22000000],
    "profit": [9000000, 10000000, 9000000, 10000000, 11000000, 10000000]
  }
}
```

---

## SQL Queries (Reference)

### Revenue Today
```sql
SELECT COALESCE(SUM(total), 0)
FROM sales
WHERE tenant_id = $1
  AND DATE(created_at AT TIME ZONE 'Asia/Jakarta') = CURRENT_DATE
  AND status = 'completed';
```

### Top Products
```sql
SELECT p.id, p.name, 
  SUM(si.quantity) as qty_sold,
  SUM(si.subtotal) as revenue
FROM sale_items si
JOIN sales s ON si.sale_id = s.id
JOIN products p ON si.product_id = p.id
WHERE s.tenant_id = $1
  AND s.status = 'completed'
  AND s.created_at BETWEEN $2 AND $3
GROUP BY p.id, p.name
ORDER BY revenue DESC
LIMIT $4;
```

### Low Stock
```sql
SELECT id, name, stock, min_stock
FROM products
WHERE tenant_id = $1
  AND stock <= min_stock
  AND deleted_at IS NULL
  AND is_active = true
ORDER BY (min_stock - stock) DESC;
```

### Gross Profit
```sql
SELECT 
  SUM(si.subtotal) as revenue,
  SUM(si.quantity * p.cost_price) as cost,
  SUM(si.subtotal) - SUM(si.quantity * p.cost_price) as profit
FROM sale_items si
JOIN sales s ON si.sale_id = s.id
JOIN products p ON si.product_id = p.id
WHERE s.tenant_id = $1
  AND s.status = 'completed'
  AND s.created_at BETWEEN $2 AND $3;
```

---

## Go File Structure

```
backend/internal/analytics/
├── domain.go          # Response structs: DashboardData, SalesReport, etc.
├── repository.go      # Interface: AnalyticsRepository (read-only queries)
├── usecase.go         # AnalyticsUsecase
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation (complex queries)
```

---

## UI Design

### Dashboard (`/dashboard`) — Owner Only

```
┌────────────────────────────────────────────────────────────────────┐
│ Sidebar │ Dashboard                              8 Juni 2026       │
│         │                                                          │
│         │ ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌──────────┐│
│         │ │ Hari Ini  │ │ Minggu Ini│ │ Bulan Ini │ │ vs Bulan ││
│         │ │Rp 1.250K  │ │Rp 8.500K  │ │Rp 32.0M  │ │ ↑ +12.5% ││
│         │ │ 15 trx    │ │ 95 trx    │ │ 380 trx   │ │          ││
│         │ └───────────┘ └───────────┘ └───────────┘ └──────────┘│
│         │                                                          │
│         │ ┌─── Revenue Chart (30 hari) ──────────────────────────┐│
│         │ │ [line chart: daily revenue]                           ││
│         │ └──────────────────────────────────────────────────────┘│
│         │                                                          │
│         │ ┌─── Alerts ──────┐ ┌─── Top 5 Produk ────────────────┐│
│         │ │ ⚠️ Low Stock (3) │ │ 1. Royal Canin — 45 pcs        ││
│         │ │ • Whiskas (2/5)  │ │ 2. Whiskas — 38 pcs            ││
│         │ │ • Vitamin (1/3)  │ │ 3. Shampoo — 30 pcs            ││
│         │ │ • Kalung (2/3)   │ │ 4. Kalung M — 22 pcs           ││
│         │ │                  │ │ 5. Snack — 18 pcs               ││
│         │ │ 🎫 Expiring (2)  │ └────────────────────────────────┘│
│         │ │ • Budi (5 hari)  │                                    │
│         │ │ • Siti (12 hari) │ ┌─── Appointment Hari Ini ────────┐│
│         │ │                  │ │ 09:00 Max (Budi) — Grooming 🟡  ││
│         │ │ 💰 Unpaid (1)    │ │ 11:00 Luna (Andi) — Mandi 🟢   ││
│         │ │ • PUR-0605 500K  │ │ 14:00 Buddy (Siti) — Trim 🟡   ││
│         │ └─────────────────┘ └──────────────────────────────────┘│
└────────────────────────────────────────────────────────────────────┘
```

### Sales Report (`/reports`)

```
┌──────────────────────────────────────────────────────────────────┐
│ Sidebar │ Laporan Penjualan                                       │
│         │                                                         │
│         │ [📅 01/06 - 30/06] [Group: Harian ▼]  [🖨️ Print]       │
│         │                                                         │
│         │ ┌── Summary ────────────────────────────────────────────┐│
│         │ │ Revenue: Rp 32.0M │ Cost: Rp 22.0M │ Profit: Rp 10M ││
│         │ │ Transactions: 380 │ Avg: Rp 84K    │ Margin: 31%     ││
│         │ └──────────────────────────────────────────────────────┘│
│         │                                                         │
│         │ ┌── Payment Breakdown ──┐ ┌── Daily Table ──────────────┐│
│         │ │ Cash:     Rp 18.0M    │ │ Tanggal │ Revenue │ Trx    ││
│         │ │ QRIS:     Rp  8.0M    │ │ 1 Jun   │ Rp 1.25M│ 15    ││
│         │ │ Transfer: Rp  4.0M    │ │ 2 Jun   │ Rp 980K │ 12    ││
│         │ │ Card:     Rp  2.0M    │ │ ...     │ ...     │ ...   ││
│         │ └───────────────────────┘ └────────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Owner only** — Semua analytics endpoint restricted ke role owner.
2. **Timezone** — Semua perhitungan daily pakai Asia/Jakarta timezone.
3. **Voided sales excluded** — Revenue hanya dari status = 'completed'.
4. **Gross profit** — Revenue - COGS (cost_price × quantity). Bukan net profit (belum kurang opex).
5. **Print-ready** — Report page punya print CSS (hide sidebar, full-width table).
6. **No caching** — Semua query real-time dari DB. Bisa ditambah caching nanti jika slow.

---

## Testing Checklist

- [ ] Dashboard: revenue today/week/month correct
- [ ] Dashboard: top products correct
- [ ] Dashboard: low stock alerts correct
- [ ] Dashboard: appointments today correct
- [ ] Dashboard: expiring memberships correct
- [ ] Sales report: date range filter works
- [ ] Sales report: group by day/week/month correct
- [ ] Sales report: payment breakdown correct
- [ ] Top products: sorted by revenue/quantity
- [ ] Gross profit calculation correct (revenue - cost)
- [ ] Voided sales NOT included in revenue
- [ ] Revenue chart data correct
- [ ] Print button produces clean print layout
