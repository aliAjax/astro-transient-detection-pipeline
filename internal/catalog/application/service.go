package application

import (
	"context"
	"fmt"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/domain"
)

type Service struct {
	versions  map[string]*cd.Index
	published string
}

func New() *Service { return &Service{versions: map[string]*cd.Index{}} }
func (s *Service) Publish(ctx context.Context, version string, stars []cd.Star) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if version == "" {
		return fmt.Errorf("catalog version required")
	}
	s.versions[version] = cd.New(stars, 1, version)
	s.published = version
	return nil
}
func (s *Service) Match(ctx context.Context, ra, dec, radius float64) ([]cd.Match, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	idx := s.versions[s.published]
	if idx == nil {
		return nil, fmt.Errorf("no catalog published")
	}
	return idx.Match(ra, dec, radius), nil
}
