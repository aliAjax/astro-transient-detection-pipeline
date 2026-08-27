package domain

type HDU struct {
	Index     int     `json:"index"`
	Header    Header  `json:"header"`
	BITPIX    int     `json:"bitpix"`
	Axes      []int   `json:"axes"`
	BScale    float64 `json:"bscale"`
	BZero     float64 `json:"bzero"`
	Blank     *int64  `json:"blank,omitempty"`
	DataBytes int64   `json:"data_bytes"`
	Checksum  string  `json:"checksum,omitempty"`
}

func (h HDU) PixelCount() int64 {
	if len(h.Axes) == 0 {
		return 0
	}
	n := int64(1)
	for _, axis := range h.Axes {
		n *= int64(axis)
	}
	return n
}
func (h HDU) Width() int {
	if len(h.Axes) > 0 {
		return h.Axes[0]
	}
	return 0
}
func (h HDU) Height() int {
	if len(h.Axes) > 1 {
		return h.Axes[1]
	}
	return 1
}
