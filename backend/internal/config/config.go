package config

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	JWTSecret     string
	JWTExpiredHrs int
	DBDriver      string
	DatabaseURL   string
	MySQLDSN      string
	FrontendURL   string
}

var contohSecrets = map[string]bool{
	"ganti-secret-acak-panjang-di-production":                  true,
	"ganti-dengan-string-acak-minimal-32-karakter-abcdef123456": true,
	"ganti_dengan_secret_acak_minimal_32_karakter":               true,
	"secret":        true,
	"changeme":      true,
	"your-secret":   true,
	"your-jwt-key":  true,
	"jwt-secret":    true,
	"rahasia":       true,
}

// ValidateJWTSecret memastikan JWT_SECRET diisi, tidak memakai nilai contoh, dan minimal 32 karakter.
func ValidateJWTSecret(secret string) error {
	s := strings.TrimSpace(secret)
	if s == "" {
		return errors.New("JWT_SECRET wajib diisi dan tidak boleh kosong")
	}
	lower := strings.ToLower(s)
	if contohSecrets[lower] || strings.HasPrefix(lower, "ganti-") || strings.HasPrefix(lower, "ganti_") || strings.Contains(lower, "placeholder") {
		return errors.New("JWT_SECRET tidak boleh menggunakan nilai contoh/placeholder")
	}
	if len(s) < 32 {
		return errors.New("JWT_SECRET minimal harus 32 karakter")
	}
	return nil
}

func Load() *Config {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

	// Baca PORT terlebih dahulu (standar Render/Railway), lalu fallback ke APP_PORT.
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("APP_PORT"))
	}
	if port == "" {
		port = "3000"
	}

	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if err := ValidateJWTSecret(secret); err != nil {
		log.Fatal("Konfigurasi tidak valid: ", err)
	}

	expHrs := 24
	if v := os.Getenv("JWT_EXPIRED_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			expHrs = n
		}
	}

	driver := os.Getenv("DB_DRIVER")
	if driver == "" {
		if os.Getenv("DATABASE_URL") != "" {
			driver = "postgres"
		} else if os.Getenv("MYSQL_DSN") != "" {
			driver = "mysql"
		} else {
			driver = "sqlite"
		}
	}

	frontendURL := strings.TrimSpace(os.Getenv("FRONTEND_URL"))
	if frontendURL == "" || frontendURL == "*" {
		log.Println("PERINGATAN: FRONTEND_URL bernilai '*' atau kosong. Di produksi, set ke URL frontend HTTPS.")
	}

	return &Config{
		Port:          port,
		JWTSecret:     secret,
		JWTExpiredHrs: expHrs,
		DBDriver:      driver,
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		MySQLDSN:      os.Getenv("MYSQL_DSN"),
		FrontendURL:   frontendURL,
	}
}
