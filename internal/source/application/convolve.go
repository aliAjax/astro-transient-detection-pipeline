package application

import (
	"context"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"math"
)

func GaussianKernel(radius int, sigma float64) [][]float64 {
	if radius < 1 {
		radius = 1
	}
	if sigma <= 0 {
		sigma = float64(radius) / 1.5
	}
	size := radius*2 + 1
	kernel := make([][]float64, size)
	sum := 0.0
	for y := -radius; y <= radius; y++ {
		kernel[y+radius] = make([]float64, size)
		for x := -radius; x <= radius; x++ {
			v := math.Exp(-float64(x*x+y*y) / (2 * sigma * sigma))
			kernel[y+radius][x+radius] = v
			sum += v
		}
	}
	for y := range kernel {
		for x := range kernel[y] {
			kernel[y][x] /= sum
		}
	}
	return kernel
}
func Convolve(ctx context.Context, img *id.Image, kernel [][]float64) (*id.Image, error) {
	radius := len(kernel) / 2
	out, _ := id.New(img.Width, img.Height, int64(img.Width*img.Height*16))
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			sum, weight := 0.0, 0.0
			for ky := -radius; ky <= radius; ky++ {
				for kx := -radius; kx <= radius; kx++ {
					n, ok := img.Index(x+kx, y+ky)
					if !ok || img.Mask[n] || math.IsNaN(img.Pixels[n]) {
						continue
					}
					w := kernel[ky+radius][kx+radius]
					sum += img.Pixels[n] * w
					weight += w
				}
			}
			n, _ := out.Index(x, y)
			if weight == 0 {
				out.Mask[n] = true
				out.Pixels[n] = math.NaN()
			} else {
				out.Pixels[n] = sum / weight
			}
		}
	}
	return out, nil
}
