package domain

type Cell struct {
	X      int     `json:"x"`
	Y      int     `json:"y"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Median float64 `json:"median"`
	Sigma  float64 `json:"sigma"`
	Count  int     `json:"count"`
}
type Grid struct {
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Cells    []Cell `json:"cells"`
	CellSize int    `json:"cell_size"`
}

func (g Grid) At(x, y int) Cell {
	if g.CellSize <= 0 {
		return Cell{}
	}
	cx := x / g.CellSize
	cy := y / g.CellSize
	for _, c := range g.Cells {
		if c.X == cx && c.Y == cy {
			return c
		}
	}
	return Cell{}
}
