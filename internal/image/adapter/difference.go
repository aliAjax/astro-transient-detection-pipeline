package adapter

import (
	"fmt"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
)

func FromDifference(result dd.Result, budget int64) (*id.Image, error) {
	image, err := id.New(result.Width, result.Height, budget)
	if err != nil {
		return nil, err
	}
	if len(result.Pixels) != len(image.Pixels) {
		return nil, fmt.Errorf("difference pixel count mismatch")
	}
	copy(image.Pixels, result.Pixels)
	copy(image.Mask, result.Mask)
	return image, nil
}
