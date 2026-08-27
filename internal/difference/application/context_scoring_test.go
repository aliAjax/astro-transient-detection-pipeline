package application

import (
	"context"
	"testing"

	da "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/adapter"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	di "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/infrastructure"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
)

func TestDifferenceStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	science, _ := id.New(2, 2, 1<<20)
	reference, _ := id.New(2, 2, 1<<20)
	science.Pixels = []float64{5, 4, 3, 2}
	reference.Pixels = []float64{1, 1, 1, 1}

	if _, err := Subtract(ctx, science, reference, dd.Config{}); err == nil {
		t.Fatal("subtract ignored canceled context")
	}

	result := dd.Result{Width: 2, Height: 2, Pixels: []float64{4, 3, 2, 1}}
	if got := da.Significant(ctx, result, 0); got != 0 {
		t.Fatal("quality adapter ignored canceled context")
	}

	cache := di.New()
	if err := cache.Put(ctx, "canceled", result); err == nil {
		t.Fatal("difference cache accepted canceled context")
	}
	if err := cache.Put(context.Background(), "snapshot", result); err != nil {
		t.Fatal(err)
	}
	first, ok := cache.Get("snapshot")
	if !ok {
		t.Fatal("missing cached difference result")
	}
	first.Pixels[0] = -999
	second, ok := cache.Get("snapshot")
	if !ok {
		t.Fatal("missing cached difference result after mutation")
	}
	if second.Pixels[0] == -999 {
		t.Fatal("difference cache returned shared result snapshot")
	}
}
