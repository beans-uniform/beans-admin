package local_cache

import (
	"sync"
)

// GenericNode represents a doubly linked list node with generic types
type GenericNode[K comparable, V any] struct {
	Key   K
	Value V
	Prev  *GenericNode[K, V]
	Next  *GenericNode[K, V]
}

// GenericLRUCache is a thread-safe generic LRU cache implementation
type GenericLRUCache[K comparable, V any] struct {
	capacity int
	size     int
	cache    map[K]*GenericNode[K, V]
	head     *GenericNode[K, V]
	tail     *GenericNode[K, V]
	mutex    sync.RWMutex
}

// NewGenericLRUCache creates a new generic LRU cache with the given capacity
func NewGenericLRUCache[K comparable, V any](capacity int) *GenericLRUCache[K, V] {
	if capacity <= 0 {
		panic("LRU cache capacity must be positive")
	}

	// Create dummy head and tail nodes
	head := &GenericNode[K, V]{}
	tail := &GenericNode[K, V]{}
	head.Next = tail
	tail.Prev = head

	return &GenericLRUCache[K, V]{
		capacity: capacity,
		size:     0,
		cache:    make(map[K]*GenericNode[K, V]),
		head:     head,
		tail:     tail,
	}
}

// Get retrieves a value from the cache by key
func (lru *GenericLRUCache[K, V]) Get(key K) (V, bool) {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	if node, exists := lru.cache[key]; exists {
		// Move to front (most recently used)
		lru.moveToHead(node)
		return node.Value, true
	}

	var zero V
	return zero, false
}

// Put adds or updates a key-value pair in the cache
func (lru *GenericLRUCache[K, V]) Put(key K, value V) {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	if node, exists := lru.cache[key]; exists {
		// Update existing node
		node.Value = value
		lru.moveToHead(node)
	} else {
		// Add new node
		newNode := &GenericNode[K, V]{
			Key:   key,
			Value: value,
		}

		lru.cache[key] = newNode
		lru.addToHead(newNode)
		lru.size++

		// Check if we exceed capacity
		if lru.size > lru.capacity {
			// Remove least recently used node (tail)
			tail := lru.removeTail()
			delete(lru.cache, tail.Key)
			lru.size--
		}
	}
}

// Delete removes a key from the cache
func (lru *GenericLRUCache[K, V]) Delete(key K) bool {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	if node, exists := lru.cache[key]; exists {
		lru.removeNode(node)
		delete(lru.cache, key)
		lru.size--
		return true
	}
	return false
}

// Size returns the current size of the cache
func (lru *GenericLRUCache[K, V]) Size() int {
	lru.mutex.RLock()
	defer lru.mutex.RUnlock()
	return lru.size
}

// Capacity returns the maximum capacity of the cache
func (lru *GenericLRUCache[K, V]) Capacity() int {
	return lru.capacity
}

// Clear removes all items from the cache
func (lru *GenericLRUCache[K, V]) Clear() {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	lru.cache = make(map[K]*GenericNode[K, V])
	lru.head.Next = lru.tail
	lru.tail.Prev = lru.head
	lru.size = 0
}

// Keys returns all keys in the cache (from most recently used to least recently used)
func (lru *GenericLRUCache[K, V]) Keys() []K {
	lru.mutex.RLock()
	defer lru.mutex.RUnlock()

	keys := make([]K, 0, lru.size)
	current := lru.head.Next
	for current != lru.tail {
		keys = append(keys, current.Key)
		current = current.Next
	}
	return keys
}

// Contains checks if a key exists in the cache without updating its position
func (lru *GenericLRUCache[K, V]) Contains(key K) bool {
	lru.mutex.RLock()
	defer lru.mutex.RUnlock()
	_, exists := lru.cache[key]
	return exists
}

// addToHead adds a node right after head
func (lru *GenericLRUCache[K, V]) addToHead(node *GenericNode[K, V]) {
	node.Prev = lru.head
	node.Next = lru.head.Next
	lru.head.Next.Prev = node
	lru.head.Next = node
}

// removeNode removes an existing node from the linked list
func (lru *GenericLRUCache[K, V]) removeNode(node *GenericNode[K, V]) {
	node.Prev.Next = node.Next
	node.Next.Prev = node.Prev
}

// moveToHead moves a node to the front (right after head)
func (lru *GenericLRUCache[K, V]) moveToHead(node *GenericNode[K, V]) {
	lru.removeNode(node)
	lru.addToHead(node)
}

// removeTail removes the last node (least recently used)
func (lru *GenericLRUCache[K, V]) removeTail() *GenericNode[K, V] {
	lastNode := lru.tail.Prev
	lru.removeNode(lastNode)
	return lastNode
}
