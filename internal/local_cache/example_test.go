package local_cache

import (
	"fmt"
	"testing"
)

// ExampleLRUCache_basicUsage demonstrates basic usage of LRU cache
func ExampleLRUCache_basicUsage() {
	// Create a new LRU cache with capacity 3
	cache := NewLRUCache(3)

	// Add some key-value pairs
	cache.Put("user:123", "Alice")
	cache.Put("user:456", "Bob")
	cache.Put("user:789", "Charlie")

	// Get a value
	if value, exists := cache.Get("user:123"); exists {
		fmt.Printf("Found: %s\n", value)
	}

	// Add another item (this will evict the least recently used item)
	cache.Put("user:999", "David")

	// Check if an item was evicted
	if _, exists := cache.Get("user:456"); !exists {
		fmt.Println("user:456 was evicted")
	}

	fmt.Printf("Current cache size: %d\n", cache.Size())
	// Output:
	// Found: Alice
	// user:456 was evicted
	// Current cache size: 3
}

// ExampleLRUCache_interface demonstrates using the Cache interface
func ExampleLRUCache_interface() {
	// Create cache using the interface
	var cache Cache = NewCache(2)

	// Add items
	cache.Put("key1", "value1")
	cache.Put("key2", "value2")

	// Check statistics
	stats := GetStats(cache)
	fmt.Printf("Cache stats - Size: %d, Capacity: %d\n", stats.Size, stats.Capacity)

	// Test contains
	fmt.Printf("Contains key1: %v\n", cache.Contains("key1"))
	fmt.Printf("Contains key3: %v\n", cache.Contains("key3"))

	// Output:
	// Cache stats - Size: 2, Capacity: 2
	// Contains key1: true
	// Contains key3: false
}

func TestExampleUsage(t *testing.T) {
	// Test string keys and values
	cache := NewLRUCache(3)

	cache.Put("name", "John")
	cache.Put("age", 30)
	cache.Put("city", "New York")

	// Test different data types
	cache.Put(123, "numeric key")
	cache.Put(struct{ ID int }{ID: 1}, "struct key")

	if value, exists := cache.Get("name"); exists {
		t.Logf("Name: %v", value)
	}

	if value, exists := cache.Get(123); exists {
		t.Logf("Numeric key value: %v", value)
	}

	// Test cache behavior with different types
	cache.Clear()

	type User struct {
		ID   int
		Name string
	}

	users := []User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
		{ID: 3, Name: "Charlie"},
	}

	for _, user := range users {
		cache.Put(user.ID, user)
	}

	if value, exists := cache.Get(2); exists {
		if user, ok := value.(User); ok {
			t.Logf("User 2: %s", user.Name)
		}
	}
}
