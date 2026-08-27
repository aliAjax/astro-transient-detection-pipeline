package infrastructure

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu        sync.RWMutex
	versions  map[string]string
	published string
}

func New() *Registry { return &Registry{versions: map[string]string{}} }
func (r *Registry) Publish(version, digest string) error {
	if version == "" || digest == "" {
		return fmt.Errorf("version and digest required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.versions[version] = digest
	r.published = version
	return nil
}
func (r *Registry) Current() (string, string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	digest, ok := r.versions[r.published]
	return r.published, digest, ok
}
