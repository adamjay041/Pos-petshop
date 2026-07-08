# Architecture Decisions — Petshop POS

Dokumen ini menjelaskan keputusan arsitektur yang sudah dibuat dan TIDAK boleh diubah
tanpa diskusi. Untuk reference Claude Code saat generate atau review kode.

---

## Clean Architecture Layers

```
delivery/http/     ← Gin handlers, middleware, router, DTO
usecase/           ← Business logic ONLY
repository/        ← DB implementations (implements domain interfaces)
domain/            ← Entities + Repository interfaces (zero external deps)
infrastructure/    ← DB conn, notif adapters, config
```

### Dependency Rule
```
delivery → usecase → domain ← repository
                              infrastructure
```

- `domain/` tidak boleh import apapun selain stdlib Go
- `usecase/` tidak boleh import `repository/` secara langsung — hanya lewat interface
- `delivery/` tidak boleh berisi business logic
- Handler hanya: parse request → call usecase → return response

### Contoh Benar

```go
// domain/sale.go — entity + interface
type Sale struct {
  ID       uuid.UUID
  TenantID uuid.UUID
  Total    int64  // BIGINT rupiah
  // ...
}

type SaleRepository interface {
  Create(ctx context.Context, sale *Sale) error
  FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Sale, error)
  List(ctx context.Context, tenantID uuid.UUID, filter SaleFilter) ([]Sale, int64, error)
}

// usecase/sale_usecase.go — business logic
type SaleUsecase struct {
  saleRepo    domain.SaleRepository
  productRepo domain.ProductRepository
  customerRepo domain.CustomerRepository
  notifSvc    domain.NotificationSender
}

// repository/sale_repo.go — DB implementation
type saleRepository struct {
  db *pgxpool.Pool
}
func (r *saleRepository) Create(ctx context.Context, sale *domain.Sale) error {
  tenantID := ctx.Value(domain.TenantIDKey).(uuid.UUID)
  _, err := r.db.Exec(ctx,
    `INSERT INTO sales (id, tenant_id, ...) VALUES ($1, $2, ...)`,
    sale.ID, tenantID, ...)
  return err
}
```

---

## Module Structure

Setiap modul punya folder sendiri di `internal/`:
```
internal/
  auth/
    domain.go        # entity User, TokenPair
    repository.go    # interface UserRepository, TokenRepository
    usecase.go       # AuthUsecase struct + methods
    handler.go       # Gin handler (di dalam delivery/http/)
    repo_impl.go     # pgx implementation
  sale/
    ...
  inventory/
    ...
```

Alternatif: flat structure di `internal/` dengan prefix modul jika lebih nyaman.
Yang penting: satu folder per modul, tidak campur logic antar modul.

---

## Notification Pattern

Interface wajib — tidak boleh call HTTP WhatsApp langsung dari usecase:

```go
// domain/notification.go
type NotificationSender interface {
  Send(ctx context.Context, msg NotificationMessage) error
}

type NotificationMessage struct {
  To       string          // phone number
  Template string          // "appointment_reminder"
  Payload  map[string]any
}
```

Flow:
1. Usecase → insert ke tabel `notification_outbox` (dalam transaksi DB yang sama)
2. Background worker (goroutine + ticker, setiap 30 detik) → poll pending outbox
3. Worker → call `NotificationSender.Send()` → update status
4. Jika gagal: increment `attempts`, retry max 3x, lalu mark `failed`

Provider implementations di `infrastructure/notif/`:
- `fonnte_sender.go` — Fonnte API
- `wablas_sender.go` — Wablas API  
- `meta_sender.go` — Meta Cloud API (BSP)

Pilih provider via env `NOTIF_PROVIDER`. Wire di `main.go`.

---

## Money Handling

