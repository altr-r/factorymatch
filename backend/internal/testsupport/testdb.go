// Package testsupport contains shared helpers for database-backed tests.
package testsupport

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"factorymatch/internal/db"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DatabaseName extracts the database name from a PostgreSQL URL or
// keyword/value DSN.
func DatabaseName(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	if parsed, err := url.Parse(dsn); err == nil && parsed.Scheme != "" {
		return strings.TrimPrefix(parsed.Path, "/")
	}
	for _, field := range strings.Fields(dsn) {
		if value, ok := strings.CutPrefix(field, "dbname="); ok {
			return strings.Trim(value, `'"`)
		}
	}
	return ""
}

// ValidateTestDSN refuses databases whose names do not clearly indicate a
// disposable test database.
func ValidateTestDSN(dsn string) error {
	name := DatabaseName(dsn)
	if name == "" {
		return errors.New("TEST_DATABASE_URL must name a database")
	}
	if !strings.Contains(strings.ToLower(name), "test") {
		return fmt.Errorf("refusing to run integration tests against non-test database %q", name)
	}
	return nil
}

// Open validates, connects to, and migrates a disposable test database.
func Open(dsn string) (*gorm.DB, error) {
	if err := ValidateTestDSN(dsn); err != nil {
		return nil, err
	}
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(database); err != nil {
		return nil, err
	}
	return database, nil
}
