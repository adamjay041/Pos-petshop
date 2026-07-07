package http

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/internal/domain"
)

type Handlers struct {
	Auth        *AuthHandler
	Customer    *CustomerHandler
	Service     *ServiceHandler
	Inventory   *InventoryHandler
	Promo       *PromoHandler
	Membership  *MembershipHandler
	Appointment *AppointmentHandler
	Settings    *SettingsHandler
	Sale        *SaleHandler
}

func NewRouter(h Handlers, tokenSvc domain.TokenService, corsOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	v1 := r.Group("/api/v1")

	// Public
	v1.POST("/auth/login", h.Auth.Login)
	v1.POST("/auth/refresh", h.Auth.Refresh)

	// Authenticated
	auth := v1.Group("", AuthMiddleware(tokenSvc))
	{
		auth.POST("/auth/logout", h.Auth.Logout)
		auth.GET("/auth/me", h.Auth.Me)
		auth.GET("/groomers", h.Auth.ListGroomers)

		// Manajemen karyawan — RBAC: hanya owner
		auth.GET("/users", RequireRole("owner"), h.Auth.ListUsers)
		auth.POST("/users", RequireRole("owner"), h.Auth.CreateUser)
		auth.PUT("/users/:id", RequireRole("owner"), h.Auth.UpdateUser)
		auth.PATCH("/users/:id/password", RequireRole("owner"), h.Auth.ResetPassword)

		// Customers & pets (biodata)
		auth.GET("/customers", h.Customer.List)
		auth.POST("/customers", h.Customer.Create)
		auth.GET("/customers/:id", h.Customer.Get)
		auth.PUT("/customers/:id", h.Customer.Update)
		auth.DELETE("/customers/:id", h.Customer.Delete)
		auth.GET("/customers/:id/pets", h.Customer.ListPets)
		auth.POST("/customers/:id/pets", h.Customer.CreatePet)
		auth.PUT("/pets/:id", h.Customer.UpdatePet)
		auth.DELETE("/pets/:id", h.Customer.DeletePet)

		// Kartu member: scan barcode → pet + owner
		auth.GET("/members/:code", h.Customer.ScanMember)

		// Sales / POS (kasir)
		auth.POST("/sales", h.Sale.Checkout)
		auth.GET("/sales", h.Sale.List)
		auth.GET("/sales/:id", h.Sale.Get)

		// Punch card 10x grooming
		auth.GET("/customers/:id/grooming-reward", h.Appointment.RewardStatus)

		// Memberships
		auth.GET("/customers/:id/memberships", h.Membership.ListByCustomer)
		auth.POST("/customers/:id/memberships", h.Membership.Sell)
		auth.GET("/memberships", h.Membership.List)
		auth.GET("/membership-types", h.Membership.ListTypes)
		auth.POST("/membership-types", RequireRole("owner"), h.Membership.CreateType)
		auth.PUT("/membership-types/:id", RequireRole("owner"), h.Membership.UpdateType)
		auth.DELETE("/membership-types/:id", RequireRole("owner"), h.Membership.DeleteType)

		// Services (katalog grooming)
		auth.GET("/services", h.Service.List)
		auth.POST("/services", RequireRole("owner"), h.Service.Create)
		auth.PUT("/services/:id", RequireRole("owner"), h.Service.Update)
		auth.DELETE("/services/:id", RequireRole("owner"), h.Service.Delete)

		// Inventory (input/output stok)
		auth.GET("/products", h.Inventory.ListProducts)
		auth.POST("/products", h.Inventory.CreateProduct)
		auth.GET("/products/:id", h.Inventory.GetProduct)
		auth.PUT("/products/:id", h.Inventory.UpdateProduct)
		auth.DELETE("/products/:id", RequireRole("owner"), h.Inventory.DeleteProduct)
		auth.POST("/products/:id/stock", h.Inventory.RecordMovement)
		auth.GET("/stock-movements", h.Inventory.ListMovements)

		// Promo & diskon
		auth.GET("/promos", h.Promo.List)
		auth.GET("/promos/applicable", h.Promo.Applicable)
		auth.GET("/promos/:id", h.Promo.Get)
		auth.POST("/promos", RequireRole("owner"), h.Promo.Create)
		auth.PUT("/promos/:id", RequireRole("owner"), h.Promo.Update)
		auth.DELETE("/promos/:id", RequireRole("owner"), h.Promo.Delete)

		// Appointments
		auth.GET("/appointments", h.Appointment.List)
		auth.POST("/appointments", h.Appointment.Create)
		auth.GET("/appointments/:id", h.Appointment.Get)
		auth.PUT("/appointments/:id", h.Appointment.Reschedule)
		auth.PATCH("/appointments/:id/status", h.Appointment.ChangeStatus)
		auth.PATCH("/appointments/:id/contacted", h.Appointment.MarkContacted)

		// Pengingat admin
		auth.GET("/reminders", h.Appointment.ListReminders)

		// Settings
		auth.GET("/settings/grooming-reward", h.Settings.GetGroomingReward)
		auth.PUT("/settings/grooming-reward", RequireRole("owner"), h.Settings.UpdateGroomingReward)
	}

	return r
}
