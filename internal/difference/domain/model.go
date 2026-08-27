package domain

type Result struct {
	Width  int       `json:"width"`
	Height int       `json:"height"`
	Pixels []float64 `json:"pixels,omitempty"`
	Mask   []bool    `json:"mask,omitempty"`
}
type Config struct {
	Scale bool    `json:"scale"`
	Sigma float64 `json:"sigma"`
}

func (r Result) Clone() Result { return r }
