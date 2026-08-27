package application

import (
	"context"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"testing"
)

func TestBiasDarkFlatCalibration(t *testing.T) {
	target, _ := id.New(1, 1, 1024)
	bias, _ := id.New(1, 1, 1024)
	dark, _ := id.New(1, 1, 1024)
	flat, _ := id.New(1, 1, 1024)
	target.Pixels[0] = 120
	bias.Pixels[0] = 10
	dark.Pixels[0] = 2
	flat.Pixels[0] = 2
	set := cd.Set{Bias: &cd.Frame{Image: bias}, Dark: &cd.Frame{Image: dark, Exposure: 5}, Flat: &cd.Frame{Image: flat}}
	if err := Apply(context.Background(), target, set); err != nil {
		t.Fatal(err)
	}
	if target.Pixels[0] != 50 {
		t.Fatalf("calibrated=%v", target.Pixels[0])
	}
}
