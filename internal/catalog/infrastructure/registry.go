package infrastructure

import (
	"context"
	"fmt"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/domain"
	"sync"
)

type Registry struct {
	mu       sync.RWMutex
	versions map[string][]cd.Star
}

func New() *Registry { return &Registry{versions: map[string][]cd.Star{}} }
func (r *Registry) Save(ctx context.Context, version string, stars []cd.Star) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if version == "" {
		return fmt.Errorf("version required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.versions[version] = append([]cd.Star(nil), stars...)
	return nil
}
func (r *Registry) Load(ctx context.Context, version string) ([]cd.Star, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	stars, ok := r.versions[version]
	if !ok {
		return nil, fmt.Errorf("catalog version not found")
	}
	return append([]cd.Star(nil), stars...), nil
}
