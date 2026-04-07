package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DBPath          string
	JWTSecret       string
	JWTExpiryHours  int
}

func Load() Config {
	expiryHours := 168
	if v := os.Getenv("JWT_EXPIRY_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			expiryHours = n
		}
	}

	// SERVER_PORT takes priority; fall back to PORT (Render injects this)
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./termchat.db"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}

	return Config{
		Port:           port,
		DBPath:         dbPath,
		JWTSecret:      jwtSecret,
		JWTExpiryHours: expiryHours,
	}
}
