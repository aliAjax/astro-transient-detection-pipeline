package application

import (
	"context"
	"errors"
	"testing"

	ca "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/adapter"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/domain"
	ci "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/infrastructure"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
)

func TestCalibrationErrorChainPreserved(t *testing.T) {
	ctx := context.Background()
	target, err := id.New(2, 2, 1024)
	if err != nil {
		t.Fatal(err)
	}
	bad, err := id.New(1, 1, 1024)
	if err != nil {
		t.Fatal(err)
	}
	set := cd.Set{Bias: &cd.Frame{Image: bad}}

	if err := set.Validate(target); !errors.Is(err, cd.ErrCalibration) {
		t.Fatalf("domain validation lost calibration sentinel: %v", err)
	}
	if err := Apply(ctx, target, set); !errors.Is(err, cd.ErrCalibration) {
		t.Fatalf("application apply lost calibration sentinel: %v", err)
	}
	if _, err := ca.EncodeSet(set); !errors.Is(err, cd.ErrCalibration) {
		t.Fatalf("adapter encode lost calibration sentinel: %v", err)
	}

	reg := ci.New()
	if _, err := reg.Get(ctx, "missing"); !errors.Is(err, cd.ErrCalibrationFrameNotFound) {
		t.Fatalf("registry get lost frame-not-found sentinel: %v", err)
	}
}
