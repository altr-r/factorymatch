package testsupport

import "testing"

func TestValidateTestDSN(t *testing.T) {
	valid := []string{
		"postgres://user:pass@localhost:5432/factorymatch_test?sslmode=disable",
		"host=localhost dbname=test_factorymatch user=postgres",
	}
	for _, dsn := range valid {
		if err := ValidateTestDSN(dsn); err != nil {
			t.Errorf("ValidateTestDSN(%q) rejected a test database: %v", dsn, err)
		}
	}

	invalid := []string{
		"postgres://user:pass@localhost:5432/factorymatch?sslmode=disable",
		"host=localhost dbname=production user=postgres",
		"postgres://user:pass@localhost:5432/?sslmode=disable",
	}
	for _, dsn := range invalid {
		if err := ValidateTestDSN(dsn); err == nil {
			t.Errorf("ValidateTestDSN(%q) accepted a non-test database", dsn)
		}
	}
}
