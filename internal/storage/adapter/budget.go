package adapter

import (
	"fmt"
	"io"
)

type BudgetReader struct {
	reader    io.Reader
	remaining int64
}

func NewBudgetReader(r io.Reader, budget int64) *BudgetReader {
	return &BudgetReader{reader: r, remaining: budget}
}
func (r *BudgetReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, fmt.Errorf("read budget exhausted")
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.reader.Read(p)
	r.remaining -= int64(n)
	return n, err
}
