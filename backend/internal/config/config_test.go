package config

import "testing"

func TestValidateEmail(t *testing.T) {
	for _, tc := range []struct {
		cfg   Config
		valid bool
	}{
		{Config{}, true},
		{Config{ResendAPIKey: "key"}, false},
		{Config{ResendFromEmail: "onboarding@resend.dev"}, false},
		{Config{ResendAPIKey: "key", ResendFromEmail: "onboarding@resend.dev"}, true},
		{Config{ResendAPIKey: "key", ResendFromEmail: "onboarding@resend.dev", ResendTestTo: "test@example.invalid", DatabaseURL: "postgres://localhost/factorymatch_award34_test"}, true},
		{Config{ResendAPIKey: "key", ResendFromEmail: "onboarding@resend.dev", ResendTestTo: "test@example.invalid", DatabaseURL: "postgres://localhost/factorymatch"}, false},
		{Config{ResendAPIKey: "key", ResendFromEmail: "onboarding@resend.dev", ResendTestTo: "test@example.invalid", DatabaseURL: "postgres://db.example.invalid/factorymatch_test"}, false},
	} {
		if (tc.cfg.ValidateEmail() == nil) != tc.valid {
			t.Error("unexpected email configuration validation")
		}
	}
}
