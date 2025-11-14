package cache

import (
	"container/list"
	"context"
	"sync"
	"time"
)

// Cache defines the interface for a generic cache implementation.
// All cache operations are context-aware to support cancellation and timeouts.
type Cache interface {
	// Get retrieves a value from the cache. Returns the value and true if found, nil and false otherwise.
	Get(ctx context.Context, key string) (interface{}, bool)

	// Set stores a value in the cache with a TTL. A TTL of 0 means no expiration.
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Delete removes a key from the cache.
	Delete(ctx context.Context, key string) error

	// Clear removes all entries from the cache.
	Clear(ctx context.Context) error

	// Stats returns current cache statistics.
	Stats() CacheStats

	// Close stops background cleanup and releases resources.
	Close() error
}

// CacheStats provides metrics about cache performance.
type CacheStats struct {
	Hits      int64 // Number of successful cache hits
	Misses    int64 // Number of cache misses
	Evictions int64 // Number of entries evicted due to size constraints
	Size      int   // Current number of entries in cache
	MaxSize   int   // Maximum capacity of the cache
}

// cacheEntry represents a single entry in the cache.
type cacheEntry struct {
	key       string
	value     interface{}
	expiresAt time.Time
	element   *list.Element // Reference to the element in the LRU list
}

// MemoryCache is a thread-safe in-memory cache with LRU eviction and TTL support.
// It uses a doubly-linked list for LRU tracking and a map for O(1) lookups.
type MemoryCache struct {
	mu         sync.RWMutex
	entries    map[string]*cacheEntry
	lruList    *list.List
	maxSize    int
	hits       int64
	misses     int64
	evictions  int64
	stopCleanup chan struct{}
	cleanupDone chan struct{}
}

// NewMemoryCache creates a new in-memory cache with the specified maximum size.
// The cleanup interval determines how often expired entries are removed (default: 1 minute).
func NewMemoryCache(maxSize int, cleanupInterval time.Duration) *MemoryCache {
	if maxSize <= 0 {
		maxSize = 1000 // Default max size
	}

	if cleanupInterval == 0 {
		cleanupInterval = 1 * time.Minute
	}

	cache := &MemoryCache{
		entries:     make(map[string]*cacheEntry),
		lruList:     list.New(),
		maxSize:     maxSize,
		stopCleanup: make(chan struct{}),
		cleanupDone: make(chan struct{}),
	}

	// Start background cleanup goroutine
	go cache.cleanupExpired(cleanupInterval)

	return cache
}

// Get retrieves a value from the cache.
func (mc *MemoryCache) Get(ctx context.Context, key string) (interface{}, bool) {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, false
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	entry, exists := mc.entries[key]
	if !exists {
		mc.misses++
		return nil, false
	}

	// Check if entry has expired
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		// Entry expired, remove it
		mc.removeEntry(entry)
		mc.misses++
		return nil, false
	}

	// Move to front of LRU list (most recently used)
	mc.lruList.MoveToFront(entry.element)
	mc.hits++

	return entry.value, true
}

// Set stores a value in the cache with a TTL.
func (mc *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Calculate expiration time
	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	// Check if key already exists
	if existingEntry, exists := mc.entries[key]; exists {
		// Update existing entry
		existingEntry.value = value
		existingEntry.expiresAt = expiresAt
		mc.lruList.MoveToFront(existingEntry.element)
		return nil
	}

	// Create new entry
	entry := &cacheEntry{
		key:       key,
		value:     value,
		expiresAt: expiresAt,
	}

	// Add to front of LRU list
	entry.element = mc.lruList.PushFront(entry)
	mc.entries[key] = entry

	// Evict oldest entry if cache is full
	if mc.lruList.Len() > mc.maxSize {
		mc.evictOldest()
	}

	return nil
}

// Delete removes a key from the cache.
func (mc *MemoryCache) Delete(ctx context.Context, key string) error {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	if entry, exists := mc.entries[key]; exists {
		mc.removeEntry(entry)
	}

	return nil
}

// Clear removes all entries from the cache.
func (mc *MemoryCache) Clear(ctx context.Context) error {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.entries = make(map[string]*cacheEntry)
	mc.lruList = list.New()

	return nil
}

// Stats returns current cache statistics.
func (mc *MemoryCache) Stats() CacheStats {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	return CacheStats{
		Hits:      mc.hits,
		Misses:    mc.misses,
		Evictions: mc.evictions,
		Size:      len(mc.entries),
		MaxSize:   mc.maxSize,
	}
}

// Close stops the background cleanup goroutine and releases resources.
func (mc *MemoryCache) Close() error {
	close(mc.stopCleanup)
	<-mc.cleanupDone
	return nil
}

// removeEntry removes an entry from both the map and LRU list.
// Must be called with lock held.
func (mc *MemoryCache) removeEntry(entry *cacheEntry) {
	delete(mc.entries, entry.key)
	mc.lruList.Remove(entry.element)
}

// evictOldest removes the least recently used entry from the cache.
// Must be called with lock held.
func (mc *MemoryCache) evictOldest() {
	oldest := mc.lruList.Back()
	if oldest != nil {
		entry := oldest.Value.(*cacheEntry)
		mc.removeEntry(entry)
		mc.evictions++
	}
}

// cleanupExpired periodically removes expired entries from the cache.
func (mc *MemoryCache) cleanupExpired(interval time.Duration) {
	defer close(mc.cleanupDone)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-mc.stopCleanup:
			return
		case <-ticker.C:
			mc.removeExpiredEntries()
		}
	}
}

// removeExpiredEntries removes all expired entries from the cache.
func (mc *MemoryCache) removeExpiredEntries() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	now := time.Now()
	toRemove := make([]*cacheEntry, 0)

	// Find all expired entries
	for _, entry := range mc.entries {
		if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
			toRemove = append(toRemove, entry)
		}
	}

	// Remove expired entries
	for _, entry := range toRemove {
		mc.removeEntry(entry)
	}
}
