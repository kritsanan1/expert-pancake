package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/cors"

    "github.com/example/vehiclerbac/internal/config"
    "github.com/example/vehiclerbac/internal/db"
    "github.com/example/vehiclerbac/internal/handlers"
    mw "github.com/example/vehiclerbac/internal/middleware"
)

func main() {
    cfg := config.Load()

    pool, err := db.Open(context.Background(), cfg.DatabaseURL)
    if err != nil {
        log.Fatalf("failed to connect to database: %v", err)
    }
    defer pool.Close()

    router := chi.NewRouter()
    router.Use(cors.Handler(cors.Options{
        AllowedOrigins:   []string{"*"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
        ExposedHeaders:   []string{"Link"},
        AllowCredentials: true,
        MaxAge:           300,
    }))

    api := handlers.NewAPI(cfg, pool)

    router.Get("/healthz", api.Health)

    router.Route("/api", func(r chi.Router) {
        r.Group(func(r chi.Router) {
            r.Post("/auth/register", api.Register)
            r.Post("/auth/login", api.Login)
        })

        r.Group(func(r chi.Router) {
            r.Use(mw.JWTAuth(cfg.JWTSecret))
            r.Get("/me", api.Me)

            r.Route("/vehicles", func(r chi.Router) {
                r.Get("/", api.ListVehicles)
                r.Post("/", api.CreateVehicle)
                r.Get("/{id}", api.GetVehicle)
                r.Put("/{id}", api.UpdateVehicle)
                r.Delete("/{id}", api.DeleteVehicle)
            })
        })
    })

    srv := &http.Server{
        Addr:         ":" + cfg.Port,
        Handler:      router,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 20 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    log.Printf("server listening on :%s", cfg.Port)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Println("server error:", err)
        os.Exit(1)
    }
}

