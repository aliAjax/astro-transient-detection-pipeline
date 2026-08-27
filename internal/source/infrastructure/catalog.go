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
	r.items[exposure] = cloneSources(sources)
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
	return cloneSources(sources), nil
}

func cloneSources(sources []sd.Source) []sd.Source {
	if sources == nil {
		return nil
	}
	out := make([]sd.Source, len(sources))
	for i := range sources {
		out[i] = sources[i].Clone()
	}
	return out
}
