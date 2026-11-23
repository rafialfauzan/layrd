package user

import (
	"strings"
	"sync"
	"testing"

	"github.com/rafialfauzan/layrd/pkg/config"
	"gorm.io/gorm/schema"
)

func TestUserSchemaConstraintsAndIndexes(t *testing.T) {
	parsed, err := schema.Parse(&User{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("schema.Parse(&User{}) error = %v", err)
	}

	if parsed.Table != "users" {
		t.Fatalf("table = %q, want %q", parsed.Table, "users")
	}

	for _, col := range []string{"username", "email", "password", "role", "avatar", "is_active", "created_at", "updated_at"} {
		field, ok := parsed.FieldsByDBName[col]
		if !ok {
			t.Fatalf("missing column %q in users schema", col)
		}
		if !field.NotNull {
			t.Errorf("column %q NotNull = false, want true", col)
		}
	}

	checks := parsed.ParseCheckConstraints()
	for _, name := range []string{
		"chk_users_username_length",
		"chk_users_email_not_empty",
		"chk_users_password_not_empty",
		"chk_users_role_not_empty",
	} {
		if _, ok := checks[name]; !ok {
			t.Errorf("missing check constraint %q", name)
		}
	}

	indexes := parsed.ParseIndexes()
	for _, want := range []struct {
		name  string
		class string
	}{
		{name: "idx_users_username", class: "UNIQUE"},
		{name: "idx_users_email", class: "UNIQUE"},
		{name: "idx_users_role", class: ""},
		{name: "idx_users_deleted_at", class: ""},
	} {
		idx, ok := indexes[want.name]
		if !ok {
			t.Errorf("missing index %q", want.name)
			continue
		}
		if idx.Class != want.class {
			t.Errorf("index %q class = %q, want %q", want.name, idx.Class, want.class)
		}
	}
}

func TestResolveSeedAdmin(t *testing.T) {
	t.Run("development defaults", func(t *testing.T) {
		username, email, password, err := resolveSeedAdmin(&config.Config{AppEnv: "development"})
		if err != nil {
			t.Fatalf("resolveSeedAdmin() error = %v", err)
		}
		if username != defaultSeedAdminUsername || email != defaultSeedAdminEmail || password != defaultSeedAdminPassword {
			t.Fatalf("got (%q, %q, %q), want defaults", username, email, password)
		}
	})

	t.Run("production requires explicit non-default password", func(t *testing.T) {
		for _, pw := range []string{"", defaultSeedAdminPassword} {
			_, _, _, err := resolveSeedAdmin(&config.Config{
				AppEnv: "production",
				Seed: config.SeedConfig{
					AdminUsername: "admin",
					AdminEmail:    "admin@example.com",
					AdminPassword: pw,
				},
			})
			if err == nil {
				t.Fatalf("resolveSeedAdmin() with production password %q error = nil, want error", pw)
			}
		}

		username, email, password, err := resolveSeedAdmin(&config.Config{
			AppEnv: "production",
			Seed: config.SeedConfig{
				AdminUsername: "owner",
				AdminEmail:    "owner@example.com",
				AdminPassword: "very-strong-password-123",
			},
		})
		if err != nil {
			t.Fatalf("resolveSeedAdmin() with explicit production password error = %v", err)
		}
		if username != "owner" || email != "owner@example.com" || password != "very-strong-password-123" {
			t.Fatalf("unexpected resolved credentials: (%q, %q, %q)", username, email, password)
		}
	})

	t.Run("validates username email and password bounds", func(t *testing.T) {
		cases := []config.SeedConfig{
			{AdminUsername: "ab", AdminEmail: "ok@example.com", AdminPassword: "valid-password"},
			{AdminUsername: "admin", AdminEmail: "invalid-email", AdminPassword: "valid-password"},
			{AdminUsername: "admin", AdminEmail: "ok@example.com", AdminPassword: "short"},
			{AdminUsername: "admin", AdminEmail: "ok@example.com", AdminPassword: strings.Repeat("a", 73)},
		}
		for _, tc := range cases {
			if _, _, _, err := resolveSeedAdmin(&config.Config{AppEnv: "development", Seed: tc}); err == nil {
				t.Errorf("resolveSeedAdmin(%#v) error = nil, want validation error", tc)
			}
		}
	})
}
