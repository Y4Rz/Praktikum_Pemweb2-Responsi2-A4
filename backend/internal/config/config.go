package config

import (
	"os"
	"strconv"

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

func Load() *Config {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "3000"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "ganti-secret-acak-panjang-di-production"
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

	return &Config{
		Port:          port,
		JWTSecret:     secret,
		JWTExpiredHrs: expHrs,
		DBDriver:      driver,
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		MySQLDSN:      os.Getenv("MYSQL_DSN"),
		FrontendURL:   os.Getenv("FRONTEND_URL"),
	}
}
