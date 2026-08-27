package adapter

import sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"

func HighConfidence(sources []sd.Source, minSNR float64) []sd.Source {
	out := make([]sd.Source, 0, len(sources))
	for _, s := range sources {
		if s.SNR >= minSNR && len(s.Flags) == 0 {
			out = append(out, s.Clone())
		}
	}
	return out
}
