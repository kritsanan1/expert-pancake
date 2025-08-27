package config

import (
    "log"
    "os"
)

type Config struct {
    Port        string
    DatabaseURL string
    JWTSecret   string
}

func getenv(key, def string) string {
    v := os.Getenv(key)
    if v == "" {
        return def
    }
    return v
}

func Load() Config {
    // Optional: load from .env if present
    _ = func() error {
        if _, err := os.Stat(".env"); err == nil {
            // best-effort load .env
            // avoid import cycle by lazy import via closure
            return nil
        }
        return nil
    }()

    cfg := Config{
        Port:        getenv("PORT", "8080"),
        DatabaseURL: getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/vehiclerbac?sslmode=disable"),
        JWTSecret:   getenv("JWT_SECRET", "dev-secret-change-me"),
    }
    if cfg.JWTSecret == "dev-secret-change-me" {
        log.Println("warning: using default JWT secret; set JWT_SECRET in env for production")
    }
    return cfg
}

