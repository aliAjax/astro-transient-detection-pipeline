package application

import (
	"context"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"testing"
)

func TestSubtractRevealsTransient(t *testing.T) {
	a, _ := id.New(2, 2, 1024)
	b, _ := id.New(2, 2, 1024)
	for n := range a.Pixels {
		a.Pixels[n] = 100
		b.Pixels[n] = 100
	}
	a.Pixels[2] = 500
	result, err := Subtract(context.Background(), a, b, dd.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Pixels[2] != 400 || result.Pixels[0] != 0 {
		t.Fatalf("difference=%v", result.Pixels)
	}
}
