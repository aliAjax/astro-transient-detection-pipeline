package domain

import (
	"errors"
	"fmt"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
)

var (
	ErrCalibration           = errors.New("calibration failure")
	ErrCalibrationFrameNotFound = errors.New("calibration frame not found")
)

type Frame struct {
	ID       string    `json:"id"`
	Version  string    `json:"version"`
	Image    *id.Image `json:"-"`
	Exposure float64   `json:"exposure"`
}
type Set struct {
	Bias      *Frame       `json:"bias,omitempty"`
	Dark      *Frame       `json:"dark,omitempty"`
	Flat      *Frame       `json:"flat,omitempty"`
	BadPixels map[int]bool `json:"bad_pixels,omitempty"`
}

func (s Set) Validate(target *id.Image) error {
	if target == nil {
		return fmt.Errorf("target image required: %v", ErrCalibration)
	}
	for name, frame := range map[string]*Frame{"bias": s.Bias, "dark": s.Dark, "flat": s.Flat} {
		if frame != nil && (frame.Image.Width != target.Width || frame.Image.Height != target.Height) {
			return fmt.Errorf("%s dimensions differ: %v", name, ErrCalibration)
		}
	}
	return nil
}
