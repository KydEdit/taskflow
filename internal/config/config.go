package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL            string
	JWTSecret              string
	Port                   string
	AllowedOrigins         string
	StaticDir              string
	AutoMigrate            bool
	BootstrapAdminEmail    string
	BootstrapAdminPassword string
	BootstrapCompanyName   string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	databaseURL, err := getEnv("DATABASE_URL", "", true)
	if err != nil {
		return nil, err
	}

	jwtSecret, err := getEnv("JWT_SECRET", "", true)
	if err != nil {
		return nil, err
	}

	port, _ := getEnv("PORT", "8080", false)
	allowedOrigins, _ := getEnv("ALLOWED_ORIGINS", "http://localhost:5173", false)
	staticDir, _ := getEnv("STATIC_DIR", "", false)
	autoMigrateValue, _ := getEnv("AUTO_MIGRATE", "true", false)
	bootstrapAdminEmail, _ := getEnv("BOOTSTRAP_ADMIN_EMAIL", "", false)
	bootstrapAdminPassword, _ := getEnv("BOOTSTRAP_ADMIN_PASSWORD", "", false)
	bootstrapCompanyName, _ := getEnv("BOOTSTRAP_COMPANY_NAME", "Main Company", false)

	return &Config{
		DatabaseURL:            databaseURL,
		JWTSecret:              jwtSecret,
		Port:                   port,
		AllowedOrigins:         allowedOrigins,
		StaticDir:              staticDir,
		AutoMigrate:            autoMigrateValue != "false",
		BootstrapAdminEmail:    bootstrapAdminEmail,
		BootstrapAdminPassword: bootstrapAdminPassword,
		BootstrapCompanyName:   bootstrapCompanyName,
	}, nil
}

func getEnv(key, defaultValue string, required bool) (string, error) {
	value := os.Getenv(key)
	if value != "" {
		return value, nil
	}

	if required {
		return "", fmt.Errorf("Environment variable %s is required but not set", key)
	}

	return defaultValue, nil
}
