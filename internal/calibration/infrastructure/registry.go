package infrastructure

import (
	"context"
	"fmt"
	cd "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/domain"
	"sync"
)

type Registry struct {
	mu     sync.RWMutex
	frames map[string]*cd.Frame
}

func New() *Registry { return &Registry{frames: map[string]*cd.Frame{}} }
func (r *Registry) Put(ctx context.Context, frame *cd.Frame) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if frame == nil || frame.ID == "" {
		return fmt.Errorf("frame id required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frames[frame.ID] = frame
	return nil
}
func (r *Registry) Get(ctx context.Context, id string) (*cd.Frame, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.frames[id]
	if !ok {
		return nil, fmt.Errorf("calibration frame %s not found", id)
	}
	return f, nil
}
