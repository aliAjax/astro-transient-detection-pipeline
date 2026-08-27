package application

import (
	"fmt"
	wd "github.com/enterprise-labs/fits-transient-pipeline/internal/wcs/domain"
	"strconv"
	"strings"
)

func FromHeader(h map[string]string) (wd.TAN, error) {
	get := func(key string) (float64, error) {
		raw, ok := h[key]
		if !ok {
			return 0, fmt.Errorf("WCS keyword %s missing", key)
		}
		raw = strings.Trim(strings.TrimSpace(raw), "'")
		v, err := strconv.ParseFloat(strings.ReplaceAll(raw, "D", "E"), 64)
		if err != nil {
			return 0, fmt.Errorf("parse %s: %w", key, err)
		}
		return v, nil
	}
	var w wd.TAN
	var err error
	if w.CRPIX1, err = get("CRPIX1"); err != nil {
		return w, err
	}
	if w.CRPIX2, err = get("CRPIX2"); err != nil {
		return w, err
	}
	if w.CRVAL1, err = get("CRVAL1"); err != nil {
		return w, err
	}
	if w.CRVAL2, err = get("CRVAL2"); err != nil {
		return w, err
	}
	if w.CD11, err = get("CD1_1"); err != nil {
		return w, err
	}
	if w.CD12, err = get("CD1_2"); err != nil {
		return w, err
	}
	if w.CD21, err = get("CD2_1"); err != nil {
		return w, err
	}
	if w.CD22, err = get("CD2_2"); err != nil {
		return w, err
	}
	return w, w.Validate()
}
