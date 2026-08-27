package domain

import (
	wd "github.com/enterprise-labs/fits-transient-pipeline/internal/wcs/domain"
	"math"
	"sort"
)

type Star struct {
	ID        string  `json:"id"`
	RA        float64 `json:"ra"`
	Dec       float64 `json:"dec"`
	Magnitude float64 `json:"magnitude"`
	Version   string  `json:"version"`
}
type Match struct {
	Star           Star    `json:"star"`
	DistanceArcsec float64 `json:"distance_arcsec"`
}
type Index struct {
	CellDegrees float64
	cells       map[string][]Star
	Version     string
}

func New(stars []Star, cellDegrees float64, version string) *Index {
	if cellDegrees <= 0 {
		cellDegrees = 1
	}
	idx := &Index{CellDegrees: cellDegrees, cells: map[string][]Star{}, Version: version}
	for _, s := range stars {
		key := idx.key(s.RA, s.Dec)
		idx.cells[key] = append(idx.cells[key], s)
	}
	return idx
}
func (i *Index) key(ra, dec float64) string {
	return fmtCell(int(math.Floor(ra/i.CellDegrees)), int(math.Floor((dec+90)/i.CellDegrees)))
}
func fmtCell(a, b int) string { return string(rune(a+1)) + ":" + string(rune(b+1)) }
func (i *Index) Match(ra, dec, radiusArcsec float64) []Match {
	radius := radiusArcsec / 3600
	cx := int(math.Floor(ra / i.CellDegrees))
	cy := int(math.Floor((dec + 90) / i.CellDegrees))
	reach := int(math.Ceil(radius/i.CellDegrees)) + 1
	out := []Match{}
	for y := cy - reach; y <= cy+reach; y++ {
		for x := cx - reach; x <= cx+reach; x++ {
			for _, s := range i.cells[fmtCell(x, y)] {
				d := wd.AngularDistance(ra, dec, s.RA, s.Dec)
				if d <= radius {
					out = append(out, Match{Star: s, DistanceArcsec: d * 3600})
				}
			}
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].DistanceArcsec < out[b].DistanceArcsec })
	return out
}
