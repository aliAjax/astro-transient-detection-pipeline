package adapter

import (
	bd "github.com/enterprise-labs/fits-transient-pipeline/internal/background/domain"
	"math"
)

func ValueAt(grid bd.Grid, x, y int) float64 {
	cell := grid.At(x, y)
	if cell.Count == 0 {
		return math.NaN()
	}
	return cell.Median
}
