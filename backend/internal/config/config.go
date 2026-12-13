package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	DatabaseURL         string
	JWTSecret           string
	FrontendOrigin      string
	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
	InitialAdminEmail   string
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() Config {
	// Load separately so a missing .env in one location does not prevent
	// godotenv from checking the other. Existing process variables win,
	// followed by .env, then backend/.env.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("backend/.env")

	return Config{
		Port:                getenv("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		JWTSecret:           getenv("JWT_SECRET", "dev-secret"),
		FrontendOrigin:      getenv("FRONTEND_ORIGIN", "http://localhost:5173"),
		CloudinaryCloudName: strings.TrimSpace(os.Getenv("CLOUDINARY_CLOUD_NAME")),
		CloudinaryAPIKey:    strings.TrimSpace(os.Getenv("CLOUDINARY_API_KEY")),
		CloudinaryAPISecret: strings.TrimSpace(os.Getenv("CLOUDINARY_API_SECRET")),
		InitialAdminEmail:   strings.ToLower(strings.TrimSpace(os.Getenv("INITIAL_ADMIN_EMAIL"))),
	}
}
