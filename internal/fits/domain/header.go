package domain

import (
	"fmt"
	"strings"
)

type Header struct {
	Cards []Card `json:"cards"`
	byKey map[string][]Card
}

func NewHeader(cards []Card) Header {
	h := Header{Cards: append([]Card(nil), cards...), byKey: map[string][]Card{}}
	for _, c := range cards {
		key := strings.ToUpper(c.Keyword)
		h.byKey[key] = append(h.byKey[key], c)
	}
	return h
}
func (h Header) Get(key string) (Card, bool) {
	cards := h.byKey[strings.ToUpper(key)]
	if len(cards) == 0 {
		return Card{}, false
	}
	return cards[len(cards)-1], true
}
func (h Header) RequiredInt(key string) (int64, error) {
	c, ok := h.Get(key)
	if !ok {
		return 0, fmt.Errorf("required FITS keyword %s missing", key)
	}
	return c.Int64()
}
func (h Header) Float(key string, def float64) (float64, error) {
	c, ok := h.Get(key)
	if !ok {
		return def, nil
	}
	return c.Float64()
}
func (h Header) Text(key, def string) string {
	c, ok := h.Get(key)
	if !ok {
		return def
	}
	v, err := c.StringValue()
	if err != nil {
		return strings.TrimSpace(c.Value)
	}
	return v
}
