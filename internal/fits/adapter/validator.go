package adapter

import (
	"fmt"
	fd "github.com/enterprise-labs/fits-transient-pipeline/internal/fits/domain"
)

func ValidateHDU(h fd.HDU) error {
	if h.BITPIX != 8 && h.BITPIX != 16 && h.BITPIX != 32 && h.BITPIX != 64 && h.BITPIX != -32 && h.BITPIX != -64 {
		return fmt.Errorf("unsupported BITPIX %d", h.BITPIX)
	}
	if h.Width() <= 0 || h.Height() <= 0 {
		return fmt.Errorf("HDU has no 2D image")
	}
	if h.BScale == 0 {
		return fmt.Errorf("BSCALE cannot be zero")
	}
	return nil
}
