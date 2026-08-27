package domain

import "time"

type Config struct {
	Listen         string
	DataDir        string
	Token          string
	MemoryBudget   int64
	MaxUpload      int64
	RequestTimeout time.Duration
	Workers        int
}

func Default() Config {
	return Config{Listen: ":18337", DataDir: "./data", Token: "development-token", MemoryBudget: 256 << 20, MaxUpload: 128 << 20, RequestTimeout: 30 * time.Second, Workers: 2}
}
