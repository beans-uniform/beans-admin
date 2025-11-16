# Local Cache Package

This package implements a local cache based on the LRU (Least Recently Used) algorithm, providing high-performance in-memory caching functionality.

## Features

- ✅ **LRU Algorithm**: Automatically removes least recently used items
- ✅ **Thread Safe**: Supports concurrent read/write operations
- ✅ **O(1) Complexity**: O(1) time complexity for Get and Put operations
- ✅ **Generic Support**: Supports any type of keys and values
- ✅ **Rich API**: Provides complete cache operation interfaces

## Basic Usage

### Creating a Cache

```go
import "your-module/pkg/local_cache"

// Create an LRU cache with capacity 100
cache := local_cache.NewLRUCache(100)

// Or create using interface
var cache local_cache.Cache = local_cache.NewCache(100)
```

### Basic Operations

```go
// Store key-value pairs
cache.Put("user:123", "Alice")
cache.Put("user:456", "Bob")

// Get value
if value, exists := cache.Get("user:123"); exists {
    fmt.Printf("User: %s\n", value)
}

// Delete key
deleted := cache.Delete("user:123")

// Check if key exists
exists := cache.Contains("user:456")

// Get cache size
size := cache.Size()

// Clear cache
cache.Clear()
```

### Supporting Different Types

```go
cache := local_cache.NewLRUCache(10)

// String type
cache.Put("name", "John")

// Number type
cache.Put("age", 30)

// Struct type
type User struct {
    ID   int
    Name string
}
user := User{ID: 1, Name: "Alice"}
cache.Put(user.ID, user)

// Get and type assertion
if value, exists := cache.Get(1); exists {
    if user, ok := value.(User); ok {
        fmt.Printf("User: %s\n", user.Name)
    }
}
```

## API Documentation

### LRUCache Methods

| Method | Description | Time Complexity |
|--------|-------------|-----------------|
| `NewLRUCache(capacity int)` | Creates a new LRU cache | O(1) |
| `Get(key interface{})` | Retrieves a value and updates its access order | O(1) |
| `Put(key, value interface{})` | Adds or updates a key-value pair | O(1) |
| `Delete(key interface{})` | Deletes a key-value pair | O(1) |
| `Size()` | Returns the current cache size | O(1) |
| `Capacity()` | Returns the maximum capacity | O(1) |
| `Clear()` | Clears all cache entries | O(1) |
| `Keys()` | Returns all keys (in access order) | O(n) |
| `Contains(key interface{})` | Checks if a key exists (without updating access order) | O(1) |

### Cache Interface

```go
type Cache interface {
    Get(key interface{}) (interface{}, bool)
    Put(key, value interface{})
    Delete(key interface{}) bool
    Size() int
    Clear()
    Contains(key interface{}) bool
}
```

## Performance Benchmarks

Running Benchmarks:

```bash
go test -bench=. ./pkg/local_cache
```

Typical Performance:
- Put operation: ~50ns/op
- Get operation: ~30ns/op
- Mixed operations: ~40ns/op

## Thread Safety

This cache implementation is fully thread-safe, using a read-write lock internally to protect concurrent access:

```go
cache := local_cache.NewLRUCache(100)

// Can be safely used across multiple goroutines
go func() {
    cache.Put("key1", "value1")
}()

go func() {
    if value, exists := cache.Get("key1"); exists {
        fmt.Println(value)
    }
}()
```

## Use Cases

- **Web Application Cache**: Cache database query results, API responses, etc.
- **Configuration Cache**: Cache frequently accessed configuration information
- **Computation Cache**: Cache results of expensive computations
- **Session Cache**: Cache user session data

## Important Notes

1. Cache keys and values are of type `interface{}`, type assertions are needed when using them
2. When cache reaches maximum capacity, least recently used items will be automatically removed
3. `Get` operations update item access order, while `Contains` operations do not
4. All operations are thread-safe, but it's recommended to avoid frequent `Keys()` operations in high concurrency scenarios
