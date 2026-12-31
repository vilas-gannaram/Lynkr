package server

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vilas-gannaram/Lynkr/internal/cache"
	"github.com/vilas-gannaram/Lynkr/internal/database"
)

type Server struct {
	queries *database.Queries
	conn    *pgxpool.Pool
	cache   *cache.Cache
}

func New(pool *pgxpool.Pool, c *cache.Cache) *Server {
    return &Server{queries: database.New(pool), conn: pool, cache: c}
}