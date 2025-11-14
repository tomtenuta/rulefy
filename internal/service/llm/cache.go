package llm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
)

// CacheEntry represents a cached prompt response with expiration.
type CacheEntry struct {
	Response  *MessageResponse
	ExpiresAt time.Time
}

// IsExpired checks if the cache entry has expired.
func (e *CacheEntry) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

// PromptCache defines the interface for caching prompt responses.
type PromptCache interface {
	// Get retrieves a cached response by key.
	// Returns the response, a boolean indicating if found, and any error.
	Get(ctx context.Context, key string) (*MessageResponse, bool, error)

	// Set stores a response in the cache with the given TTL.
	Set(ctx context.Context, key string, response *MessageResponse, ttl time.Duration) error

	// Delete removes an entry from the cache.
	Delete(ctx context.Context, key string) error

	// Clear removes all entries from the cache.
	Clear(ctx context.Context) error

	// GetStats returns cache statistics.
	GetStats() CacheStats
}

// CacheStats holds cache performance statistics.
type CacheStats struct {
	Hits          int64
	Misses        int64
	Evictions     int64
	Size          int
	HitRate       float64
	TotalRequests int64
}

// lruCache implements PromptCache using an LRU cache with TTL support.
type lruCache struct {
	mu sync.RWMutex

	cache *lru.Cache[string, *CacheEntry]

	// Statistics
	hits      int64
	misses    int64
	evictions int64

	// Cleanup
	cleanupInterval time.Duration
	stopCleanup     chan struct{}
	wg              sync.WaitGroup
}

// LRUCacheConfig defines configuration for the LRU cache.
type LRUCacheConfig struct {
	MaxSize         int           // Maximum number of entries
	CleanupInterval time.Duration // How often to run cleanup (0 = no cleanup)
}

// DefaultLRUCacheConfig returns a sensible default configuration.
func DefaultLRUCacheConfig() LRUCacheConfig {
	return LRUCacheConfig{
		MaxSize:         100,
		CleanupInterval: 5 * time.Minute,
	}
}

// NewLRUCache creates a new LRU cache with the given configuration.
func NewLRUCache(config LRUCacheConfig) (PromptCache, error) {
	if config.MaxSize <= 0 {
		return nil, fmt.Errorf("max size must be positive, got %d", config.MaxSize)
	}

	// Create LRU cache with eviction callback
	cache, err := lru.NewWithEvict(config.MaxSize, func(key string, value *CacheEntry) {
		// This callback is invoked on eviction
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create LRU cache: %w", err)
	}

	lc := &lruCache{
		cache:           cache,
		cleanupInterval: config.CleanupInterval,
		stopCleanup:     make(chan struct{}),
	}

	// Start cleanup goroutine if interval is set
	if config.CleanupInterval > 0 {
		lc.wg.Add(1)
		go lc.runCleanup()
	}

	return lc, nil
}

// Get retrieves a cached response by key.
func (c *lruCache) Get(ctx context.Context, key string) (*MessageResponse, bool, error) {
	// Check context
	if err := ctx.Err(); err != nil {
		return nil, false, fmt.Errorf("context cancelled: %w", err)
	}

	c.mu.RLock()
	entry, found := c.cache.Get(key)
	c.mu.RUnlock()

	if !found {
		c.mu.Lock()
		c.misses++
		c.mu.Unlock()
		return nil, false, nil
	}

	// Check expiration
	if entry.IsExpired() {
		// Remove expired entry
		c.mu.Lock()
		c.cache.Remove(key)
		c.misses++
		c.mu.Unlock()
		return nil, false, nil
	}

	c.mu.Lock()
	c.hits++
	c.mu.Unlock()

	return entry.Response, true, nil
}

// Set stores a response in the cache with the given TTL.
func (c *lruCache) Set(ctx context.Context, key string, response *MessageResponse, ttl time.Duration) error {
	// Check context
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled: %w", err)
	}

	if response == nil {
		return fmt.Errorf("response cannot be nil")
	}

	entry := &CacheEntry{
		Response:  response,
		ExpiresAt: time.Now().Add(ttl),
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache.Add(key, entry)
	return nil
}

// Delete removes an entry from the cache.
func (c *lruCache) Delete(ctx context.Context, key string) error {
	// Check context
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache.Remove(key)
	return nil
}

// Clear removes all entries from the cache.
func (c *lruCache) Clear(ctx context.Context) error {
	// Check context
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache.Purge()
	return nil
}

// GetStats returns cache statistics.
func (c *lruCache) GetStats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	totalRequests := c.hits + c.misses
	hitRate := 0.0
	if totalRequests > 0 {
		hitRate = float64(c.hits) / float64(totalRequests)
	}

	return CacheStats{
		Hits:          c.hits,
		Misses:        c.misses,
		Evictions:     c.evictions,
		Size:          c.cache.Len(),
		HitRate:       hitRate,
		TotalRequests: totalRequests,
	}
}

// runCleanup periodically removes expired entries.
func (c *lruCache) runCleanup() {
	defer c.wg.Done()

	ticker := time.NewTicker(c.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanup()
		case <-c.stopCleanup:
			return
		}
	}
}

// cleanup removes expired entries from the cache.
func (c *lruCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Get all keys
	keys := c.cache.Keys()

	// Check each entry for expiration
	for _, key := range keys {
		if entry, found := c.cache.Peek(key); found {
			if entry.IsExpired() {
				c.cache.Remove(key)
			}
		}
	}
}

// Stop stops the cleanup goroutine and releases resources.
func (c *lruCache) Stop() {
	close(c.stopCleanup)
	c.wg.Wait()
}

// GenerateCacheKey generates a cache key from a message request.
// The key is a SHA256 hash of the request parameters.
func GenerateCacheKey(req MessageRequest) string {
	// Create a canonical representation of the request
	keyData := struct {
		Model       string
		MaxTokens   int
		Temperature float64
		System      string
		Messages    []Message
	}{
		Model:       req.Model,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		System:      req.System,
		Messages:    req.Messages,
	}

	// Marshal to JSON for consistent hashing
	data, err := json.Marshal(keyData)
	if err != nil {
		// Fallback to simple string concatenation
		return fmt.Sprintf("%s:%d:%.2f", req.Model, req.MaxTokens, req.Temperature)
	}

	// Generate SHA256 hash
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// CachingClient wraps an AnthropicClient with caching.
type CachingClient struct {
	client AnthropicClient
	cache  PromptCache
	ttl    time.Duration
}

// NewCachingClient creates a new caching client wrapper.
func NewCachingClient(client AnthropicClient, cache PromptCache, ttl time.Duration) *CachingClient {
	return &CachingClient{
		client: client,
		cache:  cache,
		ttl:    ttl,
	}
}

// CreateMessage implements AnthropicClient with caching.
func (c *CachingClient) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	// Generate cache key
	cacheKey := GenerateCacheKey(req)

	// Try to get from cache
	if cached, found, err := c.cache.Get(ctx, cacheKey); err == nil && found {
		return cached, nil
	}

	// Cache miss, call the underlying client
	resp, err := c.client.CreateMessage(ctx, req)
	if err != nil {
		return nil, err
	}

	// Store in cache (ignore cache errors, don't fail the request)
	_ = c.cache.Set(ctx, cacheKey, resp, c.ttl)

	return resp, nil
}

// StreamMessage implements AnthropicClient.
// Streaming is not cached as it's a long-lived connection.
func (c *CachingClient) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	return c.client.StreamMessage(ctx, req)
}
