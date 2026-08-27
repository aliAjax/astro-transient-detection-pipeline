package infrastructure

import (
	bd "github.com/enterprise-labs/fits-transient-pipeline/internal/background/domain"
	"sync"
)

type Cache struct {
	mu    sync.RWMutex
	items map[string]bd.Grid
}

func New() *Cache                          { return &Cache{items: map[string]bd.Grid{}} }
func (c *Cache) Put(key string, g bd.Grid) { c.mu.Lock(); defer c.mu.Unlock(); c.items[key] = g }
func (c *Cache) Get(key string) (bd.Grid, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	g, ok := c.items[key]
	return g, ok
}
