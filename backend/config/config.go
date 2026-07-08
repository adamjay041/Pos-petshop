package config

import "os"

type Config struct {
	DatabaseURL      string
	JWTSecret        string
	JWTRefreshSecret string
	NotifProvider    string
	NotifAPIKey      string
	AppEnv           string
	Port             string
	CORSOrigins      string
	DefaultTenant    string
	AdminName        string
	AdminEmail       string
	AdminPassword    string
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() Config {
	return Config{
		DatabaseURL:      get("DATABASE_URL", "postgres://petshot:petshot@localhost:5432/petshot?sslmode=disable"),
		JWTSecret:        get("JWT_SECRET", "dev-secret-change-me"),
		JWTRefreshSecret: get("JWT_REFRESH_SECRET", "dev-refresh-secret-change-me"),
		NotifProvider:    get("NOTIF_PROVIDER", "log"),
		NotifAPIKey:      get("NOTIF_API_KEY", ""),
		AppEnv:           get("APP_ENV", "development"),
		Port:             get("PORT", "8080"),
		CORSOrigins:      get("CORS_ORIGINS", "http://localhost:3000"),
		DefaultTenant:    get("DEFAULT_TENANT_SLUG", "petshot"),
		AdminName:        get("DEFAULT_ADMIN_NAME", "Owner Petshop"),
		AdminEmail:       get("DEFAULT_ADMIN_EMAIL", "admin@petshot.local"),
		AdminPassword:    get("DEFAULT_ADMIN_PASSWORD", "password123"),
	}
}
