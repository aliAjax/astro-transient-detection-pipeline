package infrastructure

import (
	"context"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	"sync"
)

type Cache struct {
	mu    sync.RWMutex
	items map[string]dd.Result
}

func New() *Cache { return &Cache{items: map[string]dd.Result{}} }
func (c *Cache) Put(ctx context.Context, k string, v dd.Result) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[k] = v
	return nil
}
func (c *Cache) Get(k string) (dd.Result, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.items[k]
	return v, ok
}
