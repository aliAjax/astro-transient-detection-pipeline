package infrastructure

import (
	"fmt"
	"sync/atomic"
)

type Metrics struct {
	requests  uint64
	imports   uint64
	processed uint64
	failures  uint64
}

func (m *Metrics) Request()   { atomic.AddUint64(&m.requests, 1) }
func (m *Metrics) Import()    { atomic.AddUint64(&m.imports, 1) }
func (m *Metrics) Processed() { atomic.AddUint64(&m.processed, 1) }
func (m *Metrics) Failure()   { atomic.AddUint64(&m.failures, 1) }
func (m *Metrics) Text() string {
	return fmt.Sprintf("fits_pipeline_requests_total %d\nfits_pipeline_imports_total %d\nfits_pipeline_processed_total %d\nfits_pipeline_failures_total %d\n", atomic.LoadUint64(&m.requests), atomic.LoadUint64(&m.imports), atomic.LoadUint64(&m.processed), atomic.LoadUint64(&m.failures))
}
