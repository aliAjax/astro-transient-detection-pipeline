package infrastructure

import (
	"encoding/json"
	"fmt"
	jd "github.com/enterprise-labs/fits-transient-pipeline/internal/job/domain"
	"os"
	"path/filepath"
	"sync"
)

type FileStore struct {
	mu    sync.Mutex
	path  string
	items map[string]jd.Job
}

func Open(path string) (*FileStore, error) {
	s := &FileStore{path: path, items: map[string]jd.Job{}}
	data, err := os.ReadFile(path)
	if err == nil && len(data) > 0 {
		if err := json.Unmarshal(data, &s.items); err != nil {
			return nil, fmt.Errorf("decode jobs: %w", err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}
func (s *FileStore) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0640); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
func (s *FileStore) Put(job jd.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[job.ID] = job
	return s.save()
}
func (s *FileStore) Get(id string) (jd.Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.items[id]
	return j, ok
}
func (s *FileStore) List() []jd.Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]jd.Job, 0, len(s.items))
	for _, j := range s.items {
		out = append(out, j)
	}
	return out
}
