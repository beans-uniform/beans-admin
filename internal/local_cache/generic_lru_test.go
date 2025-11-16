package local_cache

import (
	"fmt"
	"sync"
	"testing"
)

func TestGenericLRUCache_StringInt(t *testing.T) {
	cache := NewGenericLRUCache[string, int](3)

	// Test Put and Get with string keys and int values
	cache.Put("one", 1)
	cache.Put("two", 2)
	cache.Put("three", 3)

	// Test type-safe operations
	value, exists := cache.Get("one")
	if !exists || value != 1 {
		t.Errorf("Expected 1, got %d", value)
	}

	// Test eviction
	cache.Put("four", 4) // Should evict "two"

	_, exists = cache.Get("two")
	if exists {
		t.Error("Expected 'two' to be evicted")
	}
}

func TestGenericLRUCache_StructTypes(t *testing.T) {
	type User struct {
		ID   int
		Name string
	}

	cache := NewGenericLRUCache[int, User](2)

	user1 := User{ID: 1, Name: "Alice"}
	user2 := User{ID: 2, Name: "Bob"}

	cache.Put(1, user1)
	cache.Put(2, user2)

	retrievedUser, exists := cache.Get(1)
	if !exists || retrievedUser.Name != "Alice" {
		t.Errorf("Expected Alice, got %s", retrievedUser.Name)
	}

	// No type assertion needed!
	fmt.Printf("User: %s, ID: %d\n", retrievedUser.Name, retrievedUser.ID)
}

func TestGenericLRUCache_Interface(t *testing.T) {
	cache := NewGenericLRUCache[string, int](3)

	cache.Put("test", 42)
	value, exists := cache.Get("test")

	if !exists || value != 42 {
		t.Errorf("Expected 42, got %d", value)
	}
}

func TestGenericLRUCache_Keys(t *testing.T) {
	cache := NewGenericLRUCache[string, string](3)

	cache.Put("a", "alpha")
	cache.Put("b", "beta")
	cache.Put("c", "gamma")

	keys := cache.Keys()
	if len(keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(keys))
	}

	// Keys should be type-safe strings
	for _, key := range keys {
		if len(key) == 0 {
			t.Error("Key should not be empty")
		}
	}
}

func TestGenericLRUCache_ThreadSafety(t *testing.T) {
	cache := NewGenericLRUCache[int, string](100)
	var wg sync.WaitGroup
	numGoroutines := 10
	numOperations := 100

	// Test concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := id*1000 + j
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
				key := id*1000 + j%10
				cache.Get(key)
			}
		}(i)
	}

	wg.Wait()

	if cache.Size() > cache.Capacity() {
		t.Errorf("Cache size %d exceeds capacity %d", cache.Size(), cache.Capacity())
	}
}

func BenchmarkGenericLRUCache_Put(b *testing.B) {
	cache := NewGenericLRUCache[int, string](1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Put(i, fmt.Sprintf("value_%d", i))
	}
}

func BenchmarkGenericLRUCache_Get(b *testing.B) {
	cache := NewGenericLRUCache[int, string](1000)
	// Pre-populate cache
	for i := 0; i < 1000; i++ {
		cache.Put(i, fmt.Sprintf("value_%d", i))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(i % 1000)
	}
}
