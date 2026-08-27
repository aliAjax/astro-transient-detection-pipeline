package application

import (
	"context"
	"testing"

	ca "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/adapter"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/domain"
	ci "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/infrastructure"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
)

func TestCandidateSnapshotsRemainIndependent(t *testing.T) {
	ctx := context.Background()
	sources := []sd.Source{{ID: 7, SNR: 11, Flags: []string{"raw"}}}
	built, err := Build(ctx, "exp-7", sources, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	sources[0].Flags[0] = "mutated"
	if built[0].Source.Flags[0] != "raw" {
		t.Fatal("build result retained caller source flags")
	}
	items := []cd.Candidate{{ID: "low", SNR: 2, Quality: []string{"clean"}, Evidence: []string{"detect"}}, {ID: "high", SNR: 9, Quality: []string{"clean"}, Evidence: []string{"detect"}}}
	ranked := ca.Rank(items)
	ranked[0].Quality[0] = "changed"
	if items[1].Quality[0] != "clean" {
		t.Fatal("ranking changed caller candidate")
	}
	store := ci.New()
	if err := store.Save(ctx, "exp-7", items); err != nil {
		t.Fatal(err)
	}
	items[0].Evidence[0] = "changed"
	first, err := store.List(ctx, "exp-7")
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Evidence[0] != "detect" {
		t.Fatal("stored snapshot retained caller evidence")
	}
	first[0].Quality[0] = "changed"
	second, err := store.List(ctx, "exp-7")
	if err != nil {
		t.Fatal(err)
	}
	if second[0].Quality[0] != "clean" {
		t.Fatal("list result changed stored snapshot")
	}
}
