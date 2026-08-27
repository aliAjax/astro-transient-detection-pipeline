package domain

import (
	"math"
	"testing"
)

func TestTANRoundTrip(t *testing.T) {
	w := TAN{CRPIX1: 32.5, CRPIX2: 32.5, CRVAL1: 180, CRVAL2: 30, CD11: -0.0002777778, CD22: 0.0002777778}
	ra, dec, err := w.PixelToSky(35, 18)
	if err != nil {
		t.Fatal(err)
	}
	x, y, err := w.SkyToPixel(ra, dec)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(x-35) > 1e-6 || math.Abs(y-18) > 1e-6 {
		t.Fatalf("round trip (%v,%v)", x, y)
	}
}
