package adapter

import (
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/domain"
	"sort"
)

func Rank(items []cd.Candidate) []cd.Candidate {
	out := make([]cd.Candidate, len(items))
	for i := range items {
		out[i] = cloneCandidate(items[i])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SNR > out[j].SNR })
	return out
}

func cloneCandidate(c cd.Candidate) cd.Candidate {
	if c.Quality != nil {
		c.Quality = append([]string(nil), c.Quality...)
	}
	if c.Evidence != nil {
		c.Evidence = append([]string(nil), c.Evidence...)
	}
	c.Source = c.Source.Clone()
	return c
}
