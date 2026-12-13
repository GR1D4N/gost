package main

import (
	"container/list"
	"sync"
	"time"
)

const (
	defaultResultCacheSize = 512
	defaultResultCacheTTL  = 10 * time.Minute
)

type cacheEntry struct {
	key     string
	result  CheckResult
	expires time.Time
}

// resultCache — небольшой LRU. Playground и сам кеширует ответы, но локальный
// кеш избавляет от повторной сети, когда пользователь нажимает «Проверить»
// несколько раз подряд с тем же кодом.
type resultCache struct {
	mu      sync.Mutex
	max     int
	ttl     time.Duration
	entries map[string]*list.Element
	order   *list.List
}

func newResultCache(max int, ttl time.Duration) *resultCache {
	if max < 0 {
		max = 0
	}
	return &resultCache{
		max:     max,
		ttl:     ttl,
		entries: map[string]*list.Element{},
		order:   list.New(),
	}
}

func (c *resultCache) get(key string) (CheckResult, bool) {
	if c == nil || c.max == 0 {
		return CheckResult{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	el := c.entries[key]
	if el == nil {
		return CheckResult{}, false
	}
	entry := el.Value.(*cacheEntry)
	if c.ttl > 0 && time.Now().After(entry.expires) {
		c.order.Remove(el)
		delete(c.entries, key)
		return CheckResult{}, false
	}
	c.order.MoveToFront(el)
	return entry.result, true
}

func (c *resultCache) put(key string, result CheckResult) {
	if c == nil || c.max == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	expires := time.Time{}
	if c.ttl > 0 {
		expires = time.Now().Add(c.ttl)
	}
	if el := c.entries[key]; el != nil {
		el.Value.(*cacheEntry).result = result
		el.Value.(*cacheEntry).expires = expires
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&cacheEntry{key: key, result: result, expires: expires})
	c.entries[key] = el
	for c.order.Len() > c.max {
		last := c.order.Back()
		if last == nil {
			break
		}
		c.order.Remove(last)
		delete(c.entries, last.Value.(*cacheEntry).key)
	}
}
