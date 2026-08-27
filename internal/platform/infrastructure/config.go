package infrastructure

import (
	"bufio"
	"fmt"
	pd "github.com/enterprise-labs/fits-transient-pipeline/internal/platform/domain"
	"os"
	"strconv"
	"strings"
	"time"
)

func Load(path string) (pd.Config, error) {
	c := pd.Default()
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return c, fmt.Errorf("open config: %w", err)
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(strings.SplitN(scanner.Text(), "#", 2)[0])
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				apply(&c, strings.TrimSpace(parts[0]), strings.Trim(strings.TrimSpace(parts[1]), "\"'"))
			}
		}
		if err := scanner.Err(); err != nil {
			return c, err
		}
	}
	for _, pair := range [][2]string{{"listen", os.Getenv("FITS_LISTEN")}, {"data_dir", os.Getenv("FITS_DATA_DIR")}, {"token", os.Getenv("FITS_TOKEN")}} {
		if pair[1] != "" {
			apply(&c, pair[0], pair[1])
		}
	}
	if c.Listen == "" || c.DataDir == "" {
		return c, fmt.Errorf("listen and data_dir required")
	}
	return c, nil
}
func apply(c *pd.Config, key, value string) {
	switch key {
	case "listen":
		c.Listen = value
	case "data_dir":
		c.DataDir = value
	case "token":
		c.Token = value
	case "memory_budget":
		c.MemoryBudget, _ = strconv.ParseInt(value, 10, 64)
	case "max_upload":
		c.MaxUpload, _ = strconv.ParseInt(value, 10, 64)
	case "request_timeout":
		if d, err := time.ParseDuration(value); err == nil {
			c.RequestTimeout = d
		}
	case "workers":
		c.Workers, _ = strconv.Atoi(value)
	}
}
