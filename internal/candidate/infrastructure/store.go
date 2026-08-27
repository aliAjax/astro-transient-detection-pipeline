package infrastructure

import (
	"context"
	"fmt"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/domain"
	"sync"
)

type Store struct {
	mu    sync.RWMutex
	items map[string][]cd.Candidate
}

func New() *Store { return &Store{items: map[string][]cd.Candidate{}} }
func (s *Store) Save(ctx context.Context, id string, items []cd.Candidate) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("exposure id required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[id] = cloneCandidates(items)
	return nil
}
func (s *Store) List(ctx context.Context, id string) ([]cd.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items, ok := s.items[id]
	if !ok {
		return nil, fmt.Errorf("candidates not found")
	}
	return cloneCandidates(items), nil
}

func cloneCandidates(items []cd.Candidate) []cd.Candidate {
	if items == nil {
		return nil
	}
	out := make([]cd.Candidate, len(items))
	for i := range items {
		out[i] = cloneCandidate(items[i])
	}
	return out
}

func cloneCandidate(c cd.Candidate) cd.Candidate {
	if c.Quality != nil {
		c.Quality = append([]string(nil), c.Quality...)
	}
	if c.Evidence != nil {
		c.Evidence = append([]string(nil), c.Evidence...)
	}
	c.Source = c.Source.Clone()
	return c
}
