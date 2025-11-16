package local_cache

import (
	"sync"
)

// Node represents a doubly linked list node
type Node struct {
	Key   interface{}
	Value interface{}
	Prev  *Node
	Next  *Node
}

// LRUCache is a thread-safe LRU cache implementation
type LRUCache struct {
	capacity int
	size     int
	cache    map[interface{}]*Node
	head     *Node
	tail     *Node
	mutex    sync.RWMutex
}

// NewLRUCache creates a new LRU cache with the given capacity
func NewLRUCache(capacity int) *LRUCache {
	if capacity <= 0 {
		panic("LRU cache capacity must be positive")
	}

	// Create dummy head and tail nodes
	head := &Node{}
	tail := &Node{}
	head.Next = tail
	tail.Prev = head

	return &LRUCache{
		capacity: capacity,
		size:     0,
		cache:    make(map[interface{}]*Node),
		head:     head,
		tail:     tail,
	}
}

// Get retrieves a value from the cache by key
func (lru *LRUCache) Get(key interface{}) (interface{}, bool) {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	if node, exists := lru.cache[key]; exists {
		// Move to front (most recently used)
		lru.moveToHead(node)
		return node.Value, true
	}
	return nil, false
}

// Put adds or updates a key-value pair in the cache
func (lru *LRUCache) Put(key, value interface{}) {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	if node, exists := lru.cache[key]; exists {
		// Update existing node
		node.Value = value
		lru.moveToHead(node)
	} else {
		// Add new node
		newNode := &Node{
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
func (lru *LRUCache) Delete(key interface{}) bool {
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
func (lru *LRUCache) Size() int {
	lru.mutex.RLock()
	defer lru.mutex.RUnlock()
	return lru.size
}

// Capacity returns the maximum capacity of the cache
func (lru *LRUCache) Capacity() int {
	return lru.capacity
}

// Clear removes all items from the cache
func (lru *LRUCache) Clear() {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()

	lru.cache = make(map[interface{}]*Node)
	lru.head.Next = lru.tail
	lru.tail.Prev = lru.head
	lru.size = 0
}

// Keys returns all keys in the cache (from most recently used to least recently used)
func (lru *LRUCache) Keys() []interface{} {
	lru.mutex.RLock()
	defer lru.mutex.RUnlock()

	keys := make([]interface{}, 0, lru.size)
	current := lru.head.Next
	for current != lru.tail {
		keys = append(keys, current.Key)
		current = current.Next
	}
	return keys
}

// Contains checks if a key exists in the cache without updating its position
func (lru *LRUCache) Contains(key interface{}) bool {
	lru.mutex.RLock()
	defer lru.mutex.RUnlock()
	_, exists := lru.cache[key]
	return exists
}

// addToHead adds a node right after head
func (lru *LRUCache) addToHead(node *Node) {
	node.Prev = lru.head
	node.Next = lru.head.Next
	lru.head.Next.Prev = node
	lru.head.Next = node
}

// removeNode removes an existing node from the linked list
func (lru *LRUCache) removeNode(node *Node) {
	node.Prev.Next = node.Next
	node.Next.Prev = node.Prev
}

// moveToHead moves a node to the front (right after head)
func (lru *LRUCache) moveToHead(node *Node) {
	lru.removeNode(node)
	lru.addToHead(node)
}

// removeTail removes the last node (least recently used)
func (lru *LRUCache) removeTail() *Node {
	lastNode := lru.tail.Prev
	lru.removeNode(lastNode)
	return lastNode
}
