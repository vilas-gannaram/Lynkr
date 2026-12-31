package cache

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache cache-aside layer for shortcode -> URL lookups. A nil rdb means no cache
// is configured (or Redis was unreachable at startup), and every method
// becomes a no-op so the app runs fine without one.
type Cache struct {
	rdb *redis.Client
}

const urlCacheTTL = 24 * time.Hour

// redisCallTimeout bounds each individual Redis call so a degraded/partitioned
// Redis fails fast and falls back to Postgres, instead of blocking on the
// client's much longer default ReadTimeout (3s) / DialTimeout (5s).
const redisCallTimeout = 150 * time.Millisecond

func New(redisURL string) *Cache {
	if redisURL == "" {
		log.Println("REDIS_URL not set, running without a cache layer")
		return &Cache{}
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Printf("Invalid REDIS_URL, running without a cache layer: %v", err)
		return &Cache{}
	}

	rdb := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("Could not connect to Redis, running without a cache layer: %v", err)
		return &Cache{}
	}

	return &Cache{rdb: rdb}
}

func (c *Cache) Close() {
	if c.rdb != nil {
		c.rdb.Close()
	}
}

// GetLink looks up a shortcode. ok is false on a miss or if caching is disabled.
func (c *Cache) GetLink(ctx context.Context, shortCode string) (id int64, originalURL string, ok bool) {
	if c.rdb == nil {
		return 0, "", false
	}

	ctx, cancel := context.WithTimeout(ctx, redisCallTimeout)
	defer cancel()

	val, err := c.rdb.Get(ctx, "url:"+shortCode).Result()
	if err != nil {
		return 0, "", false
	}

	idStr, url, found := strings.Cut(val, "\n")
	id, err = strconv.ParseInt(idStr, 10, 64)
	if !found || err != nil {
		return 0, "", false
	}

	return id, url, true
}

func (c *Cache) SetLink(ctx context.Context, shortCode string, id int64, originalURL string) {
	if c.rdb == nil {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, redisCallTimeout)
	defer cancel()

	val := fmt.Sprintf("%d\n%s", id, originalURL)
	if err := c.rdb.Set(ctx, "url:"+shortCode, val, urlCacheTTL).Err(); err != nil {
		log.Println("Error writing to cache:", err)
	}
}

// DeleteLink evicts a shortcode so a deleted link stops redirecting immediately.
func (c *Cache) DeleteLink(ctx context.Context, shortCode string) {
	if c.rdb == nil {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, redisCallTimeout)
	defer cancel()

	if err := c.rdb.Del(ctx, "url:"+shortCode).Err(); err != nil {
		log.Println("Error deleting from cache:", err)
	}
}
