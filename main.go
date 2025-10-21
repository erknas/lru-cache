package main

import (
	"container/list"
	"iter"
)

type Cacher[K comparable, V any] interface {
	Set(key K, val V)
	Get(key K) V
	Size() int
	All() iter.Seq2[K, V]
}

type node[K comparable, V any] struct {
	key K
	val V
}

type lruCache[K comparable, V any] struct {
	ll           *list.List
	cache        map[K]*list.Element
	capacity     int
	defaultValue V
}

func New[K comparable, V any](capacity int, defaultValue V) *lruCache[K, V] {
	return &lruCache[K, V]{
		ll:           list.New(),
		cache:        make(map[K]*list.Element),
		capacity:     capacity,
		defaultValue: defaultValue,
	}
}

func (c *lruCache[K, V]) Set(key K, val V) {
	if elem, ok := c.cache[key]; ok {
		node := c.getNodeFromElement(elem)
		node.val = val
		c.ll.MoveToFront(elem)
		return
	}

	if c.Size() == c.capacity {
		c.removeLatest()
	}

	node := &node[K, V]{
		key: key,
		val: val,
	}

	c.cache[key] = c.ll.PushFront(node)
}

func (c *lruCache[K, V]) Get(key K) V {
	if elem, ok := c.cache[key]; ok {
		c.ll.MoveToFront(elem)
		return c.getNodeFromElement(elem).val
	}

	return c.defaultValue
}

func (c *lruCache[K, V]) Size() int {
	return c.ll.Len()
}

func (c *lruCache[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		current := c.ll.Front()

		for range c.Size() {
			node := c.getNodeFromElement(current)
			if !yield(node.key, node.val) {
				return
			}

			current = current.Next()
		}
	}
}

func (c *lruCache[K, V]) getNodeFromElement(elem *list.Element) *node[K, V] {
	switch val := elem.Value.(type) {
	case *node[K, V]:
		return val
	default:
		panic("unsupported")
	}
}

func (c *lruCache[K, V]) removeLatest() {
	cold := c.ll.Back()
	c.ll.Remove(cold)
	delete(c.cache, c.getNodeFromElement(cold).key)
}
