package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vilas-gannaram/Lynkr/internal/cache"
	"github.com/vilas-gannaram/Lynkr/internal/server"
)

func main() {
	env := &Env{}
	env.LoadEnv()

	pool, err := pgxpool.New(context.Background(), env.DatabaseURL)
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()
	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalf("Could not connect to Supabase: %v", err)
	}

	cache := cache.New(env.RedisURL)
	defer cache.Close()

	// server setup
	s := server.New(pool, cache)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", env.Port),
		Handler: s.Routes(),
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Panic(err)
	}
}
