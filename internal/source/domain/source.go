package domain

type Source struct {
	ID         int64    `json:"id"`
	X          float64  `json:"x"`
	Y          float64  `json:"y"`
	Flux       float64  `json:"flux"`
	Peak       float64  `json:"peak"`
	Background float64  `json:"background"`
	Sigma      float64  `json:"sigma"`
	SNR        float64  `json:"snr"`
	Pixels     int      `json:"pixels"`
	Flags      []string `json:"flags,omitempty"`
}
type DetectionConfig struct {
	ThresholdSigma float64 `json:"threshold_sigma"`
	MinPixels      int     `json:"min_pixels"`
	KernelRadius   int     `json:"kernel_radius"`
	MaxSources     int     `json:"max_sources"`
}

func (c DetectionConfig) Normalize() DetectionConfig {
	if c.ThresholdSigma <= 0 {
		c.ThresholdSigma = 5
	}
	if c.MinPixels < 1 {
		c.MinPixels = 2
	}
	if c.KernelRadius < 1 {
		c.KernelRadius = 1
	}
	if c.MaxSources < 1 {
		c.MaxSources = 10000
	}
	return c
}

func (s Source) Clone() Source {
	out := s
	if s.Flags != nil {
		out.Flags = append([]string(nil), s.Flags...)
	}
	return out
}
