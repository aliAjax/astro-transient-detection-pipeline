package application

import (
	"context"
	bd "github.com/enterprise-labs/fits-transient-pipeline/internal/background/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
	"math"
)

type point struct{ x, y int }

func Detect(ctx context.Context, img *id.Image, background bd.Grid, config sd.DetectionConfig) ([]sd.Source, error) {
	config = config.Normalize()
	smooth, err := Convolve(ctx, img, GaussianKernel(config.KernelRadius, float64(config.KernelRadius)))
	if err != nil {
		return nil, err
	}
	above := make([]bool, len(img.Pixels))
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			n, _ := img.Index(x, y)
			cell := background.At(x, y)
			if cell.Count > 0 && !smooth.Mask[n] && smooth.Pixels[n] > cell.Median+config.ThresholdSigma*cell.Sigma {
				above[n] = true
			}
		}
	}
	visited := make([]bool, len(above))
	sources := []sd.Source{}
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			n, _ := img.Index(x, y)
			if !above[n] || visited[n] {
				continue
			}
			component := flood(img, x, y, above, visited)
			if len(component) < config.MinPixels {
				continue
			}
			source := measure(img, background, component)
			source.ID = int64(len(sources) + 1)
			sources = append(sources, source)
			if len(sources) >= config.MaxSources {
				return sources, nil
			}
		}
	}
	return sources, nil
}
func flood(img *id.Image, startX, startY int, above, visited []bool) []point {
	queue := []point{{startX, startY}}
	component := []point{}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		n, ok := img.Index(p.x, p.y)
		if !ok || visited[n] || !above[n] {
			continue
		}
		visited[n] = true
		component = append(component, p)
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if dx != 0 || dy != 0 {
					queue = append(queue, point{p.x + dx, p.y + dy})
				}
			}
		}
	}
	return component
}
func measure(img *id.Image, bg bd.Grid, pixels []point) sd.Source {
	total, weightedX, weightedY, peak, noise := 0.0, 0.0, 0.0, -math.MaxFloat64, 0.0
	flags := []string{}
	for _, p := range pixels {
		n, _ := img.Index(p.x, p.y)
		cell := bg.At(p.x, p.y)
		signal := img.Pixels[n] - cell.Median
		if signal < 0 {
			signal = 0
		}
		total += signal
		weightedX += float64(p.x) * signal
		weightedY += float64(p.y) * signal
		if img.Pixels[n] > peak {
			peak = img.Pixels[n]
		}
		noise += cell.Sigma * cell.Sigma
		if p.x == 0 || p.y == 0 || p.x == img.Width-1 || p.y == img.Height-1 {
			flags = appendUnique(flags, "edge")
		}
	}
	x, y := float64(pixels[0].x), float64(pixels[0].y)
	if total > 0 {
		x = weightedX / total
		y = weightedY / total
	}
	sigma := math.Sqrt(noise)
	snr := 0.0
	if sigma > 0 {
		snr = total / sigma
	}
	cell := bg.At(int(math.Round(x)), int(math.Round(y)))
	return sd.Source{X: x, Y: y, Flux: total, Peak: peak, Background: cell.Median, Sigma: sigma, SNR: snr, Pixels: len(pixels), Flags: flags}
}
func appendUnique(values []string, value string) []string {
	for _, v := range values {
		if v == value {
			return values
		}
	}
	return append(values, value)
}
