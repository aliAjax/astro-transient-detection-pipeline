package adapter

import (
	"encoding/json"
	"fmt"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/domain"
)

func EncodeSet(s cd.Set) ([]byte, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encode calibration set: %w", err)
	}
	return b, nil
}
