package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Jeyshen/article-service/internal/handler"
	"github.com/Jeyshen/article-service/internal/repository"
	"github.com/Jeyshen/article-service/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ctx := context.Background()
	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/articles")

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	h := handler.New(service.New(repository.New(pool)))
	srv := &http.Server{
		Addr:              ":" + getenv("PORT", "8080"),
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
