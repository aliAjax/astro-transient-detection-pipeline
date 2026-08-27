package infrastructure

import (
	"context"
	"fmt"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[string][]sd.Source
}

func New() *Repository { return &Repository{items: map[string][]sd.Source{}} }
func (r *Repository) Save(ctx context.Context, exposure string, sources []sd.Source) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if exposure == "" {
		return fmt.Errorf("exposure id required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[exposure] = append([]sd.Source(nil), sources...)
	return nil
}
func (r *Repository) Get(ctx context.Context, exposure string) ([]sd.Source, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	sources, ok := r.items[exposure]
	if !ok {
		return nil, fmt.Errorf("sources for %s not found", exposure)
	}
	return append([]sd.Source(nil), sources...), nil
}
