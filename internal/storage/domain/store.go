package domain

import (
	"context"
	"io"
	"time"
)

type Object struct {
	Key       string    `json:"key"`
	Size      int64     `json:"size"`
	SHA256    string    `json:"sha256"`
	CreatedAt time.Time `json:"created_at"`
}
type Store interface {
	Put(context.Context, string, io.Reader, int64) (Object, error)
	Open(context.Context, string) (io.ReadCloser, Object, error)
	Delete(context.Context, string) error
	List(context.Context, string) ([]Object, error)
}
