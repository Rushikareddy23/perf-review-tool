package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/api"
	"github.com/Rushikareddy23/perf-review-tool/backend/internal/db"
	"github.com/Rushikareddy23/perf-review-tool/backend/internal/notifier"
	"github.com/Rushikareddy23/perf-review-tool/backend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/perf_review?sslmode=disable"
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-only-perf-review-secret-change-me"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	repo := db.New(pool)
	bus := notifier.NewBus()
	bus.Subscribe(notifier.ReviewSubmitted, notifier.LogObserver)
	bus.Subscribe(notifier.ReviewSubmitted, notifier.SendGridObserver)
	bus.Subscribe(notifier.GoalCompleted, notifier.LogObserver)
	bus.Subscribe(notifier.GoalAtRisk, notifier.LogObserver)

	srv := &api.Server{
		Repo:            repo,
		TemplateFactory: services.TemplateFactory{},
		GoalFactory:     services.GoalFactory{},
		Bus:             bus,
		JWTSecret:       []byte(jwtSecret),
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5176"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))
	srv.Routes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}
	log.Printf("perf-review listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("run: %v", err)
	}
}
