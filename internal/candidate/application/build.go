package application

import (
	"context"
	"fmt"
	cand "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/domain"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/domain"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
	wd "github.com/enterprise-labs/fits-transient-pipeline/internal/wcs/domain"
	"time"
)

func Build(ctx context.Context, exposure string, sources []sd.Source, wcs *wd.TAN, catalog func(float64, float64, float64) ([]cd.Match, error)) ([]cand.Candidate, error) {
	out := make([]cand.Candidate, 0, len(sources))
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		candidate := cand.Candidate{ID: fmt.Sprintf("%s-%d", exposure, source.ID), ExposureID: exposure, X: source.X, Y: source.Y, DeltaFlux: source.Flux, SNR: source.SNR, Source: source, CreatedAt: time.Now().UTC(), Evidence: []string{"detection", "background", "difference"}}
		if wcs != nil {
			ra, dec, err := wcs.PixelToSky(source.X, source.Y)
			if err != nil {
				candidate.Quality = append(candidate.Quality, "wcs_error")
			} else {
				candidate.RA, candidate.Dec = ra, dec
				if catalog != nil {
					matches, err := catalog(ra, dec, 3)
					if err == nil && len(matches) > 0 {
						candidate.Quality = append(candidate.Quality, fmt.Sprintf("catalog_match:%s", matches[0].Star.ID))
					}
				}
			}
		}
		out = append(out, candidate)
	}
	return out, nil
}
