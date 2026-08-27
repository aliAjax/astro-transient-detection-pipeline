package domain

import (
	"fmt"
	"strconv"
	"strings"
)

const CardSize = 80

type Card struct {
	Keyword string `json:"keyword"`
	Value   string `json:"value,omitempty"`
	Comment string `json:"comment,omitempty"`
	Raw     string `json:"-"`
}

func ParseCard(raw []byte) (Card, error) {
	if len(raw) != CardSize {
		return Card{}, fmt.Errorf("FITS card must be 80 bytes")
	}
	text := string(raw)
	keyword := strings.TrimSpace(text[:8])
	card := Card{Keyword: keyword, Raw: text}
	if keyword == "" || keyword == "COMMENT" || keyword == "HISTORY" {
		card.Comment = strings.TrimSpace(text[8:])
		return card, nil
	}
	if len(text) > 9 && text[8] == '=' {
		value, comment := splitValue(text[10:])
		card.Value = value
		card.Comment = comment
	}
	return card, nil
}
func splitValue(text string) (string, string) {
	quoted := false
	for i, r := range text {
		if r == '\'' {
			quoted = !quoted
		}
		if r == '/' && !quoted {
			return strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+1:])
		}
	}
	return strings.TrimSpace(text), ""
}
func (c Card) StringValue() (string, error) {
	v := strings.TrimSpace(c.Value)
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'"), nil
	}
	return "", fmt.Errorf("%s is not a FITS string", c.Keyword)
}
func (c Card) Int64() (int64, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(c.Value), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", c.Keyword, err)
	}
	return v, nil
}
func (c Card) Float64() (float64, error) {
	value := strings.ReplaceAll(strings.TrimSpace(c.Value), "D", "E")
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", c.Keyword, err)
	}
	return v, nil
}
func (c Card) Bool() (bool, error) {
	switch strings.TrimSpace(c.Value) {
	case "T":
		return true, nil
	case "F":
		return false, nil
	}
	return false, fmt.Errorf("parse %s as boolean", c.Keyword)
}
