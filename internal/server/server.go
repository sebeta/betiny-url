package server

import (
	"strings"

	"github.com/go-redis/redis_rate/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Server holds the dependencies shared by the HTTP handlers.
type Server struct {
	pool    *pgxpool.Pool
	cache   *redis.Client
	limiter *redis_rate.Limiter
	baseURL string
}

// New builds a Server with the given database pool, Redis client, and public base URL.
func New(
	pool *pgxpool.Pool,
	redisClient *redis.Client,
	baseURL string,
) *Server {
	return &Server{
		pool:    pool,
		cache:   redisClient,
		limiter: redis_rate.NewLimiter(redisClient),
		baseURL: strings.TrimSuffix(baseURL, "/"),
	}
}
