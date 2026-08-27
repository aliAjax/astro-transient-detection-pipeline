package infrastructure

import (
	wd "github.com/enterprise-labs/fits-transient-pipeline/internal/wcs/domain"
	"sync"
)

type Cache struct {
	mu     sync.RWMutex
	models map[string]wd.TAN
}

func New() *Cache                        { return &Cache{models: map[string]wd.TAN{}} }
func (c *Cache) Put(id string, w wd.TAN) { c.mu.Lock(); defer c.mu.Unlock(); c.models[id] = w }
func (c *Cache) Get(id string) (wd.TAN, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	w, ok := c.models[id]
	return w, ok
}
