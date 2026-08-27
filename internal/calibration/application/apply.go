package application

import (
	"context"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"fmt"
	"math"
)

func Apply(ctx context.Context, target *id.Image, set cd.Set) error {
	if err := set.Validate(target); err != nil {
		return fmt.Errorf("apply calibration: %v", err)
	}
	for n := range target.Pixels {
		if err := ctx.Err(); err != nil {
			return err
		}
		if set.BadPixels[n] {
			target.Mask[n] = true
			target.Pixels[n] = math.NaN()
			continue
		}
		value := target.Pixels[n]
		if set.Bias != nil {
			value -= set.Bias.Image.Pixels[n]
		}
		if set.Dark != nil {
			value -= set.Dark.Image.Pixels[n] * set.Dark.Exposure
		}
		if set.Flat != nil {
			flat := set.Flat.Image.Pixels[n]
			if flat == 0 || math.IsNaN(flat) {
				target.Mask[n] = true
				target.Pixels[n] = math.NaN()
				continue
			}
			value /= flat
		}
		target.Pixels[n] = value
	}
	return nil
}
func MedianFrame(frames []*cd.Frame) *cd.Frame {
	if len(frames) == 0 {
		return nil
	}
	base := frames[0].Image.Clone()
	for n := range base.Pixels {
		values := make([]float64, 0, len(frames))
		for _, f := range frames {
			if n < len(f.Image.Pixels) && !f.Image.Mask[n] {
				values = append(values, f.Image.Pixels[n])
			}
		}
		if len(values) == 0 {
			base.Mask[n] = true
			base.Pixels[n] = math.NaN()
			continue
		}
		sortFloat(values)
		base.Pixels[n] = values[len(values)/2]
	}
	return &cd.Frame{ID: "master", Version: "median", Image: base}
}
func sortFloat(v []float64) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}
