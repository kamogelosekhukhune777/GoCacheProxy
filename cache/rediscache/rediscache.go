// Package rediscache provides a Redis-backed caching implementation
// compatible with the proxy.Cache interface.
//
// It supports storing raw bytes, integers, and HTTP headers with automatic
// TTL expiration handled by Redis itself.
//
// Features:
//   - Redis-based cache storage
//   - Automatic TTL expiration per entry
//   - Support for raw bytes ([]byte), integers, and HTTP headers
//   - Drop-in replacement for filecache
package rediscache

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client  *redis.Client
	timeout time.Duration // TTL for cache entries
}

// New creates a new Redis cache with the given connection parameters and TTL.
func New(addr, password string, db int, timeout time.Duration) *Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &Cache{client: rdb, timeout: timeout}
}

// Has checks if a cache entry exists for the given key.
func (c *Cache) Has(key string) bool {
	ctx := context.Background()
	n, err := c.client.Exists(ctx, key).Result()
	return err == nil && n > 0
}

// Get retrieves raw data from the cache for the given key.
func (c *Cache) Get(key string) ([]byte, bool) {
	ctx := context.Background()
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	return data, true
}

// GetInt retrieves an integer value from the cache for the given key.
func (c *Cache) GetInt(key string) (int, bool) {
	data, ok := c.Get(key)
	if !ok {
		return 0, false
	}
	val, err := strconv.Atoi(string(data))
	if err != nil {
		return 0, false
	}
	return val, true
}

// GetHeaders retrieves HTTP headers from the cache for the given key.
func (c *Cache) GetHeaders(key string) (*http.Header, bool) {
	data, ok := c.Get(key)
	if !ok {
		return nil, false
	}

	headers := make(http.Header)
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ": ", 2)
		if len(parts) != 2 {
			return nil, false
		}
		headers.Add(parts[0], parts[1])
	}

	return &headers, true
}

// Set stores raw data in the cache with the given key.
func (c *Cache) Set(key string, value []byte) error {
	ctx := context.Background()
	return c.client.Set(ctx, key, value, c.timeout).Err()
}

// SetInt stores an integer value in the cache with the given key.
func (c *Cache) SetInt(key string, value int) error {
	return c.Set(key, []byte(strconv.Itoa(value)))
}

// SetHeaders stores HTTP headers in the cache with the given key.
func (c *Cache) SetHeaders(key string, headers *http.Header) error {
	var buf bytes.Buffer
	for name, values := range *headers {
		for _, v := range values {
			buf.WriteString(fmt.Sprintf("%s: %s\n", name, v))
		}
	}
	return c.Set(key, buf.Bytes())
}
