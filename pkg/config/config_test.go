package config

import "testing"

func TestLoadConfigDatabaseDrivers(t *testing.T) {
	for key, value := range map[string]string{
		"DB_DRIVER":        "  MySQL ",
		"DB_HOST":          "",
		"DB_PORT":          "",
		"DB_USER":          "",
		"DB_PASSWORD":      "",
		"DB_USER_NAME":     "secondary",
		"DB_USER_DRIVER":   "postgres",
		"DB_USER_HOST":     "",
		"DB_USER_PORT":     "",
		"DB_USER_USER":     "",
		"DB_USER_PASSWORD": "",
		"DB_USER_SSLMODE":  "",
	} {
		t.Setenv(key, value)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	primary := cfg.Databases["default"]
	if primary.Driver != "mysql" || primary.Port != "3306" || primary.User != "root" {
		t.Errorf("unexpected MySQL defaults: driver=%q port=%q user=%q", primary.Driver, primary.Port, primary.User)
	}

	secondary := cfg.Databases["user"]
	if secondary.Driver != "postgres" || secondary.Port != "5432" || secondary.User != "postgres" {
		t.Errorf("unexpected PostgreSQL defaults: driver=%q port=%q user=%q", secondary.Driver, secondary.Port, secondary.User)
	}
}

func TestLoadConfigRequiresStrongJWTSecretInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "short-secret")

	if _, err := LoadConfig(); err == nil {
		t.Fatal("LoadConfig() error = nil, want production JWT secret validation error")
	}

	t.Setenv("JWT_SECRET", "production-secret-with-at-least-32-characters")
	if _, err := LoadConfig(); err != nil {
		t.Fatalf("LoadConfig() with strong secret error = %v", err)
	}
}

func TestLoadConfigSecondaryDatabaseIgnoredWhenBlankOrQuoted(t *testing.T) {
	testCases := []string{"", "   ", `""`, `''`}
	for _, tc := range testCases {
		t.Run("val="+tc, func(t *testing.T) {
			t.Setenv("DB_USER_NAME", tc)
			cfg, err := LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig() error = %v", err)
			}
			if _, exists := cfg.Databases["user"]; exists {
				t.Errorf("expected secondary database 'user' to be omitted when DB_USER_NAME=%q", tc)
			}
		})
	}
}

func TestLoadConfigSeedDefaultsAndOverrides(t *testing.T) {
	t.Setenv("SEED_ADMIN_USERNAME", "")
	t.Setenv("SEED_ADMIN_EMAIL", "")
	t.Setenv("SEED_ADMIN_PASSWORD", "")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.Seed.AdminUsername != "admin" || cfg.Seed.AdminEmail != "admin@layrd.local" || cfg.Seed.AdminPassword != "" {
		t.Fatalf("unexpected default seed config: %#v", cfg.Seed)
	}

	t.Setenv("SEED_ADMIN_USERNAME", "  superadmin  ")
	t.Setenv("SEED_ADMIN_EMAIL", "  owner@example.com  ")
	t.Setenv("SEED_ADMIN_PASSWORD", "strong-secret-pass")

	cfg, err = LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() with seed overrides error = %v", err)
	}
	if cfg.Seed.AdminUsername != "superadmin" || cfg.Seed.AdminEmail != "owner@example.com" || cfg.Seed.AdminPassword != "strong-secret-pass" {
		t.Fatalf("unexpected overridden seed config: %#v", cfg.Seed)
	}
}

func TestLoadConfigErrorLogDefaultsAndOverrides(t *testing.T) {
	t.Setenv("ERROR_LOG_PATH", "")
	t.Setenv("ERROR_LOG_MAX_SIZE_MB", "")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.ErrorLogPath != "./storage/logs/error.log" || cfg.ErrorLogMaxSizeMB != 5 {
		t.Fatalf("unexpected default error log config: path=%q maxSizeMB=%d", cfg.ErrorLogPath, cfg.ErrorLogMaxSizeMB)
	}

	t.Setenv("ERROR_LOG_PATH", "./custom/error.log")
	t.Setenv("ERROR_LOG_MAX_SIZE_MB", "10")

	cfg, err = LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() override error = %v", err)
	}
	if cfg.ErrorLogPath != "./custom/error.log" || cfg.ErrorLogMaxSizeMB != 10 {
		t.Fatalf("unexpected overridden error log config: path=%q maxSizeMB=%d", cfg.ErrorLogPath, cfg.ErrorLogMaxSizeMB)
	}
}
