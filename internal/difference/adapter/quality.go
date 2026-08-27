package adapter

import (
	"context"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	"math"
)

func Significant(ctx context.Context, r dd.Result, threshold float64) int {
	n := 0
	for i, v := range r.Pixels {
		if !r.Mask[i] && !math.IsNaN(v) && math.Abs(v) >= threshold {
			n++
		}
	}
	return n
}
