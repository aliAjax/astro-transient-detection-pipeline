package application

import (
	"bytes"
	"context"
	fa "github.com/enterprise-labs/fits-transient-pipeline/internal/fits/adapter"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"testing"
)

func TestWriterReaderRoundTrip(t *testing.T) {
	image, _ := id.New(4, 3, 4096)
	for n := range image.Pixels {
		image.Pixels[n] = float64(n * 2)
	}
	var buffer bytes.Buffer
	if err := fa.WriteImage(&buffer, image, map[string]interface{}{"CRPIX1": 2.5, "CRPIX2": 2.0, "CRVAL1": 180.0, "CRVAL2": 30.0, "CD1_1": -0.001, "CD1_2": 0.0, "CD2_1": 0.0, "CD2_2": 0.001}); err != nil {
		t.Fatal(err)
	}
	images, hdus, err := (Reader{Budget: 1 << 20}).Read(context.Background(), bytes.NewReader(buffer.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 1 || len(hdus) != 1 || images[0].Width != 4 || images[0].Height != 3 {
		t.Fatalf("images=%d hdus=%d", len(images), len(hdus))
	}
	if images[0].Pixels[5] != 10 {
		t.Fatalf("pixel=%v", images[0].Pixels[5])
	}
}
