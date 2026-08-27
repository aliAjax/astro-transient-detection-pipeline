package application

import (
	"context"
	"testing"

	sa "github.com/enterprise-labs/fits-transient-pipeline/internal/source/adapter"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
	si "github.com/enterprise-labs/fits-transient-pipeline/internal/source/infrastructure"
)

func TestSourceRepositoryReturnsIndependentDetectionSnapshots(t *testing.T) {
	ctx := context.Background()
	emptyFlags := make([]string, 0)
	unflagged := []sd.Source{{ID: 7, SNR: 11, Flags: emptyFlags}}
	filtered := sa.HighConfidence(unflagged, 5)
	if filtered[0].Flags != nil {
		t.Fatal("confidence filter retained empty caller flag backing array")
	}

	sources := []sd.Source{{ID: 8, SNR: 12, Flags: []string{"raw"}}}
	sources[0].Flags[0] = "mutated"
	if sources[0].Flags[0] != "mutated" {
		t.Fatal("unexpected source flag value")
	}

	clone := sources[0].Clone()
	clone.Flags[0] = "changed"
	if sources[0].Flags[0] != "mutated" {
		t.Fatal("Source.Clone returned shared flag backing array")
	}

	repo := si.New()
	if err := repo.Save(ctx, "exp-7", sources); err != nil {
		t.Fatal(err)
	}
	sources[0].Flags[0] = "mutated-again"
	first, err := repo.Get(ctx, "exp-7")
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Flags[0] != "mutated" {
		t.Fatal("repository stored caller source snapshot")
	}
	first[0].Flags[0] = "changed"
	second, err := repo.Get(ctx, "exp-7")
	if err != nil {
		t.Fatal(err)
	}
	if second[0].Flags[0] != "mutated" {
		t.Fatal("repository returned shared source snapshot")
	}
}
