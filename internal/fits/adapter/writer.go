package adapter

import (
	"encoding/binary"
	"fmt"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"io"
	"math"
	"strings"
)

func WriteImage(w io.Writer, img *id.Image, extra map[string]interface{}) error {
	if err := img.Validate(); err != nil {
		return err
	}
	cards := []string{card("SIMPLE", true), card("BITPIX", 16), card("NAXIS", 2), card("NAXIS1", img.Width), card("NAXIS2", img.Height), card("BSCALE", 1), card("BZERO", 0)}
	for _, key := range []string{"CRPIX1", "CRPIX2", "CRVAL1", "CRVAL2", "CD1_1", "CD1_2", "CD2_1", "CD2_2"} {
		if value, ok := extra[key]; ok {
			cards = append(cards, card(key, value))
		}
	}
	cards = append(cards, pad("END"))
	header := strings.Join(cards, "")
	header += strings.Repeat(" ", (2880-len(header)%2880)%2880)
	if _, err := io.WriteString(w, header); err != nil {
		return fmt.Errorf("write FITS header: %w", err)
	}
	for n, value := range img.Pixels {
		v := int16(math.Round(value))
		if len(img.Mask) > n && img.Mask[n] {
			v = 0
		}
		if err := binary.Write(w, binary.BigEndian, v); err != nil {
			return fmt.Errorf("write pixel %d: %w", n, err)
		}
	}
	bytes := img.Width * img.Height * 2
	if padding := (2880 - bytes%2880) % 2880; padding > 0 {
		_, err := w.Write(make([]byte, padding))
		return err
	}
	return nil
}
func card(key string, value interface{}) string {
	var encoded string
	switch v := value.(type) {
	case bool:
		if v {
			encoded = "T"
		} else {
			encoded = "F"
		}
	case string:
		encoded = "'" + strings.ReplaceAll(v, "'", "''") + "'"
	default:
		encoded = fmt.Sprintf("%v", v)
	}
	return pad(fmt.Sprintf("%-8s= %20s", key, encoded))
}
func pad(value string) string {
	if len(value) > 80 {
		return value[:80]
	}
	return value + strings.Repeat(" ", 80-len(value))
}
