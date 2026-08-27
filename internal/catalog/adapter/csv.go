package adapter

import (
	"encoding/csv"
	"fmt"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/domain"
	"io"
	"strconv"
)

func ReadCSV(r io.Reader, version string) ([]cd.Star, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read catalog CSV: %w", err)
	}
	out := []cd.Star{}
	for n, row := range rows {
		if len(row) < 4 {
			return nil, fmt.Errorf("catalog row %d has too few columns", n+1)
		}
		ra, e1 := strconv.ParseFloat(row[1], 64)
		dec, e2 := strconv.ParseFloat(row[2], 64)
		mag, e3 := strconv.ParseFloat(row[3], 64)
		if e1 != nil || e2 != nil || e3 != nil {
			return nil, fmt.Errorf("catalog row %d invalid", n+1)
		}
		out = append(out, cd.Star{ID: row[0], RA: ra, Dec: dec, Magnitude: mag, Version: version})
	}
	return out, nil
}
