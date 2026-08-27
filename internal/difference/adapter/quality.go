package adapter

import (
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	"math"
)

func Significant(r dd.Result, threshold float64) int {
	n := 0
	for i, v := range r.Pixels {
		if !r.Mask[i] && !math.IsNaN(v) && math.Abs(v) >= threshold {
			n++
		}
	}
	return n
}
