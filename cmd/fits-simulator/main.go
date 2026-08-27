package main

import (
	"flag"
	"fmt"
	fa "github.com/enterprise-labs/fits-transient-pipeline/internal/fits/adapter"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"math"
	"os"
)

func main() {
	output := flag.String("output", "science.fits", "output FITS path")
	transient := flag.Bool("transient", false, "add transient source")
	flag.Parse()
	image, _ := id.New(64, 64, 64*64*16)
	for y := 0; y < image.Height; y++ {
		for x := 0; x < image.Width; x++ {
			image.Set(x, y, 100+2*math.Sin(float64(x)/7)+2*math.Cos(float64(y)/9))
		}
	}
	addStar(image, 20, 22, 900, 1.5)
	addStar(image, 45, 40, 700, 1.7)
	if *transient {
		addStar(image, 35, 18, 1200, 1.3)
	}
	file, err := os.Create(*output)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	wcs := map[string]interface{}{"CRPIX1": 32.5, "CRPIX2": 32.5, "CRVAL1": 180.0, "CRVAL2": 30.0, "CD1_1": -0.0002777778, "CD1_2": 0.0, "CD2_1": 0.0, "CD2_2": 0.0002777778}
	if err := fa.WriteImage(file, image, wcs); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %s transient=%v\n", *output, *transient)
}
func addStar(image *id.Image, cx, cy int, amplitude, sigma float64) {
	for y := cy - 5; y <= cy+5; y++ {
		for x := cx - 5; x <= cx+5; x++ {
			n, ok := image.Index(x, y)
			if !ok {
				continue
			}
			dx, dy := float64(x-cx), float64(y-cy)
			image.Pixels[n] += amplitude * math.Exp(-(dx*dx+dy*dy)/(2*sigma*sigma))
		}
	}
}
