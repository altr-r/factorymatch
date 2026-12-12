package config

import (
	"errors"
	"net/mail"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	FrontendOrigin  string
	ResendAPIKey    string
	ResendFromEmail string
	ResendTestTo    string
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() Config {
	return Config{
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       getenv("JWT_SECRET", "dev-secret"),
		FrontendOrigin:  getenv("FRONTEND_ORIGIN", "http://localhost:5173"),
		ResendAPIKey:    strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		ResendFromEmail: strings.TrimSpace(os.Getenv("RESEND_FROM_EMAIL")),
		ResendTestTo:    strings.TrimSpace(os.Getenv("RESEND_TEST_TO")),
	}
}

// ValidateEmail prevents partially configured senders and accidental test-recipient overrides in production.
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
