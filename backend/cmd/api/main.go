package main

import (
	"context"
	"log"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/config"
	deliveryhttp "github.com/petshot/pos-backend/internal/delivery/http"
	infraauth "github.com/petshot/pos-backend/internal/infrastructure/auth"
	"github.com/petshot/pos-backend/internal/infrastructure/db"
	"github.com/petshot/pos-backend/internal/infrastructure/notif"
	"github.com/petshot/pos-backend/internal/repository"
	"github.com/petshot/pos-backend/internal/usecase"
	"github.com/petshot/pos-backend/internal/worker"
)

func main() {
	cfg := config.Load()
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	// Repositories
	userRepo := repository.NewUserRepo(pool)
	refreshRepo := repository.NewRefreshTokenRepo(pool)
	tenantRepo := repository.NewTenantRepo(pool)
	customerRepo := repository.NewCustomerRepo(pool)
	petRepo := repository.NewPetRepo(pool)
	serviceRepo := repository.NewServiceRepo(pool)
	productRepo := repository.NewProductRepo(pool)
	movementRepo := repository.NewStockMovementRepo(pool)
	promoRepo := repository.NewPromoRepo(pool)
	mtRepo := repository.NewMembershipTypeRepo(pool)
	cmRepo := repository.NewCustomerMembershipRepo(pool)
	apptRepo := repository.NewAppointmentRepo(pool)
	settingsRepo := repository.NewSettingsRepo(pool)
	outboxRepo := repository.NewOutboxRepo(pool)
	saleRepo := repository.NewSaleRepo(pool)
	txManager := repository.NewTxManager(pool)

	// Infrastructure
	tokenSvc := infraauth.NewJWTService(cfg.JWTSecret, cfg.JWTRefreshSecret)
	sender := notif.NewSender(cfg.NotifProvider, cfg.NotifAPIKey)

	// Usecases
	authUC := usecase.NewAuthUsecase(userRepo, refreshRepo, tokenSvc)
	customerUC := usecase.NewCustomerUsecase(customerRepo, petRepo)
	serviceUC := usecase.NewServiceUsecase(serviceRepo)
	inventoryUC := usecase.NewInventoryUsecase(productRepo, movementRepo, txManager)
	promoUC := usecase.NewPromoUsecase(promoRepo, productRepo, txManager)
	membershipUC := usecase.NewMembershipUsecase(mtRepo, cmRepo, serviceRepo, customerRepo)
	settingsUC := usecase.NewSettingsUsecase(settingsRepo)
	apptUC := usecase.NewAppointmentUsecase(apptRepo, customerRepo, petRepo, serviceRepo, cmRepo, userRepo, outboxRepo, settingsUC, txManager)
	saleUC := usecase.NewSaleUsecase(saleRepo, productRepo, serviceRepo, movementRepo, customerRepo, petRepo, cmRepo, txManager)

	// Seed default owner (first run only)
	if tenant, err := tenantRepo.FindBySlug(ctx, cfg.DefaultTenant); err == nil {
		if err := authUC.SeedAdmin(ctx, tenant.ID, cfg.AdminName, cfg.AdminEmail, cfg.AdminPassword); err != nil {
			log.Printf("seed admin: %v", err)
		} else {
			log.Printf("default tenant %q ready (admin: %s)", cfg.DefaultTenant, cfg.AdminEmail)
		}
	} else {
		log.Printf("default tenant %q not found — jalankan migrations dulu", cfg.DefaultTenant)
	}

	// Background workers
	worker.New(outboxRepo, cmRepo, apptUC, sender).Start(ctx)

	// HTTP
	router := deliveryhttp.NewRouter(deliveryhttp.Handlers{
		Auth:        deliveryhttp.NewAuthHandler(authUC),
		Customer:    deliveryhttp.NewCustomerHandler(customerUC, membershipUC),
		Service:     deliveryhttp.NewServiceHandler(serviceUC),
		Inventory:   deliveryhttp.NewInventoryHandler(inventoryUC),
		Promo:       deliveryhttp.NewPromoHandler(promoUC),
		Membership:  deliveryhttp.NewMembershipHandler(membershipUC),
		Appointment: deliveryhttp.NewAppointmentHandler(apptUC),
		Settings:    deliveryhttp.NewSettingsHandler(settingsUC),
		Sale:        deliveryhttp.NewSaleHandler(saleUC),
	}, tokenSvc, parseCORSOrigins(cfg.CORSOrigins))

	log.Printf("Petshop POS API listening on :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("run server: %v", err)
	}
}

// parseCORSOrigins mem-split CORS_ORIGINS berdasar koma dan membuang spasi
// di tiap origin — env var lewat dashboard (Render dkk) gampang kepencet spasi
// setelah koma, dan itu bikin origin tidak pernah match tanpa pesan error jelas.
func parseCORSOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
