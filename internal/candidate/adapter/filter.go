package adapter

import (
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/domain"
	"sort"
)

func Rank(items []cd.Candidate) []cd.Candidate {
	out := append([]cd.Candidate(nil), items...)
	sort.Slice(out, func(i, j int) bool { return out[i].SNR > out[j].SNR })
	return out
}
