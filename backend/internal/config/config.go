package config

import (
	"errors"
	"net/mail"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                  string
	ListenHost            string
	DatabaseURL           string
	JWTSecret             string
	FrontendOrigin        string
	CloudinaryCloudName   string
	CloudinaryAPIKey      string
	CloudinaryAPISecret   string
	InitialAdminEmail     string
	ResendAPIKey          string
	ResendFromEmail       string
	ResendTestTo          string
	GeocodingBaseURL      string
	GeocodingUserAgent    string
	GeminiAPIKey          string
	GeminiModel           string
	SteadfastAPIKey       string
	SteadfastSecretKey    string
	SteadfastBaseURL      string
	SteadfastWebhookToken string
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
		Port:                  getenv("PORT", "8080"),
		ListenHost:            os.Getenv("LISTEN_HOST"),
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		JWTSecret:             getenv("JWT_SECRET", "dev-secret"),
		FrontendOrigin:        getenv("FRONTEND_ORIGIN", "http://localhost:5173"),
		CloudinaryCloudName:   strings.TrimSpace(os.Getenv("CLOUDINARY_CLOUD_NAME")),
		CloudinaryAPIKey:      strings.TrimSpace(os.Getenv("CLOUDINARY_API_KEY")),
		CloudinaryAPISecret:   strings.TrimSpace(os.Getenv("CLOUDINARY_API_SECRET")),
		InitialAdminEmail:     strings.ToLower(strings.TrimSpace(os.Getenv("INITIAL_ADMIN_EMAIL"))),
		ResendAPIKey:          strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		ResendFromEmail:       strings.TrimSpace(os.Getenv("RESEND_FROM_EMAIL")),
		ResendTestTo:          strings.TrimSpace(os.Getenv("RESEND_TEST_TO")),
		GeocodingBaseURL:      strings.TrimSpace(os.Getenv("GEOCODING_BASE_URL")),
		GeocodingUserAgent:    strings.TrimSpace(os.Getenv("GEOCODING_USER_AGENT")),
		GeminiAPIKey:          strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		GeminiModel:           getenv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
		SteadfastAPIKey:       strings.TrimSpace(os.Getenv("STEADFAST_API_KEY")),
		SteadfastSecretKey:    strings.TrimSpace(os.Getenv("STEADFAST_SECRET_KEY")),
		SteadfastBaseURL:      strings.TrimSpace(os.Getenv("STEADFAST_BASE_URL")),
		SteadfastWebhookToken: strings.TrimSpace(os.Getenv("STEADFAST_WEBHOOK_TOKEN")),
	}
}

func (c Config) ValidateEmail() error {
	if (c.ResendAPIKey == "") != (c.ResendFromEmail == "") {
		return errors.New("set both RESEND_API_KEY and RESEND_FROM_EMAIL, or neither")
	}
	if c.ResendFromEmail != "" {
		if _, err := mail.ParseAddress(c.ResendFromEmail); err != nil {
			return errors.New("invalid RESEND_FROM_EMAIL")
		}
	}
	if c.ResendTestTo == "" {
		return nil
	}
	if c.ResendAPIKey == "" {
		return errors.New("RESEND_TEST_TO requires a configured sender")
	}
	if a, err := mail.ParseAddress(c.ResendTestTo); err != nil || a.Address != c.ResendTestTo {
		return errors.New("RESEND_TEST_TO must be a plain email address")
	}
	u, err := url.Parse(c.DatabaseURL)
	if err != nil || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") || !strings.HasSuffix(u.Path, "_test") {
		return errors.New("RESEND_TEST_TO is restricted to a local _test database")
	}
	return nil
}
