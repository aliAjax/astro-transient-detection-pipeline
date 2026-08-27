package domain

import (
	"fmt"
	"math"
)

type TAN struct {
	CRPIX1 float64 `json:"crpix1"`
	CRPIX2 float64 `json:"crpix2"`
	CRVAL1 float64 `json:"crval1"`
	CRVAL2 float64 `json:"crval2"`
	CD11   float64 `json:"cd11"`
	CD12   float64 `json:"cd12"`
	CD21   float64 `json:"cd21"`
	CD22   float64 `json:"cd22"`
}

func (w TAN) Validate() error {
	det := w.CD11*w.CD22 - w.CD12*w.CD21
	if math.Abs(det) < 1e-15 {
		return fmt.Errorf("singular WCS CD matrix")
	}
	if w.CRVAL2 < -90 || w.CRVAL2 > 90 {
		return fmt.Errorf("declination outside range")
	}
	return nil
}
func (w TAN) PixelToSky(x, y float64) (float64, float64, error) {
	if err := w.Validate(); err != nil {
		return 0, 0, err
	}
	dx, dy := x+1-w.CRPIX1, y+1-w.CRPIX2
	xi := (w.CD11*dx + w.CD12*dy) * math.Pi / 180
	eta := (w.CD21*dx + w.CD22*dy) * math.Pi / 180
	ra0 := w.CRVAL1 * math.Pi / 180
	dec0 := w.CRVAL2 * math.Pi / 180
	den := math.Cos(dec0) - eta*math.Sin(dec0)
	ra := math.Atan2(xi, den) + ra0
	dec := math.Atan2(math.Sin(dec0)+eta*math.Cos(dec0), math.Sqrt(den*den+xi*xi))
	return normalizeDeg(ra * 180 / math.Pi), dec * 180 / math.Pi, nil
}
func (w TAN) SkyToPixel(ra, dec float64) (float64, float64, error) {
	if err := w.Validate(); err != nil {
		return 0, 0, err
	}
	rar, decr := ra*math.Pi/180, dec*math.Pi/180
	ra0, dec0 := w.CRVAL1*math.Pi/180, w.CRVAL2*math.Pi/180
	dra := rar - ra0
	cosc := math.Sin(dec0)*math.Sin(decr) + math.Cos(dec0)*math.Cos(decr)*math.Cos(dra)
	if cosc <= 0 {
		return 0, 0, fmt.Errorf("coordinate outside TAN hemisphere")
	}
	xi := math.Cos(decr) * math.Sin(dra) / cosc * 180 / math.Pi
	eta := (math.Cos(dec0)*math.Sin(decr) - math.Sin(dec0)*math.Cos(decr)*math.Cos(dra)) / cosc * 180 / math.Pi
	det := w.CD11*w.CD22 - w.CD12*w.CD21
	dx := (w.CD22*xi - w.CD12*eta) / det
	dy := (-w.CD21*xi + w.CD11*eta) / det
	return dx + w.CRPIX1 - 1, dy + w.CRPIX2 - 1, nil
}
func normalizeDeg(v float64) float64 {
	v = math.Mod(v, 360)
	if v < 0 {
		v += 360
	}
	return v
}
func AngularDistance(ra1, dec1, ra2, dec2 float64) float64 {
	r1, r2 := ra1*math.Pi/180, ra2*math.Pi/180
	d1, d2 := dec1*math.Pi/180, dec2*math.Pi/180
	cosine := math.Sin(d1)*math.Sin(d2) + math.Cos(d1)*math.Cos(d2)*math.Cos(r1-r2)
	if cosine > 1 {
		cosine = 1
	}
	if cosine < -1 {
		cosine = -1
	}
	return math.Acos(cosine) * 180 / math.Pi
}
