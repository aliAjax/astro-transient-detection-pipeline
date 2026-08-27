package application

import (
	"context"
	bd "github.com/enterprise-labs/fits-transient-pipeline/internal/background/domain"
	ia "github.com/enterprise-labs/fits-transient-pipeline/internal/image/application"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"math"
)

func Estimate(ctx context.Context, img *id.Image, cellSize int) (bd.Grid, error) {
	if cellSize < 4 {
		cellSize = 4
	}
	grid := bd.Grid{Width: img.Width, Height: img.Height, CellSize: cellSize}
	for y := 0; y < img.Height; y += cellSize {
		for x := 0; x < img.Width; x += cellSize {
			values := []float64{}
			for yy := y; yy < y+cellSize && yy < img.Height; yy++ {
				for xx := x; xx < x+cellSize && xx < img.Width; xx++ {
					n, _ := img.Index(xx, yy)
					if !img.Mask[n] && !math.IsNaN(img.Pixels[n]) {
						values = append(values, img.Pixels[n])
					}
				}
			}
			if err := ctx.Err(); err != nil {
				return grid, err
			}
			med, sigma := ia.SigmaClipped(values, 3, 3)
			grid.Cells = append(grid.Cells, bd.Cell{X: x / cellSize, Y: y / cellSize, Width: min(cellSize, img.Width-x), Height: min(cellSize, img.Height-y), Median: med, Sigma: sigma, Count: len(values)})
		}
	}
	return grid, nil
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
