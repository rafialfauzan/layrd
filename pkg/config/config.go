package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type DatabaseConfig struct {
	Name            string
	Driver          string
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int // in minutes
	Optional        bool
}

type SeedConfig struct {
	AdminUsername string
	AdminEmail    string
	AdminPassword string
}

type Config struct {
	AppName            string
	AppEnv             string
	AppPort            string
	GinMode            string
	APIPrefix          string
	JWTSecret          string
	JWTExpirationHours int
	CORSAllowedOrigins []string
	RateLimitRPS       float64
	RateLimitBurst     int
	StoragePath        string
	StorageURL         string
	ErrorLogPath       string
	ErrorLogMaxSizeMB  int
	SPAEnabled         bool
	WSEnabled          bool
	WSPath             string
	Seed               SeedConfig
	Databases          map[string]DatabaseConfig
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("[Config] .env file not found, using environment variables")
	}

	cfg := &Config{
		AppName:            getEnv("APP_NAME", "BarongFramework"),
		AppEnv:             getEnv("APP_ENV", "development"),
		AppPort:            getEnv("APP_PORT", "8080"),
		GinMode:            getEnv("GIN_MODE", "debug"),
		APIPrefix:          getEnv("API_PREFIX", "/api/v1"),
		JWTSecret:          getEnv("JWT_SECRET", "default-insecure-secret-key-32-chars"),
		JWTExpirationHours: getEnvAsInt("JWT_EXPIRATION_HOURS", 24),
		CORSAllowedOrigins: parseCommaSeparated(getEnv("CORS_ALLOWED_ORIGINS", "*")),
		RateLimitRPS:       getEnvAsFloat("RATE_LIMIT_RPS", 20.0),
		RateLimitBurst:     getEnvAsInt("RATE_LIMIT_BURST", 40),
		StoragePath:        getEnv("STORAGE_PATH", "./storage/uploads"),
		StorageURL:         getEnv("STORAGE_URL", "/storage"),
		ErrorLogPath:       getEnv("ERROR_LOG_PATH", "./storage/logs/error.log"),
		ErrorLogMaxSizeMB:  getEnvAsInt("ERROR_LOG_MAX_SIZE_MB", 5),
		SPAEnabled:         getEnvAsBool("SPA_ENABLED", false),
		WSEnabled:          getEnvAsBool("WS_ENABLED", true),
		WSPath:             getEnv("WS_PATH", "/ws"),
		Seed: SeedConfig{
			AdminUsername: strings.TrimSpace(getEnv("SEED_ADMIN_USERNAME", "admin")),
			AdminEmail:    strings.TrimSpace(getEnv("SEED_ADMIN_EMAIL", "admin@layrd.local")),
			AdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
		},
		Databases:          make(map[string]DatabaseConfig),
	}
	if strings.EqualFold(cfg.AppEnv, "production") &&
		(len(cfg.JWTSecret) < 32 || cfg.JWTSecret == "default-insecure-secret-key-32-chars") {
		return nil, fmt.Errorf("JWT_SECRET must be explicitly configured with at least 32 characters in production")
	}

	// 1. Primary/Default Database
	defaultDriver := strings.ToLower(strings.TrimSpace(getEnv("DB_DRIVER", "postgres")))
	cfg.Databases["default"] = DatabaseConfig{
		Name:            "default",
		Driver:          defaultDriver,
		Host:            getEnv("DB_HOST", "127.0.0.1"),
		Port:            getEnv("DB_PORT", defaultDatabasePort(defaultDriver)),
		User:            getEnv("DB_USER", defaultDatabaseUser(defaultDriver)),
		Password:        getEnv("DB_PASSWORD", defaultDatabasePassword(defaultDriver)),
		DBName:          getEnv("DB_NAME", "barong_main"),
		SSLMode:         getEnv("DB_SSLMODE", "disable"),
		MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
		ConnMaxLifetime: getEnvAsInt("DB_CONN_MAX_LIFETIME_MIN", 5),
		Optional:        false,
	}

	// 2. Secondary DB (Optional User DB)
	userDBName := strings.TrimSpace(os.Getenv("DB_USER_NAME"))
	userDBName = strings.Trim(userDBName, `"'`)
	if userDBName != "" {
		userDriver := strings.ToLower(strings.TrimSpace(getEnv("DB_USER_DRIVER", defaultDriver)))
		userDefaultPort := defaultDatabasePort(userDriver)
		userDefaultName := defaultDatabaseUser(userDriver)
		userDefaultPassword := defaultDatabasePassword(userDriver)
		if userDriver == defaultDriver {
			userDefaultPort = cfg.Databases["default"].Port
			userDefaultName = cfg.Databases["default"].User
			userDefaultPassword = cfg.Databases["default"].Password
		}
		cfg.Databases["user"] = DatabaseConfig{
			Name:            "user",
			Driver:          userDriver,
			Host:            getEnv("DB_USER_HOST", cfg.Databases["default"].Host),
			Port:            getEnv("DB_USER_PORT", userDefaultPort),
			User:            getEnv("DB_USER_USER", userDefaultName),
			Password:        getEnv("DB_USER_PASSWORD", userDefaultPassword),
			DBName:          userDBName,
			SSLMode:         getEnv("DB_USER_SSLMODE", "disable"),
			MaxOpenConns:    getEnvAsInt("DB_USER_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvAsInt("DB_USER_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvAsInt("DB_USER_CONN_MAX_LIFETIME_MIN", 5),
			Optional:        true,
		}
	}

	return cfg, nil
}

func defaultDatabasePort(driver string) string {
	if driver == "mysql" {
		return "3306"
	}
	return "5432"
}

func defaultDatabaseUser(driver string) string {
	if driver == "mysql" {
		return "root"
	}
	return "postgres"
}

func defaultDatabasePassword(driver string) string {
	if driver == "mysql" {
		return ""
	}
	return "postgres"
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvAsFloat(key string, defaultVal float64) float64 {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valStr := strings.TrimSpace(os.Getenv(key))
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.ParseBool(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func parseCommaSeparated(val string) []string {
	if strings.TrimSpace(val) == "" {
		return []string{}
	}
	parts := strings.Split(val, ",")
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
