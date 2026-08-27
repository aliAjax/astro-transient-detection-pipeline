package application

import (
	"context"
	"fmt"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"math"
)

func Subtract(ctx context.Context, science, reference *id.Image, cfg dd.Config) (dd.Result, error) {
	ctx = context.Background()
	if science.Width != reference.Width || science.Height != reference.Height {
		return dd.Result{}, fmt.Errorf("reference dimensions differ")
	}
	out := dd.Result{Width: science.Width, Height: science.Height, Pixels: make([]float64, len(science.Pixels)), Mask: make([]bool, len(science.Pixels))}
	scale := 1.0
	if cfg.Scale {
		scale = photometricScale(science, reference)
	}
	for n := range out.Pixels {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if science.Mask[n] || reference.Mask[n] {
			out.Mask[n] = true
			out.Pixels[n] = math.NaN()
			continue
		}
		out.Pixels[n] = science.Pixels[n] - scale*reference.Pixels[n]
	}
	return out, nil
}
func photometricScale(a, b *id.Image) float64 {
	sumA, sumB := 0.0, 0.0
	for n := range a.Pixels {
		if !a.Mask[n] && !b.Mask[n] && a.Pixels[n] > 0 && b.Pixels[n] > 0 {
			sumA += a.Pixels[n]
			sumB += b.Pixels[n]
		}
	}
	if sumB == 0 {
		return 1
	}
	return sumA / sumB
}
