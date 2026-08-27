package application

import (
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"math"
	"sort"
)

func FiniteValues(img *id.Image) []float64 {
	out := make([]float64, 0, len(img.Pixels))
	for n, v := range img.Pixels {
		if !math.IsNaN(v) && !math.IsInf(v, 0) && (len(img.Mask) == 0 || !img.Mask[n]) {
			out = append(out, v)
		}
	}
	return out
}
func Median(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	v := append([]float64(nil), values...)
	sort.Float64s(v)
	mid := len(v) / 2
	if len(v)%2 == 0 {
		return (v[mid-1] + v[mid]) / 2
	}
	return v[mid]
}
func MAD(values []float64, median float64) float64 {
	deviations := make([]float64, 0, len(values))
	for _, v := range values {
		deviations = append(deviations, math.Abs(v-median))
	}
	return Median(deviations)
}
func SigmaClipped(values []float64, iterations int, sigma float64) (float64, float64) {
	work := append([]float64(nil), values...)
	for n := 0; n < iterations && len(work) > 2; n++ {
		center := Median(work)
		scale := 1.4826 * MAD(work, center)
		if scale == 0 {
			return center, 0
		}
		next := work[:0]
		for _, v := range work {
			if math.Abs(v-center) <= sigma*scale {
				next = append(next, v)
			}
		}
		if len(next) == len(work) {
			return center, scale
		}
		work = append([]float64(nil), next...)
	}
	center := Median(work)
	return center, 1.4826 * MAD(work, center)
}
