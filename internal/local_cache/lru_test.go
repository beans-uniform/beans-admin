package local_cache

import (
	"fmt"
	"sync"
	"testing"
)

func TestNewLRUCache(t *testing.T) {
	cache := NewLRUCache(3)
	if cache.Capacity() != 3 {
		t.Errorf("Expected capacity 3, got %d", cache.Capacity())
	}
	if cache.Size() != 0 {
		t.Errorf("Expected size 0, got %d", cache.Size())
	}
}

func TestLRUCache_PutAndGet(t *testing.T) {
	cache := NewLRUCache(2)

	// Test put and get
	cache.Put("key1", "value1")
	cache.Put("key2", "value2")

	value, exists := cache.Get("key1")
	if !exists || value != "value1" {
		t.Errorf("Expected value1, got %v", value)
	}

	value, exists = cache.Get("key2")
	if !exists || value != "value2" {
		t.Errorf("Expected value2, got %v", value)
	}

	// Test non-existent key
	_, exists = cache.Get("key3")
	if exists {
		t.Error("Expected key3 to not exist")
	}
}

func TestLRUCache_Eviction(t *testing.T) {
	cache := NewLRUCache(2)

	cache.Put("key1", "value1")
	cache.Put("key2", "value2")
	cache.Put("key3", "value3") // This should evict key1

	// key1 should be evicted
	_, exists := cache.Get("key1")
	if exists {
		t.Error("Expected key1 to be evicted")
	}

	// key2 and key3 should still exist
	value, exists := cache.Get("key2")
	if !exists || value != "value2" {
		t.Errorf("Expected value2, got %v", value)
	}

	value, exists = cache.Get("key3")
	if !exists || value != "value3" {
		t.Errorf("Expected value3, got %v", value)
	}
}

func TestLRUCache_UpdateExistingKey(t *testing.T) {
	cache := NewLRUCache(2)

	cache.Put("key1", "value1")
	cache.Put("key1", "updated_value1") // Update existing key

	value, exists := cache.Get("key1")
	if !exists || value != "updated_value1" {
		t.Errorf("Expected updated_value1, got %v", value)
	}

	// Size should still be 1
	if cache.Size() != 1 {
		t.Errorf("Expected size 1, got %d", cache.Size())
	}
}

func TestLRUCache_AccessOrder(t *testing.T) {
	cache := NewLRUCache(3)

	cache.Put("key1", "value1")
	cache.Put("key2", "value2")
	cache.Put("key3", "value3")

	// Access key1 to make it most recently used
	cache.Get("key1")

	// Add key4, this should evict key2 (least recently used)
	cache.Put("key4", "value4")

	// key2 should be evicted
	_, exists := cache.Get("key2")
	if exists {
		t.Error("Expected key2 to be evicted")
	}

	// key1, key3, key4 should still exist
	keys := []string{"key1", "key3", "key4"}
	for _, key := range keys {
		_, exists := cache.Get(key)
		if !exists {
			t.Errorf("Expected %s to exist", key)
		}
	}
}

func TestLRUCache_Delete(t *testing.T) {
	cache := NewLRUCache(3)

	cache.Put("key1", "value1")
	cache.Put("key2", "value2")

	// Delete existing key
	deleted := cache.Delete("key1")
	if !deleted {
		t.Error("Expected key1 to be deleted")
	}

	// Verify deletion
	_, exists := cache.Get("key1")
	if exists {
		t.Error("Expected key1 to not exist after deletion")
	}

	// Size should be reduced
	if cache.Size() != 1 {
		t.Errorf("Expected size 1 after deletion, got %d", cache.Size())
	}

	// Delete non-existent key
	deleted = cache.Delete("key3")
	if deleted {
		t.Error("Expected deletion of non-existent key to return false")
	}
}

func TestLRUCache_Clear(t *testing.T) {
	cache := NewLRUCache(3)

	cache.Put("key1", "value1")
	cache.Put("key2", "value2")
	cache.Put("key3", "value3")

	cache.Clear()

	if cache.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", cache.Size())
	}

	_, exists := cache.Get("key1")
	if exists {
		t.Error("Expected cache to be empty after clear")
	}
}

func TestLRUCache_Keys(t *testing.T) {
	cache := NewLRUCache(3)

	cache.Put("key1", "value1")
	cache.Put("key2", "value2")
	cache.Put("key3", "value3")

	// Access key1 to make it most recently used
	cache.Get("key1")

	keys := cache.Keys()
	if len(keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(keys))
	}

	// key1 should be first (most recently used)
	if keys[0] != "key1" {
		t.Errorf("Expected first key to be key1, got %v", keys[0])
	}
}

func TestLRUCache_Contains(t *testing.T) {
	cache := NewLRUCache(2)

	cache.Put("key1", "value1")

	if !cache.Contains("key1") {
		t.Error("Expected key1 to be contained")
	}

	if cache.Contains("key2") {
		t.Error("Expected key2 to not be contained")
	}
}

func TestLRUCache_ThreadSafety(t *testing.T) {
	cache := NewLRUCache(100)
	var wg sync.WaitGroup
	numGoroutines := 10
	numOperations := 100

	// Test concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				value := fmt.Sprintf("value_%d_%d", id, j)
				cache.Put(key, value)
			}
		}(i)
	}

	// Test concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j%10) // Read some keys that might exist
				cache.Get(key)
			}
		}(i)
	}

	wg.Wait()

	// The cache should not exceed its capacity
	if cache.Size() > cache.Capacity() {
		t.Errorf("Cache size %d exceeds capacity %d", cache.Size(), cache.Capacity())
	}
}

func TestLRUCache_PanicOnInvalidCapacity(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for invalid capacity")
		}
	}()
	NewLRUCache(0)
}

func BenchmarkLRUCache_Put(b *testing.B) {
	cache := NewLRUCache(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Put(i, i)
	}
}

func BenchmarkLRUCache_Get(b *testing.B) {
	cache := NewLRUCache(1000)
	// Pre-populate cache
	for i := 0; i < 1000; i++ {
		cache.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(i % 1000)
	}
}

func BenchmarkLRUCache_Mixed(b *testing.B) {
	cache := NewLRUCache(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			cache.Put(i, i)
		} else {
			cache.Get(i / 2)
		}
	}
}
