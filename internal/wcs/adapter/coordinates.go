package adapter

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseSexagesimal(value string, hours bool) (float64, error) {
	sign := 1.0
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "-") {
		sign = -1
		value = strings.TrimPrefix(value, "-")
	} else {
		value = strings.TrimPrefix(value, "+")
	}
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == ':' || r == ' ' })
	if len(parts) != 3 {
		return 0, fmt.Errorf("expected three coordinate fields")
	}
	a, _ := strconv.ParseFloat(parts[0], 64)
	b, _ := strconv.ParseFloat(parts[1], 64)
	c, _ := strconv.ParseFloat(parts[2], 64)
	out := sign * (a + b/60 + c/3600)
	if hours {
		out *= 15
	}
	return out, nil
}
