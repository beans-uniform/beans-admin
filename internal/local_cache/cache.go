package local_cache

// Cache interface defines the common operations for a cache
type Cache interface {
	// Get retrieves a value from the cache by key
	Get(key interface{}) (interface{}, bool)

	// Put adds or updates a key-value pair in the cache
	Put(key, value interface{})

	// Delete removes a key from the cache
	Delete(key interface{}) bool

	// Size returns the current size of the cache
	Size() int

	// Clear removes all items from the cache
	Clear()

	// Contains checks if a key exists in the cache
	Contains(key interface{}) bool
}

// CacheStats provides statistics about cache usage
type CacheStats struct {
	Capacity int     `json:"capacity"`
	Size     int     `json:"size"`
	HitRate  float64 `json:"hit_rate,omitempty"`
}

// NewCache creates a new LRU cache with the specified capacity
func NewCache(capacity int) Cache {
	return NewLRUCache(capacity)
}

// GetStats returns basic statistics about the cache
func GetStats(cache Cache) CacheStats {
	size := cache.Size()

	// Try to get capacity from LRU cache
	capacity := 0
	if lruCache, ok := cache.(*LRUCache); ok {
		capacity = lruCache.Capacity()
	}

	return CacheStats{
		Capacity: capacity,
		Size:     size,
	}
}