```go
// BENAR — simpan dan hitung sebagai int64
total := int64(quantity) * unitPrice  // unitPrice adalah int64 rupiah

// SALAH — jangan pernah ini
total := float64(quantity) * float64(unitPrice)

// Display di frontend (TypeScript)
const formatRupiah = (amount: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 })
    .format(amount)
// 12500 → "Rp 12.500"
```

---

## Error Handling Pattern

```go
// Selalu wrap error dengan konteks
func (u *SaleUsecase) Create(ctx context.Context, cmd CreateSaleCommand) (*domain.Sale, error) {
  product, err := u.productRepo.FindByID(ctx, cmd.TenantID, cmd.Items[0].ProductID)
  if err != nil {
    return nil, fmt.Errorf("SaleUsecase.Create: find product: %w", err)
  }
  // ...
}

// Sentinel errors di domain untuk membedakan jenis error
var (
  ErrNotFound      = errors.New("not found")
  ErrUnauthorized  = errors.New("unauthorized")
  ErrInvalidInput  = errors.New("invalid input")
  ErrStockInsufficient = errors.New("insufficient stock")
)

// Handler: map domain error ke HTTP status
func mapError(err error) (int, string) {
  switch {
  case errors.Is(err, domain.ErrNotFound):
    return http.StatusNotFound, err.Error()
  case errors.Is(err, domain.ErrUnauthorized):
    return http.StatusForbidden, err.Error()
  case errors.Is(err, domain.ErrInvalidInput):
    return http.StatusBadRequest, err.Error()
  default:
    return http.StatusInternalServerError, "Internal server error"
  }
}
```

---

## Database Transaction Pattern

```go
// Usecase yang butuh transaksi DB — inject TxManager interface
type TxManager interface {
  WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Contoh: Create sale (harus atomik: insert sale + sale_items + update stock + insert outbox)
func (u *SaleUsecase) Create(ctx context.Context, cmd CreateSaleCommand) (*domain.Sale, error) {
  var sale *domain.Sale
  err := u.txManager.WithTx(ctx, func(txCtx context.Context) error {
    // semua operasi DB dalam satu transaksi
    var err error
    sale, err = u.saleRepo.Create(txCtx, &newSale)
    if err != nil { return err }
    
    for _, item := range cmd.Items {
      if err = u.saleItemRepo.Create(txCtx, &saleItem); err != nil { return err }
      if err = u.productRepo.DecrementStock(txCtx, item.ProductID, item.Quantity); err != nil { return err }
    }
    
    // insert outbox (dalam transaksi yang sama!)
    return u.outboxRepo.Insert(txCtx, notifMessage)
  })
  return sale, err
}
```

---

## Frontend Patterns (Nuxt 3)

```ts
// stores/sale.ts — cart state
export const useSaleStore = defineStore('sale', () => {
  const cart = ref<CartItem[]>([])
  const customer = ref<Customer | null>(null)

  // Computed
  const subtotal = computed(() =>
    cart.value.reduce((sum, item) => sum + item.unitPrice * item.quantity - item.discount, 0)
  )

  // Actions
  async function checkout(payload: CheckoutPayload) {
    const { data } = await useApi('/sales', { method: 'POST', body: payload })
    cart.value = []  // clear cart setelah berhasil
    return data
  }

  return { cart, customer, subtotal, checkout }
})

// composables/useApi.ts — wrapper $fetch dengan base URL + auth header
export const useApi = <T>(url: string, options?: UseFetchOptions<T>) => {
  const token = useCookie('access_token')
  return useFetch<T>(url, {
    baseURL: '/api/v1',
    headers: { Authorization: `Bearer ${token.value}` },
    ...options,
  })
}
```

---

## Multi-Tenancy Checklist

Setiap kali buat repository method baru, cek:
- [ ] Query punya `WHERE tenant_id = $N`?
- [ ] `tenant_id` diambil dari `ctx` (bukan dari parameter URL atau body)?
- [ ] Insert/update menyertakan `tenant_id`?
- [ ] Response tidak bocorkan data tenant lain?
