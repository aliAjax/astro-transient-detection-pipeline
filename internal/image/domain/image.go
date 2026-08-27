package domain

import (
	"errors"
	"fmt"
	"math"
)

var ErrBudget = errors.New("image exceeds memory budget")

type Image struct {
	Width  int               `json:"width"`
	Height int               `json:"height"`
	Pixels []float64         `json:"-"`
	Mask   []bool            `json:"-"`
	Header map[string]string `json:"header,omitempty"`
}

func New(width, height int, budget int64) (*Image, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid image dimensions")
	}
	count := int64(width) * int64(height)
	if count > math.MaxInt/8 || count*9 > budget {
		return nil, ErrBudget
	}
	return &Image{Width: width, Height: height, Pixels: make([]float64, count), Mask: make([]bool, count), Header: map[string]string{}}, nil
}
func (i *Image) Index(x, y int) (int, bool) {
	if x < 0 || y < 0 || x >= i.Width || y >= i.Height {
		return 0, false
	}
	return y*i.Width + x, true
}
func (i *Image) At(x, y int) float64 {
	n, ok := i.Index(x, y)
	if !ok {
		return math.NaN()
	}
	return i.Pixels[n]
}
func (i *Image) Set(x, y int, v float64) bool {
	n, ok := i.Index(x, y)
	if !ok {
		return false
	}
	i.Pixels[n] = v
	return true
}
func (i *Image) Clone() *Image {
	out := &Image{Width: i.Width, Height: i.Height, Pixels: append([]float64(nil), i.Pixels...), Mask: append([]bool(nil), i.Mask...), Header: map[string]string{}}
	for k, v := range i.Header {
		out.Header[k] = v
	}
	return out
}
func (i *Image) Validate() error {
	if len(i.Pixels) != i.Width*i.Height {
		return fmt.Errorf("pixel count mismatch")
	}
	if len(i.Mask) != 0 && len(i.Mask) != len(i.Pixels) {
		return fmt.Errorf("mask count mismatch")
	}
	return nil
}
