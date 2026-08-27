package application

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	fd "github.com/enterprise-labs/fits-transient-pipeline/internal/fits/domain"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	"io"
	"math"
	"strings"
)

type Reader struct{ Budget int64 }

func (r Reader) Read(ctx context.Context, src io.Reader) ([]*id.Image, []fd.HDU, error) {
	if r.Budget <= 0 {
		r.Budget = 256 << 20
	}
	br := bufio.NewReaderSize(src, 2880)
	images := []*id.Image{}
	hdus := []fd.HDU{}
	for index := 0; ; index++ {
		h, err := readHeader(ctx, br, index)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, hdus, fmt.Errorf("read FITS header: %w", err)
		}
		hdu := h
		hdu.DataBytes = hdu.PixelCount() * int64(abs(hdu.BITPIX)) / 8
		if hdu.DataBytes > r.Budget {
			return nil, hdus, id.ErrBudget
		}
		img, err := readImage(ctx, br, hdu, r.Budget)
		if err != nil {
			return nil, hdus, fmt.Errorf("read FITS HDU %d data: %w", index, err)
		}
		if img != nil {
			images = append(images, img)
		}
		hdus = append(hdus, hdu)
		if err := skipPadding(br, hdu.DataBytes); err != nil {
			return nil, hdus, err
		}
	}
	return images, hdus, nil
}
func readHeader(ctx context.Context, br *bufio.Reader, index int) (fd.HDU, error) {
	cards := []fd.Card{}
	foundEnd := false
	for {
		if err := ctx.Err(); err != nil {
			return fd.HDU{}, err
		}
		raw := make([]byte, fd.CardSize)
		if _, err := io.ReadFull(br, raw); err != nil {
			return fd.HDU{}, err
		}
		card, err := fd.ParseCard(raw)
		if err != nil {
			return fd.HDU{}, err
		}
		cards = append(cards, card)
		if card.Keyword == "END" {
			foundEnd = true
			break
		}
	}
	if !foundEnd {
		return fd.HDU{}, fmt.Errorf("HDU %d missing END", index)
	}
	headerBytes := len(cards) * fd.CardSize
	pad := ((headerBytes+2879)/2880)*2880 - headerBytes
	if pad > 0 {
		if _, err := io.CopyN(io.Discard, br, int64(pad)); err != nil {
			return fd.HDU{}, fmt.Errorf("skip header padding: %w", err)
		}
	}
	h := fd.NewHeader(cards)
	bitpix, err := h.RequiredInt("BITPIX")
	if err != nil {
		return fd.HDU{}, err
	}
	naxis, err := h.RequiredInt("NAXIS")
	if err != nil {
		return fd.HDU{}, err
	}
	if naxis < 0 || naxis > 8 {
		return fd.HDU{}, fmt.Errorf("invalid NAXIS %d", naxis)
	}
	axes := make([]int, naxis)
	for i := range axes {
		axis, err := h.RequiredInt(fmt.Sprintf("NAXIS%d", i+1))
		if err != nil || axis < 0 || axis > 100000 {
			if err == nil {
				err = fmt.Errorf("invalid axis")
			}
			return fd.HDU{}, err
		}
		axes[i] = int(axis)
	}
	bscale, err := h.Float("BSCALE", 1)
	if err != nil {
		return fd.HDU{}, err
	}
	bzero, err := h.Float("BZERO", 0)
	if err != nil {
		return fd.HDU{}, err
	}
	var blank *int64
	if c, ok := h.Get("BLANK"); ok {
		v, e := c.Int64()
		if e != nil {
			return fd.HDU{}, e
		}
		blank = &v
	}
	return fd.HDU{Index: index, Header: h, BITPIX: int(bitpix), Axes: axes, BScale: bscale, BZero: bzero, Blank: blank}, nil
}
func readImage(ctx context.Context, br *bufio.Reader, h fd.HDU, budget int64) (*id.Image, error) {
	if len(h.Axes) < 2 || h.PixelCount() == 0 {
		return nil, nil
	}
	img, err := id.New(h.Width(), h.Height(), budget)
	if err != nil {
		return nil, err
	}
	img.Header = map[string]string{}
	for _, c := range h.Header.Cards {
		img.Header[c.Keyword] = strings.TrimSpace(c.Value)
	}
	for n := range img.Pixels {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		raw, err := readSample(br, h.BITPIX)
		if err != nil {
			return nil, err
		}
		if h.Blank != nil && raw == float64(*h.Blank) {
			img.Pixels[n] = math.NaN()
			img.Mask[n] = true
		} else {
			img.Pixels[n] = raw*h.BScale + h.BZero
		}
	}
	return img, nil
}
func readSample(r io.Reader, bitpix int) (float64, error) {
	switch bitpix {
	case 8:
		var v uint8
		if err := binary.Read(r, binary.BigEndian, &v); err != nil {
			return 0, err
		}
		return float64(v), nil
	case 16:
		var v int16
		if err := binary.Read(r, binary.BigEndian, &v); err != nil {
			return 0, err
		}
		return float64(v), nil
	case 32:
		var v int32
		if err := binary.Read(r, binary.BigEndian, &v); err != nil {
			return 0, err
		}
		return float64(v), nil
	case 64:
		var v int64
		if err := binary.Read(r, binary.BigEndian, &v); err != nil {
			return 0, err
		}
		return float64(v), nil
	case -32:
		var v float32
		if err := binary.Read(r, binary.BigEndian, &v); err != nil {
			return 0, err
		}
		return float64(v), nil
	case -64:
		var v float64
		if err := binary.Read(r, binary.BigEndian, &v); err != nil {
			return 0, err
		}
		return v, nil
	}
	return 0, fmt.Errorf("unsupported BITPIX %d", bitpix)
}
func skipPadding(r io.Reader, size int64) error {
	pad := (2880 - size%2880) % 2880
	if pad == 0 {
		return nil
	}
	if _, err := io.CopyN(io.Discard, r, pad); err != nil {
		return fmt.Errorf("skip data padding: %w", err)
	}
	return nil
}
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
